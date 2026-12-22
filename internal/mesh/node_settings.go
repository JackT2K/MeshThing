package mesh

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

// SettingOption is one choice in a select/dropdown.
type SettingOption struct {
	Value int32  `json:"value"`
	Label string `json:"label"`
}

// NodeSettingField describes one editable Meshtastic node setting.
type NodeSettingField struct {
	Key      string          `json:"key"`
	Label    string          `json:"label"`
	Type     string          `json:"type"` // toggle, select, number, text
	Value    any             `json:"value"`
	Options  []SettingOption `json:"options,omitempty"`
	Min      *int            `json:"min,omitempty"`
	Max      *int            `json:"max,omitempty"`
	Step     int             `json:"step,omitempty"`
	Unit     string          `json:"unit,omitempty"`
	Help     string          `json:"help,omitempty"`
	ReadOnly bool            `json:"readonly,omitempty"`
}

// NodeSettingSection groups related settings. The section ID is also the key
// accepted by UpdateNodeSettings.
type NodeSettingSection struct {
	ID     string             `json:"id"`
	Title  string             `json:"title"`
	Group  string             `json:"group"`
	Help   string             `json:"help,omitempty"`
	Reboot bool               `json:"reboot,omitempty"`
	Fields []NodeSettingField `json:"fields"`
}

// NodeSettingsInfo is the full node settings form definition returned to the UI.
type NodeSettingsInfo struct {
	Available   bool                 `json:"available"`
	Reason      string               `json:"reason,omitempty"`
	NodeNum     uint32               `json:"node_num"`
	Sections    []NodeSettingSection `json:"sections"`
	Channels    []NodeChannelInfo    `json:"channels,omitempty"`
	MaxChannels int                  `json:"max_channels,omitempty"`
	UpdatedAt   int64                `json:"updated_at"`
}

type adminReply struct {
	admin   *pb.AdminMessage
	ack     bool
	errCode int32
}

type adminSession struct {
	passkey []byte
	at      time.Time
}

// errAdminNoAck means a set command was sent but the node disconnected or did
// not acknowledge it (for example because it restarted to apply the change).
var errAdminNoAck = errors.New("no acknowledgement from node")

type adminRejectedError struct{ detail string }

func (e *adminRejectedError) Error() string {
	return "node rejected admin request: " + e.detail
}

func intPtr(v int) *int { return &v }

