package mesh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

func ipv4String(v uint32) string {
	if v == 0 {
		return ""
	}
	return net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v)).String()
}

func parseIPv4Field(key, s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	ip := net.ParseIP(s).To4()
	if ip == nil {
		return 0, fmt.Errorf("%s must be an IPv4 address", key)
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3]), nil
}

func (c *Client) nodeExtraSectionsLocked() []NodeSettingSection {
	var out []NodeSettingSection
	if n := c.networkCfg; n != nil {
		ip := n.GetIpv4Config()
		var ipF, gwF, snF, dnsF uint32
		if ip != nil {
			ipF, gwF, snF, dnsF = ip.GetIp(), ip.GetGateway(), ip.GetSubnet(), ip.GetDns()
		}
		out = append(out, NodeSettingSection{
			ID: "network", Title: "Network", Group: "Meshtastic node", Reboot: true,
			Help: "WiFi, Ethernet and network services. Enabling WiFi or Ethernet can disable the node's Bluetooth connection; changes usually reboot the node.",
			Fields: []NodeSettingField{
				toggleField("wifi_enabled", "WiFi enabled", n.GetWifiEnabled(), "Enabling WiFi will disable the Bluetooth connection to MeshThing."),
				textField("wifi_ssid", "WiFi SSID", n.GetWifiSsid(), ""),
				textField("wifi_psk", "WiFi password", n.GetWifiPsk(), ""),
				toggleField("eth_enabled", "Ethernet enabled", n.GetEthEnabled(), ""),
				textField("ntp_server", "NTP server", n.GetNtpServer(), "Defaults to meshtastic.pool.ntp.org when empty."),
				selectField("address_mode", "Address mode", int32(n.GetAddressMode()), enumOptions(pb.Config_NetworkConfig_AddressMode_name, false), ""),
				textField("ipv4_ip", "Static IP", ipv4String(ipF), "Used when address mode is Static."),
				textField("ipv4_gateway", "Gateway", ipv4String(gwF), ""),
				textField("ipv4_subnet", "Subnet", ipv4String(snF), ""),
				textField("ipv4_dns", "DNS", ipv4String(dnsF), ""),
				selectField("enabled_protocols", "Network protocols", int32(n.GetEnabledProtocols()), enumOptions(pb.Config_NetworkConfig_ProtocolFlags_name, false), ""),
				toggleField("ipv6_enabled", "IPv6 enabled", n.GetIpv6Enabled(), ""),
				textField("rsyslog_server", "Rsyslog server", n.GetRsyslogServer(), ""),
			},
		})
	}
	if sec := c.securityCfg; sec != nil {
		out = append(out, NodeSettingSection{
			ID: "security", Title: "Security", Group: "Meshtastic node", Reboot: true,
			Help: "Security and signing policy. Managed mode requires at least one admin key; this form keeps existing keys unchanged.",
			Fields: []NodeSettingField{
				toggleField("is_managed", "Managed device", sec.GetIsManaged(), "Settings are changed by a mesh administrator using an admin key. Needs at least one admin key."),
				selectField("packet_signature_policy", "Packet signature policy", int32(sec.GetPacketSignaturePolicy()), enumOptions(pb.Config_SecurityConfig_PacketSignaturePolicy_name, false), ""),
				toggleField("serial_enabled", "Serial console", sec.GetSerialEnabled(), "Serial Console over the Stream API."),
				toggleField("debug_log_api_enabled", "Debug log API", sec.GetDebugLogApiEnabled(), ""),
				toggleField("admin_channel_enabled", "Admin channel", sec.GetAdminChannelEnabled(), "Allow admin messages on the admin channel."),
			},
		})
	}
	if m := c.mqttCfg; m != nil {
		mrs := m.GetMapReportSettings()
		var pubInt, posPrec uint32
		var shareLoc bool
		if mrs != nil {
			pubInt, posPrec, shareLoc = mrs.GetPublishIntervalSecs(), mrs.GetPositionPrecision(), mrs.GetShouldReportLocation()
		}
		out = append(out, NodeSettingSection{
			ID: "mqtt", Title: "MQTT module", Group: "Modules", Reboot: true,
			Help: "MQTT gateway settings for the node. Leave disabled to keep the node fully local.",
			Fields: []NodeSettingField{
				toggleField("enabled", "MQTT enabled", m.GetEnabled(), ""),
				textField("address", "Server address", m.GetAddress(), ""),
				textField("username", "Username", m.GetUsername(), ""),
				textField("password", "Password", m.GetPassword(), ""),
				toggleField("encryption_enabled", "Encryption enabled", m.GetEncryptionEnabled(), "Send encrypted packets to MQTT."),
				toggleField("tls_enabled", "TLS enabled", m.GetTlsEnabled(), ""),
				textField("root", "Root topic", m.GetRoot(), "Defaults to msh."),
				toggleField("proxy_to_client_enabled", "Client proxy", m.GetProxyToClientEnabled(), ""),
				toggleField("map_reporting_enabled", "Map reporting", m.GetMapReportingEnabled(), "Periodically report this node to the MQTT map."),
				numberField("map_publish_interval_secs", "Map publish interval", int(pubInt), 0, 86400, 60, "s", "Minimum 3600 when enabled."),
				numberField("map_position_precision", "Map position precision", int(posPrec), 0, 32, 1, "bits", "32 is full precision."),
				toggleField("map_share_location", "Share on map", shareLoc, "Consent to publish node details and approximate location to the MQTT map."),
			},
		})
	}
	if m := c.telemetryCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "telemetry", Title: "Telemetry module", Group: "Modules",
			Help: "Device, environment, air-quality and power telemetry intervals for the node.",
			Fields: []NodeSettingField{
				numberField("device_update_interval", "Device update interval", int(m.GetDeviceUpdateInterval()), 0, 86400, 60, "s", ""),
				toggleField("device_telemetry_enabled", "Device telemetry enabled", m.GetDeviceTelemetryEnabled(), ""),
				numberField("environment_update_interval", "Environment update interval", int(m.GetEnvironmentUpdateInterval()), 0, 86400, 60, "s", ""),
				toggleField("environment_measurement_enabled", "Environment measurement enabled", m.GetEnvironmentMeasurementEnabled(), ""),
				toggleField("environment_screen_enabled", "Environment screen enabled", m.GetEnvironmentScreenEnabled(), ""),
				toggleField("environment_display_fahrenheit", "Environment in Fahrenheit", m.GetEnvironmentDisplayFahrenheit(), ""),
				toggleField("air_quality_enabled", "Air quality enabled", m.GetAirQualityEnabled(), ""),
				numberField("air_quality_interval", "Air quality interval", int(m.GetAirQualityInterval()), 0, 86400, 60, "s", ""),
				toggleField("air_quality_screen_enabled", "Air quality screen enabled", m.GetAirQualityScreenEnabled(), ""),
				toggleField("power_measurement_enabled", "Power measurement enabled", m.GetPowerMeasurementEnabled(), ""),
				numberField("power_update_interval", "Power update interval", int(m.GetPowerUpdateInterval()), 0, 86400, 60, "s", ""),
				toggleField("power_screen_enabled", "Power screen enabled", m.GetPowerScreenEnabled(), ""),
			},
		})
	}
	if m := c.storeFwdCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "store_forward", Title: "Store & Forward", Group: "Modules",
			Help: "Store & Forward keeps recent messages for nodes that reconnect later.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Enabled", m.GetEnabled(), ""),
				toggleField("is_server", "Server mode", m.GetIsServer(), ""),
				toggleField("heartbeat", "Heartbeat", m.GetHeartbeat(), ""),
				numberField("records", "Records", int(m.GetRecords()), 0, 10000, 10, "", ""),
				numberField("history_return_max", "History return max", int(m.GetHistoryReturnMax()), 0, 10000, 10, "", ""),
				numberField("history_return_window", "History return window", int(m.GetHistoryReturnWindow()), 0, 86400, 60, "s", ""),
			},
		})
	}
	if m := c.rangeTestCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "range_test", Title: "Range Test", Group: "Modules",
			Help: "Range Test broadcasts test messages with position and SNR. Some newer firmware builds omit this module.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Enabled", m.GetEnabled(), ""),
				numberField("sender", "Sender node", int(m.GetSender()), 0, 1000000000, 1, "", "0 uses the node's own number."),
				toggleField("save", "Save results", m.GetSave(), ""),
				toggleField("clear_on_reboot", "Clear on reboot", m.GetClearOnReboot(), ""),
			},
		})
	}
	if m := c.cannedCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "canned_message", Title: "Canned Messages", Group: "Modules",
			Help: "Node-side canned-message module and input broker settings. MeshThing's own quick replies are configured in Chat & Interface.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Enabled", m.GetEnabled(), ""),
				toggleField("rotary1_enabled", "Rotary input", m.GetRotary1Enabled(), ""),
				toggleField("updown1_enabled", "Up/down input", m.GetUpdown1Enabled(), ""),
				toggleField("send_bell", "Send bell", m.GetSendBell(), ""),
				textField("allow_input_source", "Allowed input source", m.GetAllowInputSource(), ""),
			},
		})
	}
	if m := c.neighborCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "neighbor_info", Title: "Neighbor Info", Group: "Modules",
			Help: "Broadcast directly-heard neighbors to help build the mesh topology view.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Enabled", m.GetEnabled(), ""),
				numberField("update_interval", "Update interval", int(m.GetUpdateInterval()), 0, 86400, 3600, "s", "Minimum 14400 seconds (4 hours) when enabled."),
				toggleField("transmit_over_lora", "Transmit over LoRa", m.GetTransmitOverLora(), ""),
			},
		})
	}
	if m := c.detectionCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "detection_sensor", Title: "Detection Sensor", Group: "Modules",
			Help: "GPIO detection sensor module for motion/contact alerts.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Enabled", m.GetEnabled(), ""),
				textField("name", "Name", m.GetName(), "Max 20 characters."),
				numberField("monitor_pin", "Monitor pin", int(m.GetMonitorPin()), 0, 64, 1, "", "0 disables the pin."),
				selectField("detection_trigger_type", "Trigger type", int32(m.GetDetectionTriggerType()), enumOptions(pb.ModuleConfig_DetectionSensorConfig_TriggerType_name, false), ""),
				toggleField("use_pullup", "Use internal pull-up", m.GetUsePullup(), ""),
				numberField("minimum_broadcast_secs", "Minimum broadcast interval", int(m.GetMinimumBroadcastSecs()), 0, 86400, 1, "s", ""),
				numberField("state_broadcast_secs", "State broadcast interval", int(m.GetStateBroadcastSecs()), 0, 86400, 1, "s", ""),
				toggleField("send_bell", "Send bell", m.GetSendBell(), ""),
			},
		})
	}
	if m := c.paxCfg; m != nil {
		out = append(out, NodeSettingSection{
			ID: "paxcounter", Title: "Pax Counter", Group: "Modules",
			Help: "Counts nearby WiFi and Bluetooth devices. WiFi and Bluetooth must be disabled on the node for PAX counter to work.",
			Fields: []NodeSettingField{
				toggleField("enabled", "Enabled", m.GetEnabled(), ""),
				numberField("paxcounter_update_interval", "Update interval", int(m.GetPaxcounterUpdateInterval()), 0, 86400, 60, "s", ""),
				numberField("wifi_threshold", "WiFi RSSI threshold", int(m.GetWifiThreshold()), -120, 0, 1, "dBm", ""),
				numberField("ble_threshold", "BLE RSSI threshold", int(m.GetBleThreshold()), -120, 0, 1, "dBm", ""),
			},
		})
	}
	return out
}

