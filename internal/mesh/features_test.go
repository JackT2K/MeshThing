package mesh

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

func TestNeighborInfoAndWaypointPackets(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	// Neighbor info report from Alice listing Bob and a third node.
	ni := &pb.NeighborInfo{
		NodeId: testAliceNum, LastSentById: testAliceNum, NodeBroadcastIntervalSecs: 14400,
		Neighbors: []*pb.Neighbor{
			{NodeId: testBobNum, Snr: 5.5},
			{NodeId: 0x44444444, Snr: -3.25},
		},
	}
	rx := uint32(1_780_000_000)
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Id: 9501, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_NEIGHBORINFO_APP, Payload: mustProto(ni)}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		n := nodeByNumSnapshot(h.c.Snapshot(), testAliceNum)
		return n != nil && len(n.Neighbors) == 2 && n.NeighborTime == int64(rx) &&
			n.Neighbors[0].NodeID == testBobNum && n.Neighbors[0].Snr == 5.5 && n.Neighbors[1].NodeID == 0x44444444
	})

	// Incoming waypoint from Alice.
	wp := &pb.Waypoint{
		Id: 7001, LatitudeI: i32ptr(390234500), LongitudeI: i32ptr(-1050678900),
		Name: "Camp Cache", Description: "Water under the pine", Icon: 0x1F4CD, Expire: rx + 86400,
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: BroadcastAddr, Id: 9502, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_WAYPOINT_APP, Payload: mustProto(wp)}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		st := h.c.Snapshot()
		return len(st.Waypoints) == 1 && st.Waypoints[0].ID == 7001 && st.Waypoints[0].Name == "Camp Cache" &&
			st.Waypoints[0].Latitude > 39.02 && st.Waypoints[0].Longitude < -105.06
	})

	// Send waypoint broadcasts a WAYPOINT_APP packet and stores it locally.
	id, err := h.c.SendWaypoint(SendWaypointRequest{Name: "Ridge Spring", Latitude: 39.1, Longitude: -105.2})
	if err != nil || id == 0 {
		t.Fatalf("SendWaypoint: id=%d err=%v", id, err)
	}
	msg := h.next()
	pkt := msg.GetPacket()
	if pkt == nil || pkt.GetDecoded().GetPortnum() != pb.PortNum_WAYPOINT_APP || pkt.GetTo() != BroadcastAddr {
		t.Fatalf("waypoint packet = %+v", pkt)
	}
	var sent pb.Waypoint
	if err := proto.Unmarshal(pkt.GetDecoded().GetPayload(), &sent); err != nil {
		t.Fatalf("unmarshal waypoint: %v", err)
	}
	if sent.GetName() != "Ridge Spring" || sent.GetLatitudeI() != 391000000 || sent.GetLongitudeI() != -1052000000 || sent.GetIcon() != 0x1F4CD {
		t.Fatalf("sent waypoint = %+v", &sent)
	}
	waitFor(t, 2*time.Second, func() bool {
		st := h.c.Snapshot()
		for _, w := range st.Waypoints {
			if w.ID == id && w.Mine && w.Name == "Ridge Spring" {
				return true
			}
		}
		return false
	})
	// A waypoint can target a configured secondary channel.
	id2, err := h.c.SendWaypoint(SendWaypointRequest{Name: "Ops Pin", Latitude: 39.2, Longitude: -105.3, Channel: 1})
	if err != nil || id2 == 0 {
		t.Fatalf("SendWaypoint(channel 1): id=%d err=%v", id2, err)
	}
	pkt2 := h.next().GetPacket()
	if pkt2 == nil || pkt2.GetChannel() != 1 || pkt2.GetTo() != BroadcastAddr || pkt2.GetDecoded().GetPortnum() != pb.PortNum_WAYPOINT_APP {
		t.Fatalf("channel 1 waypoint packet = %+v", pkt2)
	}
	waitFor(t, 2*time.Second, func() bool {
		st := h.c.Snapshot()
		for _, w := range st.Waypoints {
			if w.ID == id2 && w.Channel == 1 && w.Mine && w.Name == "Ops Pin" {
				return true
			}
		}
		return false
	})
	// Delete sends the firmware-compatible expire=1 broadcast and removes the local entry.
	if err := h.c.DeleteWaypoint(DeleteWaypointRequest{ID: id, Channel: 0}); err != nil {
		t.Fatalf("DeleteWaypoint: %v", err)
	}
	delPkt := h.next().GetPacket()
	if delPkt == nil || delPkt.GetChannel() != 0 || delPkt.GetTo() != BroadcastAddr ||
		delPkt.GetDecoded().GetPortnum() != pb.PortNum_WAYPOINT_APP {
		t.Fatalf("delete waypoint packet = %+v", delPkt)
	}
	var delWP pb.Waypoint
	if err := proto.Unmarshal(delPkt.GetDecoded().GetPayload(), &delWP); err != nil {
		t.Fatalf("unmarshal delete waypoint: %v", err)
	}
	if delWP.GetId() != id || delWP.GetExpire() != 1 {
		t.Fatalf("delete waypoint payload = %+v", &delWP)
	}
	waitFor(t, 2*time.Second, func() bool {
		for _, w := range h.c.Snapshot().Waypoints {
			if w.ID == id {
				return false
			}
		}
		return true
	})
	// Incoming firmware-style deletion removes a remote waypoint.
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: BroadcastAddr, Id: 9503, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_WAYPOINT_APP,
			Payload: mustProto(&pb.Waypoint{Id: 7001, Expire: 1, Name: "Camp Cache"}),
		}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		for _, w := range h.c.Snapshot().Waypoints {
			if w.ID == 7001 {
				return false
			}
		}
		return true
	})
	if err := h.c.DeleteWaypoint(DeleteWaypointRequest{}); err == nil {
		t.Error("DeleteWaypoint with empty id should fail")
	}
	if err := h.c.DeleteWaypoint(DeleteWaypointRequest{ID: id2, Channel: 9}); err == nil {
		t.Error("DeleteWaypoint with unknown channel should fail")
	}
	for _, bad := range []SendWaypointRequest{
		{Name: "bad", Latitude: 91, Longitude: 0},
		{Name: "bad", Latitude: 0, Longitude: 181},
		{Name: strings.Repeat("x", 31), Latitude: 1, Longitude: 1},
		{Name: "bad channel", Latitude: 1, Longitude: 1, Channel: 9},
	} {
		if _, err := h.c.SendWaypoint(bad); err == nil {
			t.Errorf("SendWaypoint(%+v) should fail", bad)
		}
	}
}

