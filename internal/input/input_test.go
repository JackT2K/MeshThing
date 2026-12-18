//go:build linux

package input

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDefaultMappingAndEventHandling(t *testing.T) {
	var got []string
	r := NewReader(nil, nil, false, func(a string) { got = append(got, a) }, slog.New(slog.NewTextHandler(io.Discard, nil)))

	steps := []inputEvent{
		{Type: evKey, Code: 103, Value: 1}, // KEY_UP press
		{Type: evKey, Code: 103, Value: 0}, // release: ignored
		{Type: evKey, Code: 103, Value: 2}, // autorepeat of an arrow: emitted
		{Type: evKey, Code: 28, Value: 2},  // autorepeat of select: ignored
		{Type: evKey, Code: 28, Value: 1},  // KEY_ENTER
		{Type: evKey, Code: 158, Value: 1}, // KEY_BACK
		{Type: evKey, Code: 2, Value: 1},   // KEY_1 -> preset1
		{Type: evKey, Code: 50, Value: 2},  // KEY_M autorepeat: ignored
		{Type: evKey, Code: 50, Value: 1},  // KEY_M (fifth top button) -> sleep
		{Type: evKey, Code: 200, Value: 1}, // unmapped
		{Type: evRel, Code: 7, Value: 1},   // REL_DIAL + -> down
		{Type: evRel, Code: 7, Value: -2},  // REL_DIAL - -> up
		{Type: evRel, Code: 8, Value: 1},   // REL_WHEEL + -> up
		{Type: evRel, Code: 8, Value: -1},  // REL_WHEEL - -> down
		{Type: evRel, Code: 7, Value: 0},   // no movement: ignored
	}
	for _, ev := range steps {
		r.handle(ev)
	}
	want := []string{"up", "up", "select", "back", "preset1", "sleep", "down", "up", "up", "down"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("actions = %v, want %v", got, want)
	}
}

func TestLoadMappingOverrides(t *testing.T) {
	defaults := DefaultMapping()
	if defaults["1:103"] != "up" || defaults["2:7"] != "rot:down" || defaults["1:50"] != "sleep" {
		t.Fatalf("unexpected default mapping: %v", defaults)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "map.json")
	if err := os.WriteFile(path, []byte(`{"1:200":"select","2:7":"rot:up","1:103":"preset2"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := LoadMapping(path)
	if err != nil {
		t.Fatalf("LoadMapping: %v", err)
	}
	if m["1:200"] != "select" || m["2:7"] != "rot:up" || m["1:103"] != "preset2" {
		t.Errorf("overrides not applied: %v", m)
	}
	if m["1:108"] != "down" {
		t.Errorf("defaults were lost: %v", m)
	}

	// Empty path keeps defaults.
	m2, err := LoadMapping("")
	if err != nil || m2["1:103"] != "up" {
		t.Errorf("LoadMapping(\"\") = %v, %v", m2, err)
	}

	// Invalid JSON is an error.
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{oops"), 0o600)
	if _, err := LoadMapping(bad); err == nil {
		t.Error("expected error for invalid mapping JSON")
	}
}

func TestNormalizeHelpers(t *testing.T) {
	if got := opposite("up"); got != "down" {
		t.Errorf("opposite(up) = %q", got)
	}
	if got := opposite("left"); got != "right" {
		t.Errorf("opposite(left) = %q", got)
	}
	if got := opposite("preset1"); got != "preset1" {
		t.Errorf("opposite(preset1) = %q", got)
	}
	if skipDevice("Some USB Keyboard") != true || skipDevice("superbird-keys") != false || skipDevice("gpio-keys") != false {
		t.Error("skipDevice classification is wrong")
	}
}
