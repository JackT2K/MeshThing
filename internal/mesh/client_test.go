package mesh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
	"meshthing/internal/transport"
)

const (
	testSelfNum  uint32 = 0x11111111
	testAliceNum uint32 = 0x22222222
	testBobNum   uint32 = 0x33333333
)

type fakeTransport struct {
	sent   chan *pb.ToRadio
	recv   chan *pb.FromRadio
	closed chan struct{}
	once   sync.Once
}

func newFakeTransport() *fakeTransport {
	return &fakeTransport{
		sent:   make(chan *pb.ToRadio, 64),
		recv:   make(chan *pb.FromRadio, 64),
		closed: make(chan struct{}),
	}
}

func (f *fakeTransport) Send(msg *pb.ToRadio) error {
	select {
	case <-f.closed:
		return errors.New("transport closed")
	default:
	}
	select {
	case f.sent <- msg:
		return nil
	case <-f.closed:
		return errors.New("transport closed")
	}
}

func (f *fakeTransport) Recv() <-chan *pb.FromRadio { return f.recv }

func (f *fakeTransport) Close() error {
	f.once.Do(func() { close(f.closed) })
	return nil
}

type harness struct {
	t        *testing.T
	tr       *fakeTransport
	c        *Client
	cancel   context.CancelFunc
	done     chan error
	configID uint32
	clock    *atomic.Int64
}

func newHarness(t *testing.T) *harness {
	return newHarnessWith(t, nil)
}

func newHarnessWith(t *testing.T, configure func(*Options)) *harness {
	t.Helper()
	tr := newFakeTransport()
	clock := &atomic.Int64{}
	clock.Store(time.Now().UnixNano())
	nowFn := func() time.Time { return time.Unix(0, clock.Load()) }
	h := &harness{t: t, tr: tr, clock: clock}
	opts := Options{Mode: "test", Now: nowFn}
	if configure != nil {
		configure(&opts)
	}
	h.c = New(tr, opts)
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.done = make(chan error, 1)
	go func() { h.done <- h.c.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-h.done:
		case <-time.After(2 * time.Second):
			t.Errorf("client.Run did not stop")
		}
	})
	return h
}

func (h *harness) advance(d time.Duration) { h.clock.Add(int64(d)) }

func (h *harness) next() *pb.ToRadio {
	h.t.Helper()
	select {
	case msg := <-h.tr.sent:
		return msg
	case <-time.After(2 * time.Second):
		h.t.Fatal("timed out waiting for ToRadio message")
		return nil
	}
}

func (h *harness) expectNoSend(d time.Duration) {
	h.t.Helper()
	select {
	case msg := <-h.tr.sent:
		h.t.Fatalf("unexpected ToRadio message: %v", msg)
	case <-time.After(d):
	}
}

func (h *harness) start() {
	h.t.Helper()
	msg := h.next()
	h.configID = msg.GetWantConfigId()
	if h.configID == 0 {
		h.t.Fatalf("first ToRadio message should request config, got %v", msg)
	}
}

