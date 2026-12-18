package mesh

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

const maxChannels = 8

// NodeChannelInfo is one enabled channel from the node's channel table.
type NodeChannelInfo struct {
	Index           int32  `json:"index"`
	Name            string `json:"name"`
	Role            string `json:"role"`     // primary or secondary
	PskKind         string `json:"psk_kind"` // none, default, custom
	PskBase64       string `json:"psk_base64,omitempty"`
	PskBytes        int    `json:"psk_bytes,omitempty"`
	UplinkEnabled   bool   `json:"uplink_enabled,omitempty"`
	DownlinkEnabled bool   `json:"downlink_enabled,omitempty"`
}

// ChannelUpdate is the request accepted by UpdateNodeChannel.
type ChannelUpdate struct {
	Action          string `json:"action"` // add, save, delete
	Index           int32  `json:"index,omitempty"`
	Name            string `json:"name,omitempty"`
	PskMode         string `json:"psk_mode,omitempty"` // keep, random, default, none, custom
	PskBase64       string `json:"psk_base64,omitempty"`
	UplinkEnabled   *bool  `json:"uplink_enabled,omitempty"`
	DownlinkEnabled *bool  `json:"downlink_enabled,omitempty"`
}

func pskKind(psk []byte) string {
	switch len(psk) {
	case 0:
		return "none"
	case 1:
		return "default"
	default:
		return "custom"
	}
}

func channelRoleName(role pb.Channel_Role) string {
	if role == pb.Channel_PRIMARY {
		return "primary"
	}
	return "secondary"
}

func (c *Client) nodeChannelsLocked() []NodeChannelInfo {
	seen := map[int32]bool{}
	out := make([]NodeChannelInfo, 0, maxChannels)
	for idx := int32(0); idx < maxChannels; idx++ {
		raw := c.channelCfg[idx]
		if raw == nil || raw.Role == pb.Channel_DISABLED {
			continue
		}
		seen[idx] = true
		settings := raw.GetSettings()
		name := ""
		if settings != nil {
			name = settings.GetName()
		}
		if name == "" {
			if raw.Role == pb.Channel_PRIMARY || idx == 0 {
				name = "Primary"
			} else {
				name = fmt.Sprintf("Channel %d", idx+1)
			}
		}
		psk := []byte(nil)
		if settings != nil {
			psk = settings.GetPsk()
		}
		out = append(out, NodeChannelInfo{
			Index:           idx,
			Name:            name,
			Role:            channelRoleName(raw.Role),
			PskKind:         pskKind(psk),
			PskBase64:       base64.StdEncoding.EncodeToString(psk),
			PskBytes:        len(psk),
			UplinkEnabled:   settings.GetUplinkEnabled(),
			DownlinkEnabled: settings.GetDownlinkEnabled(),
		})
	}
	// Fallback for channels learned through the simplified channel map (e.g.
	// a synthetic Primary before the full channel payload arrives).
	for idx, ch := range c.channels {
		if seen[idx] {
			continue
		}
		out = append(out, NodeChannelInfo{Index: idx, Name: ch.Name, Role: ch.Role})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

func validateChannelName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("channel name cannot be empty")
	}
	if !utf8.ValidString(name) || len([]byte(name)) > 11 {
		return "", errors.New("channel name must be less than 12 bytes")
	}
	return name, nil
}

func buildChannelPSK(mode, encoded string, existing []byte) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "keep":
		return append([]byte(nil), existing...), nil
	case "random":
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("generate channel key: %w", err)
		}
		return key, nil
	case "default":
		return []byte{1}, nil
	case "none":
		return nil, nil
	case "custom":
		enc := strings.TrimSpace(encoded)
		if enc == "" {
			return nil, errors.New("enter a channel key or choose another key option")
		}
		key, err := base64.StdEncoding.DecodeString(enc)
		if err != nil {
			key, err = base64.RawStdEncoding.DecodeString(enc)
		}
		if err != nil {
			return nil, errors.New("channel key must be valid base64")
		}
		switch len(key) {
		case 1:
			if key[0] < 1 || key[0] > 10 {
				return nil, errors.New("single-byte channel key shorthand must be 1-10")
			}
		case 16, 32:
		default:
			return nil, errors.New("channel key must decode to 16 or 32 bytes")
		}
		return key, nil
	default:
		return nil, fmt.Errorf("unknown key option %q", mode)
	}
}