func TestClearThreadAndResend(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()
	rx := uint32(1_780_100_000)
	// One channel-0 message, one channel-1 message, one DM.
	for _, pkt := range []*pb.FromRadio{
		textPacket(testAliceNum, BroadcastAddr, 0, 9601, "primary hello", rx, 5, 3, 3),
		textPacket(testAliceNum, BroadcastAddr, 1, 9602, "ops hello", rx, 5, 3, 3),
		textPacket(testAliceNum, testSelfNum, 0, 9603, "direct hello", rx, 5, 3, 3),
	} {
		h.tr.recv <- pkt
	}
	waitFor(t, 2*time.Second, func() bool { return len(h.c.Snapshot().Messages) == 3 })

	if err := h.c.ClearThread("bogus"); err == nil {
		t.Fatal("bad thread key should fail")
	}
	if err := h.c.ClearThread("ch:0"); err != nil {
		t.Fatalf("ClearThread: %v", err)
	}
	st := h.c.Snapshot()
	if len(st.Messages) != 2 {
		t.Fatalf("after clearing ch:0 messages = %+v", st.Messages)
	}
	for _, m := range st.Messages {
		if !m.Direct && m.Channel == 0 {
			t.Fatalf("ch:0 message survived: %+v", m)
		}
	}
	if err := h.c.ClearThread("ch:1"); err != nil {
		t.Fatalf("ClearThread ch:1: %v", err)
	}
	if err := h.c.ClearThread("dm:572662306"); err != nil {
		t.Fatalf("ClearThread dm: %v", err)
	}
	if got := len(h.c.Snapshot().Messages); got != 0 {
		t.Fatalf("all threads cleared, messages = %d", got)
	}

	// Resend requires a failed outgoing message.
	id, err := h.c.SendText(SendRequest{Text: "retry me", Dest: testAliceNum})
	if err != nil {
		t.Fatalf("SendText: %v", err)
	}
	req := h.next().GetPacket()
	if req == nil || req.GetId() != id {
		t.Fatalf("send packet = %+v", req)
	}
	respondRoutingAck(t, h, req, pb.Routing_NO_ROUTE)
	waitFor(t, 2*time.Second, func() bool {
		m := h.c.Snapshot().Messages
		for _, x := range m {
			if x.ID == id && x.Status == "failed" {
				return true
			}
		}
		return false
	})
	newID, err := h.c.ResendMessage(id)
	if err != nil || newID == 0 || newID == id {
		t.Fatalf("ResendMessage: newID=%d err=%v", newID, err)
	}
	resendPkt := h.next().GetPacket()
	if resendPkt == nil || resendPkt.GetTo() != testAliceNum || resendPkt.GetId() != newID {
		t.Fatalf("resend packet = %+v", resendPkt)
	}
	waitFor(t, 2*time.Second, func() bool {
		st := h.c.Snapshot()
		foundNew := false
		for _, m := range st.Messages {
			if m.ID == id {
				return false
			}
			if m.ID == newID && m.Text == "retry me" && m.Direct && m.Mine {
				foundNew = true
			}
		}
		return foundNew
	})
	if _, err := h.c.ResendMessage(123456); err == nil {
		t.Fatal("resending missing message should fail")
	}
}

