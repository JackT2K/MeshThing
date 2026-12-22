package mesh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
	"meshthing/internal/transport"
)

var (
	// ErrNotReady is returned when sending before the node finished its
	// configuration handshake.
	ErrNotReady = errors.New("radio is not ready yet")
	// ErrEmptyMessage is returned for blank text messages.
	ErrEmptyMessage = errors.New("message is empty")
	// ErrMessageTooLong is returned when the UTF-8 payload exceeds 233 bytes.
	ErrMessageTooLong = fmt.Errorf("message is longer than %d bytes", MaxMessageBytes)
)

// Options configures a Client.
type Options struct {
	Mode     string // "ble" or "mock", shown in the UI
	OnChange func() // called (outside locks) whenever state may have changed
	Now      func() time.Time

	// HistoryPath, when set, persists a rolling message log to this JSON file
	// and loads it on startup. HistoryLimit is the number of messages kept
	// (RAM + disk), default 1000, clamped to 50..50000.
	HistoryPath  string
	HistoryLimit int

	// OnNodeTime is called outside the client lock with the node's wall-clock
	// timestamp (seconds since epoch) from a live packet's rx_time.
	OnNodeTime func(unix int64)
	// OnReady is called outside the client lock once the config handshake
	// completes.
	OnReady func()
}

type pendingAck struct {
	id     uint32
	sentAt time.Time
}

// Client speaks the Meshtastic phone API over a Transport.
type Client struct {
	tr   transport.Transport
	recv <-chan *pb.FromRadio
	opts Options
	now  func() time.Time

	mu             sync.Mutex
	link           string // configuring, ready, disconnected
	linkErr        string
	myNum          uint32
	firmware       string
	region         string
	modemPreset    string
	role           string
	hopLimit       uint32
	channels       map[int32]Channel
	channelCfg     map[int32]*pb.Channel
	nodes          map[uint32]*Node
	msgs           []Message
	waypoints      map[uint32]*Waypoint
	pending        map[uint32]*pendingAck
	configID       uint32
	lastConfigReq  time.Time
	lastActivity   time.Time
	configAttempts int
	packetSeq      uint32
	rng            *rand.Rand
	msgLimit       int
	historyPath    string
	historyLimit   int
	historyDirty   chan struct{}
	historyFlush   chan chan struct{}
	historyStop    chan struct{}
	historyDone    chan struct{}
	runDone        chan struct{}

	// Node configuration cache (from FromRadio.Config) and admin protocol.
	deviceCfg      *pb.Config_DeviceConfig
	positionCfg    *pb.Config_PositionConfig
	powerCfg       *pb.Config_PowerConfig
	displayCfg     *pb.Config_DisplayConfig
	loraCfg        *pb.Config_LoRaConfig
	bluetoothCfg   *pb.Config_BluetoothConfig
	networkCfg     *pb.Config_NetworkConfig
	securityCfg    *pb.Config_SecurityConfig
	mqttCfg        *pb.ModuleConfig_MQTTConfig
	telemetryCfg   *pb.ModuleConfig_TelemetryConfig
	storeFwdCfg    *pb.ModuleConfig_StoreForwardConfig
	rangeTestCfg   *pb.ModuleConfig_RangeTestConfig
	cannedCfg      *pb.ModuleConfig_CannedMessageConfig
	neighborCfg    *pb.ModuleConfig_NeighborInfoConfig
	detectionCfg   *pb.ModuleConfig_DetectionSensorConfig
	paxCfg         *pb.ModuleConfig_PaxcounterConfig
	selfUser       *pb.User
	pendingAdmin   map[uint32]chan adminReply
	remotePasskeys map[uint32]adminSession
	remoteStates   map[uint32]*remoteNodeState
	adminPasskey   []byte
	adminPasskeyAt time.Time
}

const (
	defaultStoredMessages = 1000
	minHistoryLimit       = 50
	maxHistoryLimit       = 50000
	// configIdleRetry is how long the client waits without receiving any
	// FromRadio packet before resending WantConfig. Dumps of large node DBs
	// (80+ nodes over BLE) take several seconds; retrying on a fixed timer
	// would restart the dump and it would never finish.
	configIdleRetry   = 6 * time.Second
	maxConfigAttempts = 15
	ackTimeout        = 25 * time.Second
)

