package display

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func setupFakeSysfs(t *testing.T, max, brightness, alsRaw, alsLux int) string {
	t.Helper()
	root := t.TempDir()
	blDir := filepath.Join(root, "sys/class/backlight/aml-bl")
	iioDir := filepath.Join(root, "sys/bus/iio/devices/iio:device0")
	for _, d := range []string{blDir, iioDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, v string) {
		if err := os.WriteFile(path, []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(blDir, "max_brightness"), strconv.Itoa(max))
	write(filepath.Join(blDir, "brightness"), strconv.Itoa(brightness))
	write(filepath.Join(blDir, "bl_power"), "0")
	write(filepath.Join(iioDir, "in_intensity0_raw"), strconv.Itoa(alsRaw))
	write(filepath.Join(iioDir, "in_illuminance0_input"), strconv.Itoa(alsLux))
	t.Setenv("MESHTHING_SYSFS_ROOT", root)
	return blDir
}

func readBrightness(t *testing.T, blDir string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(blDir, "brightness"))
	if err != nil {
		t.Fatal(err)
	}
	v, _ := strconv.Atoi(string(b))
	return v
}

func TestManualBrightnessAndPersistence(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	settingsPath := filepath.Join(t.TempDir(), "display.json")
	m := New(settingsPath, nil)
	info := m.Info()
	if !info.Supported || !info.HasAmbient || info.MaxBrightness != 255 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if !info.AutoBrightness {
		t.Errorf("default should be auto brightness")
	}
	// aml-bl is inverted: raw 80/255 = 69% brightness.
	if info.Brightness != 69 || info.Current != 69 || info.RawBrightness != 80 {
		t.Errorf("initial brightness = %d current=%d raw=%d, want 69/69/80", info.Brightness, info.Current, info.RawBrightness)
	}

	autoOff := false
	sixty := 60
	info, err := m.Update(UpdateRequest{AutoBrightness: &autoOff, Brightness: &sixty})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if info.AutoBrightness || info.Brightness != 60 || info.Current != 60 {
		t.Errorf("after manual update: %+v", info)
	}
	// 60% brightness maps to inverted raw 255 - 153 = 102.
	if got := readBrightness(t, blDir); got != 102 {
		t.Errorf("sysfs brightness = %d, want 102", got)
	}
	raw, _ := os.ReadFile(settingsPath)
	var saved Settings
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("settings file invalid: %v", err)
	}
	if saved.AutoBrightness || saved.Brightness != 60 {
		t.Errorf("saved settings = %+v", saved)
	}

	// Clamping: below min -> 5%, above max -> 100%.
	low := 1
	info, _ = m.Update(UpdateRequest{Brightness: &low})
	if info.Brightness != MinBrightnessPercent || readBrightness(t, blDir) != 242 {
		t.Errorf("low clamp: %+v raw=%d", info, readBrightness(t, blDir))
	}
	high := 250
	info, _ = m.Update(UpdateRequest{Brightness: &high})
	if info.Brightness != 100 || readBrightness(t, blDir) != 1 {
		t.Errorf("high clamp: %+v raw=%d", info, readBrightness(t, blDir))
	}

	// A second Manager (daemon restart) restores the saved manual setting.
	m2 := New(settingsPath, nil)
	info2 := m2.Info()
	if info2.AutoBrightness || info2.Brightness != 100 {
		t.Errorf("settings not restored: %+v", info2)
	}
}