func (h *harness) completeConfig() {
	h.t.Helper()
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_MyInfo{MyInfo: &pb.MyNodeInfo{
		MyNodeNum: testSelfNum, RebootCount: 2, PioEnv: "heltec-v4-test",
	}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_NodeInfo{NodeInfo: &pb.NodeInfo{
		Num:       testSelfNum,
		User:      &pb.User{Id: "!11111111", LongName: "Self Node", ShortName: "SELF", HwModel: pb.HardwareModel_HELTEC_V4, Role: pb.Config_DeviceConfig_CLIENT},
		LastHeard: 1000,
		HopsAway:  u32ptr(0),
		DeviceMetrics: &pb.DeviceMetrics{
			BatteryLevel: u32ptr(80),
			Voltage:      f32ptr(4.05),
		},
	}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_NodeInfo{NodeInfo: &pb.NodeInfo{
		Num:       testAliceNum,
		User:      &pb.User{Id: "!22222222", LongName: "Alice Base", ShortName: "ALIC", HwModel: pb.HardwareModel_RAK4631, Role: pb.Config_DeviceConfig_ROUTER},
		Snr:       6.5,
		LastHeard: 990,
		HopsAway:  u32ptr(1),
		Position:  &pb.Position{LatitudeI: i32ptr(374219000), LongitudeI: i32ptr(-1220840000), Altitude: i32ptr(42)},
	}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Channel{Channel: &pb.Channel{Index: 0, Role: pb.Channel_PRIMARY, Settings: &pb.ChannelSettings{Name: "Mesh"}}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Channel{Channel: &pb.Channel{Index: 1, Role: pb.Channel_SECONDARY, Settings: &pb.ChannelSettings{Name: "Ops"}}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Channel{Channel: &pb.Channel{Index: 2, Role: pb.Channel_DISABLED}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Config{Config: &pb.Config{PayloadVariant: &pb.Config_Lora{Lora: &pb.Config_LoRaConfig{
		UsePreset: true, ModemPreset: pb.Config_LoRaConfig_LONG_FAST, Region: pb.Config_LoRaConfig_US, HopLimit: 4,
	}}}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Config{Config: &pb.Config{PayloadVariant: &pb.Config_Device{Device: &pb.Config_DeviceConfig{Role: pb.Config_DeviceConfig_CLIENT}}}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_ConfigCompleteId{ConfigCompleteId: h.configID}}

	waitFor(h.t, 2*time.Second, func() bool { return h.c.Ready() })
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func textPacket(from, to, channel, id uint32, text string, rxTime uint32, snr float32, hopStart, hopLimit uint32) *pb.FromRadio {
	return &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: from, To: to, Channel: channel, Id: id,
		RxTime: &rxTime, RxSnr: snr, HopStart: hopStart, HopLimit: hopLimit,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_TEXT_MESSAGE_APP, Payload: []byte(text),
		}},
	}}}
}

func TestHandshakePopulatesState(t *testing.T) {
	h := newHarness(t)
	h.start()

	// Before the node answers, state is configuring and sends are refused.
	if got := h.c.Snapshot().Link; got != "configuring" {
		t.Fatalf("link = %q, want configuring", got)
	}
	if _, err := h.c.SendText(SendRequest{Text: "too early", Channel: 0}); !errors.Is(err, ErrNotReady) {
		t.Fatalf("SendText before ready: err = %v, want ErrNotReady", err)
	}

	h.completeConfig()

	st := h.c.Snapshot()
	if st.Link != "ready" {
		t.Errorf("link = %q, want ready", st.Link)
	}
	if st.MyNodeNum != testSelfNum {
		t.Errorf("my node = %#x, want %#x", st.MyNodeNum, testSelfNum)
	}
	if st.Firmware != "heltec-v4-test" {
		t.Errorf("firmware = %q", st.Firmware)
	}
	if st.Region != "US" || st.ModemPreset != "LONG FAST" || st.HopLimit != 4 || st.Role != "CLIENT" {
		t.Errorf("config fields: region=%q preset=%q hop=%d role=%q", st.Region, st.ModemPreset, st.HopLimit, st.Role)
	}
	if len(st.Channels) != 2 {
		t.Fatalf("channels = %+v, want 2 enabled channels", st.Channels)
	}
	if st.Channels[0].Index != 0 || st.Channels[0].Name != "Mesh" || !st.Channels[0].Primary {
		t.Errorf("channel 0 = %+v", st.Channels[0])
	}
	if st.Channels[1].Index != 1 || st.Channels[1].Name != "Ops" || st.Channels[1].Primary {
		t.Errorf("channel 1 = %+v", st.Channels[1])
	}
	if len(st.Nodes) != 2 {
		t.Fatalf("nodes = %+v, want 2", st.Nodes)
	}
	self, alice := st.Nodes[0], st.Nodes[1]
	if !self.IsSelf || self.Num != testSelfNum || self.LongName != "Self Node" || self.ShortName != "SELF" {
		t.Errorf("self node = %+v", self)
	}
	if self.Battery == nil || *self.Battery != 80 || self.Voltage != 4.05 {
		t.Errorf("self metrics: battery=%v voltage=%v", self.Battery, self.Voltage)
	}
	if alice.IsSelf || alice.Num != testAliceNum || alice.Role != "ROUTER" || alice.HwModel != "RAK4631" {
		t.Errorf("alice node = %+v", alice)
	}
	if alice.HopsAway != 1 || alice.Snr != 6.5 {
		t.Errorf("alice hops/snr = %d/%v", alice.HopsAway, alice.Snr)
	}
	if alice.Latitude == nil || *alice.Latitude < 37.42 || *alice.Latitude > 37.43 {
		t.Errorf("alice latitude = %v", alice.Latitude)
	}
	if alice.Longitude == nil || *alice.Longitude > -122.0 || *alice.Longitude < -122.1 {
		t.Errorf("alice longitude = %v", alice.Longitude)
	}
}

func TestConfigRetryUsesFreshRequest(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.advance(15 * time.Second) // make the idle retry due on the next tick
	msg := h.next()
	if msg.GetWantConfigId() == 0 {
		t.Fatalf("expected a WantConfigId retry, got %v", msg)
	}
	// A completion for a stale request must not mark the client ready.
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_ConfigCompleteId{ConfigCompleteId: h.configID}}
	time.Sleep(30 * time.Millisecond) // let the client consume the packet
	h.advance(15 * time.Second)
	msg2 := h.next()
	if msg2.GetWantConfigId() == 0 {
		t.Fatalf("expected another WantConfigId retry, got %v", msg2)
	}
	if h.c.Ready() {
		t.Fatal("stale config-complete id should not mark the client ready")
	}
	// Completing with the latest ID does.
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_ConfigCompleteId{ConfigCompleteId: msg2.GetWantConfigId()}}
	waitFor(t, 2*time.Second, func() bool { return h.c.Ready() })
}

func TestSendTextBroadcastDirectAndAcks(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	// Broadcast on a secondary channel: no ACK expected.
	id, err := h.c.SendText(SendRequest{Text: "  hello mesh  ", Channel: 1})
	if err != nil {
		t.Fatalf("SendText broadcast: %v", err)
	}
	msg := h.next()
	pkt := msg.GetPacket()
	if pkt == nil {
		t.Fatalf("expected packet, got %v", msg)
	}
	if pkt.To != BroadcastAddr || pkt.Channel != 1 || pkt.WantAck || pkt.HopLimit != 4 || pkt.Id != id {
		t.Errorf("broadcast packet = %+v", pkt)
	}
	if pkt.Priority != pb.MeshPacket_RELIABLE {
		t.Errorf("priority = %v, want RELIABLE", pkt.Priority)
	}
	dec := pkt.GetDecoded()
	if dec == nil || dec.Portnum != pb.PortNum_TEXT_MESSAGE_APP || string(dec.Payload) != "hello mesh" {
		t.Errorf("decoded = %+v", dec)
	}
	if pkt.From != 0 {
		t.Errorf("outgoing packet From = %d, want 0 (firmware fills it)", pkt.From)
	}

	st := h.c.Snapshot()
	if len(st.Messages) != 1 {
		t.Fatalf("messages = %+v", st.Messages)
	}
	m := st.Messages[0]
	if !m.Mine || m.Direct || m.Channel != 1 || m.From != testSelfNum || m.Text != "hello mesh" || m.Status != "sent" {
		t.Errorf("stored broadcast message = %+v", m)
	}

	// Direct message: goes on channel 0 with want_ack.
	id2, err := h.c.SendText(SendRequest{Text: "secret", Dest: testAliceNum, Channel: 1})
	if err != nil {
		t.Fatalf("SendText direct: %v", err)
	}
	pkt2 := h.next().GetPacket()
	if pkt2.To != testAliceNum || pkt2.Channel != 0 || !pkt2.WantAck || pkt2.Id != id2 {
		t.Errorf("direct packet = %+v", pkt2)
	}
	m2 := h.c.Snapshot().Messages[1]
	if !m2.Mine || !m2.Direct || m2.To != testAliceNum || m2.Status != "sent" {
		t.Errorf("stored direct message = %+v", m2)
	}

	// Delivery ACK (NONE) marks the message delivered.
	h.tr.recv <- routingFromRadio(testAliceNum, testSelfNum, id2, pb.Routing_NONE)
	waitFor(t, 2*time.Second, func() bool { return h.c.Snapshot().Messages[1].Status == "delivered" })

	// A later failure must not downgrade a delivered message.
	h.tr.recv <- routingFromRadio(testAliceNum, testSelfNum, id2, pb.Routing_MAX_RETRANSMIT)
	time.Sleep(30 * time.Millisecond)
	if got := h.c.Snapshot().Messages[1].Status; got != "delivered" {
		t.Errorf("status after late NAK = %q, want delivered", got)
	}

	// Direct message NAK carries the routing error reason.
	id3, err := h.c.SendText(SendRequest{Text: "anyone?", Dest: testBobNum})
	if err != nil {
		t.Fatalf("SendText direct 2: %v", err)
	}
	h.next()
	h.tr.recv <- routingFromRadio(testBobNum, testSelfNum, id3, pb.Routing_NO_ROUTE)
	waitFor(t, 2*time.Second, func() bool {
		m := findMessage(h.c.Snapshot().Messages, id3)
		return m != nil && m.Status == "failed"
	})
	m3 := findMessage(h.c.Snapshot().Messages, id3)
	if m3.StatusDetail != "no route" {
		t.Errorf("status detail = %q, want 'no route'", m3.StatusDetail)
	}

	// Unacknowledged direct message transitions to no_ack after the timeout.
	id4, err := h.c.SendText(SendRequest{Text: "silence", Dest: testBobNum})
	if err != nil {
		t.Fatalf("SendText direct 3: %v", err)
	}
	h.next()
	h.advance(30 * time.Second)
	waitFor(t, 3*time.Second, func() bool {
		m := findMessage(h.c.Snapshot().Messages, id4)
		return m != nil && m.Status == "no_ack"
	})
}

func TestSendValidation(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	if _, err := h.c.SendText(SendRequest{Text: "   "}); !errors.Is(err, ErrEmptyMessage) {
		t.Errorf("blank message: err = %v, want ErrEmptyMessage", err)
	}
	if _, err := h.c.SendText(SendRequest{Text: string(make([]byte, MaxMessageBytes+1))}); !errors.Is(err, ErrMessageTooLong) {
		t.Errorf("long message: err = %v, want ErrMessageTooLong", err)
	}
	if _, err := h.c.SendText(SendRequest{Text: "hi", Channel: 9}); err == nil {
		t.Error("unknown channel should fail")
	}
	if _, err := h.c.SendText(SendRequest{Text: "hi", Dest: testSelfNum}); err == nil {
		t.Error("direct message to self should fail")
	}
	// Multi-byte characters are limited by bytes, not runes.
	if _, err := h.c.SendText(SendRequest{Text: string(make([]rune, 0)) + repeatRune('é', MaxMessageBytes/2+1), Channel: 0}); !errors.Is(err, ErrMessageTooLong) {
		t.Errorf("multibyte long message: err = %v, want ErrMessageTooLong", err)
	}
	h.expectNoSend(50 * time.Millisecond)

	// 233 bytes exactly is allowed (fits in one LoRa payload).
	text := repeatRune('a', MaxMessageBytes)
	if _, err := h.c.SendText(SendRequest{Text: text, Channel: 0}); err != nil {
		t.Errorf("233-byte message rejected: %v", err)
	}
	pkt := h.next().GetPacket()
	if pkt == nil || len(pkt.GetDecoded().GetPayload()) != MaxMessageBytes {
		t.Errorf("payload not sent intact: %v", pkt)
	}
}

func TestReceiveMessagesDedupeAndNodeUpdates(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	// Incoming broadcast text with 2 hops.
	h.tr.recv <- textPacket(testAliceNum, BroadcastAddr, 1, 0xA1, "hello from alice", 1700000000, 6.5, 3, 1)
	waitFor(t, 2*time.Second, func() bool { return len(h.c.Snapshot().Messages) == 1 })
	m := h.c.Snapshot().Messages[0]
	if m.ID != 0xA1 || m.From != testAliceNum || m.Direct || m.Mine || m.Channel != 1 || m.Text != "hello from alice" {
		t.Errorf("incoming message = %+v", m)
	}
	if m.Time != 1700000000 {
		t.Errorf("message time = %d, want RxTime 1700000000", m.Time)
	}
	if m.Hops == nil || *m.Hops != 2 {
		t.Errorf("hops = %v, want 2", m.Hops)
	}
	if m.RxSnr != 6.5 {
		t.Errorf("snr = %v", m.RxSnr)
	}

	// Duplicate packet ID from the same sender is ignored.
	h.tr.recv <- textPacket(testAliceNum, BroadcastAddr, 1, 0xA1, "hello from alice", 1700000000, 6.5, 3, 1)
	time.Sleep(30 * time.Millisecond)
	if got := len(h.c.Snapshot().Messages); got != 1 {
		t.Errorf("duplicate message stored: %d messages", got)
	}

	// Incoming direct message.
	h.tr.recv <- textPacket(testBobNum, testSelfNum, 0, 0xB2, "psst", 1700000010, 3.0, 3, 3)
	waitFor(t, 2*time.Second, func() bool { return len(h.c.Snapshot().Messages) == 2 })
	dm := h.c.Snapshot().Messages[1]
	if !dm.Direct || dm.From != testBobNum || dm.To != testSelfNum || dm.Text != "psst" {
		t.Errorf("incoming DM = %+v", dm)
	}
	// Unknown sender is materialised as a placeholder node.
	if n := nodeByNumSnapshot(h.c.Snapshot(), testBobNum); n == nil || n.LongName != "!33333333" {
		t.Errorf("placeholder node for unknown sender = %+v", n)
	}

	// Own outgoing message echo is not duplicated.
	sentID, err := h.c.SendText(SendRequest{Text: "outgoing", Channel: 0})
	if err != nil {
		t.Fatalf("send outgoing: %v", err)
	}
	h.next()
	h.tr.recv <- textPacket(testSelfNum, BroadcastAddr, 0, sentID, "outgoing", 1700000020, 0, 0, 0)
	time.Sleep(20 * time.Millisecond)
	if got := len(h.c.Snapshot().Messages); got != 3 {
		t.Errorf("own echo stored as incoming: %d messages (want 3)", got)
	}

	// NODEINFO_APP updates the unknown node's name.
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testBobNum, To: BroadcastAddr, Id: 0xD1,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_NODEINFO_APP,
			Payload: mustProto(&pb.User{Id: "!33333333", LongName: "Bob Mobile", ShortName: "BOB"}),
		}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		n := nodeByNumSnapshot(h.c.Snapshot(), testBobNum)
		return n != nil && n.LongName == "Bob Mobile"
	})

	// POSITION_APP and TELEMETRY_APP update the node.
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testBobNum, To: BroadcastAddr, Id: 0xD2,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_POSITION_APP,
			Payload: mustProto(&pb.Position{LatitudeI: i32ptr(374100000), LongitudeI: i32ptr(-1220800000)}),
		}},
	}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testBobNum, To: BroadcastAddr, Id: 0xD3,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_TELEMETRY_APP,
			Payload: mustProto(&pb.Telemetry{Variant: &pb.Telemetry_DeviceMetrics{DeviceMetrics: &pb.DeviceMetrics{
				BatteryLevel: u32ptr(55), Voltage: f32ptr(3.81),
			}}}),
		}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		n := nodeByNumSnapshot(h.c.Snapshot(), testBobNum)
		return n != nil && n.Latitude != nil && *n.Latitude > 37.40 &&
			n.Battery != nil && *n.Battery == 55 && n.Voltage == 3.81
	})
}