// New creates a Client bound to an already connected transport.
func New(tr transport.Transport, opts Options) *Client {
	if opts.Mode == "" {
		opts.Mode = "ble"
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	limit := opts.HistoryLimit
	if limit <= 0 {
		limit = defaultStoredMessages
	}
	if limit < minHistoryLimit {
		limit = minHistoryLimit
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}
	historyPath := strings.TrimSpace(opts.HistoryPath)
	c := &Client{
		tr:             tr,
		recv:           tr.Recv(),
		opts:           opts,
		now:            opts.Now,
		link:           "configuring",
		channels:       map[int32]Channel{},
		channelCfg:     map[int32]*pb.Channel{},
		nodes:          map[uint32]*Node{},
		pending:        map[uint32]*pendingAck{},
		pendingAdmin:   map[uint32]chan adminReply{},
		remotePasskeys: map[uint32]adminSession{},
		remoteStates:   map[uint32]*remoteNodeState{},
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
		hopLimit:       3,
		msgLimit:       limit,
		historyPath:    historyPath,
		historyLimit:   limit,
		runDone:        make(chan struct{}),
	}
	if historyPath != "" {
		c.historyDirty = make(chan struct{}, 1)
		c.historyFlush = make(chan chan struct{}, 1)
		if loaded, err := loadHistoryFile(historyPath); err == nil {
			if len(loaded) > limit {
				loaded = loaded[len(loaded)-limit:]
			}
			c.msgs = loaded
		} else if !os.IsNotExist(err) {
			slog.Warn("could not load message history", "path", historyPath, "err", err)
		}
	}
	return c
}

func loadHistoryFile(path string) ([]Message, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	var msgs []Message
	if err := json.Unmarshal(data, &msgs); err != nil {
		return nil, fmt.Errorf("parse message history: %w", err)
	}
	return msgs, nil
}

func (c *Client) changed() {
	if c.opts.OnChange != nil {
		c.opts.OnChange()
	}
}

// Ready reports whether the configuration handshake completed.
func (c *Client) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.link == "ready"
}

// Run drives the session until ctx is cancelled or the transport closes.
// It always sends the WantConfig request first, retrying until the node
// answers with ConfigCompleteId, then keeps the link alive with heartbeats.
func (c *Client) Run(ctx context.Context) error {
	defer close(c.runDone)
	if c.historyPath != "" {
		c.historyStop = make(chan struct{})
		c.historyDone = make(chan struct{})
		go c.historyLoop()
		defer func() {
			close(c.historyStop)
			<-c.historyDone
		}()
	}
	c.mu.Lock()
	c.link = "configuring"
	c.mu.Unlock()
	if err := c.startConfig(); err != nil {
		return c.failLink(err)
	}
	c.changed()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			_ = c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Disconnect{Disconnect: true}})
			c.setLink("disconnected", "")
			c.changed()
			return ctx.Err()
		case fr, ok := <-c.recv:
			if !ok {
				return c.failLink(errors.New("node disconnected"))
			}
			c.mu.Lock()
			c.lastActivity = c.now()
			c.mu.Unlock()
			c.handleFromRadio(fr)
			c.changed()
		case <-ticker.C:
			changed, err := c.tick()
			if err != nil {
				return c.failLink(err)
			}
			if changed {
				c.changed()
			}
		case <-heartbeat.C:
			if c.Ready() {
				// Keeps serial/Bluetooth connections from idling out; new
				// firmware understands Heartbeat, old firmware ignores it.
				_ = c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Heartbeat{Heartbeat: &pb.Heartbeat{}}})
			}
		}
	}
}

func (c *Client) setLink(link, errMsg string) {
	c.mu.Lock()
	c.link = link
	c.linkErr = errMsg
	c.mu.Unlock()
}

func (c *Client) failLink(err error) error {
	c.setLink("disconnected", err.Error())
	if c.opts.OnChange != nil {
		c.opts.OnChange()
	}
	return err
}

func (c *Client) startConfig() error {
	c.mu.Lock()
	id := c.rng.Uint32()
	if id == 0 {
		id = 1
	}
	c.configID = id
	c.configAttempts++
	c.lastConfigReq = c.now()
	c.mu.Unlock()
	return c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_WantConfigId{WantConfigId: id}})
}

func (c *Client) tick() (bool, error) {
	now := c.now()

	c.mu.Lock()
	link := c.link
	lastReq := c.lastConfigReq
	attempts := c.configAttempts
	c.mu.Unlock()

	if link != "ready" {
		c.mu.Lock()
		lastActivity := c.lastActivity
		c.mu.Unlock()
		idleSince := lastReq
		if lastActivity.After(idleSince) {
			idleSince = lastActivity
		}
		if now.Sub(idleSince) >= configIdleRetry {
			if attempts >= maxConfigAttempts {
				return false, errors.New("timed out waiting for the node to send its configuration")
			}
			if err := c.startConfig(); err != nil {
				return false, err
			}
			return true, nil
		}
	}

	changed := false
	c.mu.Lock()
	for id, p := range c.pending {
		if now.Sub(p.sentAt) < ackTimeout {
			continue
		}
		if m := c.findMsgLocked(id); m != nil && m.Mine && m.Status != "delivered" && m.Status != "failed" {
			m.Status = "no_ack"
			m.StatusDetail = ""
			changed = true
		}
		delete(c.pending, id)
	}
	c.mu.Unlock()
	return changed, nil
}

