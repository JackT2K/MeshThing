package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"meshthing/internal/bus"
	"meshthing/internal/mesh"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func waitFor(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestMockLifecycleAndSend(t *testing.T) {
	b := bus.New()
	a := New(Config{Mock: true}, b, testLogger())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	stopped := false
	var runErr error
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case runErr = <-done:
		case <-time.After(3 * time.Second):
			t.Error("App.Run did not stop")
		}
	}
	defer stop()

	waitFor(t, 4*time.Second, "mock link ready", func() bool {
		st := a.State()
		return st.Mode == "mock" && st.Link == "ready" && st.MyNodeNum == 0x7A3C1D2B && len(st.Nodes) == 4
	})

	// State is published to bus subscribers as {"type":"state","state":{...}}.
	sub, unsub := b.Subscribe()
	defer unsub()
	select {
	case raw := <-sub:
		var ev struct {
			Type  string     `json:"type"`
			State mesh.State `json:"state"`
		}
		if err := json.Unmarshal(raw, &ev); err != nil {
			t.Fatalf("bus event is not JSON: %v", err)
		}
		if ev.Type != "state" {
			t.Errorf("bus event type = %q", ev.Type)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no state event published on the bus")
	}

	if _, err := a.SendText(mesh.SendRequest{Text: "   "}); err == nil {
		t.Error("expected error for empty message")
	}
	id, err := a.SendText(mesh.SendRequest{Text: "hi from app", Channel: 0})
	if err != nil {
		t.Fatalf("SendText: %v", err)
	}
	waitFor(t, 4*time.Second, "own message and reply", func() bool {
		st := a.State()
		var own, reply bool
		for _, m := range st.Messages {
			if m.ID == id && m.Mine && m.Text == "hi from app" && m.Status == "sent" {
				own = true
			}
			if !m.Mine && m.From == 0x5C41E9B7 && m.Channel == 0 {
				reply = true
			}
		}
		return own && reply
	})

	// Direct messages are acknowledged by the mock node.
	dmID, err := a.SendText(mesh.SendRequest{Text: "dm", Dest: 0x3B8F12A4})
	if err != nil {
		t.Fatalf("SendText DM: %v", err)
	}
	waitFor(t, 4*time.Second, "delivery ack", func() bool {
		for _, m := range a.State().Messages {
			if m.ID == dmID && m.Status == "delivered" {
				return true
			}
		}
		return false
	})

	// Disconnect stops the session and clears mesh state.
	if err := a.Disconnect(); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	waitFor(t, 3*time.Second, "disconnected state", func() bool {
		st := a.State()
		return st.Link == "disconnected" && len(st.Messages) == 0 && len(st.Nodes) == 0
	})

	// Connect resumes mock mode with a fresh simulated node.
	if err := a.Connect("", ""); err != nil {
		t.Fatalf("Connect mock: %v", err)
	}
	waitFor(t, 4*time.Second, "mock reconnected", func() bool {
		st := a.State()
		return st.Link == "ready" && len(st.Nodes) == 4 && len(st.Messages) >= 1
	})

	stop()
	if runErr != nil {
		t.Errorf("Run returned %v, want nil on context cancel", runErr)
	}
}

func TestScanRejectedInMockMode(t *testing.T) {
	a := New(Config{Mock: true}, bus.New(), testLogger())
	if _, err := a.Scan(context.Background(), time.Second); err == nil {
		t.Fatal("Scan in mock mode should return an error")
	}
}

func TestConnectValidationBLE(t *testing.T) {
	a := New(Config{Mock: false}, bus.New(), testLogger())
	if err := a.Connect("", ""); err == nil {
		t.Error("empty address should be rejected")
	}
	if err := a.Connect("not-a-mac", ""); err == nil {
		t.Error("invalid address should be rejected")
	}
	if st := a.State(); st.Mode != "ble" || st.Link != "disconnected" {
		t.Errorf("initial BLE state: mode=%q link=%q", st.Mode, st.Link)
	}
}