func TestIncomingUnknownPortsIgnored(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Id: 1,
		PayloadVariant: &pb.MeshPacket_Encrypted{Encrypted: []byte{1, 2, 3}},
	}}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: BroadcastAddr, Id: 2,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_STORE_FORWARD_APP, Payload: []byte{1}}},
	}}}
	// Another node's direct message must not show up as ours.
	h.tr.recv <- textPacket(testAliceNum, testBobNum, 0, 3, "not for us", 1700000000, 0, 3, 3)
	time.Sleep(40 * time.Millisecond)
	if got := len(h.c.Snapshot().Messages); got != 0 {
		t.Errorf("unexpected messages = %+v", h.c.Snapshot().Messages)
	}
}

func TestDisconnectClosesSession(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()
	close(h.tr.recv)
	select {
	case err := <-h.done:
		if err == nil {
			t.Error("Run returned nil error after transport closed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after transport closed")
	}
	st := h.c.Snapshot()
	if st.Link != "disconnected" || st.LinkError == "" {
		t.Errorf("state after disconnect: link=%q err=%q", st.Link, st.LinkError)
	}
	h.done <- nil // cleanup will read from done
}

func TestMockTransportEndToEnd(t *testing.T) {
	tr := transport.NewMock()
	c := New(tr, Options{Mode: "mock"})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	defer func() {
		cancel()
		tr.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("client did not stop")
		}
	}()

	waitFor(t, 3*time.Second, c.Ready)
	st := c.Snapshot()
	if st.Mode != "mock" || st.MyNodeNum != 0x7A3C1D2B {
		t.Fatalf("mock state: mode=%q num=%#x", st.Mode, st.MyNodeNum)
	}
	if len(st.Channels) != 2 || len(st.Nodes) != 4 {
		t.Fatalf("mock config: %d channels, %d nodes", len(st.Channels), len(st.Nodes))
	}

	// The mock node greets us shortly after config.
	waitFor(t, 3*time.Second, func() bool {
		for _, m := range c.Snapshot().Messages {
			if m.Text == "MeshThing mock node online. Say hello!" && m.From == 0x3B8F12A4 {
				return true
			}
		}
		return false
	})

	// Broadcast: own message + simulated reply.
	id, err := c.SendText(SendRequest{Text: "testing", Channel: 0})
	if err != nil {
		t.Fatalf("send broadcast: %v", err)
	}
	waitFor(t, 3*time.Second, func() bool {
		msgs := c.Snapshot().Messages
		var own, reply bool
		for _, m := range msgs {
			if m.ID == id && m.Mine && m.Text == "testing" && m.Status == "sent" {
				own = true
			}
			if !m.Mine && m.From == 0x5C41E9B7 && m.Channel == 0 && m.Text != "" {
				reply = true
			}
		}
		return own && reply
	})

	// Direct message: want_ack -> ACK from destination marks it delivered, and
	// the simulated peer replies directly.
	id2, err := c.SendText(SendRequest{Text: "dm test", Dest: 0x3B8F12A4})
	if err != nil {
		t.Fatalf("send DM: %v", err)
	}
	waitFor(t, 3*time.Second, func() bool {
		msgs := c.Snapshot().Messages
		dm := findMessage(msgs, id2)
		if dm == nil || dm.Status != "delivered" || !dm.Direct {
			return false
		}
		for _, m := range msgs {
			if !m.Mine && m.From == 0x3B8F12A4 && m.To == 0x7A3C1D2B && m.Direct && m.Text != "" {
				return true
			}
		}
		return false
	})

	// Secondary channel replies come from Carol.
	id3, err := c.SendText(SendRequest{Text: "ops check", Channel: 1})
	if err != nil {
		t.Fatalf("send on channel 1: %v", err)
	}
	waitFor(t, 3*time.Second, func() bool {
		for _, m := range c.Snapshot().Messages {
			if m.ID == id3 || (m.From == 0x6D2A84C3 && m.Channel == 1) {
				if m.From == 0x6D2A84C3 && m.Channel == 1 {
					return true
				}
			}
		}
		return false
	})
}