func (c *Client) handleFromRadio(fr *pb.FromRadio) {
	if fr == nil {
		return
	}
	var nodeTime int64
	var becameReady bool
	c.mu.Lock()
	switch v := fr.PayloadVariant.(type) {
	case *pb.FromRadio_MyInfo:
		if mi := v.MyInfo; mi != nil {
			c.myNum = mi.MyNodeNum
			if mi.PioEnv != "" {
				c.firmware = mi.PioEnv
			}
			if c.myNum != 0 {
				_ = c.ensureNodeLocked(c.myNum)
			}
		}
	case *pb.FromRadio_NodeInfo:
		c.applyNodeInfoLocked(v.NodeInfo)
	case *pb.FromRadio_Channel:
		c.applyChannelLocked(v.Channel)
	case *pb.FromRadio_Config:
		c.applyConfigLocked(v.Config)
	case *pb.FromRadio_ConfigCompleteId:
		if v.ConfigCompleteId == c.configID && c.link != "ready" {
			c.link = "ready"
			c.linkErr = ""
			becameReady = true
		}
	case *pb.FromRadio_Packet:
		if p := v.Packet; p != nil && p.RxTime != nil && *p.RxTime > 1_600_000_000 {
			nodeTime = int64(*p.RxTime)
		}
		c.handlePacketLocked(v.Packet)
	case *pb.FromRadio_ModuleConfig:
		c.applyModuleConfigLocked(v.ModuleConfig)
	case *pb.FromRadio_QueueStatus, *pb.FromRadio_LogRecord,
		*pb.FromRadio_Metadata, *pb.FromRadio_DeviceuiConfig, *pb.FromRadio_Rebooted,
		*pb.FromRadio_MqttClientProxyMessage, *pb.FromRadio_XmodemPacket:
		// Not needed by this client.
	}
	c.mu.Unlock()
	if nodeTime > 0 && c.opts.OnNodeTime != nil {
		c.opts.OnNodeTime(nodeTime)
	}
	if becameReady && c.opts.OnReady != nil {
		c.opts.OnReady()
	}
}

func (c *Client) ensureNodeLocked(num uint32) *Node {
	if n, ok := c.nodes[num]; ok {
		return n
	}
	n := &Node{
		Num:       num,
		UserID:    fmt.Sprintf("!%08x", num),
		LongName:  fmt.Sprintf("!%08x", num),
		ShortName: fmt.Sprintf("%04X", num&0xFFFF),
		HopsAway:  -1,
		IsSelf:    num == c.myNum,
	}
	c.nodes[num] = n
	return n
}

func (c *Client) applyNodeInfoLocked(n *pb.NodeInfo) {
	if n == nil || n.Num == 0 {
		return
	}
	node := c.ensureNodeLocked(n.Num)
	if n.Num == c.myNum && n.GetUser() != nil {
		c.selfUser = proto.Clone(n.GetUser()).(*pb.User)
	}
	c.applyUserLocked(node, n.GetUser())
	if pos := n.GetPosition(); pos != nil {
		applyPosition(node, pos)
	}
	if dm := n.GetDeviceMetrics(); dm != nil {
		applyMetrics(node, dm)
	}
	node.Snr = n.Snr
	if n.LastHeard != 0 {
		node.LastHeard = n.LastHeard
	}
	node.HopsAway = int32(n.GetHopsAway())
	node.ViaMqtt = n.ViaMqtt
	node.IsFavorite = n.IsFavorite
	node.IsSelf = n.Num == c.myNum
}

func (c *Client) applyUserLocked(node *Node, u *pb.User) {
	if u == nil {
		return
	}
	if u.LongName != "" {
		node.LongName = u.LongName
	}
	if u.ShortName != "" {
		node.ShortName = u.ShortName
	}
	if u.Id != "" {
		node.UserID = u.Id
	}
	if name, ok := pb.HardwareModel_name[int32(u.HwModel)]; ok && u.HwModel != 0 {
		node.HwModel = name
	}
	if name, ok := pb.Config_DeviceConfig_Role_name[int32(u.Role)]; ok {
		node.Role = cleanEnum(name, "")
	}
}

func applyPosition(node *Node, pos *pb.Position) {
	if pos == nil {
		return
	}
	latI, lonI := pos.GetLatitudeI(), pos.GetLongitudeI()
	if latI != 0 || lonI != 0 {
		lat := float64(latI) / 1e7
		lon := float64(lonI) / 1e7
		node.Latitude = &lat
		node.Longitude = &lon
	}
	if alt := pos.GetAltitude(); alt != 0 {
		node.Altitude = &alt
	}
}

func float32Ptr(v float32) *float32 { return &v }
func uint32Ptr(v uint32) *uint32    { return &v }

func applyMetrics(node *Node, dm *pb.DeviceMetrics) {
	if dm == nil {
		return
	}
	if bl := dm.GetBatteryLevel(); bl != 0 {
		b := int(bl)
		node.Battery = &b
	}
	if v := dm.GetVoltage(); v != 0 {
		node.Voltage = v
	}
	if v := dm.GetChannelUtilization(); v != 0 {
		node.ChannelUtilization = float32Ptr(v)
	}
	if v := dm.GetAirUtilTx(); v != 0 {
		node.AirUtilTx = float32Ptr(v)
	}
	if v := dm.GetUptimeSeconds(); v != 0 {
		node.UptimeSeconds = uint32Ptr(v)
	}
}