func prettyEnum(s string) string {
	words := strings.Fields(strings.ReplaceAll(s, "_", " "))
	for i, w := range words {
		if len(w) == 0 {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
	}
	return strings.Join(words, " ")
}

func enumOptions(m map[int32]string, skipZero bool) []SettingOption {
	keys := make([]int, 0, len(m))
	for k := range m {
		if skipZero && k == 0 {
			continue
		}
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	out := make([]SettingOption, 0, len(keys))
	for _, k := range keys {
		out = append(out, SettingOption{Value: int32(k), Label: prettyEnum(m[int32(k)])})
	}
	return out
}

func toggleField(key, label string, val bool, help string) NodeSettingField {
	return NodeSettingField{Key: key, Label: label, Type: "toggle", Value: val, Help: help}
}

func selectField(key, label string, val int32, opts []SettingOption, help string) NodeSettingField {
	return NodeSettingField{Key: key, Label: label, Type: "select", Value: val, Options: opts, Help: help}
}

func numberField(key, label string, val, min, max, step int, unit, help string) NodeSettingField {
	return NodeSettingField{Key: key, Label: label, Type: "number", Value: val, Min: intPtr(min), Max: intPtr(max), Step: step, Unit: unit, Help: help}
}

func textField(key, label, val, help string) NodeSettingField {
	return NodeSettingField{Key: key, Label: label, Type: "text", Value: val, Help: help}
}

func readonlyField(key, label, val, help string) NodeSettingField {
	return NodeSettingField{Key: key, Label: label, Type: "text", Value: val, Help: help, ReadOnly: true}
}

// sendAdmin sends an ADMIN_APP packet to the local node. When wantReply is
// true it waits for the node's AdminMessage response; otherwise it waits for a
// clean routing ACK.
func (c *Client) sendAdmin(ctx context.Context, am *pb.AdminMessage, wantReply bool) (*pb.AdminMessage, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	payload, err := proto.Marshal(am)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	if c.link != "ready" || c.myNum == 0 {
		c.mu.Unlock()
		return nil, ErrNotReady
	}
	if c.pendingAdmin == nil {
		c.pendingAdmin = map[uint32]chan adminReply{}
	}
	id := c.nextPacketIDLocked()
	ch := make(chan adminReply, 8)
	c.pendingAdmin[id] = ch
	myNum := c.myNum
	channel := uint32(0)
	for idx, chn := range c.channels {
		if strings.EqualFold(strings.TrimSpace(chn.Name), "admin") {
			channel = uint32(idx)
			break
		}
	}
	hop := c.hopLimit
	if hop == 0 {
		hop = 3
	}
	c.mu.Unlock()

	cleanup := func() {
		c.mu.Lock()
		delete(c.pendingAdmin, id)
		c.mu.Unlock()
	}

	pkt := &pb.MeshPacket{
		To:           myNum,
		Channel:      channel,
		Id:           id,
		WantAck:      true,
		HopLimit:     hop,
		PkiEncrypted: true,
		Priority:     pb.MeshPacket_RELIABLE,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum:      pb.PortNum_ADMIN_APP,
			Payload:      payload,
			WantResponse: true,
		}},
	}
	if err := c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Packet{Packet: pkt}}); err != nil {
		cleanup()
		return nil, err
	}

	timer := time.NewTimer(12 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			cleanup()
			return nil, ctx.Err()
		case <-c.runDone:
			cleanup()
			if wantReply {
				return nil, errors.New("connection to node closed while waiting for its admin response")
			}
			return nil, errAdminNoAck
		case <-timer.C:
			cleanup()
			if wantReply {
				return nil, errors.New("timed out waiting for the node to answer the settings request")
			}
			return nil, fmt.Errorf("%w: timed out waiting for the node to confirm the change", errAdminNoAck)
		case rep := <-ch:
			if rep.admin != nil {
				cleanup()
				return rep.admin, nil
			}
			if rep.ack {
				if wantReply {
					// Routing ACK can beat the admin response; keep waiting for the payload.
					continue
				}
				cleanup()
				return nil, nil
			}
			detail := strings.ToLower(strings.ReplaceAll(pb.Routing_Error(rep.errCode).String(), "_", " "))
			cleanup()
			return nil, &adminRejectedError{detail: detail}
		}
	}
}

func (c *Client) ensureAdminPasskey(ctx context.Context, force bool) error {
	c.mu.Lock()
	ok := !force && len(c.adminPasskey) > 0 && time.Since(c.adminPasskeyAt) < 240*time.Second
	c.mu.Unlock()
	if ok {
		return nil
	}
	req := &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetConfigRequest{GetConfigRequest: pb.AdminMessage_DEVICE_CONFIG}}
	resp, err := c.sendAdmin(ctx, req, true)
	if err != nil {
		return fmt.Errorf("admin session request failed: %w", err)
	}
	if cfg := resp.GetGetConfigResponse(); cfg != nil && cfg.GetDevice() != nil {
		c.mu.Lock()
		c.applyConfigLocked(cfg)
		c.mu.Unlock()
		c.changed()
	}
	c.mu.Lock()
	have := len(c.adminPasskey) > 0
	c.mu.Unlock()
	if !have {
		return errors.New("node did not return an admin session key")
	}
	return nil
}