func applyNetworkValues(v *pb.Config_NetworkConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "wifi_enabled"); err != nil {
		return err
	} else if ok {
		v.WifiEnabled = b
	}
	if s, ok, err := valString(values, "wifi_ssid"); err != nil {
		return err
	} else if ok {
		v.WifiSsid = strings.TrimSpace(s)
	}
	if s, ok, err := valString(values, "wifi_psk"); err != nil {
		return err
	} else if ok {
		v.WifiPsk = s
	}
	if b, ok, err := valBool(values, "eth_enabled"); err != nil {
		return err
	} else if ok {
		v.EthEnabled = b
	}
	if s, ok, err := valString(values, "ntp_server"); err != nil {
		return err
	} else if ok {
		v.NtpServer = strings.TrimSpace(s)
	}
	if n, ok, err := valEnum(values, "address_mode", pb.Config_NetworkConfig_AddressMode_name, true); err != nil {
		return err
	} else if ok {
		v.AddressMode = pb.Config_NetworkConfig_AddressMode(n)
	}
	if n, ok, err := valEnum(values, "enabled_protocols", pb.Config_NetworkConfig_ProtocolFlags_name, true); err != nil {
		return err
	} else if ok {
		v.EnabledProtocols = uint32(n)
	}
	if b, ok, err := valBool(values, "ipv6_enabled"); err != nil {
		return err
	} else if ok {
		v.Ipv6Enabled = b
	}
	if s, ok, err := valString(values, "rsyslog_server"); err != nil {
		return err
	} else if ok {
		v.RsyslogServer = strings.TrimSpace(s)
	}
	ipKeys := []string{"ipv4_ip", "ipv4_gateway", "ipv4_subnet", "ipv4_dns"}
	anyIP := false
	for _, k := range ipKeys {
		if _, ok := values[k]; ok {
			anyIP = true
		}
	}
	if anyIP {
		if v.Ipv4Config == nil {
			v.Ipv4Config = &pb.Config_NetworkConfig_IpV4Config{}
		}
		for _, item := range []struct {
			key string
			dst *uint32
		}{
			{"ipv4_ip", &v.Ipv4Config.Ip}, {"ipv4_gateway", &v.Ipv4Config.Gateway},
			{"ipv4_subnet", &v.Ipv4Config.Subnet}, {"ipv4_dns", &v.Ipv4Config.Dns},
		} {
			if s, ok, err := valString(values, item.key); err != nil {
				return err
			} else if ok {
				parsed, err := parseIPv4Field(item.key, s)
				if err != nil {
					return err
				}
				*item.dst = parsed
			}
		}
	}
	return nil
}