func TestShareChannelsAndNodeAction(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	share, err := h.c.ShareChannels()
	if err != nil {
		t.Fatalf("ShareChannels: %v", err)
	}
	if !strings.HasPrefix(share.URL, "https://meshtastic.org/e/#") || len(share.Channels) != 2 || share.Channels[0] != "Mesh" || share.Channels[1] != "Ops" {
		t.Fatalf("share info = %+v", share)
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(share.URL, "https://meshtastic.org/e/#"))
	if err != nil || len(raw) == 0 {
		t.Fatalf("decode share payload: %v", err)
	}
	fields := 0
	for len(raw) > 0 {
		_, typ, n := protowire.ConsumeTag(raw)
		if n < 0 || typ != protowire.BytesType {
			t.Fatalf("bad share wire tag")
		}
		raw = raw[n:]
		_, n = protowire.ConsumeBytes(raw)
		if n < 0 {
			t.Fatalf("bad share wire bytes")
		}
		raw = raw[n:]
		fields++
	}
	if fields != 3 { // two channels + lora config
		t.Fatalf("share payload fields = %d, want 3", fields)
	}
	single, err := h.c.ShareChannel(1)
	if err != nil {
		t.Fatalf("ShareChannel(1): %v", err)
	}
	if len(single.Channels) != 1 || single.Channels[0] != "Ops" {
		t.Fatalf("single share channels = %v", single.Channels)
	}
	rawSingle, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(single.URL, "https://meshtastic.org/e/#"))
	if err != nil || len(rawSingle) == 0 {
		t.Fatalf("decode single share payload: %v", err)
	}
	singleFields := 0
	for len(rawSingle) > 0 {
		_, typ, n := protowire.ConsumeTag(rawSingle)
		if n < 0 || typ != protowire.BytesType {
			t.Fatalf("bad single share wire tag")
		}
		rawSingle = rawSingle[n:]
		_, n = protowire.ConsumeBytes(rawSingle)
		if n < 0 {
			t.Fatalf("bad single share wire bytes")
		}
		rawSingle = rawSingle[n:]
		singleFields++
	}
	if singleFields != 2 { // selected channel + lora config
		t.Fatalf("single share payload fields = %d, want 2", singleFields)
	}
	if _, err := h.c.ShareChannel(2); err == nil {
		t.Fatal("disabled channel share should fail")
	}
	if _, err := h.c.ShareChannel(9); err == nil {
		t.Fatal("unknown channel share should fail")
	}

	// Unknown action is rejected before sending anything.
	if err := h.c.RunNodeAction(context.Background(), "bogus"); err == nil {
		t.Fatal("unknown node action should fail")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- h.c.RunNodeAction(ctx, "reboot") }()
	pkt, am := adminGetRequest(t, h.next())
	if am.GetGetConfigRequest() != pb.AdminMessage_DEVICE_CONFIG {
		t.Fatalf("expected get_config_request, got %v", am.GetPayloadVariant())
	}
	respondAdminConfig(t, h, pkt, "action-key", 1_780_200_000)
	actPkt, actMsg := adminGetRequest(t, h.next())
	if string(actMsg.GetSessionPasskey()) != "action-key" || actMsg.GetRebootSeconds() != 5 {
		t.Fatalf("reboot admin message = %+v", actMsg)
	}
	respondRoutingAck(t, h, actPkt, pb.Routing_NONE)
	if err := <-done; err != nil {
		t.Fatalf("RunNodeAction reboot: %v", err)
	}
}

