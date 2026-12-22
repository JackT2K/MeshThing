package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"meshthing/internal/app"
	"meshthing/internal/bus"
	"meshthing/internal/display"
	"meshthing/internal/mesh"
	"meshthing/internal/transport"
	w "meshthing/web"
)

type fakeBackend struct {
	mu         sync.Mutex
	state      mesh.State
	sendErr    error
	connectErr error
	scanErr    error
	scanResult []transport.DeviceInfo
	lastSend   mesh.SendRequest
	lastAddr   string
	lastPin    string
	scanTO     time.Duration
	disconnect int

	settings           app.SettingsInfo
	displayErr         error
	lastDisplayReq     display.UpdateRequest
	clearHistory       int
	forgetNode         int
	reboot             int
	lastThread         string
	lastNodeAction     string
	lastWaypoint       mesh.SendWaypointRequest
	lastDeleteWaypoint mesh.DeleteWaypointRequest
	shareInfo          mesh.ChannelShareInfo
	shareErr           error
	lastShareIndex     int32
	resendErr          error
	lastResendID       uint32
}

func (f *fakeBackend) State() mesh.State {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state
}

func (f *fakeBackend) SendText(req mesh.SendRequest) (uint32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastSend = req
	if f.sendErr != nil {
		return 0, f.sendErr
	}
	return 42, nil
}

func (f *fakeBackend) Connect(address, pin string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastAddr, f.lastPin = address, pin
	return f.connectErr
}

func (f *fakeBackend) Disconnect() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.disconnect++
	return nil
}

func (f *fakeBackend) Scan(_ context.Context, timeout time.Duration) ([]transport.DeviceInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scanTO = timeout
	if f.scanErr != nil {
		return nil, f.scanErr
	}
	return f.scanResult, nil
}

func (f *fakeBackend) Settings() app.SettingsInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.settings
}

func (f *fakeBackend) UpdateDisplay(req display.UpdateRequest) (app.SettingsInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastDisplayReq = req
	if f.displayErr != nil {
		return f.settings, f.displayErr
	}
	if req.AutoBrightness != nil {
		f.settings.AutoBrightness = *req.AutoBrightness
	}
	if req.Brightness != nil {
		f.settings.Brightness = *req.Brightness
		f.settings.AutoBrightness = false
	}
	return f.settings, nil
}

func (f *fakeBackend) ClearHistory() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clearHistory++
	return nil
}

func (f *fakeBackend) ForgetNode() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forgetNode++
	return nil
}

func (f *fakeBackend) Reboot() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reboot++
	return nil
}

func newTestServer(backend *fakeBackend) (*Server, *bus.Bus) {
	b := bus.New()
	return New(backend, b, slog.New(slog.NewTextHandler(io.Discard, nil))), b
}