func applySecurityValues(v *pb.Config_SecurityConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "is_managed"); err != nil {
		return err
	} else if ok {
		v.IsManaged = b
	}
	if n, ok, err := valEnum(values, "packet_signature_policy", pb.Config_SecurityConfig_PacketSignaturePolicy_name, true); err != nil {
		return err
	} else if ok {
		v.PacketSignaturePolicy = pb.Config_SecurityConfig_PacketSignaturePolicy(n)
	}
	if b, ok, err := valBool(values, "serial_enabled"); err != nil {
		return err
	} else if ok {
		v.SerialEnabled = b
	}
	if b, ok, err := valBool(values, "debug_log_api_enabled"); err != nil {
		return err
	} else if ok {
		v.DebugLogApiEnabled = b
	}
	if b, ok, err := valBool(values, "admin_channel_enabled"); err != nil {
		return err
	} else if ok {
		v.AdminChannelEnabled = b
	}
	return nil
}

func applyMQTTValues(v *pb.ModuleConfig_MQTTConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if s, ok, err := valString(values, "address"); err != nil {
		return err
	} else if ok {
		v.Address = strings.TrimSpace(s)
	}
	if s, ok, err := valString(values, "username"); err != nil {
		return err
	} else if ok {
		v.Username = strings.TrimSpace(s)
	}
	if s, ok, err := valString(values, "password"); err != nil {
		return err
	} else if ok {
		v.Password = s
	}
	if b, ok, err := valBool(values, "encryption_enabled"); err != nil {
		return err
	} else if ok {
		v.EncryptionEnabled = b
	}
	if b, ok, err := valBool(values, "tls_enabled"); err != nil {
		return err
	} else if ok {
		v.TlsEnabled = b
	}
	if s, ok, err := valString(values, "root"); err != nil {
		return err
	} else if ok {
		v.Root = strings.TrimSpace(s)
	}
	if b, ok, err := valBool(values, "proxy_to_client_enabled"); err != nil {
		return err
	} else if ok {
		v.ProxyToClientEnabled = b
	}
	if b, ok, err := valBool(values, "map_reporting_enabled"); err != nil {
		return err
	} else if ok {
		v.MapReportingEnabled = b
	}
	needMap := false
	for _, k := range []string{"map_publish_interval_secs", "map_position_precision", "map_share_location"} {
		if _, ok := values[k]; ok {
			needMap = true
		}
	}
	if needMap {
		if v.MapReportSettings == nil {
			v.MapReportSettings = &pb.ModuleConfig_MapReportSettings{}
		}
		if n, ok, err := valInt(values, "map_publish_interval_secs", 0, 86400); err != nil {
			return err
		} else if ok {
			v.MapReportSettings.PublishIntervalSecs = uint32(n)
		}
		if n, ok, err := valInt(values, "map_position_precision", 0, 32); err != nil {
			return err
		} else if ok {
			v.MapReportSettings.PositionPrecision = uint32(n)
		}
		if b, ok, err := valBool(values, "map_share_location"); err != nil {
			return err
		} else if ok {
			v.MapReportSettings.ShouldReportLocation = b
		}
	}
	return nil
}

