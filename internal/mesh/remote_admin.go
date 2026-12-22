package mesh

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

type remoteNodeState struct {
	owner        *pb.User
	deviceCfg    *pb.Config_DeviceConfig
	loraCfg      *pb.Config_LoRaConfig
	positionCfg  *pb.Config_PositionConfig
	powerCfg     *pb.Config_PowerConfig
	displayCfg   *pb.Config_DisplayConfig
	bluetoothCfg *pb.Config_BluetoothConfig
	securityCfg  *pb.Config_SecurityConfig
	telemetryCfg *pb.ModuleConfig_TelemetryConfig
	storeFwdCfg  *pb.ModuleConfig_StoreForwardConfig
	rangeTestCfg *pb.ModuleConfig_RangeTestConfig
	cannedCfg    *pb.ModuleConfig_CannedMessageConfig
	neighborCfg  *pb.ModuleConfig_NeighborInfoConfig
	detectionCfg *pb.ModuleConfig_DetectionSensorConfig
	paxCfg       *pb.ModuleConfig_PaxcounterConfig
	channelCfg   map[int32]*pb.Channel
	sectionAt    map[string]time.Time
	updatedAt    time.Time
}

const remoteStateTTL = 2 * time.Minute

// sendRemoteAdmin sends an ADMIN_APP packet over the mesh to a remote node.
func (c *Client) sendRemoteAdmin(ctx context.Context, target uint32, am *pb.AdminMessage, wantReply bool) (*pb.AdminMessage, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if target == 0 || target == BroadcastAddr {
		return nil, errors.New("choose a specific node")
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
	if target == c.myNum {
		c.mu.Unlock()
		return nil, errors.New("cannot remotely administer this node itself")
	}
	if c.pendingAdmin == nil {
		c.pendingAdmin = map[uint32]chan adminReply{}
	}
	id := c.nextPacketIDLocked()
	ch := make(chan adminReply, 8)
	c.pendingAdmin[id] = ch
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
		To:           target,
		Channel:      0,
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
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			cleanup()
			return nil, ctx.Err()
		case <-c.runDone:
			cleanup()
			if wantReply {
				return nil, errors.New("connection to node closed while waiting for remote admin response")
			}
			return nil, errAdminNoAck
		case <-timer.C:
			cleanup()
			if wantReply {
				return nil, errors.New("timed out waiting for the remote node to answer")
			}
			return nil, fmt.Errorf("%w: timed out waiting for the remote node to confirm the change", errAdminNoAck)
		case rep := <-ch:
			if rep.admin != nil {
				cleanup()
				return rep.admin, nil
			}
			if rep.ack {
				if wantReply {
					continue
				}
				cleanup()
				return nil, nil
			}
			detail := strings.ToLower(strings.ReplaceAll(pb.Routing_Error(rep.errCode).String(), "_", " "))
			cleanup()
			if rep.errCode == int32(pb.Routing_ADMIN_PUBLIC_KEY_UNAUTHORIZED) {
				detail = "this node's admin keys do not authorize the connected radio (add its public key to the remote node's Security admin keys)"
			}
			return nil, &adminRejectedError{detail: detail}
		}
	}
}

func (c *Client) remoteAdminGet(ctx context.Context, target uint32, am *pb.AdminMessage) (*pb.AdminMessage, error) {
	return c.sendRemoteAdmin(ctx, target, am, true)
}

func (c *Client) remoteAdminPasskey(target uint32) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.remotePasskeys[target]; ok && len(s.passkey) > 0 && time.Since(s.at) < 240*time.Second {
		return append([]byte(nil), s.passkey...)
	}
	return nil
}

func (c *Client) ensureRemotePasskey(ctx context.Context, target uint32, force bool) error {
	if !force && len(c.remoteAdminPasskey(target)) > 0 {
		return nil
	}
	resp, err := c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetOwnerRequest{GetOwnerRequest: true}})
	if err != nil {
		return fmt.Errorf("remote admin session request failed: %w", err)
	}
	if resp.GetGetOwnerResponse() == nil || len(resp.GetSessionPasskey()) == 0 {
		return errors.New("remote node did not return an admin session key")
	}
	return nil
}

