package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

func uniqueUint32(in []uint32, allowZero bool) []uint32 {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[uint32]bool, len(in))
	out := make([]uint32, 0, len(in))
	for _, v := range in {
		if (!allowZero && v == 0) || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Prefs holds local MeshThing UI preferences (stored separately from display
// hardware settings and from the Meshtastic node configuration).
type Prefs struct {
	ScreenTimeoutSecs int    `json:"screen_timeout_secs"` // 0 = never dim
	SleepTimeoutSecs  int    `json:"sleep_timeout_secs"`  // 0 = never turn screen off
	WakeOnMessage     bool   `json:"wake_on_message"`     // wake screen when a new message arrives
	Theme             string `json:"theme"`               // "forest", "ocean", "ember", "violet", "daylight"
	ClockFormat       string `json:"clock_format"`        // "24h" or "12h"
	UtcOffsetMinutes  int    `json:"utc_offset_minutes"`
	HistoryLimit      int    `json:"history_limit"`
	AutoConnect       bool   `json:"auto_connect"`
	KnobReverse       bool   `json:"knob_reverse"`
	ShowMetadata      bool   `json:"show_metadata"`
	CompactChat       bool   `json:"compact_chat"`
	FontScale         string `json:"font_scale"`       // "normal" or "large"
	NodesSort         string `json:"nodes_sort"`       // "recent", "name", "hops", "battery"
	NodesHeardSecs    int    `json:"nodes_heard_secs"` // 0 = any time
	NodesDirectOnly   bool   `json:"nodes_direct_only"`
	NodesHideMqtt     bool   `json:"nodes_hide_mqtt"`
	// Local favorites / notification controls.
	FavoriteNodes     []uint32 `json:"favorite_nodes,omitempty"`
	IgnoredNodes      []uint32 `json:"ignored_nodes,omitempty"`
	MutedChannels     []uint32 `json:"muted_channels,omitempty"`
	WakeMode          string   `json:"wake_mode"`        // all, direct_favorites, none
	WakeKeepLocked    bool     `json:"wake_keep_locked"` // message wake keeps fifth-button touch lock
	QuietHoursEnabled bool     `json:"quiet_hours_enabled"`
	QuietStartMin     int      `json:"quiet_start_min"` // minutes since local midnight
	QuietEndMin       int      `json:"quiet_end_min"`
	CannedMessages    []string `json:"canned_messages"`
}

// PrefsPatch is a partial preference update.
type PrefsPatch struct {
	ScreenTimeoutSecs *int      `json:"screen_timeout_secs,omitempty"`
	SleepTimeoutSecs  *int      `json:"sleep_timeout_secs,omitempty"`
	WakeOnMessage     *bool     `json:"wake_on_message,omitempty"`
	Theme             *string   `json:"theme,omitempty"`
	ClockFormat       *string   `json:"clock_format,omitempty"`
	UtcOffsetMinutes  *int      `json:"utc_offset_minutes,omitempty"`
	HistoryLimit      *int      `json:"history_limit,omitempty"`
	AutoConnect       *bool     `json:"auto_connect,omitempty"`
	KnobReverse       *bool     `json:"knob_reverse,omitempty"`
	ShowMetadata      *bool     `json:"show_metadata,omitempty"`
	CompactChat       *bool     `json:"compact_chat,omitempty"`
	FontScale         *string   `json:"font_scale,omitempty"`
	NodesSort         *string   `json:"nodes_sort,omitempty"`
	NodesHeardSecs    *int      `json:"nodes_heard_secs,omitempty"`
	NodesDirectOnly   *bool     `json:"nodes_direct_only,omitempty"`
	NodesHideMqtt     *bool     `json:"nodes_hide_mqtt,omitempty"`
	FavoriteNodes     *[]uint32 `json:"favorite_nodes,omitempty"`
	IgnoredNodes      *[]uint32 `json:"ignored_nodes,omitempty"`
	MutedChannels     *[]uint32 `json:"muted_channels,omitempty"`
	WakeMode          *string   `json:"wake_mode,omitempty"`
	WakeKeepLocked    *bool     `json:"wake_keep_locked,omitempty"`
	QuietHoursEnabled *bool     `json:"quiet_hours_enabled,omitempty"`
	QuietStartMin     *int      `json:"quiet_start_min,omitempty"`
	QuietEndMin       *int      `json:"quiet_end_min,omitempty"`
	CannedMessages    *[]string `json:"canned_messages,omitempty"`
}

func defaultPrefs(historyLimit int) Prefs {
	if historyLimit < 50 || historyLimit > 50000 {
		historyLimit = 1000
	}
	return Prefs{
		ScreenTimeoutSecs: 0,
		SleepTimeoutSecs:  0,
		WakeOnMessage:     true,
		Theme:             "forest",
		ClockFormat:       "24h",
		UtcOffsetMinutes:  0,
		HistoryLimit:      historyLimit,
		AutoConnect:       true,
		KnobReverse:       false,
		ShowMetadata:      true,
		CompactChat:       false,
		FontScale:         "normal",
		NodesSort:         "recent",
		NodesHeardSecs:    0,
		NodesDirectOnly:   false,
		NodesHideMqtt:     false,
		WakeMode:          "all",
		QuietStartMin:     22 * 60,
		QuietEndMin:       7 * 60,
		CannedMessages:    []string{"On my way", "Copy that", "At camp", "Standing by", "Need help"},
	}
}

func normalizePrefs(p Prefs, fallbackHistory int) (Prefs, error) {
	d := defaultPrefs(fallbackHistory)
	if p.ClockFormat == "" {
		p.ClockFormat = d.ClockFormat
	}
	if p.Theme == "" {
		p.Theme = d.Theme
	}
	if p.FontScale == "" {
		p.FontScale = d.FontScale
	}
	if p.WakeMode == "" {
		if p.WakeOnMessage {
			p.WakeMode = "all"
		} else {
			p.WakeMode = "none"
		}
	}
	if p.CannedMessages == nil {
		p.CannedMessages = append([]string(nil), d.CannedMessages...)
	}
	p.FavoriteNodes = uniqueUint32(p.FavoriteNodes, false)
	p.IgnoredNodes = uniqueUint32(p.IgnoredNodes, false)
	p.MutedChannels = uniqueUint32(p.MutedChannels, true)
	if len(p.FavoriteNodes) > 500 || len(p.IgnoredNodes) > 500 || len(p.MutedChannels) > 16 {
		return p, errors.New("too many favorites, ignored nodes, or muted channels")
	}
	for _, ch := range p.MutedChannels {
		if ch > 7 {
			return p, errors.New("muted channel index must be between 0 and 7")
		}
	}
	if p.WakeMode != "all" && p.WakeMode != "direct_favorites" && p.WakeMode != "none" {
		return p, errors.New("wake_mode must be all, direct_favorites or none")
	}
	p.WakeOnMessage = p.WakeMode != "none"
	if p.QuietStartMin < 0 || p.QuietStartMin > 1439 || p.QuietEndMin < 0 || p.QuietEndMin > 1439 {
		return p, errors.New("quiet hours must be between 0 and 1439 minutes")
	}
	cleaned := make([]string, 0, len(p.CannedMessages))
	for _, msg := range p.CannedMessages {
		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		if utf8.RuneCountInString(msg) > 120 {
			return p, errors.New("canned messages must be at most 120 characters")
		}
		cleaned = append(cleaned, msg)
		if len(cleaned) > 12 {
			return p, errors.New("at most 12 canned messages are supported")
		}
	}
	p.CannedMessages = cleaned
	if p.NodesSort == "" {
		p.NodesSort = d.NodesSort
	}
	if p.HistoryLimit == 0 {
		p.HistoryLimit = d.HistoryLimit
	}
	if p.ScreenTimeoutSecs < 0 || p.ScreenTimeoutSecs > 3600 {
		return p, errors.New("screen_timeout_secs must be between 0 and 3600")
	}
	if p.SleepTimeoutSecs < 0 || p.SleepTimeoutSecs > 86400 {
		return p, errors.New("sleep_timeout_secs must be between 0 and 86400")
	}
	if p.Theme != "forest" && p.Theme != "ocean" && p.Theme != "ember" && p.Theme != "violet" && p.Theme != "daylight" {
		return p, errors.New("theme must be forest, ocean, ember, violet or daylight")
	}
	if p.ClockFormat != "24h" && p.ClockFormat != "12h" {
		return p, errors.New("clock_format must be 24h or 12h")
	}
	if p.UtcOffsetMinutes < -720 || p.UtcOffsetMinutes > 840 {
		return p, errors.New("utc_offset_minutes must be between -720 and 840")
	}
	if p.HistoryLimit < 50 || p.HistoryLimit > 50000 {
		return p, errors.New("history_limit must be between 50 and 50000")
	}
	if p.FontScale != "normal" && p.FontScale != "large" {
		return p, errors.New("font_scale must be normal or large")
	}
	if p.NodesSort != "recent" && p.NodesSort != "name" && p.NodesSort != "hops" && p.NodesSort != "battery" {
		return p, errors.New("nodes_sort must be recent, name, hops or battery")
	}
	if p.NodesHeardSecs < 0 || p.NodesHeardSecs > 366*24*3600 {
		return p, errors.New("nodes_heard_secs must be between 0 and 366 days")
	}
	return p, nil
}

func loadPrefs(path string, fallbackHistory int) Prefs {
	prefs := defaultPrefs(fallbackHistory)
	path = strings.TrimSpace(path)
	if path == "" {
		return prefs
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			// Caller's logger isn't available here; ignore and use defaults.
		}
		return prefs
	}
	// Start from defaults so booleans added in newer versions get sane values,
	// except fields explicitly present in the JSON.
	loaded := prefs
	// Older prefs files only had wake_on_message; let normalize derive wake_mode.
	loaded.WakeMode = ""
	if err := json.Unmarshal(data, &loaded); err != nil {
		return prefs
	}
	normalized, err := normalizePrefs(loaded, fallbackHistory)
	if err != nil {
		return prefs
	}
	return normalized
}

func savePrefsFile(path string, p Prefs) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write prefs: %w", err)
	}
	return os.Rename(tmp, path)
}