func applyEnvironmentMetrics(node *Node, em *pb.EnvironmentMetrics) {
	if em == nil {
		return
	}
	if v := em.GetTemperature(); v != 0 {
		node.EnvTemperature = float32Ptr(v)
	}
	if v := em.GetRelativeHumidity(); v != 0 {
		node.EnvHumidity = float32Ptr(v)
	}
	if v := em.GetBarometricPressure(); v != 0 {
		node.EnvPressure = float32Ptr(v)
	}
	if v := em.GetGasResistance(); v != 0 {
		node.EnvGasResistance = float32Ptr(v)
	}
	if v := em.GetVoltage(); v != 0 {
		node.EnvVoltage = float32Ptr(v)
	}
	if v := em.GetCurrent(); v != 0 {
		node.EnvCurrent = float32Ptr(v)
	}
	if v := em.GetLux(); v != 0 {
		node.EnvLux = float32Ptr(v)
	}
	if v := em.GetIaq(); v != 0 {
		node.EnvIaq = uint32Ptr(v)
	}
}

func applyAirQualityMetrics(node *Node, aq *pb.AirQualityMetrics) {
	if aq == nil {
		return
	}
	if v := aq.GetPm25Standard(); v != 0 {
		node.AirPm25 = uint32Ptr(v)
	}
	if v := aq.GetPm10Standard(); v != 0 {
		node.AirPm10 = uint32Ptr(v)
	}
	if v := aq.GetPm100Standard(); v != 0 {
		node.AirPm100 = uint32Ptr(v)
	}
}

func applyLocalStats(node *Node, ls *pb.LocalStats) {
	if ls == nil {
		return
	}
	if v := ls.GetChannelUtilization(); v != 0 {
		node.ChannelUtilization = float32Ptr(v)
	}
	if v := ls.GetAirUtilTx(); v != 0 {
		node.AirUtilTx = float32Ptr(v)
	}
	if v := ls.GetUptimeSeconds(); v != 0 {
		node.UptimeSeconds = uint32Ptr(v)
	}
}

func (c *Client) applyChannelLocked(ch *pb.Channel) {
	if ch == nil {
		return
	}
	if ch.Role == pb.Channel_DISABLED {
		delete(c.channels, ch.Index)
		delete(c.channelCfg, ch.Index)
		return
	}
	c.channelCfg[ch.Index] = proto.Clone(ch).(*pb.Channel)
	name := ""
	if s := ch.GetSettings(); s != nil {
		name = s.Name
	}
	primary := ch.Role == pb.Channel_PRIMARY || ch.Index == 0
	if name == "" {
		if primary {
			name = "Primary"
		} else {
			name = fmt.Sprintf("Channel %d", ch.Index+1)
		}
	}
	role := "secondary"
	if primary {
		role = "primary"
	}
	c.channels[ch.Index] = Channel{Index: ch.Index, Name: name, Role: role, Primary: primary}
}

func (c *Client) applyConfigLocked(cfg *pb.Config) {
	if cfg == nil {
		return
	}
	switch v := cfg.PayloadVariant.(type) {
	case *pb.Config_Lora:
		if v.Lora != nil {
			c.loraCfg = proto.Clone(v.Lora).(*pb.Config_LoRaConfig)
		}
	case *pb.Config_Device:
		if v.Device != nil {
			c.deviceCfg = proto.Clone(v.Device).(*pb.Config_DeviceConfig)
		}
	case *pb.Config_Position:
		if v.Position != nil {
			c.positionCfg = proto.Clone(v.Position).(*pb.Config_PositionConfig)
		}
	case *pb.Config_Power:
		if v.Power != nil {
			c.powerCfg = proto.Clone(v.Power).(*pb.Config_PowerConfig)
		}
	case *pb.Config_Display:
		if v.Display != nil {
			c.displayCfg = proto.Clone(v.Display).(*pb.Config_DisplayConfig)
		}
	case *pb.Config_Bluetooth:
		if v.Bluetooth != nil {
			c.bluetoothCfg = proto.Clone(v.Bluetooth).(*pb.Config_BluetoothConfig)
		}
	case *pb.Config_Network:
		if v.Network != nil {
			c.networkCfg = proto.Clone(v.Network).(*pb.Config_NetworkConfig)
		}
	case *pb.Config_Security:
		if v.Security != nil {
			c.securityCfg = proto.Clone(v.Security).(*pb.Config_SecurityConfig)
		}
	}
	if l := cfg.GetLora(); l != nil {
		if l.HopLimit > 0 {
			c.hopLimit = l.HopLimit
		}
		c.region = cleanEnum(pb.Config_LoRaConfig_RegionCode_name[int32(l.Region)], "REGION_")
		if l.UsePreset {
			c.modemPreset = cleanEnum(pb.Config_LoRaConfig_ModemPreset_name[int32(l.ModemPreset)], "")
		} else {
			c.modemPreset = "custom"
		}
	}
	if d := cfg.GetDevice(); d != nil {
		c.role = cleanEnum(pb.Config_DeviceConfig_Role_name[int32(d.Role)], "")
	}
}

func cleanEnum(name, prefix string) string {
	name = strings.TrimPrefix(name, prefix)
	name = strings.ReplaceAll(name, "_", " ")
	if name == "UNSET" {
		return ""
	}
	return name
}