// applyAdmin sends a set command, requesting a fresh session passkey first.
// noAck is true when the set packet was sent but the node did not confirm it.
func (c *Client) applyAdmin(ctx context.Context, build func(passkey []byte) *pb.AdminMessage) (noAck bool, err error) {
	if err := c.ensureAdminPasskey(ctx, false); err != nil {
		return false, err
	}
	call := func() error {
		c.mu.Lock()
		pass := append([]byte(nil), c.adminPasskey...)
		c.mu.Unlock()
		_, err := c.sendAdmin(ctx, build(pass), false)
		return err
	}
	err = call()
	if err == nil {
		return false, nil
	}
	var rejected *adminRejectedError
	if errors.As(err, &rejected) {
		// Retry once with a fresh passkey in case the cached one expired.
		if e2 := c.ensureAdminPasskey(ctx, true); e2 != nil {
			return false, err
		}
		err2 := call()
		if err2 == nil {
			return false, nil
		}
		if errors.Is(err2, errAdminNoAck) {
			return true, err2
		}
		return false, err2
	}
	if errors.Is(err, errAdminNoAck) {
		return true, err
	}
	return false, err
}

func (c *Client) handleAdminLocked(pkt *pb.MeshPacket, dec *pb.Data, now time.Time) {
	var am pb.AdminMessage
	if err := proto.Unmarshal(dec.Payload, &am); err != nil {
		return
	}
	if len(am.SessionPasskey) > 0 {
		if pkt.From != 0 && pkt.From != c.myNum {
			if c.remotePasskeys == nil {
				c.remotePasskeys = map[uint32]adminSession{}
			}
			c.remotePasskeys[pkt.From] = adminSession{passkey: append([]byte(nil), am.SessionPasskey...), at: now}
		} else {
			c.adminPasskey = append([]byte(nil), am.SessionPasskey...)
			c.adminPasskeyAt = now
		}
	}
	reqID := dec.RequestId
	if reqID == 0 {
		reqID = pkt.Id
	}
	if ch := c.pendingAdmin[reqID]; ch != nil {
		select {
		case ch <- adminReply{admin: &am}:
		default:
		}
	}
}

// SecurityPublicKey returns this radio's public key as base64, if generated.
func (c *Client) SecurityPublicKey() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.securityCfg == nil || len(c.securityCfg.GetPublicKey()) == 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString(c.securityCfg.GetPublicKey())
}