func TestExtraNodeSettingsSectionsAndUpdates(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()
	// Feed security and local module configs like the phone API config dump.
	// Network and MQTT configs are intentionally not exposed as settings.
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Config{Config: &pb.Config{PayloadVariant: &pb.Config_Network{Network: &pb.Config_NetworkConfig{
		WifiSsid: "camp", WifiPsk: "secret", NtpServer: "pool.ntp.org", AddressMode: pb.Config_NetworkConfig_DHCP,
	}}}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Config{Config: &pb.Config{PayloadVariant: &pb.Config_Security{Security: &pb.Config_SecurityConfig{
		SerialEnabled: true, PacketSignaturePolicy: pb.Config_SecurityConfig_PACKET_SIGNATURE_POLICY_COMPATIBLE, PublicKey: []byte{1, 2, 3},
	}}}}}
	for _, mc := range []*pb.ModuleConfig{
		{PayloadVariant: &pb.ModuleConfig_Mqtt{Mqtt: &pb.ModuleConfig_MQTTConfig{Enabled: true, Address: "mqtt.example", Root: "msh"}}},
		{PayloadVariant: &pb.ModuleConfig_Telemetry{Telemetry: &pb.ModuleConfig_TelemetryConfig{DeviceUpdateInterval: 1800, EnvironmentMeasurementEnabled: true}}},
		{PayloadVariant: &pb.ModuleConfig_StoreForward{StoreForward: &pb.ModuleConfig_StoreForwardConfig{Enabled: true, Records: 100}}},
		{PayloadVariant: &pb.ModuleConfig_RangeTest{RangeTest: &pb.ModuleConfig_RangeTestConfig{Enabled: true, Sender: 42}}},
		{PayloadVariant: &pb.ModuleConfig_CannedMessage{CannedMessage: &pb.ModuleConfig_CannedMessageConfig{Enabled: true, AllowInputSource: "rotEnc1"}}},
		{PayloadVariant: &pb.ModuleConfig_NeighborInfo{NeighborInfo: &pb.ModuleConfig_NeighborInfoConfig{Enabled: true, UpdateInterval: 14400}}},
		{PayloadVariant: &pb.ModuleConfig_DetectionSensor{DetectionSensor: &pb.ModuleConfig_DetectionSensorConfig{Enabled: true, Name: "Motion", MonitorPin: 5}}},
		{PayloadVariant: &pb.ModuleConfig_Paxcounter{Paxcounter: &pb.ModuleConfig_PaxcounterConfig{Enabled: true, WifiThreshold: -80}}},
	} {
		h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_ModuleConfig{ModuleConfig: mc}}
	}
	want := []string{"security", "telemetry", "store_forward", "range_test", "canned_message", "neighbor_info", "detection_sensor", "paxcounter"}
	waitFor(t, 2*time.Second, func() bool {
		ns := h.c.NodeSettings()
		have := map[string]bool{}
		for _, s := range ns.Sections {
			have[s.ID] = true
		}
		for _, id := range want {
			if !have[id] {
				return false
			}
		}
		return true
	})
	ns := h.c.NodeSettings()
	if !ns.Available {
		t.Fatal("node settings should be available")
	}
	// Sections that depend on WiFi/internet must not be listed or editable.
	for _, removed := range []string{"network", "mqtt"} {
		for _, sec := range ns.Sections {
			if sec.ID == removed {
				t.Fatalf("section %q should not be exposed", removed)
			}
		}
		if _, err := h.c.UpdateNodeSettings(context.Background(), removed, map[string]any{}); err == nil {
			t.Fatalf("UpdateNodeSettings(%q) should be rejected", removed)
		}
	}

	// Update security first: this requests the config/passkey, preserving the public key.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := h.c.UpdateNodeSettings(ctx, "security", map[string]any{"serial_enabled": false, "debug_log_api_enabled": true})
		done <- err
	}()
	pkt, am := adminGetRequest(t, h.next())
	if am.GetGetConfigRequest() != pb.AdminMessage_DEVICE_CONFIG {
		t.Fatalf("expected get_config request, got %v", am.GetPayloadVariant())
	}
	respondAdminConfig(t, h, pkt, "extra-key", 1_780_300_000)
	setPkt, setMsg := adminGetRequest(t, h.next())
	sec := setMsg.GetSetConfig().GetSecurity()
	if string(setMsg.GetSessionPasskey()) != "extra-key" || sec == nil || sec.GetSerialEnabled() || !sec.GetDebugLogApiEnabled() || len(sec.GetPublicKey()) != 3 {
		t.Fatalf("security set_config = %+v", setMsg)
	}
	respondRoutingAck(t, h, setPkt, pb.Routing_NONE)
	if err := <-done; err != nil {
		t.Fatalf("UpdateNodeSettings security: %v", err)
	}

	// Update telemetry module config (reuses cached passkey).
	done2 := make(chan error, 1)
	go func() {
		_, err := h.c.UpdateNodeSettings(ctx, "telemetry", map[string]any{"device_update_interval": float64(600), "air_quality_enabled": true})
		done2 <- err
	}()
	modPkt, modMsg := adminGetRequest(t, h.next())
	tel := modMsg.GetSetModuleConfig().GetTelemetry()
	if tel == nil || tel.GetDeviceUpdateInterval() != 600 || !tel.GetAirQualityEnabled() {
		t.Fatalf("telemetry set_module_config = %+v", modMsg)
	}
	respondRoutingAck(t, h, modPkt, pb.Routing_NONE)
	if err := <-done2; err != nil {
		t.Fatalf("UpdateNodeSettings telemetry: %v", err)
	}
}

func TestHistoryLimitRaisedCap(t *testing.T) {
	if maxHistoryLimit != 50000 {
		t.Fatalf("maxHistoryLimit = %d, want 50000", maxHistoryLimit)
	}
	c := New(newFakeTransport(), Options{Mode: "test"})
	c.SetHistoryLimit(60000)
	c.mu.Lock()
	got := c.msgLimit
	c.mu.Unlock()
	if got != 50000 {
		t.Fatalf("clamped msgLimit = %d, want 50000", got)
	}
	c.SetHistoryLimit(1000)
}
