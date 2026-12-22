package mesh

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

const NodeConfigBackupFormat = "meshthing-node-config-v1"

// NodeBackupChannel is one enabled channel in a node config backup.
type NodeBackupChannel struct {
	Index           int32  `json:"index"`
	Name            string `json:"name"`
	Role            string `json:"role"`
	PskBase64       string `json:"psk_base64"`
	UplinkEnabled   bool   `json:"uplink_enabled,omitempty"`
	DownlinkEnabled bool   `json:"downlink_enabled,omitempty"`
}

// NodeConfigBackup is a local backup of the connected node's editable settings,
// owner names and enabled channels. It intentionally omits the node's private
// key; applying a backup to a different radio keeps that radio's own PKI key.
type NodeConfigBackup struct {
	Format    string                    `json:"format"`
	CreatedAt int64                     `json:"created_at"`
	NodeNum   uint32                    `json:"node_num,omitempty"`
	LongName  string                    `json:"long_name,omitempty"`
	ShortName string                    `json:"short_name,omitempty"`
	Sections  map[string]map[string]any `json:"sections"`
	Channels  []NodeBackupChannel       `json:"channels"`
}

// ExportNodeConfig builds a backup of the connected node's current settings.
func (c *Client) ExportNodeConfig() (NodeConfigBackup, error) {
	info := c.NodeSettings()
	if !info.Available {
		return NodeConfigBackup{}, errors.New(info.Reason)
	}
	out := NodeConfigBackup{
		Format:    NodeConfigBackupFormat,
		CreatedAt: time.Now().Unix(),
		NodeNum:   info.NodeNum,
		Sections:  map[string]map[string]any{},
	}
	for _, sec := range info.Sections {
		vals := map[string]any{}
		for _, f := range sec.Fields {
			if f.ReadOnly {
				continue
			}
			vals[f.Key] = f.Value
		}
		if len(vals) > 0 {
			out.Sections[sec.ID] = vals
		}
	}
	if owner := out.Sections["owner"]; owner != nil {
		if v, ok := owner["long_name"].(string); ok {
			out.LongName = v
		}
		if v, ok := owner["short_name"].(string); ok {
			out.ShortName = v
		}
	}
	for _, ch := range info.Channels {
		out.Channels = append(out.Channels, NodeBackupChannel{
			Index:           ch.Index,
			Name:            ch.Name,
			Role:            ch.Role,
			PskBase64:       ch.PskBase64,
			UplinkEnabled:   ch.UplinkEnabled,
			DownlinkEnabled: ch.DownlinkEnabled,
		})
	}
	return out, nil
}