// NodeSettings returns the current Meshtastic node settings and the form schema.
func (c *Client) NodeSettings() NodeSettingsInfo {
	c.mu.Lock()
	defer c.mu.Unlock()

	info := NodeSettingsInfo{NodeNum: c.myNum, UpdatedAt: time.Now().Unix()}
	if c.link != "ready" || c.myNum == 0 {
		info.Reason = "Connect to a Meshtastic node to view and edit its settings."
		return info
	}
	hasAny := c.deviceCfg != nil || c.loraCfg != nil || c.positionCfg != nil || c.powerCfg != nil || c.displayCfg != nil || c.bluetoothCfg != nil || c.networkCfg != nil || c.securityCfg != nil || c.selfUser != nil ||
		c.mqttCfg != nil || c.telemetryCfg != nil || c.storeFwdCfg != nil || c.rangeTestCfg != nil || c.cannedCfg != nil || c.neighborCfg != nil || c.detectionCfg != nil || c.paxCfg != nil
	if !hasAny {
		info.Reason = "Waiting for the node to report its configuration…"
		return info
	}
	info.Available = true

	if c.selfUser != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "owner", Title: "Node identity", Group: "Meshtastic node",
			Help: "Names broadcast to the mesh. The short name is limited to 4 characters.",
			Fields: []NodeSettingField{
				textField("long_name", "Long name", c.selfUser.GetLongName(), "Full name broadcast to other nodes on the mesh."),
				textField("short_name", "Short name", c.selfUser.GetShortName(), "Up to 4 characters shown next to messages and on compact node screens."),
			},
		})
	}
	if l := c.loraCfg; l != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "lora", Title: "LoRa radio", Group: "Meshtastic node", Reboot: true,
			Help: "Radio settings are shared by the whole mesh. Changing region, preset or hop limit can restart the node and briefly drop MeshThing's Bluetooth link.",
			Fields: []NodeSettingField{
				selectField("region", "Region", int32(l.Region), enumOptions(pb.Config_LoRaConfig_RegionCode_name, false), "Regulatory region; must match the rest of the mesh."),
				toggleField("use_preset", "Use modem preset", l.UsePreset, "Use the selected modem preset instead of custom LoRa parameters."),
				selectField("modem_preset", "Modem preset", int32(l.ModemPreset), enumOptions(pb.Config_LoRaConfig_ModemPreset_name, false), "Radio speed and range preset; all nodes on the mesh should use the same preset."),
				numberField("hop_limit", "Hop limit", int(l.HopLimit), 1, 7, 1, "hops", "Maximum number of mesh hops a message may take (1–7). Higher values travel farther but use more airtime."),
				toggleField("tx_enabled", "Transmit enabled", l.TxEnabled, "Disable to make the node receive-only."),
				numberField("tx_power", "TX power", int(l.TxPower), 0, 30, 1, "dBm", "0 lets the firmware use the preset default."),
			},
		})
	}
	if d := c.deviceCfg; d != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "device", Title: "Device", Group: "Meshtastic node",
			Help: "Role and rebroadcast behaviour of this node on the mesh.",
			Fields: []NodeSettingField{
				selectField("role", "Role", int32(d.Role), enumOptions(pb.Config_DeviceConfig_Role_name, false), "Most nodes should stay Client."),
				selectField("rebroadcast_mode", "Rebroadcast mode", int32(d.RebroadcastMode), enumOptions(pb.Config_DeviceConfig_RebroadcastMode_name, false), "Controls how the node rebroadcasts packets from other nodes."),
				numberField("node_info_broadcast_secs", "Node info broadcast", int(d.NodeInfoBroadcastSecs), 0, 43200, 60, "s", "How often to announce this node (0 disables)."),
				toggleField("double_tap_as_button_press", "Double tap as button press", d.DoubleTapAsButtonPress, "Treat a double tap on the node as a button press."),
				toggleField("disable_triple_click", "Disable triple click", d.DisableTripleClick, "Disable the triple-click shortcut on the node."),
				toggleField("led_heartbeat_disabled", "Disable LED heartbeat", d.LedHeartbeatDisabled, "Turn off the node’s LED heartbeat blink."),
			},
		})
	}
	if p := c.positionCfg; p != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "position", Title: "Position", Group: "Meshtastic node",
			Help: "How this node determines and broadcasts its location to the mesh.",
			Fields: []NodeSettingField{
				numberField("position_broadcast_secs", "Position broadcast", int(p.PositionBroadcastSecs), 0, 43200, 60, "s", "0 disables periodic position broadcasts."),
				toggleField("position_broadcast_smart_enabled", "Smart position broadcast", p.PositionBroadcastSmartEnabled, "Only broadcast position when the node is moving or after a meaningful change."),
				toggleField("fixed_position", "Fixed position", p.FixedPosition, "Keep using the stored fixed coordinates instead of live GPS."),
				toggleField("gps_enabled", "GPS enabled", p.GpsEnabled, "Use the node’s GPS receiver to update its position."),
				numberField("gps_update_interval", "GPS update interval", int(p.GpsUpdateInterval), 0, 43200, 1, "s", "How often the GPS receiver updates the node’s position, in seconds."),
			},
		})
	}
	if p := c.powerCfg; p != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "power", Title: "Power", Group: "Meshtastic node",
			Help: "Battery and sleep behaviour for the node itself.",
			Fields: []NodeSettingField{
				toggleField("is_power_saving", "Power saving", p.IsPowerSaving, "Reduce power use by putting the node to sleep between operations."),
				numberField("on_battery_shutdown_after_secs", "Shutdown on battery after", int(p.OnBatteryShutdownAfterSecs), 0, 43200, 60, "s", "0 disables battery shutdown."),
				numberField("wait_bluetooth_secs", "Wait for Bluetooth", int(p.WaitBluetoothSecs), 0, 43200, 1, "s", "How long the node waits for a Bluetooth connection before sleeping."),
				numberField("ls_secs", "Light sleep duration", int(p.LsSecs), 0, 43200, 1, "s", "Light-sleep duration used between radio activity."),
			},
		})
	}
	if d := c.displayCfg; d != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "display", Title: "Node display", Group: "Meshtastic node",
			Help: "Settings for the Meshtastic node's own screen, not for this Car Thing display.",
			Fields: []NodeSettingField{
				numberField("screen_on_secs", "Screen timeout", int(d.ScreenOnSecs), 0, 43200, 1, "s", "How long the node’s own screen stays on after activity."),
				numberField("auto_screen_carousel_secs", "Screen carousel interval", int(d.AutoScreenCarouselSecs), 0, 43200, 1, "s", "0 disables automatic screen switching."),
				toggleField("flip_screen", "Flip screen", d.FlipScreen, "Rotate the node’s own screen 180 degrees."),
				selectField("units", "Units", int32(d.Units), enumOptions(pb.Config_DisplayConfig_DisplayUnits_name, false), "Units shown on the node’s own screen."),
				toggleField("use_12h_clock", "12-hour clock", d.Use_12HClock, "Show a 12-hour clock on the node’s own screen."),
				toggleField("use_long_node_name", "Use long node names", d.UseLongNodeName, "Show full long names instead of short names on the node’s screen."),
				toggleField("compass_north_top", "Compass north on top", d.CompassNorthTop, "Keep north at the top of the node’s compass display."),
			},
		})
	}
	if b := c.bluetoothCfg; b != nil {
		info.Sections = append(info.Sections, NodeSettingSection{
			ID: "bluetooth", Title: "Node Bluetooth", Group: "Meshtastic node",
			Help: "Changing Bluetooth pairing settings can disconnect MeshThing or change the PIN required to reconnect. Keep Enabled on and the same PIN/Mode you used when pairing.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Bluetooth enabled", b.Enabled, "Keep Bluetooth enabled so MeshThing and other clients can connect."),
				selectField("mode", "Pairing mode", int32(b.Mode), enumOptions(pb.Config_BluetoothConfig_PairingMode_name, false), "How the node accepts Bluetooth pairing: fixed PIN, random PIN, or no PIN."),
				numberField("fixed_pin", "Fixed PIN", int(b.FixedPin), 0, 999999, 1, "", "Used when pairing mode is Fixed PIN."),
			},
		})
	}
	info.Sections = append(info.Sections, c.nodeExtraSectionsLocked()...)
	info.Channels = c.nodeChannelsLocked()
	info.MaxChannels = maxChannels
	return info
}