func doJSON(t *testing.T, h http.Handler, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestStateEndpoint(t *testing.T) {
	backend := &fakeBackend{state: mesh.State{Mode: "mock", Link: "ready", MyNodeNum: 123, Channels: []mesh.Channel{{Index: 0, Name: "Primary"}}}}
	srv, _ := newTestServer(backend)
	rec, out := doJSON(t, srv.Handler(), http.MethodGet, "/api/state", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if out["mode"] != "mock" || out["link"] != "ready" || out["my_node_num"] != float64(123) {
		t.Errorf("state response = %v", out)
	}
}

func TestSendEndpoint(t *testing.T) {
	backend := &fakeBackend{}
	srv, _ := newTestServer(backend)
	h := srv.Handler()

	rec, out := doJSON(t, h, http.MethodPost, "/api/send", `{"text":"hello","channel":1,"dest":0}`)
	if rec.Code != http.StatusOK || out["id"] != float64(42) {
		t.Fatalf("send: %d %v", rec.Code, out)
	}
	if backend.lastSend.Text != "hello" || backend.lastSend.Channel != 1 {
		t.Errorf("backend received %+v", backend.lastSend)
	}

	rec, _ = doJSON(t, h, http.MethodPost, "/api/send", `{not json`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON: status = %d, want 400", rec.Code)
	}

	backend.sendErr = mesh.ErrNotReady
	rec, out = doJSON(t, h, http.MethodPost, "/api/send", `{"text":"hi"}`)
	if rec.Code != http.StatusServiceUnavailable || out["error"] == nil {
		t.Errorf("not ready: status = %d body = %v", rec.Code, out)
	}

	backend.sendErr = errors.New("too long")
	rec, out = doJSON(t, h, http.MethodPost, "/api/send", `{"text":"hi"}`)
	if rec.Code != http.StatusBadRequest || out["error"] != "too long" {
		t.Errorf("send error: status = %d body = %v", rec.Code, out)
	}

	rec, _ = doJSON(t, h, http.MethodGet, "/api/send", "")
	if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
		t.Errorf("GET /api/send: status = %d, want 405 or 404", rec.Code)
	}
}

func TestConnectDisconnectEndpoints(t *testing.T) {
	backend := &fakeBackend{}
	srv, _ := newTestServer(backend)
	h := srv.Handler()

	rec, out := doJSON(t, h, http.MethodPost, "/api/connect", `{"address":"AA:BB:CC:DD:EE:FF","pin":"123456"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("connect: %d %v", rec.Code, out)
	}
	if backend.lastAddr != "AA:BB:CC:DD:EE:FF" || backend.lastPin != "123456" {
		t.Errorf("connect args: %q %q", backend.lastAddr, backend.lastPin)
	}

	backend.connectErr = errors.New("invalid Bluetooth address")
	rec, out = doJSON(t, h, http.MethodPost, "/api/connect", `{"address":"nope"}`)
	if rec.Code != http.StatusBadRequest || out["error"] != "invalid Bluetooth address" {
		t.Errorf("connect error: %d %v", rec.Code, out)
	}

	rec, _ = doJSON(t, h, http.MethodPost, "/api/disconnect", "")
	if rec.Code != http.StatusOK || backend.disconnect != 1 {
		t.Errorf("disconnect: status=%d count=%d", rec.Code, backend.disconnect)
	}
}

func TestScanEndpoint(t *testing.T) {
	backend := &fakeBackend{scanResult: []transport.DeviceInfo{{Address: "AA:BB:CC:DD:EE:FF", Name: "Mesh Node", RSSI: -55, Meshtastic: true}}}
	srv, _ := newTestServer(backend)
	h := srv.Handler()

	rec, out := doJSON(t, h, http.MethodGet, "/api/scan?timeout=2.5", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("scan: status = %d body = %s", rec.Code, rec.Body.String())
	}
	if backend.scanTO != 2500*time.Millisecond {
		t.Errorf("scan timeout = %v, want 2.5s", backend.scanTO)
	}
	devs, _ := out["devices"].([]any)
	if len(devs) != 1 {
		t.Fatalf("devices = %v", out["devices"])
	}
	d, _ := devs[0].(map[string]any)
	if d["address"] != "AA:BB:CC:DD:EE:FF" || d["meshtastic"] != true {
		t.Errorf("device = %v", d)
	}

	// Out-of-range timeout falls back to the default.
	_, _ = doJSON(t, h, http.MethodGet, "/api/scan?timeout=9999", "")
	if backend.scanTO <= 0 || backend.scanTO > 30*time.Second {
		t.Errorf("clamped timeout = %v", backend.scanTO)
	}

	backend.scanErr = errors.New("bluetooth adapter hci0 not available")
	rec, out = doJSON(t, h, http.MethodGet, "/api/scan", "")
	if rec.Code != http.StatusBadRequest || out["error"] == nil {
		t.Errorf("scan error: %d %v", rec.Code, out)
	}
}

func TestStaticFilesEmbedded(t *testing.T) {
	srv, _ := newTestServer(&fakeBackend{})
	h := srv.Handler()
	for _, path := range []string{"/", "/app.js", "/style.css"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: status = %d", path, rec.Code)
			continue
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("GET %s: Cache-Control = %q", path, rec.Header().Get("Cache-Control"))
		}
		if rec.Body.Len() == 0 {
			t.Errorf("GET %s: empty body", path)
		}
		if path == "/" && !strings.Contains(rec.Body.String(), "MeshThing") {
			t.Errorf("index.html does not contain MeshThing")
		}
	}
	// The embedded FS used by the server should be the same as the web package.
	if _, err := w.FS.ReadFile("index.html"); err != nil {
		t.Fatalf("embedded index.html missing: %v", err)
	}
}

func TestSSEEvents(t *testing.T) {
	backend := &fakeBackend{state: mesh.State{Mode: "ble", Link: "disconnected", Channels: []mesh.Channel{{Index: 0, Name: "Primary"}}}}
	srv, b := newTestServer(backend)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/events: %v", err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content type = %q", ct)
	}

	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "data: ") {
				lines <- strings.TrimPrefix(line, "data: ")
			}
		}
		close(lines)
	}()

	readEvent := func() string {
		t.Helper()
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("SSE stream closed early")
			}
			return line
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for SSE event")
			return ""
		}
	}

	first := readEvent()
	var ev struct {
		Type  string     `json:"type"`
		State mesh.State `json:"state"`
	}
	if err := json.Unmarshal([]byte(first), &ev); err != nil {
		t.Fatalf("initial SSE event is not JSON: %v (%q)", err, first)
	}
	if ev.Type != "state" || ev.State.Link != "disconnected" {
		t.Errorf("initial SSE event = %+v", ev)
	}

	// Emit a state update and an input event through the bus.
	backend.mu.Lock()
	backend.state.Link = "ready"
	backend.mu.Unlock()
	b.Emit("state", map[string]any{"state": backend.State()})
	b.Emit("input", map[string]any{"action": "down"})

	gotState, gotInput := false, false
	for i := 0; i < 2; i++ {
		raw := readEvent()
		var probe map[string]any
		if err := json.Unmarshal([]byte(raw), &probe); err != nil {
			t.Fatalf("event is not JSON: %v", err)
		}
		switch probe["type"] {
		case "state":
			if probe["state"].(map[string]any)["link"] == "ready" {
				gotState = true
			}
		case "input":
			if probe["action"] == "down" {
				gotInput = true
			}
		}
	}
	if !gotState || !gotInput {
		t.Errorf("forwarded events: state=%v input=%v", gotState, gotInput)
	}

	// Ensure the raw body is valid JSON lines with the "data: " framing.
	if !bytes.Contains([]byte(first), []byte(`"type":"state"`)) {
		t.Errorf("initial event framing unexpected: %q", first)
	}
}

func TestSettingsEndpoints(t *testing.T) {
	backend := &fakeBackend{settings: app.SettingsInfo{
		Info:    display.Info{Supported: true, AutoBrightness: true, Brightness: 70, Current: 42, HasAmbient: true, MaxBrightness: 255},
		Version: "1.2.3", Mode: "ble", UptimeSeconds: 77, SavedAddress: "AA:BB:CC:DD:EE:FF",
	}}
	srv, _ := newTestServer(backend)
	h := srv.Handler()

	rec, out := doJSON(t, h, http.MethodGet, "/api/settings", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/settings: %d %s", rec.Code, rec.Body.String())
	}
	if out["supported"] != true || out["auto_brightness"] != true || out["version"] != "1.2.3" || out["saved_address"] != "AA:BB:CC:DD:EE:FF" {
		t.Errorf("settings response = %v", out)
	}

	// Manual brightness update.
	rec, out = doJSON(t, h, http.MethodPost, "/api/settings", `{"brightness":55}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings: %d %v", rec.Code, out)
	}
	if out["brightness"] != float64(55) || out["auto_brightness"] != false {
		t.Errorf("updated settings = %v", out)
	}
	if backend.lastDisplayReq.Brightness == nil || *backend.lastDisplayReq.Brightness != 55 {
		t.Errorf("backend received %+v", backend.lastDisplayReq)
	}

	// Auto brightness toggle.
	backend.displayErr = display.ErrUnsupported
	rec, out = doJSON(t, h, http.MethodPost, "/api/settings", `{"auto_brightness":true}`)
	if rec.Code != http.StatusBadRequest || out["error"] == nil {
		t.Errorf("unsupported display update: %d %v", rec.Code, out)
	}
	backend.displayErr = nil
	rec, _ = doJSON(t, h, http.MethodPost, "/api/settings", `{bad json`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON: status %d, want 400", rec.Code)
	}

	// Sleep/wake endpoint.
	rec, out = doJSON(t, h, http.MethodPost, "/api/display/sleep", `{"asleep":true}`)
	if rec.Code != http.StatusOK || out["asleep"] != true {
		t.Errorf("POST /api/display/sleep true: %d %v", rec.Code, out)
	}
	rec, out = doJSON(t, h, http.MethodPost, "/api/display/sleep", `{"asleep":false}`)
	if rec.Code != http.StatusOK || out["asleep"] != nil {
		t.Errorf("POST /api/display/sleep false: %d %v", rec.Code, out)
	}
	rec, _ = doJSON(t, h, http.MethodPost, "/api/display/sleep", `{bad`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad sleep JSON: status %d, want 400", rec.Code)
	}
}

func TestMaintenanceEndpoints(t *testing.T) {
	backend := &fakeBackend{}
	srv, _ := newTestServer(backend)
	h := srv.Handler()

	rec, out := doJSON(t, h, http.MethodPost, "/api/maintenance", `{"action":"clear_history"}`)
	if rec.Code != http.StatusOK || out["ok"] != true || backend.clearHistory != 1 {
		t.Errorf("clear_history: %d %v count=%d", rec.Code, out, backend.clearHistory)
	}
	rec, out = doJSON(t, h, http.MethodPost, "/api/maintenance", `{"action":"forget_node"}`)
	if rec.Code != http.StatusOK || out["ok"] != true || backend.forgetNode != 1 {
		t.Errorf("forget_node: %d %v count=%d", rec.Code, out, backend.forgetNode)
	}
	rec, _ = doJSON(t, h, http.MethodPost, "/api/maintenance", `{"action":"bogus"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("unknown action: status %d, want 400", rec.Code)
	}
	rec, _ = doJSON(t, h, http.MethodPost, "/api/maintenance", `not json`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON: status %d, want 400", rec.Code)
	}

	// Reboot responds OK and runs asynchronously after a short delay.
	rec, out = doJSON(t, h, http.MethodPost, "/api/maintenance", `{"action":"reboot"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Errorf("reboot: %d %v", rec.Code, out)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		backend.mu.Lock()
		n := backend.reboot
		backend.mu.Unlock()
		if n == 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	backend.mu.Lock()
	defer backend.mu.Unlock()
	if backend.reboot != 1 {
		t.Errorf("reboot called %d times, want 1", backend.reboot)
	}
}

func (f *fakeBackend) Prefs() app.Prefs {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.settings.Prefs
}

func (f *fakeBackend) UpdatePrefs(patch app.PrefsPatch) (app.Prefs, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.settings.Prefs
	if patch.ShowMetadata != nil {
		p.ShowMetadata = *patch.ShowMetadata
	}
	if patch.ClockFormat != nil {
		p.ClockFormat = *patch.ClockFormat
	}
	f.settings.Prefs = p
	return p, nil
}

func (f *fakeBackend) SetIdle(idle bool) app.SettingsInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.settings.Idle = idle
	return f.settings
}

func (f *fakeBackend) SetSleep(asleep bool) app.SettingsInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.settings.Asleep = asleep
	return f.settings
}

func (f *fakeBackend) NodeSettings() mesh.NodeSettingsInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return mesh.NodeSettingsInfo{}
}