func (c *Client) buildBackupMessagesLocked(backup NodeConfigBackup) ([]*pb.AdminMessage, []*pb.Config, []*pb.ModuleConfig, []*pb.Channel, *pb.User, error) {
	if backup.Format != NodeConfigBackupFormat {
		return nil, nil, nil, nil, nil, fmt.Errorf("unsupported backup format %q", backup.Format)
	}
	if len(backup.Sections) == 0 && len(backup.Channels) == 0 {
		return nil, nil, nil, nil, nil, errors.New("backup contains no node settings")
	}
	var msgs []*pb.AdminMessage
	var cfgs []*pb.Config
	var modules []*pb.ModuleConfig
	var channels []*pb.Channel
	var owner *pb.User

	if vals := backup.Sections["owner"]; vals != nil {
		u := &pb.User{Id: fmt.Sprintf("!%08x", c.myNum)}
		if c.selfUser != nil {
			u = proto.Clone(c.selfUser).(*pb.User)
		}
		if v, ok, err := valString(vals, "long_name"); err != nil {
			return nil, nil, nil, nil, nil, err
		} else if ok {
			v = strings.TrimSpace(v)
			if v == "" || utf8.RuneCountInString(v) > 39 {
				return nil, nil, nil, nil, nil, errors.New("backup long name must be 1-39 characters")
			}
			u.LongName = v
		}
		if v, ok, err := valString(vals, "short_name"); err != nil {
			return nil, nil, nil, nil, nil, err
		} else if ok {
			v = strings.TrimSpace(v)
			if v == "" || utf8.RuneCountInString(v) > 4 {
				return nil, nil, nil, nil, nil, errors.New("backup short name must be 1-4 characters")
			}
			u.ShortName = v
		}
		owner = u
		msgs = append(msgs, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_SetOwner{SetOwner: u}})
	}
	addCfg := func(section string, vals map[string]any, fn func(*pb.Config) error) error {
		if vals == nil {
			return nil
		}
		cfg := &pb.Config{}
		if err := fn(cfg); err != nil {
			return fmt.Errorf("%s backup: %w", section, err)
		}
		cfgs = append(cfgs, cfg)
		msgs = append(msgs, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_SetConfig{SetConfig: cfg}})
		return nil
	}
	if vals := backup.Sections["lora"]; vals != nil {
		if c.loraCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its LoRa settings yet")
		}
		v := proto.Clone(c.loraCfg).(*pb.Config_LoRaConfig)
		if err := addCfg("lora", vals, func(*pb.Config) error { return applyLoRaValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Lora{Lora: v}
	}
	if vals := backup.Sections["device"]; vals != nil {
		if c.deviceCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its device settings yet")
		}
		v := proto.Clone(c.deviceCfg).(*pb.Config_DeviceConfig)
		if err := addCfg("device", vals, func(*pb.Config) error { return applyDeviceValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Device{Device: v}
	}
	if vals := backup.Sections["position"]; vals != nil {
		if c.positionCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its position settings yet")
		}
		v := proto.Clone(c.positionCfg).(*pb.Config_PositionConfig)
		if err := addCfg("position", vals, func(*pb.Config) error { return applyPositionValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Position{Position: v}
	}
	if vals := backup.Sections["power"]; vals != nil {
		if c.powerCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its power settings yet")
		}
		v := proto.Clone(c.powerCfg).(*pb.Config_PowerConfig)
		if err := addCfg("power", vals, func(*pb.Config) error { return applyPowerValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Power{Power: v}
	}
	if vals := backup.Sections["display"]; vals != nil {
		if c.displayCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its display settings yet")
		}
		v := proto.Clone(c.displayCfg).(*pb.Config_DisplayConfig)
		if err := addCfg("display", vals, func(*pb.Config) error { return applyDisplayValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Display{Display: v}
	}
	if vals := backup.Sections["bluetooth"]; vals != nil {
		if c.bluetoothCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Bluetooth settings yet")
		}
		v := proto.Clone(c.bluetoothCfg).(*pb.Config_BluetoothConfig)
		if err := addCfg("bluetooth", vals, func(*pb.Config) error { return applyBluetoothValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Bluetooth{Bluetooth: v}
	}
	if vals := backup.Sections["security"]; vals != nil {
		if c.securityCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its security settings yet")
		}
		v := proto.Clone(c.securityCfg).(*pb.Config_SecurityConfig)
		if err := addCfg("security", vals, func(*pb.Config) error { return applySecurityValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		cfgs[len(cfgs)-1].PayloadVariant = &pb.Config_Security{Security: v}
	}
	addModule := func(section string, vals map[string]any, mc *pb.ModuleConfig, fn func() error) error {
		if vals == nil {
			return nil
		}
		if err := fn(); err != nil {
			return fmt.Errorf("%s backup: %w", section, err)
		}
		modules = append(modules, mc)
		msgs = append(msgs, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_SetModuleConfig{SetModuleConfig: mc}})
		return nil
	}
	if vals := backup.Sections["telemetry"]; vals != nil {
		if c.telemetryCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its telemetry module config yet")
		}
		v := proto.Clone(c.telemetryCfg).(*pb.ModuleConfig_TelemetryConfig)
		if err := addModule("telemetry", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Telemetry{Telemetry: v}}, func() error { return applyTelemetryValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if vals := backup.Sections["store_forward"]; vals != nil {
		if c.storeFwdCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Store & Forward module config yet")
		}
		v := proto.Clone(c.storeFwdCfg).(*pb.ModuleConfig_StoreForwardConfig)
		if err := addModule("store_forward", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_StoreForward{StoreForward: v}}, func() error { return applyStoreForwardValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if vals := backup.Sections["range_test"]; vals != nil {
		if c.rangeTestCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Range Test module config yet")
		}
		v := proto.Clone(c.rangeTestCfg).(*pb.ModuleConfig_RangeTestConfig)
		if err := addModule("range_test", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_RangeTest{RangeTest: v}}, func() error { return applyRangeTestValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if vals := backup.Sections["canned_message"]; vals != nil {
		if c.cannedCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Canned Messages module config yet")
		}
		v := proto.Clone(c.cannedCfg).(*pb.ModuleConfig_CannedMessageConfig)
		if err := addModule("canned_message", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_CannedMessage{CannedMessage: v}}, func() error { return applyCannedValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if vals := backup.Sections["neighbor_info"]; vals != nil {
		if c.neighborCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Neighbor Info module config yet")
		}
		v := proto.Clone(c.neighborCfg).(*pb.ModuleConfig_NeighborInfoConfig)
		if err := addModule("neighbor_info", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_NeighborInfo{NeighborInfo: v}}, func() error { return applyNeighborValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if vals := backup.Sections["detection_sensor"]; vals != nil {
		if c.detectionCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Detection Sensor module config yet")
		}
		v := proto.Clone(c.detectionCfg).(*pb.ModuleConfig_DetectionSensorConfig)
		if err := addModule("detection_sensor", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_DetectionSensor{DetectionSensor: v}}, func() error { return applyDetectionValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if vals := backup.Sections["paxcounter"]; vals != nil {
		if c.paxCfg == nil {
			return nil, nil, nil, nil, nil, errors.New("node has not reported its Pax Counter module config yet")
		}
		v := proto.Clone(c.paxCfg).(*pb.ModuleConfig_PaxcounterConfig)
		if err := addModule("paxcounter", vals, &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Paxcounter{Paxcounter: v}}, func() error { return applyPaxValues(v, vals) }); err != nil {
			return nil, nil, nil, nil, nil, err
		}
	}
	if len(backup.Channels) > 0 {
		byIndex := map[int32]NodeBackupChannel{}
		for _, ch := range backup.Channels {
			if ch.Index < 0 || ch.Index >= maxChannels {
				return nil, nil, nil, nil, nil, fmt.Errorf("backup channel index %d is out of range", ch.Index)
			}
			byIndex[ch.Index] = ch
		}
		if _, ok := byIndex[0]; !ok {
			return nil, nil, nil, nil, nil, errors.New("backup is missing the primary channel")
		}
		for i := int32(0); i < maxChannels; i++ {
			ch, ok := byIndex[i]
			target := &pb.Channel{Index: i}
			if !ok {
				target.Role = pb.Channel_DISABLED
			} else {
				role := pb.Channel_SECONDARY
				if ch.Role == "primary" || i == 0 {
					role = pb.Channel_PRIMARY
				}
				psk, err := base64.StdEncoding.DecodeString(strings.TrimSpace(ch.PskBase64))
				if err != nil {
					return nil, nil, nil, nil, nil, fmt.Errorf("backup channel %d key is not valid base64", i)
				}
				if len(psk) == 1 && (psk[0] < 1 || psk[0] > 10) && psk[0] != 1 {
					return nil, nil, nil, nil, nil, fmt.Errorf("backup channel %d key shorthand is invalid", i)
				}
				target.Role = role
				target.Settings = &pb.ChannelSettings{
					Name:            ch.Name,
					Psk:             psk,
					UplinkEnabled:   ch.UplinkEnabled,
					DownlinkEnabled: ch.DownlinkEnabled,
				}
			}
			channels = append(channels, target)
			msgs = append(msgs, &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_SetChannel{SetChannel: target}})
		}
	}
	return msgs, cfgs, modules, channels, owner, nil
}

// ApplyNodeConfigBackup applies a backup to the connected node. It wraps the
// changes in an admin edit transaction so the node reboots only once after all
// sections and channels have been written.
func (c *Client) ApplyNodeConfigBackup(ctx context.Context, backup NodeConfigBackup) error {
	if ctx == nil {
		ctx = context.Background()
	}
	c.mu.Lock()
	if c.link != "ready" || c.myNum == 0 {
		c.mu.Unlock()
		return ErrNotReady
	}
	msgs, cfgs, modules, channels, owner, err := c.buildBackupMessagesLocked(backup)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	c.mu.Unlock()
	if err := c.ensureAdminPasskey(ctx, true); err != nil {
		return err
	}
	c.mu.Lock()
	pass := append([]byte(nil), c.adminPasskey...)
	c.mu.Unlock()
	if len(pass) == 0 {
		return errors.New("node did not return an admin session key")
	}
	begin := &pb.AdminMessage{SessionPasskey: pass, PayloadVariant: &pb.AdminMessage_BeginEditSettings{BeginEditSettings: true}}
	commit := &pb.AdminMessage{SessionPasskey: pass, PayloadVariant: &pb.AdminMessage_CommitEditSettings{CommitEditSettings: true}}
	if _, err := c.sendAdmin(ctx, begin, false); err != nil {
		return fmt.Errorf("begin config transaction: %w", err)
	}
	for _, am := range msgs {
		am.SessionPasskey = pass
		if _, err := c.sendAdmin(ctx, am, false); err != nil {
			return fmt.Errorf("write backup settings: %w", err)
		}
	}
	if _, err := c.sendAdmin(ctx, commit, false); err != nil {
		if !errors.Is(err, errAdminNoAck) && c.Ready() {
			return fmt.Errorf("commit config transaction: %w", err)
		}
	}
	// Reflect the applied state in local caches; the node will usually restart
	// after the commit and re-sync on reconnect anyway.
	c.mu.Lock()
	if owner != nil {
		c.selfUser = proto.Clone(owner).(*pb.User)
	}
	for _, cfg := range cfgs {
		c.applyConfigLocked(cfg)
	}
	for _, mc := range modules {
		c.applyModuleConfigLocked(mc)
	}
	if len(channels) > 0 {
		if c.channelCfg == nil {
			c.channelCfg = map[int32]*pb.Channel{}
		}
		for _, ch := range channels {
			c.channelCfg[ch.Index] = proto.Clone(ch).(*pb.Channel)
		}
		c.ensurePrimaryChannelLocked()
	}
	c.mu.Unlock()
	c.changed()
	return nil
}