// UpdateNodeSettings applies a partial set of values to one node settings section.
func (c *Client) UpdateNodeSettings(ctx context.Context, section string, values map[string]any) (NodeSettingsInfo, error) {
	if values == nil {
		values = map[string]any{}
	}
	if section == "owner" {
		err := c.updateOwner(ctx, values)
		if err != nil {
			return c.NodeSettings(), err
		}
		return c.NodeSettings(), nil
	}
	if info, handled, err := c.UpdateNodeExtraSettings(ctx, section, values); handled {
		return info, err
	}

	c.mu.Lock()
	var cfg *pb.Config
	switch section {
	case "lora":
		if c.loraCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("node has not reported its LoRa settings yet")
		}
		v := proto.Clone(c.loraCfg).(*pb.Config_LoRaConfig)
		if err := applyLoRaValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Lora{Lora: v}}
	case "device":
		if c.deviceCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("node has not reported its device settings yet")
		}
		v := proto.Clone(c.deviceCfg).(*pb.Config_DeviceConfig)
		if err := applyDeviceValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Device{Device: v}}
	case "position":
		if c.positionCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("node has not reported its position settings yet")
		}
		v := proto.Clone(c.positionCfg).(*pb.Config_PositionConfig)
		if err := applyPositionValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Position{Position: v}}
	case "power":
		if c.powerCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("node has not reported its power settings yet")
		}
		v := proto.Clone(c.powerCfg).(*pb.Config_PowerConfig)
		if err := applyPowerValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Power{Power: v}}
	case "display":
		if c.displayCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("node has not reported its display settings yet")
		}
		v := proto.Clone(c.displayCfg).(*pb.Config_DisplayConfig)
		if err := applyDisplayValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Display{Display: v}}
	case "bluetooth":
		if c.bluetoothCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("node has not reported its Bluetooth settings yet")
		}
		v := proto.Clone(c.bluetoothCfg).(*pb.Config_BluetoothConfig)
		if err := applyBluetoothValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Bluetooth{Bluetooth: v}}
	default:
		c.mu.Unlock()
		return c.NodeSettings(), fmt.Errorf("unknown settings section %q", section)
	}
	c.mu.Unlock()

	noAck, err := c.applyAdmin(ctx, func(passkey []byte) *pb.AdminMessage {
		return &pb.AdminMessage{
			SessionPasskey: passkey,
			PayloadVariant: &pb.AdminMessage_SetConfig{SetConfig: cfg},
		}
	})
	restarting := err != nil && noAck && !c.Ready()
	if err != nil && !restarting {
		return c.NodeSettings(), err
	}
	c.mu.Lock()
	c.applyConfigLocked(cfg)
	if section == "device" && c.role == "" {
		c.role = cleanEnum(pb.Config_DeviceConfig_Role_name[int32(c.deviceCfg.Role)], "")
	}
	c.mu.Unlock()
	c.changed()
	return c.NodeSettings(), nil
}