func (c *Client) applyModuleConfigLocked(mc *pb.ModuleConfig) {
	if mc == nil {
		return
	}
	switch v := mc.PayloadVariant.(type) {
	case *pb.ModuleConfig_Mqtt:
		if v.Mqtt != nil {
			c.mqttCfg = proto.Clone(v.Mqtt).(*pb.ModuleConfig_MQTTConfig)
		}
	case *pb.ModuleConfig_Telemetry:
		if v.Telemetry != nil {
			c.telemetryCfg = proto.Clone(v.Telemetry).(*pb.ModuleConfig_TelemetryConfig)
		}
	case *pb.ModuleConfig_StoreForward:
		if v.StoreForward != nil {
			c.storeFwdCfg = proto.Clone(v.StoreForward).(*pb.ModuleConfig_StoreForwardConfig)
		}
	case *pb.ModuleConfig_RangeTest:
		if v.RangeTest != nil {
			c.rangeTestCfg = proto.Clone(v.RangeTest).(*pb.ModuleConfig_RangeTestConfig)
		}
	case *pb.ModuleConfig_CannedMessage:
		if v.CannedMessage != nil {
			c.cannedCfg = proto.Clone(v.CannedMessage).(*pb.ModuleConfig_CannedMessageConfig)
		}
	case *pb.ModuleConfig_NeighborInfo:
		if v.NeighborInfo != nil {
			c.neighborCfg = proto.Clone(v.NeighborInfo).(*pb.ModuleConfig_NeighborInfoConfig)
		}
	case *pb.ModuleConfig_DetectionSensor:
		if v.DetectionSensor != nil {
			c.detectionCfg = proto.Clone(v.DetectionSensor).(*pb.ModuleConfig_DetectionSensorConfig)
		}
	case *pb.ModuleConfig_Paxcounter:
		if v.Paxcounter != nil {
			c.paxCfg = proto.Clone(v.Paxcounter).(*pb.ModuleConfig_PaxcounterConfig)
		}
	}
}

func (c *Client) handlePacketLocked(p *pb.MeshPacket) {
	if p == nil {
		return
	}
	dec := p.GetDecoded()
	if dec == nil {
		// Encrypted packets that are not addressed to us cannot be decoded by
		// the phone API. The node only forwards decrypted traffic for us.
		return
	}
	now := c.now()
	from := p.From

	switch dec.Portnum {
	case pb.PortNum_TEXT_MESSAGE_APP:
		c.handleTextLocked(p, dec, now)
	case pb.PortNum_ROUTING_APP:
		c.handleRoutingLocked(p, dec)
	case pb.PortNum_NODEINFO_APP:
		var u pb.User
		if err := proto.Unmarshal(dec.Payload, &u); err != nil || from == 0 {
			return
		}
		node := c.ensureNodeLocked(from)
		node.LastHeard = uint32(now.Unix())
		c.applyUserLocked(node, &u)
	case pb.PortNum_POSITION_APP:
		var pos pb.Position
		if err := proto.Unmarshal(dec.Payload, &pos); err != nil || from == 0 {
			return
		}
		node := c.ensureNodeLocked(from)
		applyPosition(node, &pos)
		node.LastHeard = uint32(now.Unix())
	case pb.PortNum_TELEMETRY_APP:
		var tel pb.Telemetry
		if err := proto.Unmarshal(dec.Payload, &tel); err != nil || from == 0 {
			return
		}
		node := c.ensureNodeLocked(from)
		updated := false
		if dm := tel.GetDeviceMetrics(); dm != nil {
			applyMetrics(node, dm)
			updated = true
		}
		if em := tel.GetEnvironmentMetrics(); em != nil {
			applyEnvironmentMetrics(node, em)
			updated = true
		}
		if aq := tel.GetAirQualityMetrics(); aq != nil {
			applyAirQualityMetrics(node, aq)
			updated = true
		}
		if ls := tel.GetLocalStats(); ls != nil {
			applyLocalStats(node, ls)
			updated = true
		}
		if updated {
			switch {
			case tel.GetTime() != 0:
				node.TelemetryTime = int64(tel.GetTime())
			case p.RxTime != nil && *p.RxTime > 1_600_000_000:
				node.TelemetryTime = int64(*p.RxTime)
			default:
				node.TelemetryTime = now.Unix()
			}
			node.LastHeard = uint32(now.Unix())
		}
	case pb.PortNum_TRACEROUTE_APP:
		var rd pb.RouteDiscovery
		if err := proto.Unmarshal(dec.Payload, &rd); err != nil || from == 0 {
			return
		}
		node := c.ensureNodeLocked(from)
		tr := &TracerouteResult{
			Time:       now.Unix(),
			Route:      append([]uint32(nil), rd.GetRoute()...),
			RouteBack:  append([]uint32(nil), rd.GetRouteBack()...),
			SnrTowards: append([]int32(nil), rd.GetSnrTowards()...),
			SnrBack:    append([]int32(nil), rd.GetSnrBack()...),
		}
		if p.RxTime != nil && *p.RxTime > 1_600_000_000 {
			tr.Time = int64(*p.RxTime)
		}
		node.Traceroute = tr
		node.LastHeard = uint32(now.Unix())
	case pb.PortNum_NEIGHBORINFO_APP:
		var ni pb.NeighborInfo
		if err := proto.Unmarshal(dec.Payload, &ni); err != nil || from == 0 {
			return
		}
		node := c.ensureNodeLocked(from)
		neighbors := make([]Neighbor, 0, len(ni.GetNeighbors()))
		for _, nb := range ni.GetNeighbors() {
			if nb == nil || nb.NodeId == 0 {
				continue
			}
			neighbors = append(neighbors, Neighbor{NodeID: nb.NodeId, Snr: nb.Snr})
		}
		sort.Slice(neighbors, func(i, j int) bool { return neighbors[i].NodeID < neighbors[j].NodeID })
		node.Neighbors = neighbors
		ts := now.Unix()
		if p.RxTime != nil && *p.RxTime > 1_600_000_000 {
			ts = int64(*p.RxTime)
		}
		node.NeighborTime = ts
		node.LastHeard = uint32(now.Unix())
		c.changed()
	case pb.PortNum_WAYPOINT_APP:
		var wp pb.Waypoint
		if err := proto.Unmarshal(dec.Payload, &wp); err != nil || from == 0 {
			return
		}
		wpID := wp.GetId()
		if wpID == 0 {
			wpID = p.Id
		}
		expire := wp.GetExpire()
		// Firmware uses expire=1 for a deletion broadcast; the Python CLI sends
		// an id-only packet with expire=0 and no position/name. Handle both.
		isDelete := expire == 1 || (expire == 0 && wp.GetLatitudeI() == 0 && wp.GetLongitudeI() == 0 &&
			wp.GetName() == "" && wp.GetDescription() == "")
		if isDelete {
			if c.waypoints != nil {
				if _, ok := c.waypoints[wpID]; ok {
					delete(c.waypoints, wpID)
					c.changed()
				}
			}
			return
		}
		if wp.GetLatitudeI() == 0 && wp.GetLongitudeI() == 0 {
			return
		}
		ts := now.Unix()
		if p.RxTime != nil && *p.RxTime > 1_600_000_000 {
			ts = int64(*p.RxTime)
		}
		const neverExpire = uint32(0x7FFFFFFF)
		if expire > 1 && expire != neverExpire && int64(expire) <= ts {
			if c.waypoints != nil {
				if _, ok := c.waypoints[wpID]; ok {
					delete(c.waypoints, wpID)
					c.changed()
				}
			}
			return
		}
		entry := &Waypoint{
			ID:          wpID,
			From:        from,
			Channel:     p.Channel,
			Name:        wp.GetName(),
			Description: wp.GetDescription(),
			Icon:        wp.GetIcon(),
			Latitude:    float64(wp.GetLatitudeI()) * 1e-7,
			Longitude:   float64(wp.GetLongitudeI()) * 1e-7,
			Expire:      int64(expire),
			LockedTo:    wp.GetLockedTo(),
			Time:        ts,
			Mine:        from == c.myNum,
		}
		if c.waypoints == nil {
			c.waypoints = map[uint32]*Waypoint{}
		}
		c.waypoints[entry.ID] = entry
		if node := c.nodes[from]; node != nil {
			node.LastHeard = uint32(now.Unix())
		}
		c.changed()
	case pb.PortNum_ADMIN_APP:
		c.handleAdminLocked(p, dec, now)
	}
}

