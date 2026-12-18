package transport

import (
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

const (
	broadcastAddr uint32 = 0xFFFFFFFF
	mockSelfNum   uint32 = 0x7A3C1D2B
	mockAliceNum  uint32 = 0x3B8F12A4
	mockBobNum    uint32 = 0x5C41E9B7
	mockCarolNum  uint32 = 0x6D2A84C3
)

// MockTransport simulates a Meshtastic node well enough to develop and test
// the UI, protocol handling and delivery tracking without a radio.
type MockTransport struct {
	mu     sync.Mutex
	recv   chan *pb.FromRadio
	quit   chan struct{}
	closed bool
	once   sync.Once

	seq       uint32
	msgSeq    uint32
	replyIdx  int
	greeted   bool
	startedAt time.Time
	now       func() time.Time
}

// NewMock returns a fresh simulated Meshtastic node.
func NewMock() *MockTransport {
	return &MockTransport{
		recv:      make(chan *pb.FromRadio, 256),
		quit:      make(chan struct{}),
		now:       time.Now,
		startedAt: time.Now(),
	}
}

func (m *MockTransport) Recv() <-chan *pb.FromRadio { return m.recv }

func (m *MockTransport) Close() error {
	m.once.Do(func() {
		m.mu.Lock()
		m.closed = true
		close(m.quit)
		close(m.recv)
		m.mu.Unlock()
	})
	return nil
}

func (m *MockTransport) emitAfter(d time.Duration, msgs ...*pb.FromRadio) {
	if len(msgs) == 0 {
		return
	}
	go func() {
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-timer.C:
			m.emit(msgs...)
		case <-m.quit:
		}
	}()
}

func (m *MockTransport) emit(msgs ...*pb.FromRadio) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	for _, msg := range msgs {
		select {
		case m.recv <- msg:
		default:
		}
	}
}

func (m *MockTransport) nextID() uint32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	return 0x40000000 + m.seq
}

func (m *MockTransport) Send(msg *pb.ToRadio) error {
	if msg == nil {
		return nil
	}
	if id := msg.GetWantConfigId(); id != 0 {
		m.sendConfig(id)
		return nil
	}
	if pkt := msg.GetPacket(); pkt != nil {
		m.handlePacket(pkt)
	}
	// Heartbeats and anything else are intentionally ignored.
	return nil
}

func (m *MockTransport) sendConfig(configID uint32) {
	now := uint32(m.now().Unix())
	m.mu.Lock()
	first := !m.greeted
	m.greeted = true
	m.mu.Unlock()

	nodes := []*pb.NodeInfo{
		{
			Num:       mockSelfNum,
			User:      &pb.User{Id: "!7a3c1d2b", LongName: "Car Thing", ShortName: "CAR", HwModel: pb.HardwareModel_HELTEC_V4, Role: pb.Config_DeviceConfig_CLIENT},
			Snr:       0,
			LastHeard: now,
			HopsAway:  u32(0),
			DeviceMetrics: &pb.DeviceMetrics{
				BatteryLevel: u32(87),
				Voltage:      f32(4.11),
			},
		},
		{
			Num:       mockAliceNum,
			User:      &pb.User{Id: "!3b8f12a4", LongName: "Alice Base", ShortName: "ALIC", HwModel: pb.HardwareModel_RAK4631, Role: pb.Config_DeviceConfig_ROUTER},
			Snr:       8.25,
			LastHeard: now - 45,
			HopsAway:  u32(0),
			Position:  &pb.Position{LatitudeI: i32(374219000), LongitudeI: i32(-1220840000), Altitude: i32(42)},
			DeviceMetrics: &pb.DeviceMetrics{
				BatteryLevel: u32(96),
				Voltage:      f32(4.18),
			},
		},
		{
			Num:       mockBobNum,
			User:      &pb.User{Id: "!5c41e9b7", LongName: "Bob Mobile", ShortName: "BOB", HwModel: pb.HardwareModel_HELTEC_V4, Role: pb.Config_DeviceConfig_CLIENT},
			Snr:       2.5,
			LastHeard: now - 310,
			HopsAway:  u32(1),
			Position:  &pb.Position{LatitudeI: i32(374165000), LongitudeI: i32(-1220790000), Altitude: i32(55)},
			DeviceMetrics: &pb.DeviceMetrics{
				BatteryLevel: u32(64),
				Voltage:      f32(3.92),
			},
		},
		{
			Num:       mockCarolNum,
			User:      &pb.User{Id: "!6d2a84c3", LongName: "Carol Ridge", ShortName: "CROL", HwModel: pb.HardwareModel_HELTEC_V4, Role: pb.Config_DeviceConfig_CLIENT},
			Snr:       -3.0,
			LastHeard: now - 7200,
			HopsAway:  u32(2),
			DeviceMetrics: &pb.DeviceMetrics{
				BatteryLevel: u32(41),
				Voltage:      f32(3.71),
			},
		},
	}

	msgs := []*pb.FromRadio{
		{PayloadVariant: &pb.FromRadio_MyInfo{MyInfo: &pb.MyNodeInfo{MyNodeNum: mockSelfNum, RebootCount: 3, PioEnv: "heltec-v4-mock", FirmwareEdition: pb.FirmwareEdition_VANILLA}}},
	}
	for _, n := range nodes {
		msgs = append(msgs, &pb.FromRadio{PayloadVariant: &pb.FromRadio_NodeInfo{NodeInfo: n}})
	}
	msgs = append(msgs,
		&pb.FromRadio{PayloadVariant: &pb.FromRadio_Channel{Channel: &pb.Channel{Index: 0, Role: pb.Channel_PRIMARY, Settings: &pb.ChannelSettings{Name: "Primary"}}}},
		&pb.FromRadio{PayloadVariant: &pb.FromRadio_Channel{Channel: &pb.Channel{Index: 1, Role: pb.Channel_SECONDARY, Settings: &pb.ChannelSettings{Name: "Ops"}}}},
		&pb.FromRadio{PayloadVariant: &pb.FromRadio_Channel{Channel: &pb.Channel{Index: 2, Role: pb.Channel_DISABLED}}},
		&pb.FromRadio{PayloadVariant: &pb.FromRadio_Config{Config: &pb.Config{PayloadVariant: &pb.Config_Lora{Lora: &pb.Config_LoRaConfig{
			UsePreset: true, ModemPreset: pb.Config_LoRaConfig_LONG_FAST, Region: pb.Config_LoRaConfig_US, HopLimit: 3,
		}}}}},
		&pb.FromRadio{PayloadVariant: &pb.FromRadio_Config{Config: &pb.Config{PayloadVariant: &pb.Config_Device{Device: &pb.Config_DeviceConfig{Role: pb.Config_DeviceConfig_CLIENT}}}}},
		&pb.FromRadio{PayloadVariant: &pb.FromRadio_ConfigCompleteId{ConfigCompleteId: configID}},
	)
	m.emit(msgs...)

	if first {
		// Give the UI a welcome message in the primary channel.
		m.emitAfter(400*time.Millisecond, m.textFromRadio(mockAliceNum, broadcastAddr, 0, "MeshThing mock node online. Say hello!"))
	}
}

