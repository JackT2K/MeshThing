package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
}

// PrefsPatch is a partial preference update.
type PrefsPatch struct {
	ScreenTimeoutSecs *int    `json:"screen_timeout_secs,omitempty"`
	SleepTimeoutSecs  *int    `json:"sleep_timeout_secs,omitempty"`
	WakeOnMessage     *bool   `json:"wake_on_message,omitempty"`
	Theme             *string `json:"theme,omitempty"`
	ClockFormat       *string `json:"clock_format,omitempty"`
	UtcOffsetMinutes  *int    `json:"utc_offset_minutes,omitempty"`
	HistoryLimit      *int    `json:"history_limit,omitempty"`
	AutoConnect       *bool   `json:"auto_connect,omitempty"`
	KnobReverse       *bool   `json:"knob_reverse,omitempty"`
	ShowMetadata      *bool   `json:"show_metadata,omitempty"`
	CompactChat       *bool   `json:"compact_chat,omitempty"`
	FontScale         *string `json:"font_scale,omitempty"`
	NodesSort         *string `json:"nodes_sort,omitempty"`
	NodesHeardSecs    *int    `json:"nodes_heard_secs,omitempty"`
	NodesDirectOnly   *bool   `json:"nodes_direct_only,omitempty"`
	NodesHideMqtt     *bool   `json:"nodes_hide_mqtt,omitempty"`
}

func defaultPrefs(historyLimit int) Prefs {
	if historyLimit < 50 || historyLimit > 5000 {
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
	if p.HistoryLimit < 50 || p.HistoryLimit > 5000 {
		return p, errors.New("history_limit must be between 50 and 5000")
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