func (c *Client) applyRemoteAdmin(ctx context.Context, target uint32, build func(passkey []byte) *pb.AdminMessage) (noAck bool, err error) {
	if err := c.ensureRemotePasskey(ctx, target, false); err != nil {
		return false, err
	}
	call := func() error {
		_, err := c.sendRemoteAdmin(ctx, target, build(c.remoteAdminPasskey(target)), false)
		return err
	}
	err = call()
	if err == nil {
		return false, nil
	}
	var rejected *adminRejectedError
	if errors.As(err, &rejected) {
		if e2 := c.ensureRemotePasskey(ctx, target, true); e2 != nil {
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

func storeRemoteConfig(st *remoteNodeState, cfg *pb.Config) {
	if cfg == nil {
		return
	}
	switch v := cfg.PayloadVariant.(type) {
	case *pb.Config_Device:
		if v.Device != nil {
			st.deviceCfg = proto.Clone(v.Device).(*pb.Config_DeviceConfig)
		}
	case *pb.Config_Lora:
		if v.Lora != nil {
			st.loraCfg = proto.Clone(v.Lora).(*pb.Config_LoRaConfig)
		}
	case *pb.Config_Position:
		if v.Position != nil {
			st.positionCfg = proto.Clone(v.Position).(*pb.Config_PositionConfig)
		}
	case *pb.Config_Power:
		if v.Power != nil {
			st.powerCfg = proto.Clone(v.Power).(*pb.Config_PowerConfig)
		}
	case *pb.Config_Display:
		if v.Display != nil {
			st.displayCfg = proto.Clone(v.Display).(*pb.Config_DisplayConfig)
		}
	case *pb.Config_Bluetooth:
		if v.Bluetooth != nil {
			st.bluetoothCfg = proto.Clone(v.Bluetooth).(*pb.Config_BluetoothConfig)
		}
	case *pb.Config_Security:
		if v.Security != nil {
			st.securityCfg = proto.Clone(v.Security).(*pb.Config_SecurityConfig)
		}
	}
}

func storeRemoteModuleConfig(st *remoteNodeState, mc *pb.ModuleConfig) {
	if mc == nil {
		return
	}
	switch v := mc.PayloadVariant.(type) {
	case *pb.ModuleConfig_Telemetry:
		if v.Telemetry != nil {
			st.telemetryCfg = proto.Clone(v.Telemetry).(*pb.ModuleConfig_TelemetryConfig)
		}
	case *pb.ModuleConfig_StoreForward:
		if v.StoreForward != nil {
			st.storeFwdCfg = proto.Clone(v.StoreForward).(*pb.ModuleConfig_StoreForwardConfig)
		}
	case *pb.ModuleConfig_RangeTest:
		if v.RangeTest != nil {
			st.rangeTestCfg = proto.Clone(v.RangeTest).(*pb.ModuleConfig_RangeTestConfig)
		}
	case *pb.ModuleConfig_CannedMessage:
		if v.CannedMessage != nil {
			st.cannedCfg = proto.Clone(v.CannedMessage).(*pb.ModuleConfig_CannedMessageConfig)
		}
	case *pb.ModuleConfig_NeighborInfo:
		if v.NeighborInfo != nil {
			st.neighborCfg = proto.Clone(v.NeighborInfo).(*pb.ModuleConfig_NeighborInfoConfig)
		}
	case *pb.ModuleConfig_DetectionSensor:
		if v.DetectionSensor != nil {
			st.detectionCfg = proto.Clone(v.DetectionSensor).(*pb.ModuleConfig_DetectionSensorConfig)
		}
	case *pb.ModuleConfig_Paxcounter:
		if v.Paxcounter != nil {
			st.paxCfg = proto.Clone(v.Paxcounter).(*pb.ModuleConfig_PaxcounterConfig)
		}
	}
}

func remoteSchema(st *remoteNodeState, target uint32) NodeSettingsInfo {
	tmp := &Client{
		link:         "ready",
		myNum:        target,
		selfUser:     st.owner,
		deviceCfg:    st.deviceCfg,
		loraCfg:      st.loraCfg,
		positionCfg:  st.positionCfg,
		powerCfg:     st.powerCfg,
		displayCfg:   st.displayCfg,
		bluetoothCfg: st.bluetoothCfg,
		securityCfg:  st.securityCfg,
		telemetryCfg: st.telemetryCfg,
		storeFwdCfg:  st.storeFwdCfg,
		rangeTestCfg: st.rangeTestCfg,
		cannedCfg:    st.cannedCfg,
		neighborCfg:  st.neighborCfg,
		detectionCfg: st.detectionCfg,
		paxCfg:       st.paxCfg,
		channelCfg:   map[int32]*pb.Channel{},
		channels:     map[int32]Channel{},
	}
	for idx, ch := range st.channelCfg {
		tmp.channelCfg[idx] = ch
	}
	info := tmp.NodeSettings()
	info.NodeNum = target
	return info
}

// RemoteNodeSettings fetches the remote node configuration over the mesh and
// returns the same section schema used by the local node settings page.
func (c *Client) RemoteNodeSettings(ctx context.Context, target uint32, section string, force bool) (NodeSettingsInfo, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if target == 0 || target == BroadcastAddr {
		return NodeSettingsInfo{}, errors.New("choose a specific node")
	}
	section = strings.ToLower(strings.TrimSpace(section))
	c.mu.Lock()
	if c.link != "ready" {
		c.mu.Unlock()
		return NodeSettingsInfo{}, ErrNotReady
	}
	if target == c.myNum {
		c.mu.Unlock()
		return c.NodeSettings(), nil
	}
	st := c.remoteStates[target]
	if !force && st != nil && section != "" {
		if at := st.sectionAt[section]; !at.IsZero() && time.Since(at) < remoteStateTTL {
			c.mu.Unlock()
			return remoteSchema(st, target), nil
		}
	}
	if !force && st != nil && section == "" && time.Since(st.updatedAt) < remoteStateTTL {
		c.mu.Unlock()
		return remoteSchema(st, target), nil
	}
	c.mu.Unlock()

	// Fetch one section on demand, or the full configuration when section is empty.
	if section != "" {
		if st == nil {
			st = &remoteNodeState{channelCfg: map[int32]*pb.Channel{}, sectionAt: map[string]time.Time{}}
		}
		if st.sectionAt == nil {
			st.sectionAt = map[string]time.Time{}
		}
		var err error
		switch section {
		case "owner":
			var resp *pb.AdminMessage
			resp, err = c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetOwnerRequest{GetOwnerRequest: true}})
			if err == nil {
				if u := resp.GetGetOwnerResponse(); u != nil {
					st.owner = proto.Clone(u).(*pb.User)
				} else {
					err = errors.New("remote node did not return owner info")
				}
			}
		default:
			configTypes := map[string]pb.AdminMessage_ConfigType{
				"lora": pb.AdminMessage_LORA_CONFIG, "device": pb.AdminMessage_DEVICE_CONFIG,
				"position": pb.AdminMessage_POSITION_CONFIG, "power": pb.AdminMessage_POWER_CONFIG,
				"display": pb.AdminMessage_DISPLAY_CONFIG, "bluetooth": pb.AdminMessage_BLUETOOTH_CONFIG,
				"security": pb.AdminMessage_SECURITY_CONFIG,
			}
			moduleTypes := map[string]pb.AdminMessage_ModuleConfigType{
				"telemetry": pb.AdminMessage_TELEMETRY_CONFIG, "store_forward": pb.AdminMessage_STOREFORWARD_CONFIG,
				"range_test": pb.AdminMessage_RANGETEST_CONFIG, "canned_message": pb.AdminMessage_CANNEDMSG_CONFIG,
				"neighbor_info": pb.AdminMessage_NEIGHBORINFO_CONFIG, "detection_sensor": pb.AdminMessage_DETECTIONSENSOR_CONFIG,
				"paxcounter": pb.AdminMessage_PAXCOUNTER_CONFIG,
			}
			if ct, ok := configTypes[section]; ok {
				var resp *pb.AdminMessage
				resp, err = c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetConfigRequest{GetConfigRequest: ct}})
				if err == nil {
					if cfg := resp.GetGetConfigResponse(); cfg != nil {
						storeRemoteConfig(st, cfg)
					} else {
						err = fmt.Errorf("remote node did not return %s settings", section)
					}
				}
			} else if mt, ok := moduleTypes[section]; ok {
				var resp *pb.AdminMessage
				resp, err = c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetModuleConfigRequest{GetModuleConfigRequest: mt}})
				if err == nil {
					if mc := resp.GetGetModuleConfigResponse(); mc != nil {
						storeRemoteModuleConfig(st, mc)
					} else {
						err = fmt.Errorf("remote node did not return its %s settings", section)
					}
				}
			} else {
				err = fmt.Errorf("unknown settings section %q", section)
			}
		}
		if err != nil {
			return NodeSettingsInfo{}, err
		}
		now := time.Now()
		st.sectionAt[section] = now
		st.updatedAt = now
		c.mu.Lock()
		if c.remoteStates == nil {
			c.remoteStates = map[uint32]*remoteNodeState{}
		}
		c.remoteStates[target] = st
		c.mu.Unlock()
		return remoteSchema(st, target), nil
	}

	// Full fetch (slow over LoRa; used by direct API calls/tests).
	st = &remoteNodeState{channelCfg: map[int32]*pb.Channel{}, sectionAt: map[string]time.Time{}}
	resp, err := c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetOwnerRequest{GetOwnerRequest: true}})
	if err != nil {
		return NodeSettingsInfo{}, err
	}
	if u := resp.GetGetOwnerResponse(); u != nil {
		st.owner = proto.Clone(u).(*pb.User)
	}
	configs := []pb.AdminMessage_ConfigType{
		pb.AdminMessage_DEVICE_CONFIG, pb.AdminMessage_POSITION_CONFIG, pb.AdminMessage_POWER_CONFIG,
		pb.AdminMessage_DISPLAY_CONFIG, pb.AdminMessage_LORA_CONFIG, pb.AdminMessage_BLUETOOTH_CONFIG,
		pb.AdminMessage_SECURITY_CONFIG,
	}
	for _, ct := range configs {
		r, err := c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetConfigRequest{GetConfigRequest: ct}})
		if err != nil {
			return NodeSettingsInfo{}, err
		}
		storeRemoteConfig(st, r.GetGetConfigResponse())
	}
	modules := []pb.AdminMessage_ModuleConfigType{
		pb.AdminMessage_STOREFORWARD_CONFIG, pb.AdminMessage_RANGETEST_CONFIG, pb.AdminMessage_TELEMETRY_CONFIG,
		pb.AdminMessage_CANNEDMSG_CONFIG, pb.AdminMessage_NEIGHBORINFO_CONFIG, pb.AdminMessage_DETECTIONSENSOR_CONFIG,
		pb.AdminMessage_PAXCOUNTER_CONFIG,
	}
	for _, mt := range modules {
		r, err := c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetModuleConfigRequest{GetModuleConfigRequest: mt}})
		if err != nil {
			return NodeSettingsInfo{}, err
		}
		storeRemoteModuleConfig(st, r.GetGetModuleConfigResponse())
	}
	for i := uint32(0); i < maxChannels; i++ {
		r, err := c.remoteAdminGet(ctx, target, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetChannelRequest{GetChannelRequest: i + 1}})
		if err != nil {
			return NodeSettingsInfo{}, err
		}
		if ch := r.GetGetChannelResponse(); ch != nil {
			st.channelCfg[int32(i)] = proto.Clone(ch).(*pb.Channel)
		}
	}
	now := time.Now()
	st.updatedAt = now
	for _, ct := range configs {
		_ = ct
	}
	c.mu.Lock()
	if c.remoteStates == nil {
		c.remoteStates = map[uint32]*remoteNodeState{}
	}
	c.remoteStates[target] = st
	c.mu.Unlock()
	return remoteSchema(st, target), nil
}

