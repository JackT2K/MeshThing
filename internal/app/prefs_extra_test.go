package app

import (
	"os"
	"path/filepath"
	"testing"

	"meshthing/internal/bus"
)

func TestPrefsExtraFields(t *testing.T) {
	dir := t.TempDir()
	prefsPath := filepath.Join(dir, "prefs.json")
	a := New(Config{Mock: true, StateFile: filepath.Join(dir, "state.json"), PrefsFile: prefsPath}, bus.New(), testLogger())
	p := a.Prefs()
	if p.WakeMode != "all" || !p.WakeOnMessage || len(p.CannedMessages) == 0 || p.WakeKeepLocked || p.QuietHoursEnabled {
		t.Fatalf("default extra prefs = %+v", p)
	}
	favs := []uint32{22, 11, 22, 0}
	ignored := []uint32{33}
	muted := []uint32{0, 2, 2}
	mode := "direct_favorites"
	keepLocked := true
	quietOn := true
	qStart, qEnd := 23*60+30, 6*60+30
	canned := []string{" On my way ", "", "Copy that"}
	got, err := a.UpdatePrefs(PrefsPatch{
		FavoriteNodes: &favs, IgnoredNodes: &ignored, MutedChannels: &muted,
		WakeMode: &mode, WakeKeepLocked: &keepLocked, QuietHoursEnabled: &quietOn,
		QuietStartMin: &qStart, QuietEndMin: &qEnd, CannedMessages: &canned,
	})
	if err != nil {
		t.Fatalf("UpdatePrefs: %v", err)
	}
	if len(got.FavoriteNodes) != 2 || got.FavoriteNodes[0] != 11 || got.FavoriteNodes[1] != 22 {
		t.Errorf("favorite nodes = %v", got.FavoriteNodes)
	}
	if len(got.IgnoredNodes) != 1 || got.IgnoredNodes[0] != 33 {
		t.Errorf("ignored nodes = %v", got.IgnoredNodes)
	}
	if len(got.MutedChannels) != 2 || got.MutedChannels[0] != 0 || got.MutedChannels[1] != 2 {
		t.Errorf("muted channels = %v (channel 0 must be allowed)", got.MutedChannels)
	}
	if got.WakeMode != "direct_favorites" || !got.WakeOnMessage || !got.WakeKeepLocked || !got.QuietHoursEnabled ||
		got.QuietStartMin != qStart || got.QuietEndMin != qEnd {
		t.Errorf("wake/quiet prefs = %+v", got)
	}
	if len(got.CannedMessages) != 2 || got.CannedMessages[0] != "On my way" || got.CannedMessages[1] != "Copy that" {
		t.Errorf("canned messages = %v", got.CannedMessages)
	}
	b := New(Config{Mock: true, StateFile: filepath.Join(dir, "state.json"), PrefsFile: prefsPath}, bus.New(), testLogger())
	rp := b.Prefs()
	if rp.WakeMode != "direct_favorites" || len(rp.FavoriteNodes) != 2 || len(rp.MutedChannels) != 2 ||
		len(rp.CannedMessages) != 2 || !rp.QuietHoursEnabled || !rp.WakeKeepLocked {
		t.Errorf("restored extra prefs = %+v", rp)
	}

	// Legacy wake_on_message=false maps to wake_mode none.
	legacy := filepath.Join(dir, "legacy.json")
	if err := os.WriteFile(legacy, []byte(`{"wake_on_message":false,"history_limit":500}`), 0o600); err != nil {
		t.Fatal(err)
	}
	lp := loadPrefs(legacy, 1000)
	if lp.WakeMode != "none" || lp.WakeOnMessage || lp.HistoryLimit != 500 || len(lp.CannedMessages) == 0 {
		t.Errorf("legacy prefs = %+v", lp)
	}
	none := "none"
	got, err = a.UpdatePrefs(PrefsPatch{WakeMode: &none})
	if err != nil || got.WakeMode != "none" || got.WakeOnMessage {
		t.Errorf("wake none = %+v err=%v", got, err)
	}
	// Old boolean patch cannot accidentally turn wake_mode back on when mode is none.
	on := true
	got, err = a.UpdatePrefs(PrefsPatch{WakeMode: &none, WakeOnMessage: &on})
	if err != nil || got.WakeMode != "none" || got.WakeOnMessage {
		t.Errorf("explicit wake_mode should win: %+v err=%v", got, err)
	}
	off := false
	got, err = a.UpdatePrefs(PrefsPatch{WakeOnMessage: &off})
	if err != nil || got.WakeMode != "none" || got.WakeOnMessage {
		t.Errorf("legacy boolean false patch = %+v err=%v", got, err)
	}

	limit := 50000
	if got, err := a.UpdatePrefs(PrefsPatch{HistoryLimit: &limit}); err != nil || got.HistoryLimit != 50000 {
		t.Errorf("max history_limit 50000 should be accepted: %+v err=%v", got, err)
	}
	tooMany := 50001
	if _, err := a.UpdatePrefs(PrefsPatch{HistoryLimit: &tooMany}); err == nil {
		t.Errorf("history_limit above 50000 should be rejected")
	}
	for _, bad := range []PrefsPatch{
		{WakeMode: strPtr("sometimes")},
		{QuietStartMin: intPtr(-1)},
		{QuietEndMin: intPtr(1440)},
		{MutedChannels: &[]uint32{8}},
		{CannedMessages: &[]string{string(make([]byte, 121))}},
	} {
		if _, err := a.UpdatePrefs(bad); err == nil {
			t.Errorf("invalid prefs patch should be rejected: %+v", bad)
		}
	}
}

func strPtr(v string) *string { return &v }
func intPtr(v int) *int       { return &v }