func (c *Client) handleTextLocked(p *pb.MeshPacket, dec *pb.Data, now time.Time) {
	from, to := p.From, p.To
	text := string(dec.Payload)
	if strings.TrimSpace(text) == "" {
		return
	}
	if from == 0 {
		return
	}
	// Ignore echoes of messages we sent ourselves; they are already stored
	// locally with delivery status.
	if from == c.myNum && c.findMsgLocked(p.Id) != nil {
		return
	}
	broadcast := to == BroadcastAddr || to == 0
	if !broadcast && to != c.myNum && from != c.myNum {
		return
	}
	// Drop duplicates (same sender and packet id) from retransmissions.
	if p.Id != 0 {
		for i := range c.msgs {
			if c.msgs[i].ID == p.Id && c.msgs[i].From == from {
				return
			}
		}
	}
	ts := now.Unix()
	if p.RxTime != nil && *p.RxTime > 0 {
		ts = int64(*p.RxTime)
	}
	msg := Message{
		ID:       p.Id,
		From:     from,
		To:       to,
		Channel:  p.Channel,
		Text:     text,
		ReplyID:  dec.ReplyId,
		Reaction: dec.Emoji != 0,
		Time:     ts,
		RxSnr:    p.RxSnr,
		Hops:     hopsFromPacket(p),
		Direct:   !broadcast,
		Mine:     from == c.myNum,
	}
	c.appendMsgLocked(msg)
	if from != c.myNum {
		node := c.ensureNodeLocked(from)
		node.LastHeard = uint32(now.Unix())
	}
}

func hopsFromPacket(p *pb.MeshPacket) *int32 {
	if p.HopStart == 0 {
		return nil
	}
	h := int32(p.HopStart) - int32(p.HopLimit)
	if h < 0 {
		h = 0
	}
	return &h
}