func (c *Client) updateOwner(ctx context.Context, values map[string]any) error {
	c.mu.Lock()
	if c.selfUser == nil {
		c.mu.Unlock()
		return errors.New("node has not reported its owner info yet")
	}
	u := proto.Clone(c.selfUser).(*pb.User)
	c.mu.Unlock()

	if v, ok, err := valString(values, "long_name"); err != nil {
		return err
	} else if ok {
		v = strings.TrimSpace(v)
		if v == "" || utf8.RuneCountInString(v) > 39 {
			return errors.New("long name must be 1-39 characters")
		}
		u.LongName = v
	}
	if v, ok, err := valString(values, "short_name"); err != nil {
		return err
	} else if ok {
		v = strings.TrimSpace(v)
		if v == "" || utf8.RuneCountInString(v) > 4 {
			return errors.New("short name must be 1-4 characters")
		}
		u.ShortName = v
	}

	noAck, err := c.applyAdmin(ctx, func(passkey []byte) *pb.AdminMessage {
		return &pb.AdminMessage{
			SessionPasskey: passkey,
			PayloadVariant: &pb.AdminMessage_SetOwner{SetOwner: u},
		}
	})
	if err != nil && !(noAck && !c.Ready()) {
		return err
	}
	c.mu.Lock()
	c.selfUser = proto.Clone(u).(*pb.User)
	if node := c.nodes[c.myNum]; node != nil {
		node.LongName = u.LongName
		node.ShortName = u.ShortName
	}
	c.mu.Unlock()
	c.changed()
	return nil
}

func valBool(values map[string]any, key string) (bool, bool, error) {
	raw, ok := values[key]
	if !ok || raw == nil {
		return false, false, nil
	}
	switch v := raw.(type) {
	case bool:
		return v, true, nil
	case float64:
		return v != 0, true, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "1", "on", "yes":
			return true, true, nil
		case "false", "0", "off", "no":
			return false, true, nil
		}
	}
	return false, true, fmt.Errorf("%s must be true or false", key)
}