func (f *fakeBackend) UpdateNodeSettings(_ context.Context, _ string, _ map[string]any) (mesh.NodeSettingsInfo, error) {
	return mesh.NodeSettingsInfo{}, nil
}

func (f *fakeBackend) RestartBluetooth() error { return nil }

func (f *fakeBackend) FactoryReset() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forgetNode++
	f.clearHistory++
	return nil
}

func (f *fakeBackend) RunNodeAction(_ context.Context, action string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastNodeAction = action
	if action == "bogus" {
		return fmt.Errorf("unknown node action %q", action)
	}
	return nil
}

func (f *fakeBackend) ClearThread(thread string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if thread == "" {
		return fmt.Errorf("missing thread")
	}
	f.lastThread = thread
	return nil
}

func (f *fakeBackend) ResendMessage(id uint32) (uint32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastResendID = id
	if f.resendErr != nil {
		return 0, f.resendErr
	}
	return id + 1, nil
}

func (f *fakeBackend) SendWaypoint(req mesh.SendWaypointRequest) (uint32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastWaypoint = req
	if req.Name == "" {
		return 0, fmt.Errorf("empty waypoint")
	}
	return 77, nil
}

func (f *fakeBackend) DeleteWaypoint(req mesh.DeleteWaypointRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastDeleteWaypoint = req
	if req.ID == 0 {
		return fmt.Errorf("empty waypoint id")
	}
	return nil
}

