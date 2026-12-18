package mesh

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

// RequestNodeTool sends a direct request to a mesh node for position,
// telemetry, or traceroute data.
func (c *Client) RequestNodeTool(nodeNum uint32, tool string) (uint32, error) {
	if nodeNum == 0 || nodeNum == BroadcastAddr {
		return 0, errors.New("choose a specific node")
	}
	var port pb.PortNum
	var payload []byte
	var err error
	switch tool {
	case "position":
		port = pb.PortNum_POSITION_APP
	case "traceroute":
		port = pb.PortNum_TRACEROUTE_APP
	case "device":
		port = pb.PortNum_TELEMETRY_APP
		payload, err = proto.Marshal(&pb.Telemetry{Variant: &pb.Telemetry_DeviceMetrics{DeviceMetrics: &pb.DeviceMetrics{}}})
	case "environment":
		port = pb.PortNum_TELEMETRY_APP
		payload, err = proto.Marshal(&pb.Telemetry{Variant: &pb.Telemetry_EnvironmentMetrics{EnvironmentMetrics: &pb.EnvironmentMetrics{}}})
	case "air":
		port = pb.PortNum_TELEMETRY_APP
		payload, err = proto.Marshal(&pb.Telemetry{Variant: &pb.Telemetry_AirQualityMetrics{AirQualityMetrics: &pb.AirQualityMetrics{}}})
	default:
		return 0, fmt.Errorf("unknown node request %q", tool)
	}
	if err != nil {
		return 0, err
	}

	c.mu.Lock()
	if c.link != "ready" {
		c.mu.Unlock()
		return 0, ErrNotReady
	}
	if nodeNum == c.myNum {
		c.mu.Unlock()
		return 0, errors.New("cannot request telemetry from this node itself")
	}
	hop := c.hopLimit
	if hop == 0 {
		hop = 3
	}
	id := c.nextPacketIDLocked()
	c.mu.Unlock()

	pkt := &pb.MeshPacket{
		To:       nodeNum,
		Channel:  0,
		Id:       id,
		HopLimit: hop,
		Priority: pb.MeshPacket_RELIABLE,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum:      port,
			Payload:      payload,
			WantResponse: true,
		}},
	}
	if err := c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Packet{Packet: pkt}}); err != nil {
		return 0, err
	}
	return id, nil
}