func valInt(values map[string]any, key string, min, max int64) (int64, bool, error) {
	raw, ok := values[key]
	if !ok || raw == nil {
		return 0, false, nil
	}
	var n int64
	switch v := raw.(type) {
	case float64:
		if v != float64(int64(v)) {
			return 0, true, fmt.Errorf("%s must be a whole number", key)
		}
		n = int64(v)
	case int:
		n = int64(v)
	case int64:
		n = v
	case int32:
		n = int64(v)
	case string:
		var parsed int64
		if _, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &parsed); err != nil {
			return 0, true, fmt.Errorf("%s must be a whole number", key)
		}
		n = parsed
	default:
		return 0, true, fmt.Errorf("%s must be a whole number", key)
	}
	if n < min || n > max {
		return 0, true, fmt.Errorf("%s must be between %d and %d", key, min, max)
	}
	return n, true, nil
}

func valEnum(values map[string]any, key string, names map[int32]string, allowZero bool) (int32, bool, error) {
	n, ok, err := valInt(values, key, 0, 100000)
	if err != nil || !ok {
		return 0, ok, err
	}
	if n == 0 && !allowZero {
		return 0, true, fmt.Errorf("%s must be selected", key)
	}
	if _, exists := names[int32(n)]; !exists {
		return 0, true, fmt.Errorf("unknown value for %s", key)
	}
	return int32(n), true, nil
}

func valString(values map[string]any, key string) (string, bool, error) {
	raw, ok := values[key]
	if !ok || raw == nil {
		return "", false, nil
	}
	v, ok := raw.(string)
	if !ok {
		return "", true, fmt.Errorf("%s must be text", key)
	}
	return v, true, nil
}

func applyLoRaValues(v *pb.Config_LoRaConfig, values map[string]any) error {
	if n, ok, err := valEnum(values, "region", pb.Config_LoRaConfig_RegionCode_name, false); err != nil {
		return err
	} else if ok {
		v.Region = pb.Config_LoRaConfig_RegionCode(n)
	}
	if b, ok, err := valBool(values, "use_preset"); err != nil {
		return err
	} else if ok {
		v.UsePreset = b
	}
	if n, ok, err := valEnum(values, "modem_preset", pb.Config_LoRaConfig_ModemPreset_name, true); err != nil {
		return err
	} else if ok {
		v.ModemPreset = pb.Config_LoRaConfig_ModemPreset(n)
	}
	if n, ok, err := valInt(values, "hop_limit", 1, 7); err != nil {
		return err
	} else if ok {
		v.HopLimit = uint32(n)
	}
	if b, ok, err := valBool(values, "tx_enabled"); err != nil {
		return err
	} else if ok {
		v.TxEnabled = b
	}
	if n, ok, err := valInt(values, "tx_power", 0, 30); err != nil {
		return err
	} else if ok {
		v.TxPower = int32(n)
	}
	return nil
}

func applyDeviceValues(v *pb.Config_DeviceConfig, values map[string]any) error {
	if n, ok, err := valEnum(values, "role", pb.Config_DeviceConfig_Role_name, true); err != nil {
		return err
	} else if ok {
		v.Role = pb.Config_DeviceConfig_Role(n)
	}
	if n, ok, err := valEnum(values, "rebroadcast_mode", pb.Config_DeviceConfig_RebroadcastMode_name, true); err != nil {
		return err
	} else if ok {
		v.RebroadcastMode = pb.Config_DeviceConfig_RebroadcastMode(n)
	}
	if n, ok, err := valInt(values, "node_info_broadcast_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.NodeInfoBroadcastSecs = uint32(n)
	}
	if b, ok, err := valBool(values, "double_tap_as_button_press"); err != nil {
		return err
	} else if ok {
		v.DoubleTapAsButtonPress = b
	}
	if b, ok, err := valBool(values, "disable_triple_click"); err != nil {
		return err
	} else if ok {
		v.DisableTripleClick = b
	}
	if b, ok, err := valBool(values, "led_heartbeat_disabled"); err != nil {
		return err
	} else if ok {
		v.LedHeartbeatDisabled = b
	}
	return nil
}