func (f *fakeBackend) ShareChannels() (mesh.ChannelShareInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastShareIndex = -1
	if f.shareErr != nil {
		return mesh.ChannelShareInfo{}, f.shareErr
	}
	return f.shareInfo, nil
}

func (f *fakeBackend) ShareChannel(index int32) (mesh.ChannelShareInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastShareIndex = index
	if f.shareErr != nil {
		return mesh.ChannelShareInfo{}, f.shareErr
	}
	if index == 7 {
		return mesh.ChannelShareInfo{}, mesh.ErrNotReady
	}
	info := f.shareInfo
	if len(info.Channels) > 1 {
		info.Channels = []string{info.Channels[index]}
	}
	info.URL = info.URL + "?single=" + fmt.Sprint(index)
	return info, nil
}

func (f *fakeBackend) RemoteNodeSettings(ctx context.Context, nodeNum uint32, section string, force bool) (mesh.NodeSettingsInfo, error) {
	return mesh.NodeSettingsInfo{Available: true, NodeNum: nodeNum}, nil
}

func (f *fakeBackend) UpdateRemoteNodeSettings(ctx context.Context, nodeNum uint32, section string, values map[string]any) (mesh.NodeSettingsInfo, error) {
	return mesh.NodeSettingsInfo{Available: true, NodeNum: nodeNum}, nil
}