func TestAutoBrightnessCurveAndSmoothing(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	m := New("", nil)

	// Enable auto explicitly (already default) and tick towards the curve target.
	on := true
	if _, err := m.Update(UpdateRequest{AutoBrightness: &on}); err != nil {
		t.Fatal(err)
	}
	// The target for raw=430 is brighter than the current 80; smoothing should
	// converge without jumping straight to the target in one step.
	start := readBrightness(t, blDir)
	m.Tick()
	afterOne := readBrightness(t, blDir)
	target := autoTargetRaw(430, 255)
	if afterOne <= start || afterOne >= target {
		t.Errorf("expected smooth step between %d and %d, got %d", start, target, afterOne)
	}
	for i := 0; i < 40; i++ {
		m.Tick()
	}
	near := readBrightness(t, blDir)
	if near < target-5 || near > target+5 {
		t.Errorf("auto brightness did not converge: %d (target %d)", near, target)
	}

	// Bright light pushes brightness up toward max.
	_ = os.WriteFile(m.alsRawPath, []byte("5000"), 0o644)
	for i := 0; i < 60; i++ {
		m.Tick()
	}
	if got := readBrightness(t, blDir); got < 1 || got > 5 {
		t.Errorf("bright ambient raw brightness = %d, want near 1", got)
	}

	// Darkness floors at about autoMinPercent.
	_ = os.WriteFile(m.alsRawPath, []byte("0"), 0o644)
	for i := 0; i < 80; i++ {
		m.Tick()
	}
	dark := readBrightness(t, blDir)
	if bottom := autoTargetRaw(0, 255); dark < bottom-4 || dark > bottom+4 {
		t.Errorf("dark brightness = %d, want near %d", dark, bottom)
	}

	// Switching auto off adopts the current on-screen brightness as manual.
	off := false
	info, err := m.Update(UpdateRequest{AutoBrightness: &off})
	if err != nil {
		t.Fatal(err)
	}
	if info.AutoBrightness {
		t.Errorf("auto should be off")
	}
	if info.Brightness != info.Current {
		t.Errorf("manual brightness %d should adopt current %d", info.Brightness, info.Current)
	}
}

func TestUnsupportedDisplay(t *testing.T) {
	t.Setenv("MESHTHING_SYSFS_ROOT", t.TempDir())
	m := New("", nil)
	info := m.Info()
	if info.Supported {
		t.Errorf("expected unsupported display: %+v", info)
	}
	if _, err := m.Update(UpdateRequest{AutoBrightness: new(bool)}); err != ErrUnsupported {
		t.Errorf("Update on unsupported display: err=%v, want ErrUnsupported", err)
	}
	m.Tick() // no-op, must not panic
}

func TestSetIdleDimsAndRestores(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	settingsPath := filepath.Join(t.TempDir(), "display.json")
	m := New(settingsPath, nil)
	autoOff := false
	sixty := 60
	if _, err := m.Update(UpdateRequest{AutoBrightness: &autoOff, Brightness: &sixty}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := readBrightness(t, blDir); got != 102 {
		t.Fatalf("manual raw = %d, want 102", got)
	}
	info := m.SetIdle(true)
	if !info.Idle {
		t.Errorf("SetIdle(true) should report Idle=true")
	}
	// The dimmed backlight uses the minimum 5% level (inverted raw 242/255).
	if got := readBrightness(t, blDir); got != 242 {
		t.Errorf("idle raw = %d, want 242", got)
	}
	if info.Current != 5 {
		t.Errorf("idle current = %d%%, want 5%%", info.Current)
	}
	// Auto ticks must not brighten the screen while idle.
	m.Tick()
	if got := readBrightness(t, blDir); got != 242 {
		t.Errorf("idle Tick changed raw to %d", got)
	}
	info = m.SetIdle(false)
	if info.Idle || info.Current != 60 {
		t.Errorf("wake info = %+v, want Idle=false Current=60", info)
	}
	if got := readBrightness(t, blDir); got != 102 {
		t.Errorf("wake raw = %d, want 102", got)
	}
}

func TestResetSettingsRestoresDefaults(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	settingsPath := filepath.Join(t.TempDir(), "display.json")
	m := New(settingsPath, nil)
	autoOff := false
	twenty := 20
	if _, err := m.Update(UpdateRequest{AutoBrightness: &autoOff, Brightness: &twenty}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	m.SetIdle(true)
	info := m.ResetSettings()
	if info.Idle || !info.AutoBrightness || info.Brightness != DefaultBrightnessPercent {
		t.Errorf("reset info = %+v, want idle=false auto=true brightness=%d", info, DefaultBrightnessPercent)
	}
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("settings file missing: %v", err)
	}
	var saved Settings
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("settings file invalid: %v", err)
	}
	if saved.AutoBrightness != true || saved.Brightness != DefaultBrightnessPercent {
		t.Errorf("saved settings = %+v", saved)
	}
	_ = readBrightness(t, blDir)
}