func (c *Client) handleRoutingLocked(p *pb.MeshPacket, dec *pb.Data) {
	var routing pb.Routing
	if err := proto.Unmarshal(dec.Payload, &routing); err != nil {
		return
	}
	reqID := dec.RequestId
	if reqID == 0 {
		reqID = dec.ReplyId
	}
	if reqID == 0 {
		reqID = p.Id
	}
	if reqID == 0 {
		return
	}
	errCode := routing.GetErrorReason()
	if errCode == pb.Routing_NONE {
		c.setMsgStatusLocked(reqID, "delivered", "")
	} else {
		detail := strings.ToLower(strings.ReplaceAll(errCode.String(), "_", " "))
		c.setMsgStatusLocked(reqID, "failed", detail)
	}
	delete(c.pending, reqID)
	if ch := c.pendingAdmin[reqID]; ch != nil {
		select {
		case ch <- adminReply{ack: errCode == pb.Routing_NONE, errCode: int32(errCode)}:
		default:
		}
	}
}

func (c *Client) findMsgLocked(id uint32) *Message {
	if id == 0 {
		return nil
	}
	for i := len(c.msgs) - 1; i >= 0; i-- {
		if c.msgs[i].ID == id {
			return &c.msgs[i]
		}
	}
	return nil
}

func (c *Client) setMsgStatusLocked(id uint32, status, detail string) {
	m := c.findMsgLocked(id)
	if m == nil || !m.Mine {
		return
	}
	// Never downgrade a confirmed delivery.
	if m.Status == "delivered" && status != "delivered" {
		return
	}
	if m.Status == status && m.StatusDetail == detail {
		return
	}
	m.Status = status
	m.StatusDetail = detail
	c.markHistoryDirtyLocked()
}

func (c *Client) appendMsgLocked(msg Message) {
	c.msgs = append(c.msgs, msg)
	if len(c.msgs) > c.msgLimit {
		c.msgs = append([]Message(nil), c.msgs[len(c.msgs)-c.msgLimit:]...)
	}
	c.markHistoryDirtyLocked()
}

func (c *Client) markHistoryDirtyLocked() {
	if c.historyPath == "" || c.historyDirty == nil {
		return
	}
	select {
	case c.historyDirty <- struct{}{}:
	default:
	}
}

// historyLoop debounces disk writes and flushes on shutdown.
func (c *Client) historyLoop() {
	defer close(c.historyDone)
	for {
		select {
		case <-c.historyStop:
			c.flushHistory()
			return
		case ack := <-c.historyFlush:
			c.flushHistory()
			close(ack)
		case <-c.historyDirty:
			// Coalesce bursts (e.g. config sync / multiple status changes).
		debounce:
			for {
				select {
				case <-c.historyStop:
					c.flushHistory()
					return
				case ack := <-c.historyFlush:
					c.flushHistory()
					close(ack)
				case <-c.historyDirty:
					continue
				case <-time.After(400 * time.Millisecond):
					break debounce
				}
			}
			c.flushHistory()
		}
	}
}

// SetHistoryLimit changes how many messages are retained (RAM and disk).
func (c *Client) SetHistoryLimit(limit int) {
	if limit < minHistoryLimit {
		limit = minHistoryLimit
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}
	c.mu.Lock()
	changed := c.msgLimit != limit
	c.msgLimit = limit
	c.historyLimit = limit
	if len(c.msgs) > limit {
		c.msgs = append([]Message(nil), c.msgs[len(c.msgs)-limit:]...)
		c.markHistoryDirtyLocked()
	} else if changed {
		c.markHistoryDirtyLocked()
	}
	c.mu.Unlock()
	if changed {
		c.changed()
	}
}

// MessageCount returns the number of retained messages.
func (c *Client) MessageCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.msgs)
}

// ClearHistory removes all stored messages from RAM and the rolling log.
func (c *Client) ClearHistory() {
	c.mu.Lock()
	c.msgs = nil
	c.markHistoryDirtyLocked()
	flushCh := c.historyFlush
	stop := c.historyStop
	c.mu.Unlock()
	if c.historyPath != "" {
		if flushCh != nil && stop != nil {
			ack := make(chan struct{})
			select {
			case flushCh <- ack:
				select {
				case <-ack:
				case <-stop:
				}
			case <-stop:
			}
		} else {
			c.flushHistory()
		}
	}
	c.changed()
}

func (c *Client) flushHistory() {
	if c.historyPath == "" {
		return
	}
	c.mu.Lock()
	msgs := append([]Message(nil), c.msgs...)
	limit := c.historyLimit
	c.mu.Unlock()
	if len(msgs) > limit {
		msgs = msgs[len(msgs)-limit:]
	}
	if err := writeHistoryFile(c.historyPath, msgs); err != nil {
		slog.Warn("could not persist message history", "path", c.historyPath, "err", err)
	}
}