func (c *Client) remoteState(target uint32) (*remoteNodeState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if st := c.remoteStates[target]; st != nil {
		return st, nil
	}
	return nil, errors.New("remote settings not loaded yet")
}

// UpdateRemoteNodeSettings applies a partial settings change to a remote node.
func (c *Client) UpdateRemoteNodeSettings(ctx context.Context, target uint32, section string, values map[string]any) (NodeSettingsInfo, error) {
	if values == nil {
		values = map[string]any{}
	}
	info, err := c.RemoteNodeSettings(ctx, target, section, false)
	if err != nil {
		return NodeSettingsInfo{}, err
	}
	_ = info
	st, err := c.remoteState(target)
	if err != nil {
		return NodeSettingsInfo{}, err
	}
	var cfg *pb.Config
	var module *pb.ModuleConfig
	var owner *pb.User
	var update func()
	switch section {
	case "owner":
		if st.owner == nil {
			return info, errors.New("node has not reported its owner info yet")
		}
		u := proto.Clone(st.owner).(*pb.User)
		if v, ok, err := valString(values, "long_name"); err != nil {
			return info, err
		} else if ok {
			v = strings.TrimSpace(v)
			if v == "" || utf8.RuneCountInString(v) > 39 {
				return info, errors.New("long name must be 1-39 characters")
			}
			u.LongName = v
		}
		if v, ok, err := valString(values, "short_name"); err != nil {
			return info, err
		} else if ok {
			v = strings.TrimSpace(v)
			if v == "" || utf8.RuneCountInString(v) > 4 {
				return info, errors.New("short name must be 1-4 characters")
			}
			u.ShortName = v
		}
		owner = u
	case "lora":
		if st.loraCfg == nil {
			return info, errors.New("node has not reported its LoRa settings yet")
		}
		v := proto.Clone(st.loraCfg).(*pb.Config_LoRaConfig)
		if err := applyLoRaValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Lora{Lora: v}}
	case "device":
		if st.deviceCfg == nil {
			return info, errors.New("node has not reported its device settings yet")
		}
		v := proto.Clone(st.deviceCfg).(*pb.Config_DeviceConfig)
		if err := applyDeviceValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Device{Device: v}}
	case "position":
		if st.positionCfg == nil {
			return info, errors.New("node has not reported its position settings yet")
		}
		v := proto.Clone(st.positionCfg).(*pb.Config_PositionConfig)
		if err := applyPositionValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Position{Position: v}}
	case "power":
		if st.powerCfg == nil {
			return info, errors.New("node has not reported its power settings yet")
		}
		v := proto.Clone(st.powerCfg).(*pb.Config_PowerConfig)
		if err := applyPowerValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Power{Power: v}}
	case "display":
		if st.displayCfg == nil {
			return info, errors.New("node has not reported its display settings yet")
		}
		v := proto.Clone(st.displayCfg).(*pb.Config_DisplayConfig)
		if err := applyDisplayValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Display{Display: v}}
	case "bluetooth":
		if st.bluetoothCfg == nil {
			return info, errors.New("node has not reported its Bluetooth settings yet")
		}
		v := proto.Clone(st.bluetoothCfg).(*pb.Config_BluetoothConfig)
		if err := applyBluetoothValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Bluetooth{Bluetooth: v}}
	case "security":
		if st.securityCfg == nil {
			return info, errors.New("node has not reported its security settings yet")
		}
		v := proto.Clone(st.securityCfg).(*pb.Config_SecurityConfig)
		if err := applySecurityValues(v, values); err != nil {
			return info, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Security{Security: v}}
	case "telemetry":
		if st.telemetryCfg == nil {
			return info, errors.New("node has not reported its telemetry module config yet")
		}
		v := proto.Clone(st.telemetryCfg).(*pb.ModuleConfig_TelemetryConfig)
		if err := applyTelemetryValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Telemetry{Telemetry: v}}
	case "store_forward":
		if st.storeFwdCfg == nil {
			return info, errors.New("node has not reported its Store & Forward module config yet")
		}
		v := proto.Clone(st.storeFwdCfg).(*pb.ModuleConfig_StoreForwardConfig)
		if err := applyStoreForwardValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_StoreForward{StoreForward: v}}
	case "range_test":
		if st.rangeTestCfg == nil {
			return info, errors.New("node has not reported its Range Test module config yet")
		}
		v := proto.Clone(st.rangeTestCfg).(*pb.ModuleConfig_RangeTestConfig)
		if err := applyRangeTestValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_RangeTest{RangeTest: v}}
	case "canned_message":
		if st.cannedCfg == nil {
			return info, errors.New("node has not reported its Canned Messages module config yet")
		}
		v := proto.Clone(st.cannedCfg).(*pb.ModuleConfig_CannedMessageConfig)
		if err := applyCannedValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_CannedMessage{CannedMessage: v}}
	case "neighbor_info":
		if st.neighborCfg == nil {
			return info, errors.New("node has not reported its Neighbor Info module config yet")
		}
		v := proto.Clone(st.neighborCfg).(*pb.ModuleConfig_NeighborInfoConfig)
		if err := applyNeighborValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_NeighborInfo{NeighborInfo: v}}
	case "detection_sensor":
		if st.detectionCfg == nil {
			return info, errors.New("node has not reported its Detection Sensor module config yet")
		}
		v := proto.Clone(st.detectionCfg).(*pb.ModuleConfig_DetectionSensorConfig)
		if err := applyDetectionValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_DetectionSensor{DetectionSensor: v}}
	case "paxcounter":
		if st.paxCfg == nil {
			return info, errors.New("node has not reported its Pax Counter module config yet")
		}
		v := proto.Clone(st.paxCfg).(*pb.ModuleConfig_PaxcounterConfig)
		if err := applyPaxValues(v, values); err != nil {
			return info, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Paxcounter{Paxcounter: v}}
	default:
		return info, fmt.Errorf("unknown settings section %q", section)
	}
	noAck, err := c.applyRemoteAdmin(ctx, target, func(passkey []byte) *pb.AdminMessage {
		switch {
		case owner != nil:
			return &pb.AdminMessage{SessionPasskey: passkey, PayloadVariant: &pb.AdminMessage_SetOwner{SetOwner: owner}}
		case cfg != nil:
			return &pb.AdminMessage{SessionPasskey: passkey, PayloadVariant: &pb.AdminMessage_SetConfig{SetConfig: cfg}}
		default:
			return &pb.AdminMessage{SessionPasskey: passkey, PayloadVariant: &pb.AdminMessage_SetModuleConfig{SetModuleConfig: module}}
		}
	})
	if err != nil && !noAck {
		return info, err
	}
	c.mu.Lock()
	if owner != nil {
		st.owner = proto.Clone(owner).(*pb.User)
	}
	if cfg != nil {
		storeRemoteConfig(st, cfg)
	}
	if module != nil {
		storeRemoteModuleConfig(st, module)
	}
	st.updatedAt = time.Now()
	if st.sectionAt == nil {
		st.sectionAt = map[string]time.Time{}
	}
	st.sectionAt[strings.ToLower(strings.TrimSpace(section))] = st.updatedAt
	c.mu.Unlock()
	if update != nil {
		update()
	}
	return remoteSchema(st, target), nil
}

// RunRemoteNodeAction sends a one-shot admin action to a remote node.
func (c *Client) RunRemoteNodeAction(ctx context.Context, target uint32, action string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if target == 0 || target == BroadcastAddr {
		return errors.New("choose a specific node")
	}
	var build func(passkey []byte) *pb.AdminMessage
	switch action {
	case "reboot":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_RebootSeconds{RebootSeconds: 5}}
		}
	case "shutdown":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_ShutdownSeconds{ShutdownSeconds: 5}}
		}
	case "reset_config":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_FactoryResetConfig{FactoryResetConfig: 1}}
		}
	case "reset_nodedb":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_NodedbReset{NodedbReset: true}}
		}
	case "factory_reset":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_FactoryResetDevice{FactoryResetDevice: 1}}
		}
	default:
		return fmt.Errorf("unknown node action %q", action)
	}
	_, err := c.applyRemoteAdmin(ctx, target, build)
	if err != nil {
		if errors.Is(err, errAdminNoAck) {
			return nil
		}
		return err
	}
	return nil
}
