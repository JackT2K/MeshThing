package mesh

import (
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

// SendWaypoint broadcasts a shared location on the primary channel (or req.Channel).
func (c *Client) SendWaypoint(req SendWaypointRequest) (uint32, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "Waypoint"
	}
	if utf8.RuneCountInString(name) > 30 {
		return 0, errors.New("waypoint name must be at most 30 characters")
	}
	desc := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(desc) > 100 {
		return 0, errors.New("waypoint description must be at most 100 characters")
	}
	if math.IsNaN(req.Latitude) || math.IsInf(req.Latitude, 0) || req.Latitude < -90 || req.Latitude > 90 {
		return 0, errors.New("invalid waypoint latitude")
	}
	if math.IsNaN(req.Longitude) || math.IsInf(req.Longitude, 0) || req.Longitude < -180 || req.Longitude > 180 {
		return 0, errors.New("invalid waypoint longitude")
	}

	now := c.now()
	c.mu.Lock()
	if c.link != "ready" {
		c.mu.Unlock()
		return 0, ErrNotReady
	}
	c.ensurePrimaryChannelLocked()
	channel := req.Channel
	if _, ok := c.channels[int32(channel)]; !ok {
		c.mu.Unlock()
		return 0, errors.New("unknown channel")
	}
	expire := req.Expire
	if expire <= 0 {
		expire = now.Unix() + 7*24*3600
	}
	if expire > int64(0xFFFFFFFF) {
		c.mu.Unlock()
		return 0, errors.New("waypoint expire is out of range")
	}
	icon := req.Icon
	if icon == 0 {
		icon = 0x1F4CD // round pushpin
	}
	id := c.nextPacketIDLocked()
	wp := &pb.Waypoint{
		Id:          id,
		LatitudeI:   proto.Int32(int32(math.Round(req.Latitude * 1e7))),
		LongitudeI:  proto.Int32(int32(math.Round(req.Longitude * 1e7))),
		Expire:      uint32(expire),
		Name:        name,
		Description: desc,
		Icon:        icon,
	}
	payload, err := proto.Marshal(wp)
	if err != nil {
		c.mu.Unlock()
		return 0, err
	}
	hop := c.hopLimit
	if hop == 0 {
		hop = 3
	}
	pkt := &pb.MeshPacket{
		To:       BroadcastAddr,
		Channel:  channel,
		Id:       id,
		HopLimit: hop,
		Priority: pb.MeshPacket_RELIABLE,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_WAYPOINT_APP,
			Payload: payload,
		}},
	}
	if c.waypoints == nil {
		c.waypoints = map[uint32]*Waypoint{}
	}
	entry := &Waypoint{
		ID: id, From: c.myNum, Channel: channel, Name: name, Description: desc, Icon: icon,
		Latitude: req.Latitude, Longitude: req.Longitude,
		Expire: expire, Time: now.Unix(), Mine: true,
	}
	c.waypoints[id] = entry
	c.mu.Unlock()

	if err := c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Packet{Packet: pkt}}); err != nil {
		c.mu.Lock()
		delete(c.waypoints, id)
		c.mu.Unlock()
		c.changed()
		return 0, err
	}
	c.changed()
	return id, nil
}

// DeleteWaypoint broadcasts a waypoint deletion (expire=1) on the waypoint's channel.
func (c *Client) DeleteWaypoint(req DeleteWaypointRequest) error {
	if req.ID == 0 {
		return errors.New("waypoint id is required")
	}
	c.mu.Lock()
	if c.link != "ready" {
		c.mu.Unlock()
		return ErrNotReady
	}
	c.ensurePrimaryChannelLocked()
	if _, ok := c.channels[int32(req.Channel)]; !ok {
		c.mu.Unlock()
		return errors.New("unknown channel")
	}
	wp := &pb.Waypoint{Id: req.ID, Expire: 1}
	if existing := c.waypoints[req.ID]; existing != nil {
		wp.LatitudeI = proto.Int32(int32(math.Round(existing.Latitude * 1e7)))
		wp.LongitudeI = proto.Int32(int32(math.Round(existing.Longitude * 1e7)))
		wp.Name = existing.Name
		wp.Description = existing.Description
		wp.Icon = existing.Icon
		wp.LockedTo = existing.LockedTo
	}
	payload, err := proto.Marshal(wp)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	hop := c.hopLimit
	if hop == 0 {
		hop = 3
	}
	pkt := &pb.MeshPacket{
		To:       BroadcastAddr,
		Channel:  req.Channel,
		Id:       c.nextPacketIDLocked(),
		HopLimit: hop,
		Priority: pb.MeshPacket_RELIABLE,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_WAYPOINT_APP,
			Payload: payload,
		}},
	}
	c.mu.Unlock()

	if err := c.tr.Send(&pb.ToRadio{PayloadVariant: &pb.ToRadio_Packet{Packet: pkt}}); err != nil {
		return err
	}
	c.mu.Lock()
	if c.waypoints != nil {
		delete(c.waypoints, req.ID)
	}
	c.mu.Unlock()
	c.changed()
	return nil
}