func applyTelemetryValues(v *pb.ModuleConfig_TelemetryConfig, values map[string]any) error {
	uintFields := []struct {
		key string
		dst *uint32
	}{
		{"device_update_interval", &v.DeviceUpdateInterval}, {"environment_update_interval", &v.EnvironmentUpdateInterval},
		{"air_quality_interval", &v.AirQualityInterval}, {"power_update_interval", &v.PowerUpdateInterval},
	}
	for _, f := range uintFields {
		if n, ok, err := valInt(values, f.key, 0, 86400); err != nil {
			return err
		} else if ok {
			*f.dst = uint32(n)
		}
	}
	boolFields := []struct {
		key string
		dst *bool
	}{
		{"device_telemetry_enabled", &v.DeviceTelemetryEnabled}, {"environment_measurement_enabled", &v.EnvironmentMeasurementEnabled},
		{"environment_screen_enabled", &v.EnvironmentScreenEnabled}, {"environment_display_fahrenheit", &v.EnvironmentDisplayFahrenheit},
		{"air_quality_enabled", &v.AirQualityEnabled}, {"air_quality_screen_enabled", &v.AirQualityScreenEnabled},
		{"power_measurement_enabled", &v.PowerMeasurementEnabled}, {"power_screen_enabled", &v.PowerScreenEnabled},
	}
	for _, f := range boolFields {
		if b, ok, err := valBool(values, f.key); err != nil {
			return err
		} else if ok {
			*f.dst = b
		}
	}
	return nil
}