func TestBLEIdleWithoutTarget(t *testing.T) {
	a := New(Config{Mock: false}, bus.New(), testLogger())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	time.Sleep(100 * time.Millisecond)
	if st := a.State(); st.Link != "disconnected" || st.Channels[0].Name != "Primary" {
		t.Errorf("idle state: link=%q channels=%+v", st.Link, st.Channels)
	}
	if _, err := a.SendText(mesh.SendRequest{Text: "hi"}); err == nil {
		t.Error("SendText without connection should fail")
	}
	if err := a.Disconnect(); err != nil {
		t.Errorf("Disconnect while idle: %v", err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("App.Run did not stop")
	}
}

func TestPersistedAddressRestored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	a := New(Config{Mock: false, StateFile: path}, bus.New(), testLogger())
	if err := a.Connect("aa:bb:cc:dd:ee:ff", "654321"); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if _, target, pin, _ := a.sessionParams(); target != "AA:BB:CC:DD:EE:FF" || pin != "654321" {
		t.Fatalf("session params after Connect: %q %q", target, pin)
	}

	// A new daemon instance restores address and PIN from the state file.
	b := New(Config{Mock: false, StateFile: path}, bus.New(), testLogger())
	if _, target, pin, _ := b.sessionParams(); target != "AA:BB:CC:DD:EE:FF" || pin != "654321" {
		t.Errorf("restored params: address=%q pin=%q", target, pin)
	}

	// An explicit --addr flag overrides the stored address (and its PIN).
	c := New(Config{Mock: false, StateFile: path, Address: "11:22:33:44:55:66", Pin: "000000"}, bus.New(), testLogger())
	if _, target, pin, _ := c.sessionParams(); target != "11:22:33:44:55:66" || pin != "000000" {
		t.Errorf("explicit flag params: address=%q pin=%q", target, pin)
	}

	// Disconnect clears the stored target so a reboot stays disconnected.
	if err := a.Disconnect(); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	d := New(Config{Mock: false, StateFile: path}, bus.New(), testLogger())
	if _, target, _, _ := d.sessionParams(); target != "" {
		t.Errorf("target after Disconnect+restart = %q, want empty", target)
	}

	// A corrupt or missing file is ignored.
	if _, target, pin, _ := New(Config{Mock: false, StateFile: filepath.Join(t.TempDir(), "missing.json")}, bus.New(), testLogger()).sessionParams(); target != "" || pin != "123456" {
		t.Errorf("defaults with missing state file: address=%q pin=%q", target, pin)
	}
	if err := writeFile(path, "{broken"); err != nil {
		t.Fatalf("write corrupt state: %v", err)
	}
	if _, target, _, _ := New(Config{Mock: false, StateFile: path}, bus.New(), testLogger()).sessionParams(); target != "" {
		t.Errorf("corrupt state file produced target %q", target)
	}
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

func TestPrefsPersistenceAndAutoConnectPause(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	prefsPath := filepath.Join(dir, "prefs.json")
	a := New(Config{Mock: false, StateFile: statePath, PrefsFile: prefsPath}, bus.New(), testLogger())
	if p := a.Prefs(); !p.AutoConnect || p.ClockFormat != "24h" || p.HistoryLimit != 1000 {
		t.Fatalf("default prefs unexpected: %+v", p)
	}
	if err := a.Connect("aa:bb:cc:dd:ee:ff", "654321"); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	auto := false
	timeout := 30
	tz := 330
	limit := 500
	clock := "12h"
	font := "large"
	compact := true
	meta := false
	reverse := true
	sortMode := "name"
	heardSecs := 86400
	directOnly := true
	hideMqtt := true
	sleepTimeout := 600
	wakeOnMsg := false
	theme := "ocean"
	got, err := a.UpdatePrefs(PrefsPatch{
		AutoConnect: &auto, ScreenTimeoutSecs: &timeout, SleepTimeoutSecs: &sleepTimeout,
		WakeOnMessage: &wakeOnMsg, Theme: &theme, UtcOffsetMinutes: &tz,
		HistoryLimit: &limit, ClockFormat: &clock, FontScale: &font,
		CompactChat: &compact, ShowMetadata: &meta, KnobReverse: &reverse,
		NodesSort: &sortMode, NodesHeardSecs: &heardSecs,
		NodesDirectOnly: &directOnly, NodesHideMqtt: &hideMqtt,
	})
	if err != nil {
		t.Fatalf("UpdatePrefs: %v", err)
	}
	if got.AutoConnect || got.ScreenTimeoutSecs != 30 || got.SleepTimeoutSecs != 600 ||
		got.WakeOnMessage || got.Theme != "ocean" || got.UtcOffsetMinutes != 330 ||
		got.HistoryLimit != 500 || got.ClockFormat != "12h" || got.FontScale != "large" ||
		!got.CompactChat || got.ShowMetadata || !got.KnobReverse || got.NodesSort != "name" ||
		got.NodesHeardSecs != 86400 || !got.NodesDirectOnly || !got.NodesHideMqtt {
		t.Fatalf("updated prefs = %+v", got)
	}

	// A new daemon instance restores prefs and stays paused when auto-connect is off.
	b := New(Config{Mock: false, StateFile: statePath, PrefsFile: prefsPath}, bus.New(), testLogger())
	_, target, pin, paused := b.sessionParams()
	if target != "AA:BB:CC:DD:EE:FF" || pin != "654321" || !paused {
		t.Errorf("restored params: target=%q pin=%q paused=%v", target, pin, paused)
	}
	if p := b.Prefs(); p.ClockFormat != "12h" || p.UtcOffsetMinutes != 330 || p.ScreenTimeoutSecs != 30 || p.SleepTimeoutSecs != 600 || p.WakeOnMessage || p.Theme != "ocean" || p.AutoConnect || p.NodesSort != "name" || p.NodesHeardSecs != 86400 || !p.NodesDirectOnly || !p.NodesHideMqtt {
		t.Errorf("restored prefs = %+v", p)
	}
	// An explicit --addr still connects at startup regardless of auto-connect prefs.
	c := New(Config{Mock: false, StateFile: statePath, PrefsFile: prefsPath, Address: "11:22:33:44:55:66"}, bus.New(), testLogger())
	if _, target, _, paused := c.sessionParams(); target != "11:22:33:44:55:66" || paused {
		t.Errorf("explicit address params: target=%q paused=%v", target, paused)
	}

	// Enabling auto-connect while paused clears the pause flag.
	on := true
	if _, err := b.UpdatePrefs(PrefsPatch{AutoConnect: &on}); err != nil {
		t.Fatalf("enable auto-connect: %v", err)
	}
	if _, _, _, paused := b.sessionParams(); paused {
		t.Errorf("paused should be false after enabling auto-connect")
	}

	badClock := "bogus"
	if _, err := c.UpdatePrefs(PrefsPatch{ClockFormat: &badClock}); err == nil {
		t.Errorf("invalid clock format should be rejected")
	}
	badLimit := 99999
	if _, err := c.UpdatePrefs(PrefsPatch{HistoryLimit: &badLimit}); err == nil {
		t.Errorf("invalid history limit should be rejected")
	}
	badSort := "alphabetical"
	if _, err := c.UpdatePrefs(PrefsPatch{NodesSort: &badSort}); err == nil {
		t.Errorf("invalid nodes sort should be rejected")
	}
	badHeard := -1
	if _, err := c.UpdatePrefs(PrefsPatch{NodesHeardSecs: &badHeard}); err == nil {
		t.Errorf("negative nodes heard window should be rejected")
	}
	badSleep := -1
	if _, err := c.UpdatePrefs(PrefsPatch{SleepTimeoutSecs: &badSleep}); err == nil {
		t.Errorf("negative sleep timeout should be rejected")
	}
	badTheme := "neon"
	if _, err := c.UpdatePrefs(PrefsPatch{Theme: &badTheme}); err == nil {
		t.Errorf("invalid theme should be rejected")
	}
}

func TestStorageInfoReportsDataDirectory(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settings, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New(Config{Mock: true, SettingsFile: settings}, bus.New(), testLogger())
	st := a.storageInfo()
	if len(st) == 0 {
		t.Fatal("storageInfo returned no partitions")
	}
	first := st[0]
	if first.Key != "meshthing" || first.Path != dir {
		t.Errorf("first partition = %+v, want meshthing at %s", first, dir)
	}
	if first.TotalBytes == 0 || first.FreeBytes > first.TotalBytes || first.UsedBytes > first.TotalBytes {
		t.Errorf("invalid storage values: %+v", first)
	}
	// Report values are visible through Settings too.
	info := a.Settings()
	if len(info.Storage) == 0 || info.Storage[0].Key != "meshthing" {
		t.Errorf("Settings().Storage = %+v", info.Storage)
	}
}
