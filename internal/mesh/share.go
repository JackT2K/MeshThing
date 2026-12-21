package mesh

import (
	"encoding/base64"
	"errors"
	"sort"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

// ChannelShareInfo is a Meshtastic-standard channel share URL plus display names.
type ChannelShareInfo struct {
	URL      string   `json:"url"`
	Channels []string `json:"channels"`
}

// ShareChannels builds https://meshtastic.org/e/#<ChannelSet> using all enabled
// channel settings and the current LoRa config.
func (c *Client) ShareChannels() (ChannelShareInfo, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.shareChannelsLocked(-1)
}

// ShareChannel builds a ChannelSet containing only the selected channel index.
func (c *Client) ShareChannel(index int32) (ChannelShareInfo, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.shareChannelsLocked(index)
}

func (c *Client) shareChannelsLocked(only int32) (ChannelShareInfo, error) {
	if c.link != "ready" || c.myNum == 0 {
		return ChannelShareInfo{}, ErrNotReady
	}
	type chEntry struct {
		idx      int32
		primary  bool
		settings *pb.ChannelSettings
	}
	var entries []chEntry
	names := []string{}
	for idx, raw := range c.channelCfg {
		if raw == nil || raw.Role == pb.Channel_DISABLED {
			continue
		}
		if only >= 0 && idx != only {
			continue
		}
		st := raw.GetSettings()
		if st == nil {
			st = &pb.ChannelSettings{}
		}
		entries = append(entries, chEntry{idx: idx, primary: raw.Role == pb.Channel_PRIMARY, settings: st})
	}
	// Fall back to the lightweight channel map when the full Channel payload
	// has not been received (mock/synthetic state or the selected channel was
	// only learned through the simplified map).
	if len(entries) == 0 && (only >= 0 || len(c.channelCfg) == 0) {
		for idx, ch := range c.channels {
			if only >= 0 && idx != only {
				continue
			}
			entries = append(entries, chEntry{idx: idx, primary: ch.Primary, settings: &pb.ChannelSettings{Name: ch.Name}})
		}
	}
	if len(entries) == 0 {
		if only >= 0 {
			return ChannelShareInfo{}, errors.New("channel not found or disabled")
		}
		return ChannelShareInfo{}, errors.New("no enabled channels to share")
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].primary != entries[j].primary {
			return entries[i].primary
		}
		return entries[i].idx < entries[j].idx
	})
	var out []byte
	for _, e := range entries {
		b, err := proto.Marshal(proto.Clone(e.settings).(*pb.ChannelSettings))
		if err != nil {
			return ChannelShareInfo{}, err
		}
		out = protowire.AppendTag(out, 1, protowire.BytesType)
		out = protowire.AppendBytes(out, b)
		name := e.settings.GetName()
		if name == "" {
			name = c.channels[e.idx].Name
		}
		if name == "" {
			if e.primary {
				name = "Primary"
			} else {
				name = "Channel"
			}
		}
		names = append(names, name)
	}
	if c.loraCfg != nil {
		b, err := proto.Marshal(c.loraCfg)
		if err != nil {
			return ChannelShareInfo{}, err
		}
		out = protowire.AppendTag(out, 2, protowire.BytesType)
		out = protowire.AppendBytes(out, b)
	}
	return ChannelShareInfo{
		URL:      "https://meshtastic.org/e/#" + base64.RawURLEncoding.EncodeToString(out),
		Channels: names,
	}, nil
}