func applyStoreForwardValues(v *pb.ModuleConfig_StoreForwardConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if b, ok, err := valBool(values, "is_server"); err != nil {
		return err
	} else if ok {
		v.IsServer = b
	}
	if b, ok, err := valBool(values, "heartbeat"); err != nil {
		return err
	} else if ok {
		v.Heartbeat = b
	}
	if n, ok, err := valInt(values, "records", 0, 10000); err != nil {
		return err
	} else if ok {
		v.Records = uint32(n)
	}
	if n, ok, err := valInt(values, "history_return_max", 0, 10000); err != nil {
		return err
	} else if ok {
		v.HistoryReturnMax = uint32(n)
	}
	if n, ok, err := valInt(values, "history_return_window", 0, 86400); err != nil {
		return err
	} else if ok {
		v.HistoryReturnWindow = uint32(n)
	}
	return nil
}

func applyRangeTestValues(v *pb.ModuleConfig_RangeTestConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if n, ok, err := valInt(values, "sender", 0, 1000000000); err != nil {
		return err
	} else if ok {
		v.Sender = uint32(n)
	}
	if b, ok, err := valBool(values, "save"); err != nil {
		return err
	} else if ok {
		v.Save = b
	}
	if b, ok, err := valBool(values, "clear_on_reboot"); err != nil {
		return err
	} else if ok {
		v.ClearOnReboot = b
	}
	return nil
}

func applyCannedValues(v *pb.ModuleConfig_CannedMessageConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if b, ok, err := valBool(values, "rotary1_enabled"); err != nil {
		return err
	} else if ok {
		v.Rotary1Enabled = b
	}
	if b, ok, err := valBool(values, "updown1_enabled"); err != nil {
		return err
	} else if ok {
		v.Updown1Enabled = b
	}
	if b, ok, err := valBool(values, "send_bell"); err != nil {
		return err
	} else if ok {
		v.SendBell = b
	}
	if s, ok, err := valString(values, "allow_input_source"); err != nil {
		return err
	} else if ok {
		v.AllowInputSource = strings.TrimSpace(s)
	}
	return nil
}