/* ---- helpers ---- */

func routingFromRadio(from, to, requestID uint32, code pb.Routing_Error) *pb.FromRadio {
	return &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: from, To: to, Id: requestID + 1,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum:   pb.PortNum_ROUTING_APP,
			RequestId: requestID,
			Payload:   mustProto(&pb.Routing{Variant: &pb.Routing_ErrorReason{ErrorReason: code}}),
		}},
	}}}
}

func mustProto(m proto.Message) []byte {
	b, err := proto.Marshal(m)
	if err != nil {
		panic(err)
	}
	return b
}

func findMessage(msgs []Message, id uint32) *Message {
	for i := range msgs {
		if msgs[i].ID == id {
			return &msgs[i]
		}
	}
	return nil
}

func nodeByNumSnapshot(st State, num uint32) *Node {
	for i := range st.Nodes {
		if st.Nodes[i].Num == num {
			return &st.Nodes[i]
		}
	}
	return nil
}

func repeatRune(r rune, n int) string {
	out := make([]rune, n)
	for i := range out {
		out[i] = r
	}
	return string(out)
}

func u32ptr(v uint32) *uint32   { return &v }
func i32ptr(v int32) *int32     { return &v }
func f32ptr(v float32) *float32 { return &v }

func TestHistoryPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	hist := filepath.Join(dir, "state", "messages.json")
	tr := newFakeTransport()
	nowFn := time.Now
	c := New(tr, Options{Mode: "test", Now: nowFn, HistoryPath: hist, HistoryLimit: 50})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()

	// Consume the initial WantConfig request.
	select {
	case <-tr.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("no WantConfig request")
	}

	// More messages than the history limit: only the newest 50 are kept.
	const total = 55
	for i := 1; i <= total; i++ {
		tr.recv <- textPacket(testAliceNum, BroadcastAddr, 0, uint32(0x1000+i), fmt.Sprintf("m%02d", i), 1700000000+uint32(i), 0, 0, 0)
	}
	waitFor(t, 3*time.Second, func() bool {
		msgs := c.Snapshot().Messages
		return len(msgs) == 50 && msgs[len(msgs)-1].Text == "m55"
	})

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("client did not stop")
	}
	if _, err := os.Stat(hist); err != nil {
		t.Fatalf("history file not written: %v", err)
	}
	data, err := os.ReadFile(hist)
	if err != nil {
		t.Fatal(err)
	}
	var saved []Message
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("history file is not valid JSON: %v", err)
	}
	if len(saved) != 50 {
		t.Fatalf("saved %d messages, want 50 (rolling limit)", len(saved))
	}
	if saved[0].Text != "m06" || saved[len(saved)-1].Text != "m55" {
		t.Errorf("rolling window = %q..%q, want m06..m55", saved[0].Text, saved[len(saved)-1].Text)
	}

	// A fresh client (next boot) loads the persisted log into its state.
	c2 := New(newFakeTransport(), Options{Mode: "test", HistoryPath: hist, HistoryLimit: 50})
	st := c2.Snapshot()
	if len(st.Messages) != 50 {
		t.Fatalf("restored %d messages, want 50", len(st.Messages))
	}
	if st.Messages[0].Text != "m06" || st.Messages[49].Text != "m55" {
		t.Errorf("restored window = %q..%q", st.Messages[0].Text, st.Messages[49].Text)
	}
	if st.Messages[0].From != testAliceNum || st.Messages[0].ID != 0x1006 {
		t.Errorf("restored message fields lost: %+v", st.Messages[0])
	}

	// Outgoing messages with delivery status also round-trip.
	c3 := New(newFakeTransport(), Options{Mode: "test", HistoryPath: hist, HistoryLimit: 3})
	if got := len(c3.Snapshot().Messages); got != 50 { // 3 is clamped up to minHistoryLimit 50
		t.Errorf("clamped low limit kept %d, want 50", got)
	}

	// A corrupt history file is ignored rather than preventing startup.
	if err := os.WriteFile(hist, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	c4 := New(newFakeTransport(), Options{Mode: "test", HistoryPath: hist})
	if got := len(c4.Snapshot().Messages); got != 0 {
		t.Errorf("corrupt history produced %d messages, want 0", got)
	}
}