func writeHistoryFile(path string, msgs []Message) error {
	data, err := json.Marshal(msgs)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (c *Client) nextPacketIDLocked() uint32 {
	for i := 0; i < 16; i++ {
		// Same scheme as the official Python client: a 10-bit counter in the
		// low bits and 22 random bits above it.
		c.packetSeq = (c.packetSeq + 1) & 0x3FF
		id := c.packetSeq | ((c.rng.Uint32() & 0x3FFFFF) << 10)
		if id == 0 {
			continue
		}
		if _, busy := c.pending[id]; busy {
			continue
		}
		if c.findMsgLocked(id) != nil {
			continue
		}
		return id
	}
	c.packetSeq = (c.packetSeq + 1) & 0x3FF
	return c.packetSeq
}

// SendText sends a text message either to a channel (req.Dest == 0 or
// BroadcastAddr) or as a direct message to req.Dest. Direct messages are
// always acknowledged by the destination node and sent on the primary channel.
func (c *Client) SendText(req SendRequest) (uint32, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return 0, ErrEmptyMessage
	}
	if len([]byte(text)) > MaxMessageBytes {
		return 0, ErrMessageTooLong
	}
	now := c.now()

	c.mu.Lock()
	if c.link != "ready" {
		c.mu.Unlock()
		return 0, ErrNotReady
	}
	to := req.Dest
	channel := req.Channel
	direct := to != 0 && to != BroadcastAddr
	if direct {
		if to == c.myNum {
			c.mu.Unlock()
			return 0, errors.New("cannot send a direct message to this node")
		}
		channel = 0 // Meshtastic direct messages go over the primary channel
	} else {
		to = BroadcastAddr
		c.ensurePrimaryChannelLocked()
		if _, ok := c.channels[int32(channel)]; !ok {
			c.mu.Unlock()
			return 0, fmt.Errorf("unknown channel %d", channel)
		}
	}
	wantAck := direct || req.WantAck || req.Reaction
	hopLimit := c.hopLimit
	if hopLimit == 0 {
		hopLimit = 3
	}
	id := c.nextPacketIDLocked()
	data := &pb.Data{
		Portnum: pb.PortNum_TEXT_MESSAGE_APP,
		Payload: []byte(text),
		ReplyId: req.ReplyID,
	}
	if req.Reaction {
		// Meshtastic tapbacks/reactions are a TEXT_MESSAGE_APP whose payload is
		// the emoji text, with reply_id pointing at the target packet id and the
		// emoji indicator field set to 1.
		data.Emoji = 1
	}
	pkt := &pb.MeshPacket{
		To:             to,
		Channel:        channel,
		Id:             id,
		WantAck:        wantAck,
		HopLimit:       hopLimit,
		Priority:       pb.MeshPacket_RELIABLE,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: data},
	}
	c.appendMsgLocked(Message{
		ID:       id,
		From:     c.myNum,
		To:       to,
		Channel:  channel,
		Text:     text,
		ReplyID:  req.ReplyID,
		Reaction: req.Reaction,
		Time:     now.Unix(),
		Direct:   direct,
		Mine:     true,
		Status:   "sending",
	})
	if wantAck {
		c.pending[id] = &pendingAck{id: id, sentAt: now}
	}
	c.mu.Unlock()

	err := c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Packet{Packet: pkt}})

	c.mu.Lock()
	if err != nil {
		c.setMsgStatusLocked(id, "failed", err.Error())
		delete(c.pending, id)
	} else if m := c.findMsgLocked(id); m != nil && m.Status == "sending" {
		m.Status = "sent"
	}
	c.mu.Unlock()
	c.changed()
	return id, err
}

func (c *Client) ensurePrimaryChannelLocked() {
	if _, ok := c.channels[0]; !ok {
		c.channels[0] = Channel{Index: 0, Name: "Primary", Role: "primary", Primary: true}
	}
}

// Snapshot returns a deep-enough copy of the current state for JSON encoding.
func (c *Client) Snapshot() State {
	c.mu.Lock()
	defer c.mu.Unlock()

	st := State{
		Mode:            c.opts.Mode,
		Link:            c.link,
		LinkError:       c.linkErr,
		MyNodeNum:       c.myNum,
		Firmware:        c.firmware,
		Region:          c.region,
		ModemPreset:     c.modemPreset,
		HopLimit:        c.hopLimit,
		Role:            c.role,
		MaxMessageBytes: MaxMessageBytes,
	}

	c.ensurePrimaryChannelLocked()
	channels := make([]Channel, 0, len(c.channels))
	for _, ch := range c.channels {
		channels = append(channels, ch)
	}
	sort.Slice(channels, func(i, j int) bool { return channels[i].Index < channels[j].Index })
	st.Channels = channels

	nodes := make([]Node, 0, len(c.nodes))
	for _, n := range c.nodes {
		cp := *n
		nodes = append(nodes, cp)
	}
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].IsSelf != nodes[j].IsSelf {
			return nodes[i].IsSelf
		}
		if nodes[i].LastHeard != nodes[j].LastHeard {
			return nodes[i].LastHeard > nodes[j].LastHeard
		}
		return nodes[i].Num < nodes[j].Num
	})
	st.Nodes = nodes
	st.Messages = append([]Message(nil), c.msgs...)
	waypoints := make([]Waypoint, 0, len(c.waypoints))
	for _, wp := range c.waypoints {
		if wp == nil {
			continue
		}
		cp := *wp
		waypoints = append(waypoints, cp)
	}
	sort.SliceStable(waypoints, func(i, j int) bool {
		if waypoints[i].Time != waypoints[j].Time {
			return waypoints[i].Time > waypoints[j].Time
		}
		return waypoints[i].ID < waypoints[j].ID
	})
	st.Waypoints = waypoints
	return st
}