func applyNeighborValues(v *pb.ModuleConfig_NeighborInfoConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if n, ok, err := valInt(values, "update_interval", 0, 86400); err != nil {
		return err
	} else if ok {
		v.UpdateInterval = uint32(n)
	}
	if b, ok, err := valBool(values, "transmit_over_lora"); err != nil {
		return err
	} else if ok {
		v.TransmitOverLora = b
	}
	return nil
}

func applyDetectionValues(v *pb.ModuleConfig_DetectionSensorConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if s, ok, err := valString(values, "name"); err != nil {
		return err
	} else if ok {
		v.Name = strings.TrimSpace(s)
	}
	if n, ok, err := valInt(values, "monitor_pin", 0, 64); err != nil {
		return err
	} else if ok {
		v.MonitorPin = uint32(n)
	}
	if n, ok, err := valEnum(values, "detection_trigger_type", pb.ModuleConfig_DetectionSensorConfig_TriggerType_name, true); err != nil {
		return err
	} else if ok {
		v.DetectionTriggerType = pb.ModuleConfig_DetectionSensorConfig_TriggerType(n)
	}
	if b, ok, err := valBool(values, "use_pullup"); err != nil {
		return err
	} else if ok {
		v.UsePullup = b
	}
	if n, ok, err := valInt(values, "minimum_broadcast_secs", 0, 86400); err != nil {
		return err
	} else if ok {
		v.MinimumBroadcastSecs = uint32(n)
	}
	if n, ok, err := valInt(values, "state_broadcast_secs", 0, 86400); err != nil {
		return err
	} else if ok {
		v.StateBroadcastSecs = uint32(n)
	}
	if b, ok, err := valBool(values, "send_bell"); err != nil {
		return err
	} else if ok {
		v.SendBell = b
	}
	return nil
}

func applyPaxValues(v *pb.ModuleConfig_PaxcounterConfig, values map[string]any) error {
	if b, ok, err := valBool(values, "enabled"); err != nil {
		return err
	} else if ok {
		v.Enabled = b
	}
	if n, ok, err := valInt(values, "paxcounter_update_interval", 0, 86400); err != nil {
		return err
	} else if ok {
		v.PaxcounterUpdateInterval = uint32(n)
	}
	if n, ok, err := valInt(values, "wifi_threshold", -120, 0); err != nil {
		return err
	} else if ok {
		v.WifiThreshold = int32(n)
	}
	if n, ok, err := valInt(values, "ble_threshold", -120, 0); err != nil {
		return err
	} else if ok {
		v.BleThreshold = int32(n)
	}
	return nil
}