func TestClearHistoryWipesRAMAndDisk(t *testing.T) {
	dir := t.TempDir()
	hist := filepath.Join(dir, "messages.json")
	tr := newFakeTransport()
	c := New(tr, Options{Mode: "test", HistoryPath: hist})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	select {
	case <-tr.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("no WantConfig request")
	}
	tr.recv <- textPacket(testAliceNum, BroadcastAddr, 0, 0x77, "keep me", 1700000001, 0, 0, 0)
	waitFor(t, 2*time.Second, func() bool { return len(c.Snapshot().Messages) == 1 })

	c.ClearHistory()
	if got := len(c.Snapshot().Messages); got != 0 {
		t.Errorf("messages after ClearHistory = %d, want 0", got)
	}
	// The flush request is acknowledged only after the file is rewritten.
	data, err := os.ReadFile(hist)
	if err != nil {
		t.Fatalf("read history: %v", err)
	}
	var saved []Message
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("history not valid JSON after clear: %v (%q)", err, data)
	}
	if len(saved) != 0 {
		t.Errorf("saved history after clear = %d messages, want 0", len(saved))
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("client did not stop")
	}
}

func TestNodeSettingsAdminUpdate(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	info := h.c.NodeSettings()
	if !info.Available || info.NodeNum != testSelfNum {
		t.Fatalf("NodeSettings not available: %+v", info)
	}
	ids := map[string]NodeSettingSection{}
	for _, s := range info.Sections {
		ids[s.ID] = s
	}
	for _, want := range []string{"owner", "lora", "device"} {
		if _, ok := ids[want]; !ok {
			t.Fatalf("missing section %q in %+v", want, ids)
		}
	}
	if len(ids["lora"].Fields) == 0 || !ids["lora"].Reboot {
		t.Errorf("lora section unexpected: %+v", ids["lora"])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type result struct {
		info NodeSettingsInfo
		err  error
	}
	resCh := make(chan result, 1)
	go func() {
		i, err := h.c.UpdateNodeSettings(ctx, "device", map[string]any{
			"node_info_broadcast_secs":   float64(600),
			"double_tap_as_button_press": true,
			"role":                       float64(pb.Config_DeviceConfig_CLIENT),
		})
		resCh <- result{i, err}
	}()

	// 1. Client asks for a fresh admin session key.
	req := h.next()
	pkt := req.GetPacket()
	if pkt == nil || pkt.GetDecoded() == nil || pkt.GetDecoded().GetPortnum() != pb.PortNum_ADMIN_APP {
		t.Fatalf("first admin message = %v, want ADMIN_APP packet", req)
	}
	if !pkt.GetPkiEncrypted() || !pkt.GetWantAck() || pkt.GetTo() != testSelfNum {
		t.Errorf("admin packet flags unexpected: %+v", pkt)
	}
	var getMsg pb.AdminMessage
	if err := proto.Unmarshal(pkt.GetDecoded().GetPayload(), &getMsg); err != nil {
		t.Fatalf("unmarshal get admin: %v", err)
	}
	if getMsg.GetGetConfigRequest() != pb.AdminMessage_DEVICE_CONFIG {
		t.Errorf("get_config_request = %v, want DEVICE_CONFIG", getMsg.GetGetConfigRequest())
	}

	// 2. Node replies with a session passkey and config response.
	cfgResp := &pb.AdminMessage{
		SessionPasskey: []byte("session-key"),
		PayloadVariant: &pb.AdminMessage_GetConfigResponse{GetConfigResponse: &pb.Config{
			PayloadVariant: &pb.Config_Device{Device: &pb.Config_DeviceConfig{Role: pb.Config_DeviceConfig_CLIENT}},
		}},
	}
	cfgPayload, err := proto.Marshal(cfgResp)
	if err != nil {
		t.Fatal(err)
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testSelfNum, Id: 9001,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ADMIN_APP, Payload: cfgPayload, RequestId: pkt.GetId(),
		}},
	}}}

	// 3. Client sends set_config with the passkey and modified values.
	req2 := h.next()
	pkt2 := req2.GetPacket()
	if pkt2 == nil || pkt2.GetDecoded() == nil || pkt2.GetDecoded().GetPortnum() != pb.PortNum_ADMIN_APP {
		t.Fatalf("second admin message = %v, want ADMIN_APP packet", req2)
	}
	var setMsg pb.AdminMessage
	if err := proto.Unmarshal(pkt2.GetDecoded().GetPayload(), &setMsg); err != nil {
		t.Fatalf("unmarshal set admin: %v", err)
	}
	if string(setMsg.GetSessionPasskey()) != "session-key" {
		t.Errorf("session passkey = %q, want session-key", setMsg.GetSessionPasskey())
	}
	dev := setMsg.GetSetConfig().GetDevice()
	if dev == nil {
		t.Fatalf("set_config did not contain a device config")
	}
	if dev.GetNodeInfoBroadcastSecs() != 600 || !dev.GetDoubleTapAsButtonPress() || dev.GetRole() != pb.Config_DeviceConfig_CLIENT {
		t.Errorf("modified device config = %+v", dev)
	}

	// 4. Node acknowledges the admin packet.
	routing, err := proto.Marshal(&pb.Routing{Variant: &pb.Routing_ErrorReason{ErrorReason: pb.Routing_NONE}})
	if err != nil {
		t.Fatal(err)
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testSelfNum, Id: 9002,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ROUTING_APP, Payload: routing, RequestId: pkt2.GetId(),
		}},
	}}}

	res := <-resCh
	if res.err != nil {
		t.Fatalf("UpdateNodeSettings: %v", res.err)
	}
	var gotBroadcast any
	for _, s := range res.info.Sections {
		if s.ID != "device" {
			continue
		}
		for _, f := range s.Fields {
			if f.Key == "node_info_broadcast_secs" {
				gotBroadcast = f.Value
			}
		}
	}
	if gotBroadcast != 600 {
		t.Errorf("cached node_info_broadcast_secs = %v, want 600", gotBroadcast)
	}
}