func applyPositionValues(v *pb.Config_PositionConfig, values map[string]any) error {
	if n, ok, err := valInt(values, "position_broadcast_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.PositionBroadcastSecs = uint32(n)
	}
	if b, ok, err := valBool(values, "position_broadcast_smart_enabled"); err != nil {
		return err
	} else if ok {
		v.PositionBroadcastSmartEnabled = b
	}
	if b, ok, err := valBool(values, "fixed_position"); err != nil {
		return err
	} else if ok {
		v.FixedPosition = b
	}
	if b, ok, err := valBool(values, "gps_enabled"); err != nil {
		return err
	} else if ok {
		v.GpsEnabled = b
	}
	if n, ok, err := valInt(values, "gps_update_interval", 0, 43200); err != nil {
		return err
	} else if ok {
		v.GpsUpdateInterval = uint32(n)
	}
	return nil
}

func applyPowerValues(v *pb.Config_PowerConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "is_power_saving"); err != nil {
		return err
	} else if ok {
		v.IsPowerSaving = b
	}
	if n, ok, err := valInt(values, "on_battery_shutdown_after_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.OnBatteryShutdownAfterSecs = uint32(n)
	}
	if n, ok, err := valInt(values, "wait_bluetooth_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.WaitBluetoothSecs = uint32(n)
	}
	if n, ok, err := valInt(values, "ls_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.LsSecs = uint32(n)
	}
	return nil
}

func applyDisplayValues(v *pb.Config_DisplayConfig, values map[string]any) error {
	if n, ok, err := valInt(values, "screen_on_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.ScreenOnSecs = uint32(n)
	}
	if n, ok, err := valInt(values, "auto_screen_carousel_secs", 0, 43200); err != nil {
		return err
	} else if ok {
		v.AutoScreenCarouselSecs = uint32(n)
	}
	if b, ok, err := valBool(values, "flip_screen"); err != nil {
		return err
	} else if ok {
		v.FlipScreen = b
	}
	if n, ok, err := valEnum(values, "units", pb.Config_DisplayConfig_DisplayUnits_name, true); err != nil {
		return err
	} else if ok {
		v.Units = pb.Config_DisplayConfig_DisplayUnits(n)
	}
	if b, ok, err := valBool(values, "use_12h_clock"); err != nil {
		return err
	} else if ok {
		v.Use_12HClock = b
	}
	if b, ok, err := valBool(values, "use_long_node_name"); err != nil {
		return err
	} else if ok {
		v.UseLongNodeName = b
	}
	if b, ok, err := valBool(values, "compass_north_top"); err != nil {
		return err
	} else if ok {
		v.CompassNorthTop = b
	}
	return nil
}

func applyBluetoothValues(v *pb.Config_BluetoothConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if n, ok, err := valEnum(values, "mode", pb.Config_BluetoothConfig_PairingMode_name, true); err != nil {
		return err
	} else if ok {
		v.Mode = pb.Config_BluetoothConfig_PairingMode(n)
	}
	if n, ok, err := valInt(values, "fixed_pin", 0, 999999); err != nil {
		return err
	} else if ok {
		v.FixedPin = uint32(n)
	}
	return nil
}

// RequestNodeTime asks the local node for a metadata response. The response
// arrives in a MeshPacket whose rx_time carries the node's current wall clock;
// the client reports that timestamp through Options.OnNodeTime.
func (c *Client) RequestNodeTime(ctx context.Context) error {
	_, err := c.sendAdmin(ctx, &pb.AdminMessage{
		PayloadVariant: &pb.AdminMessage_GetDeviceMetadataRequest{GetDeviceMetadataRequest: true},
	}, true)
	return err
}