func (f *fakeBackend) RunRemoteNodeAction(ctx context.Context, nodeNum uint32, action string) error {
	return nil
}

func (f *fakeBackend) ListNodeBackups() ([]app.NodeBackupMeta, error) {
	return nil, nil
}

func (f *fakeBackend) CreateNodeBackup() (app.NodeBackupMeta, error) {
	return app.NodeBackupMeta{ID: "backup-test"}, nil
}

func (f *fakeBackend) ApplyNodeBackup(ctx context.Context, id string) error {
	return nil
}

func (f *fakeBackend) DeleteNodeBackup(id string) error {
	return nil
}

func (f *fakeBackend) AdminSetupInfo() (app.AdminSetupInfo, error) {
	return app.AdminSetupInfo{}, nil
}

func (f *fakeBackend) AdminSetupScan(ctx context.Context, timeout time.Duration) ([]transport.DeviceInfo, error) {
	return nil, nil
}

func (f *fakeBackend) SetupAdminOnNode(ctx context.Context, targetAddr, targetPIN string) (app.AdminSetupResult, error) {
	return app.AdminSetupResult{}, nil
}

func (f *fakeBackend) RequestNodeTool(nodeNum uint32, tool string) (uint32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return 1234, nil
}

func (f *fakeBackend) UpdateNodeChannel(_ context.Context, _ mesh.ChannelUpdate) (mesh.NodeSettingsInfo, error) {
	return mesh.NodeSettingsInfo{}, nil
}