func TestNodeSettingsValidation(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()
	if _, err := h.c.UpdateNodeSettings(context.Background(), "lora", map[string]any{"hop_limit": float64(99)}); err == nil {
		t.Fatal("hop_limit 99 should be rejected")
	}
	if _, err := h.c.UpdateNodeSettings(context.Background(), "nope", nil); err == nil {
		t.Fatal("unknown section should be rejected")
	}
}

func adminGetRequest(t *testing.T, msg *pb.ToRadio) (*pb.MeshPacket, *pb.AdminMessage) {
	t.Helper()
	pkt := msg.GetPacket()
	if pkt == nil || pkt.GetDecoded() == nil || pkt.GetDecoded().GetPortnum() != pb.PortNum_ADMIN_APP {
		t.Fatalf("expected ADMIN_APP packet, got %v", msg)
	}
	var am pb.AdminMessage
	if err := proto.Unmarshal(pkt.GetDecoded().GetPayload(), &am); err != nil {
		t.Fatalf("unmarshal AdminMessage: %v", err)
	}
	return pkt, &am
}

func respondAdminConfig(t *testing.T, h *harness, req *pb.MeshPacket, passkey string, rxTime uint32) {
	t.Helper()
	resp := &pb.AdminMessage{
		SessionPasskey: []byte(passkey),
		PayloadVariant: &pb.AdminMessage_GetConfigResponse{GetConfigResponse: &pb.Config{
			PayloadVariant: &pb.Config_Device{Device: &pb.Config_DeviceConfig{Role: pb.Config_DeviceConfig_CLIENT}},
		}},
	}
	payload := mustProto(resp)
	rx := rxTime
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testSelfNum, Id: 9101, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ADMIN_APP, Payload: payload, RequestId: req.GetId(),
		}},
	}}}
}

func respondRoutingAck(t *testing.T, h *harness, req *pb.MeshPacket, code pb.Routing_Error) {
	t.Helper()
	payload := mustProto(&pb.Routing{Variant: &pb.Routing_ErrorReason{ErrorReason: code}})
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testSelfNum, Id: 9102,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ROUTING_APP, Payload: payload, RequestId: req.GetId(),
		}},
	}}}
}

func TestNodeTimeRequestAndCallback(t *testing.T) {
	var mu sync.Mutex
	var times []int64
	var readyCount atomic.Int32
	h := newHarnessWith(t, func(o *Options) {
		o.OnNodeTime = func(ts int64) {
			mu.Lock()
			times = append(times, ts)
			mu.Unlock()
		}
		o.OnReady = func() { readyCount.Add(1) }
	})
	h.start()
	h.completeConfig()
	waitFor(t, 2*time.Second, func() bool { return readyCount.Load() == 1 })

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	errCh := make(chan error, 1)
	go func() { errCh <- h.c.RequestNodeTime(ctx) }()

	req := h.next()
	pkt, am := adminGetRequest(t, req)
	if !am.GetGetDeviceMetadataRequest() {
		t.Fatalf("expected get_device_metadata_request, got %v", am.GetPayloadVariant())
	}
	rx := uint32(1_800_000_000)
	resp := &pb.AdminMessage{PayloadVariant: &pb.AdminMessage_GetDeviceMetadataResponse{
		GetDeviceMetadataResponse: &pb.DeviceMetadata{FirmwareVersion: "test-fw"},
	}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testSelfNum, Id: 9201, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ADMIN_APP, Payload: mustProto(resp), RequestId: pkt.GetId(),
		}},
	}}}
	if err := <-errCh; err != nil {
		t.Fatalf("RequestNodeTime: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		for _, ts := range times {
			if ts == int64(rx) {
				return true
			}
		}
		return false
	})
}