func TestManualBrightnessReappliedOnStartup(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	settingsPath := filepath.Join(t.TempDir(), "display.json")
	// Persist a manual 60% setting (raw 102), then reset the hardware to a
	// different raw level as happens on a cold boot.
	saved, _ := json.Marshal(Settings{AutoBrightness: false, Brightness: 60})
	if err := os.WriteFile(settingsPath, saved, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blDir, "brightness"), []byte("80"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(settingsPath, nil)
	info := m.Info()
	if info.AutoBrightness || info.Brightness != 60 || info.Current != 60 {
		t.Fatalf("startup info = %+v, want manual 60%%", info)
	}
	if got := readBrightness(t, blDir); got != 102 {
		t.Fatalf("startup hardware raw = %d, want 102", got)
	}
}

func readBlPower(t *testing.T, blDir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(blDir, "bl_power"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetSleepPowersOffAndRestores(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	settingsPath := filepath.Join(t.TempDir(), "display.json")
	m := New(settingsPath, nil)
	autoOff := false
	sixty := 60
	if _, err := m.Update(UpdateRequest{AutoBrightness: &autoOff, Brightness: &sixty}); err != nil {
		t.Fatal(err)
	}
	if got := readBrightness(t, blDir); got != 102 {
		t.Fatalf("manual raw = %d, want 102", got)
	}
	if got := readBlPower(t, blDir); got != "0" {
		t.Fatalf("initial bl_power = %q, want 0", got)
	}
	info := m.SetSleep(true)
	if !info.Asleep || info.Idle || info.Current != 0 {
		t.Errorf("SetSleep(true) info = %+v, want asleep current=0", info)
	}
	if got := readBlPower(t, blDir); got != "0" {
		t.Errorf("sleep bl_power = %q, want 0 (brightness handles off)", got)
	}
	// On the Car Thing's inverted aml-bl controller max brightness (255) is 0%.
	if got := readBrightness(t, blDir); got != 255 {
		t.Errorf("sleep raw = %d, want 255", got)
	}
	// Auto ticks and idle updates must not touch the powered-off panel.
	m.Tick()
	if got := readBrightness(t, blDir); got != 255 {
		t.Errorf("asleep Tick changed brightness to %d", got)
	}
	info = m.SetIdle(true)
	if info.Asleep != true || info.Idle {
		t.Errorf("SetIdle while asleep changed state: %+v", info)
	}
	if got := readBrightness(t, blDir); got != 255 {
		t.Errorf("SetIdle while asleep changed brightness to %d", got)
	}
	info = m.SetSleep(false)
	if info.Asleep || info.Current != 60 {
		t.Errorf("SetSleep(false) info = %+v, want awake current=60", info)
	}
	if got := readBlPower(t, blDir); got != "0" {
		t.Errorf("wake bl_power = %q, want 0", got)
	}
	if got := readBrightness(t, blDir); got != 102 {
		t.Errorf("wake raw = %d, want 102", got)
	}
	// Update/Reset should also clear sleep and power the panel back on.
	m.SetSleep(true)
	sev := 70
	if info, err := m.Update(UpdateRequest{Brightness: &sev}); err != nil || info.Asleep {
		t.Errorf("Update while asleep: info=%+v err=%v", info, err)
	}
	if got := readBlPower(t, blDir); got != "0" {
		t.Errorf("Update bl_power = %q, want 0", got)
	}
	m.SetSleep(true)
	info = m.ResetSettings()
	if info.Asleep {
		t.Errorf("ResetSettings left asleep: %+v", info)
	}
	if got := readBlPower(t, blDir); got != "0" {
		t.Errorf("Reset bl_power = %q, want 0", got)
	}
}

func TestSetSleepFallbackWithoutBlPower(t *testing.T) {
	blDir := setupFakeSysfs(t, 255, 80, 430, 38)
	if err := os.Remove(filepath.Join(blDir, "bl_power")); err != nil {
		t.Fatal(err)
	}
	m := New("", nil)
	autoOff := false
	sixty := 60
	if _, err := m.Update(UpdateRequest{AutoBrightness: &autoOff, Brightness: &sixty}); err != nil {
		t.Fatal(err)
	}
	info := m.SetSleep(true)
	if !info.Asleep || info.Current != 0 {
		t.Errorf("fallback sleep info = %+v", info)
	}
	if got := readBrightness(t, blDir); got != 255 {
		t.Errorf("fallback sleep raw = %d, want 255", got)
	}
	info = m.SetSleep(false)
	if info.Asleep || info.Current != 60 {
		t.Errorf("fallback wake info = %+v", info)
	}
	if got := readBrightness(t, blDir); got != 102 {
		t.Errorf("fallback wake raw = %d, want 102", got)
	}
}