// UpdateNodeExtraSettings handles Network, Security and ModuleConfig sections.
// handled is false when the section does not belong to this group.
func (c *Client) UpdateNodeExtraSettings(ctx context.Context, section string, values map[string]any) (info NodeSettingsInfo, handled bool, err error) {
	if values == nil {
		values = map[string]any{}
	}
	isModule := false
	switch section {
	case "network", "security":
	case "mqtt", "telemetry", "store_forward", "range_test", "canned_message", "neighbor_info", "detection_sensor", "paxcounter":
		isModule = true
	default:
		return NodeSettingsInfo{}, false, nil
	}
	c.mu.Lock()
	var cfg *pb.Config
	var module *pb.ModuleConfig
	var cacheUpdate func()
	switch section {
	case "network":
		if c.networkCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its network settings yet")
		}
		v := proto.Clone(c.networkCfg).(*pb.Config_NetworkConfig)
		if err := applyNetworkValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Network{Network: v}}
		cacheUpdate = func() { c.networkCfg = proto.Clone(v).(*pb.Config_NetworkConfig) }
	case "security":
		if c.securityCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its security settings yet")
		}
		v := proto.Clone(c.securityCfg).(*pb.Config_SecurityConfig)
		if err := applySecurityValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		cfg = &pb.Config{PayloadVariant: &pb.Config_Security{Security: v}}
		cacheUpdate = func() { c.securityCfg = proto.Clone(v).(*pb.Config_SecurityConfig) }
	case "mqtt":
		if c.mqttCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its MQTT module config yet")
		}
		v := proto.Clone(c.mqttCfg).(*pb.ModuleConfig_MQTTConfig)
		if err := applyMQTTValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Mqtt{Mqtt: v}}
		cacheUpdate = func() { c.mqttCfg = proto.Clone(v).(*pb.ModuleConfig_MQTTConfig) }
	case "telemetry":
		if c.telemetryCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its telemetry module config yet")
		}
		v := proto.Clone(c.telemetryCfg).(*pb.ModuleConfig_TelemetryConfig)
		if err := applyTelemetryValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Telemetry{Telemetry: v}}
		cacheUpdate = func() { c.telemetryCfg = proto.Clone(v).(*pb.ModuleConfig_TelemetryConfig) }
	case "store_forward":
		if c.storeFwdCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its Store & Forward module config yet")
		}
		v := proto.Clone(c.storeFwdCfg).(*pb.ModuleConfig_StoreForwardConfig)
		if err := applyStoreForwardValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_StoreForward{StoreForward: v}}
		cacheUpdate = func() { c.storeFwdCfg = proto.Clone(v).(*pb.ModuleConfig_StoreForwardConfig) }
	case "range_test":
		if c.rangeTestCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its Range Test module config yet")
		}
		v := proto.Clone(c.rangeTestCfg).(*pb.ModuleConfig_RangeTestConfig)
		if err := applyRangeTestValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_RangeTest{RangeTest: v}}
		cacheUpdate = func() { c.rangeTestCfg = proto.Clone(v).(*pb.ModuleConfig_RangeTestConfig) }
	case "canned_message":
		if c.cannedCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its Canned Messages module config yet")
		}
		v := proto.Clone(c.cannedCfg).(*pb.ModuleConfig_CannedMessageConfig)
		if err := applyCannedValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_CannedMessage{CannedMessage: v}}
		cacheUpdate = func() { c.cannedCfg = proto.Clone(v).(*pb.ModuleConfig_CannedMessageConfig) }
	case "neighbor_info":
		if c.neighborCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its Neighbor Info module config yet")
		}
		v := proto.Clone(c.neighborCfg).(*pb.ModuleConfig_NeighborInfoConfig)
		if err := applyNeighborValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_NeighborInfo{NeighborInfo: v}}
		cacheUpdate = func() { c.neighborCfg = proto.Clone(v).(*pb.ModuleConfig_NeighborInfoConfig) }
	case "detection_sensor":
		if c.detectionCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its Detection Sensor module config yet")
		}
		v := proto.Clone(c.detectionCfg).(*pb.ModuleConfig_DetectionSensorConfig)
		if err := applyDetectionValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_DetectionSensor{DetectionSensor: v}}
		cacheUpdate = func() { c.detectionCfg = proto.Clone(v).(*pb.ModuleConfig_DetectionSensorConfig) }
	case "paxcounter":
		if c.paxCfg == nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, errors.New("node has not reported its Pax Counter module config yet")
		}
		v := proto.Clone(c.paxCfg).(*pb.ModuleConfig_PaxcounterConfig)
		if err := applyPaxValues(v, values); err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), true, err
		}
		module = &pb.ModuleConfig{PayloadVariant: &pb.ModuleConfig_Paxcounter{Paxcounter: v}}
		cacheUpdate = func() { c.paxCfg = proto.Clone(v).(*pb.ModuleConfig_PaxcounterConfig) }
	}
	c.mu.Unlock()

	noAck, err := c.applyAdmin(ctx, func(passkey []byte) *pb.AdminMessage {
		if isModule {
			return &pb.AdminMessage{SessionPasskey: passkey, PayloadVariant: &pb.AdminMessage_SetModuleConfig{SetModuleConfig: module}}
		}
		return &pb.AdminMessage{SessionPasskey: passkey, PayloadVariant: &pb.AdminMessage_SetConfig{SetConfig: cfg}}
	})
	restarting := err != nil && noAck && !c.Ready()
	if err != nil && !restarting {
		return c.NodeSettings(), true, err
	}
	c.mu.Lock()
	cacheUpdate()
	c.mu.Unlock()
	c.changed()
	return c.NodeSettings(), true, nil
}