func TestNodeToolsAndTelemetry(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	// Request position.
	id, err := h.c.RequestNodeTool(testAliceNum, "position")
	if err != nil || id == 0 {
		t.Fatalf("RequestNodeTool position: id=%d err=%v", id, err)
	}
	req := h.next()
	pkt := req.GetPacket()
	if pkt == nil || pkt.GetTo() != testAliceNum || pkt.GetChannel() != 0 ||
		!pkt.GetDecoded().GetWantResponse() || pkt.GetDecoded().GetPortnum() != pb.PortNum_POSITION_APP {
		t.Fatalf("position request packet = %+v", pkt)
	}

	// Telemetry requests carry the matching Telemetry oneof variant.
	for _, tc := range []struct {
		action string
		check  func(*pb.Telemetry) bool
	}{
		{"device", func(tel *pb.Telemetry) bool { return tel.GetDeviceMetrics() != nil }},
		{"environment", func(tel *pb.Telemetry) bool { return tel.GetEnvironmentMetrics() != nil }},
		{"air", func(tel *pb.Telemetry) bool { return tel.GetAirQualityMetrics() != nil }},
	} {
		if _, err := h.c.RequestNodeTool(testAliceNum, tc.action); err != nil {
			t.Fatalf("RequestNodeTool %s: %v", tc.action, err)
		}
		p := h.next().GetPacket()
		if p == nil || p.GetDecoded() == nil || p.GetDecoded().GetPortnum() != pb.PortNum_TELEMETRY_APP || !p.GetDecoded().GetWantResponse() {
			t.Fatalf("%s request packet = %+v", tc.action, p)
		}
		var tel pb.Telemetry
		if err := proto.Unmarshal(p.GetDecoded().GetPayload(), &tel); err != nil {
			t.Fatalf("unmarshal %s telemetry request: %v", tc.action, err)
		}
		if !tc.check(&tel) {
			t.Errorf("%s telemetry request variant = %v", tc.action, tel.GetVariant())
		}
	}

	// Traceroute request.
	if _, err := h.c.RequestNodeTool(testAliceNum, "traceroute"); err != nil {
		t.Fatalf("RequestNodeTool traceroute: %v", err)
	}
	p := h.next().GetPacket()
	if p == nil || p.GetDecoded().GetPortnum() != pb.PortNum_TRACEROUTE_APP || !p.GetDecoded().GetWantResponse() {
		t.Fatalf("traceroute request packet = %+v", p)
	}
	for _, bad := range []struct {
		num  uint32
		tool string
	}{
		{0, "position"}, {BroadcastAddr, "position"}, {testSelfNum, "position"}, {testAliceNum, "bogus"},
	} {
		if _, err := h.c.RequestNodeTool(bad.num, bad.tool); err == nil {
			t.Errorf("RequestNodeTool(%d,%q) should fail", bad.num, bad.tool)
		}
	}

	// Incoming environment/air-quality telemetry updates the node.
	rx := uint32(1_760_000_000)
	envTel := &pb.Telemetry{
		Time: rx,
		Variant: &pb.Telemetry_EnvironmentMetrics{EnvironmentMetrics: &pb.EnvironmentMetrics{
			Temperature: float32Ptr(21.5), RelativeHumidity: float32Ptr(44), BarometricPressure: float32Ptr(1013.2), Lux: float32Ptr(120),
		}},
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Id: 9301, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_TELEMETRY_APP, Payload: mustProto(envTel)}},
	}}}
	airTel := &pb.Telemetry{
		Time:    rx + 1,
		Variant: &pb.Telemetry_AirQualityMetrics{AirQualityMetrics: &pb.AirQualityMetrics{Pm25Standard: uint32Ptr(7), Pm10Standard: uint32Ptr(11)}},
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Id: 9302, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_TELEMETRY_APP, Payload: mustProto(airTel)}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		n := nodeByNumSnapshot(h.c.Snapshot(), testAliceNum)
		return n != nil && n.EnvTemperature != nil && *n.EnvTemperature == 21.5 &&
			n.EnvHumidity != nil && *n.EnvHumidity == 44 && n.AirPm25 != nil && *n.AirPm25 == 7 &&
			n.TelemetryTime == int64(rx+1)
	})

	// Incoming traceroute reply is stored on the node.
	tr := &pb.RouteDiscovery{Route: []uint32{testAliceNum, 0x4444}, SnrTowards: []int32{32, -128}, RouteBack: []uint32{0x5555}, SnrBack: []int32{20}}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Id: 9303, RxTime: &rx,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_TRACEROUTE_APP, Payload: mustProto(tr)}},
	}}}
	waitFor(t, 2*time.Second, func() bool {
		n := nodeByNumSnapshot(h.c.Snapshot(), testAliceNum)
		return n != nil && n.Traceroute != nil && len(n.Traceroute.Route) == 2 &&
			len(n.Traceroute.SnrTowards) == 2 && n.Traceroute.SnrTowards[1] == -128
	})
}