// UpdateNodeChannel adds, edits, or disables a channel via an admin
// set_channel message and returns the refreshed node settings info.
func (c *Client) UpdateNodeChannel(ctx context.Context, upd ChannelUpdate) (NodeSettingsInfo, error) {
	action := strings.ToLower(strings.TrimSpace(upd.Action))
	rename := false
	var target *pb.Channel

	c.mu.Lock()
	if c.link != "ready" {
		c.mu.Unlock()
		return c.NodeSettings(), ErrNotReady
	}
	switch action {
	case "add":
		idx := int32(-1)
		for i := int32(1); i < maxChannels; i++ {
			if _, exists := c.channels[i]; !exists {
				idx = i
				break
			}
		}
		if idx < 0 {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("all 8 channel slots are already in use")
		}
		name := strings.TrimSpace(upd.Name)
		if name == "" {
			name = fmt.Sprintf("Channel %d", idx+1)
		}
		var err error
		name, err = validateChannelName(name)
		if err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		mode := upd.PskMode
		if strings.TrimSpace(mode) == "" {
			mode = "random"
		}
		psk, err := buildChannelPSK(mode, upd.PskBase64, nil)
		if err != nil {
			c.mu.Unlock()
			return c.NodeSettings(), err
		}
		settings := &pb.ChannelSettings{Name: name, Psk: psk}
		if upd.UplinkEnabled != nil {
			settings.UplinkEnabled = *upd.UplinkEnabled
		}
		if upd.DownlinkEnabled != nil {
			settings.DownlinkEnabled = *upd.DownlinkEnabled
		}
		target = &pb.Channel{Index: idx, Role: pb.Channel_SECONDARY, Settings: settings}
	case "save":
		existing := c.channelCfg[upd.Index]
		if existing == nil || existing.Role == pb.Channel_DISABLED {
			c.mu.Unlock()
			return c.NodeSettings(), fmt.Errorf("channel %d not found", upd.Index)
		}
		ch := proto.Clone(existing).(*pb.Channel)
		if ch.Settings == nil {
			ch.Settings = &pb.ChannelSettings{}
		}
		if name := strings.TrimSpace(upd.Name); name != "" && name != ch.Settings.Name {
			valid, err := validateChannelName(name)
			if err != nil {
				c.mu.Unlock()
				return c.NodeSettings(), err
			}
			ch.Settings.Name = valid
			rename = true
		}
		if strings.TrimSpace(upd.PskMode) != "" && strings.ToLower(strings.TrimSpace(upd.PskMode)) != "keep" {
			psk, err := buildChannelPSK(upd.PskMode, upd.PskBase64, ch.Settings.Psk)
			if err != nil {
				c.mu.Unlock()
				return c.NodeSettings(), err
			}
			ch.Settings.Psk = psk
		}
		if upd.UplinkEnabled != nil {
			ch.Settings.UplinkEnabled = *upd.UplinkEnabled
		}
		if upd.DownlinkEnabled != nil {
			ch.Settings.DownlinkEnabled = *upd.DownlinkEnabled
		}
		target = ch
	case "delete":
		existing := c.channelCfg[upd.Index]
		if existing == nil || existing.Role == pb.Channel_DISABLED {
			c.mu.Unlock()
			return c.NodeSettings(), fmt.Errorf("channel %d not found", upd.Index)
		}
		if upd.Index == 0 || existing.Role == pb.Channel_PRIMARY {
			c.mu.Unlock()
			return c.NodeSettings(), errors.New("the primary channel cannot be deleted")
		}
		target = &pb.Channel{Index: upd.Index, Role: pb.Channel_DISABLED, Settings: proto.Clone(existing.GetSettings()).(*pb.ChannelSettings)}
	default:
		c.mu.Unlock()
		return c.NodeSettings(), fmt.Errorf("unknown channel action %q", upd.Action)
	}
	c.mu.Unlock()
	_ = rename

	noAck, err := c.applyAdmin(ctx, func(passkey []byte) *pb.AdminMessage {
		return &pb.AdminMessage{
			SessionPasskey: passkey,
			PayloadVariant: &pb.AdminMessage_SetChannel{SetChannel: target},
		}
	})
	restarting := err != nil && noAck && !c.Ready()
	if err != nil && !restarting {
		return c.NodeSettings(), err
	}
	c.mu.Lock()
	c.applyChannelLocked(target)
	c.mu.Unlock()
	c.changed()
	return c.NodeSettings(), nil
}