func (m *MockTransport) handlePacket(pkt *pb.MeshPacket) {
	decoded := pkt.GetDecoded()
	if decoded == nil || decoded.Portnum != pb.PortNum_TEXT_MESSAGE_APP {
		return
	}
	text := string(decoded.Payload)
	to := pkt.To
	fromReply := mockBobNum
	if to == broadcastAddr {
		if pkt.Channel == 1 {
			fromReply = mockCarolNum
		}
	} else if to != 0 {
		fromReply = to
	}

	if pkt.WantAck {
		ackFrom := fromReply
		ack := &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
			From:    ackFrom,
			To:      mockSelfNum,
			Channel: pkt.Channel,
			Id:      m.nextID(),
			PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
				Portnum:   pb.PortNum_ROUTING_APP,
				RequestId: pkt.Id,
				Payload:   mustMarshal(&pb.Routing{Variant: &pb.Routing_ErrorReason{ErrorReason: pb.Routing_NONE}}),
			}},
		}}}
		m.emitAfter(180*time.Millisecond, ack)
	}
	// Reactions/tapbacks are acknowledged like text but don't trigger a chat reply.
	if decoded.Emoji != 0 {
		return
	}

	replies := []string{
		"Copy that, reading you loud and clear.",
		"Received. Signal is solid on my end.",
		"10-4, standing by.",
		"Got it — relayed across the mesh.",
		"Roger. I'll pass that along to the group.",
	}
	m.mu.Lock()
	replyText := replies[m.replyIdx%len(replies)]
	m.replyIdx++
	m.mu.Unlock()

	toReply := pkt.To
	if to != broadcastAddr {
		toReply = mockSelfNum
		if text == "" {
			replyText = "Got your message."
		}
	}
	replyFrom := fromReply
	replyChan := pkt.Channel
	if to != broadcastAddr {
		replyChan = 0
	}
	m.emitAfter(900*time.Millisecond, m.textFromRadio(replyFrom, toReply, replyChan, replyText))
}

func (m *MockTransport) textFromRadio(from, to, channel uint32, text string) *pb.FromRadio {
	now := uint32(m.now().Unix())
	return &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From:           from,
		To:             to,
		Channel:        channel,
		Id:             m.nextID(),
		RxTime:         &now,
		RxSnr:          6.5,
		RxRssi:         int32Ptr(-70),
		HopLimit:       3,
		HopStart:       3,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{Portnum: pb.PortNum_TEXT_MESSAGE_APP, Payload: []byte(text)}},
	}}}
}

func mustMarshal(msg proto.Message) []byte {
	b, err := proto.Marshal(msg)
	if err != nil {
		panic(err)
	}
	return b
}

func int32Ptr(v int32) *int32 { return &v }

func u32(v uint32) *uint32   { return &v }
func i32(v int32) *int32     { return &v }
func f32(v float32) *float32 { return &v }