func TestChannelAdminUpdates(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	info := h.c.NodeSettings()
	if len(info.Channels) != 2 || info.MaxChannels != 8 {
		t.Fatalf("initial channels = %+v max=%d", info.Channels, info.MaxChannels)
	}
	if info.Channels[0].Role != "primary" || info.Channels[1].Name != "Ops" {
		t.Fatalf("initial channel names/roles = %+v", info.Channels)
	}

	// Save: needs a fresh admin session, then set_channel.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type chResult struct {
		info NodeSettingsInfo
		err  error
	}
	run := func(upd ChannelUpdate, handle func(req *pb.MeshPacket, am *pb.AdminMessage)) chResult {
		t.Helper()
		ch := make(chan chResult, 1)
		go func() {
			info, err := h.c.UpdateNodeChannel(ctx, upd)
			ch <- chResult{info, err}
		}()
		req := h.next()
		pkt, am := adminGetRequest(t, req)
		if handle != nil {
			handle(pkt, am)
		}
		return <-ch
	}

	up := false
	down := false
	newName := "Friends"
	uplink := true
	res := run(ChannelUpdate{Action: "save", Index: 1, Name: newName, PskMode: "random", UplinkEnabled: &uplink, DownlinkEnabled: &down}, func(pkt *pb.MeshPacket, am *pb.AdminMessage) {
		if am.GetGetConfigRequest() != pb.AdminMessage_DEVICE_CONFIG {
			t.Errorf("first admin request = %v, want get_config DEVICE_CONFIG", am.GetPayloadVariant())
		}
		respondAdminConfig(t, h, pkt, "chan-key", 1_800_000_001)
		req2 := h.next()
		pkt2, am2 := adminGetRequest(t, req2)
		if string(am2.GetSessionPasskey()) != "chan-key" {
			t.Errorf("passkey = %q", am2.GetSessionPasskey())
		}
		sc := am2.GetSetChannel()
		if sc == nil {
			t.Fatalf("expected set_channel, got %v", am2.GetPayloadVariant())
		}
		if sc.GetIndex() != 1 || sc.GetRole() != pb.Channel_SECONDARY || sc.GetSettings().GetName() != "Friends" ||
			len(sc.GetSettings().GetPsk()) != 32 || !sc.GetSettings().GetUplinkEnabled() || sc.GetSettings().GetDownlinkEnabled() {
			t.Errorf("set_channel payload = %+v settings=%+v", sc, sc.GetSettings())
		}
		respondRoutingAck(t, h, pkt2, pb.Routing_NONE)
	})
	if res.err != nil {
		t.Fatalf("save channel: %v", res.err)
	}
	if len(res.info.Channels) != 2 || res.info.Channels[1].Name != "Friends" || res.info.Channels[1].PskKind != "custom" || res.info.Channels[1].PskBytes != 32 {
		t.Errorf("channels after save = %+v", res.info.Channels)
	}
	_ = up
	_ = down

	// Add channel (passkey is still cached, so only set_channel is sent).
	addRes := run(ChannelUpdate{Action: "add", Name: "Field", PskMode: "custom", PskBase64: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}, func(pkt *pb.MeshPacket, am *pb.AdminMessage) {
		sc := am.GetSetChannel()
		if sc == nil || sc.GetIndex() != 2 || sc.GetRole() != pb.Channel_SECONDARY || sc.GetSettings().GetName() != "Field" || len(sc.GetSettings().GetPsk()) != 32 {
			t.Errorf("add set_channel = %+v", sc)
		}
		respondRoutingAck(t, h, pkt, pb.Routing_NONE)
	})
	if addRes.err != nil {
		t.Fatalf("add channel: %v", addRes.err)
	}
	if len(addRes.info.Channels) != 3 || addRes.info.Channels[2].Name != "Field" {
		t.Errorf("channels after add = %+v", addRes.info.Channels)
	}

	// Delete secondary channel 2.
	delRes := run(ChannelUpdate{Action: "delete", Index: 2}, func(pkt *pb.MeshPacket, am *pb.AdminMessage) {
		sc := am.GetSetChannel()
		if sc == nil || sc.GetIndex() != 2 || sc.GetRole() != pb.Channel_DISABLED {
			t.Errorf("delete set_channel = %+v", sc)
		}
		respondRoutingAck(t, h, pkt, pb.Routing_NONE)
	})
	if delRes.err != nil {
		t.Fatalf("delete channel: %v", delRes.err)
	}
	if len(delRes.info.Channels) != 2 {
		t.Errorf("channels after delete = %+v", delRes.info.Channels)
	}

	// Validation errors do not send admin packets.
	if _, err := h.c.UpdateNodeChannel(ctx, ChannelUpdate{Action: "delete", Index: 0}); err == nil {
		t.Error("deleting primary channel should fail")
	}
	if _, err := h.c.UpdateNodeChannel(ctx, ChannelUpdate{Action: "save", Index: 1, Name: "ThisNameIsWayTooLong"}); err == nil {
		t.Error("long channel name should fail")
	}
	if _, err := h.c.UpdateNodeChannel(ctx, ChannelUpdate{Action: "save", Index: 1, PskMode: "custom", PskBase64: "not-base64!"}); err == nil {
		t.Error("invalid custom PSK should fail")
	}
	if _, err := h.c.UpdateNodeChannel(ctx, ChannelUpdate{Action: "bogus"}); err == nil {
		t.Error("unknown channel action should fail")
	}
}

func TestSendReplyAndReactionPackets(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	// Text reply: reply_id is set, emoji indicator remains 0.
	replyTo := uint32(0x12345678)
	id, err := h.c.SendText(SendRequest{Text: "ok", Channel: 1, ReplyID: replyTo})
	if err != nil {
		t.Fatalf("SendText reply: %v", err)
	}
	pkt := h.next().GetPacket()
	if pkt == nil {
		t.Fatal("expected reply packet")
	}
	dec := pkt.GetDecoded()
	if dec == nil || dec.ReplyId != replyTo || dec.Emoji != 0 || string(dec.Payload) != "ok" {
		t.Errorf("reply decoded = %+v", dec)
	}
	if pkt.To != BroadcastAddr || pkt.Channel != 1 || pkt.WantAck {
		t.Errorf("reply packet = %+v", pkt)
	}
	m := findMessage(h.c.Snapshot().Messages, id)
	if m == nil || m.ReplyID != replyTo || m.Reaction {
		t.Errorf("stored reply message = %+v", m)
	}

	// Reaction/tapback: emoji indicator is 1 and want_ack is forced on.
	rid, err := h.c.SendText(SendRequest{Text: "👍", Dest: testAliceNum, ReplyID: id, Reaction: true})
	if err != nil {
		t.Fatalf("SendText reaction: %v", err)
	}
	rpkt := h.next().GetPacket()
	if rpkt == nil {
		t.Fatal("expected reaction packet")
	}
	rdec := rpkt.GetDecoded()
	if rdec == nil || rdec.ReplyId != id || rdec.Emoji != 1 || string(rdec.Payload) != "👍" {
		t.Errorf("reaction decoded = %+v", rdec)
	}
	if rpkt.To != testAliceNum || rpkt.Channel != 0 || !rpkt.WantAck {
		t.Errorf("reaction packet = %+v", rpkt)
	}
	rm := findMessage(h.c.Snapshot().Messages, rid)
	if rm == nil || !rm.Reaction || rm.ReplyID != id || rm.Text != "👍" {
		t.Errorf("stored reaction message = %+v", rm)
	}

	// Incoming reaction and reply packets are recognized from reply_id/emoji.
	now := uint32(1234)
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Channel: 0, Id: 0x5151, RxTime: &now,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_TEXT_MESSAGE_APP, Payload: []byte("❤️"), ReplyId: id, Emoji: 1,
		}},
	}}}
	waitFor(t, 2*time.Second, func() bool { return findMessage(h.c.Snapshot().Messages, 0x5151) != nil })
	inReact := findMessage(h.c.Snapshot().Messages, 0x5151)
	if inReact == nil || !inReact.Reaction || inReact.ReplyID != id || inReact.From != testAliceNum {
		t.Errorf("incoming reaction = %+v", inReact)
	}

	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: testAliceNum, To: testSelfNum, Channel: 0, Id: 0x5252, RxTime: &now,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_TEXT_MESSAGE_APP, Payload: []byte("got it"), ReplyId: id, Emoji: 0,
		}},
	}}}
	waitFor(t, 2*time.Second, func() bool { return findMessage(h.c.Snapshot().Messages, 0x5252) != nil })
	inReply := findMessage(h.c.Snapshot().Messages, 0x5252)
	if inReply == nil || inReply.Reaction || inReply.ReplyID != id || inReply.Text != "got it" {
		t.Errorf("incoming reply = %+v", inReply)
	}
}
