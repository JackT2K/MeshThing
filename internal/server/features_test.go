package server

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"meshthing/internal/mesh"
)

func TestNodeActionResendWaypointAndShareEndpoints(t *testing.T) {
	backend := &fakeBackend{shareInfo: mesh.ChannelShareInfo{
		URL: "https://meshtastic.org/e/#demo", Channels: []string{"Primary", "Ops"},
	}}
	srv, _ := newTestServer(backend)
	h := srv.Handler()

	rec, out := doJSON(t, h, http.MethodPost, "/api/node/action", `{"action":"reboot"}`)
	if rec.Code != http.StatusOK || out["ok"] != true || backend.lastNodeAction != "reboot" {
		t.Fatalf("POST /api/node/action: %d %v last=%q", rec.Code, out, backend.lastNodeAction)
	}
	if rec, _ := doJSON(t, h, http.MethodPost, "/api/node/action", `{}`); rec.Code != http.StatusBadRequest {
		t.Errorf("empty node action status = %d", rec.Code)
	}
	if rec, _ := doJSON(t, h, http.MethodPost, "/api/node/action", `{"action":"bogus"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("bad node action status = %d", rec.Code)
	}

	rec, out = doJSON(t, h, http.MethodPost, "/api/resend", `{"id":42}`)
	if rec.Code != http.StatusOK || out["id"] != float64(43) || backend.lastResendID != 42 {
		t.Fatalf("POST /api/resend: %d %v last=%d", rec.Code, out, backend.lastResendID)
	}
	backend.resendErr = fmt.Errorf("message not found")
	if rec, _ := doJSON(t, h, http.MethodPost, "/api/resend", `{"id":999}`); rec.Code != http.StatusBadRequest {
		t.Errorf("resend error status = %d", rec.Code)
	}
	backend.resendErr = nil

	rec, out = doJSON(t, h, http.MethodPost, "/api/waypoint", `{"name":"Camp Cache","latitude":39.02,"longitude":-105.6,"description":"water"}`)
	if rec.Code != http.StatusOK || out["id"] != float64(77) || backend.lastWaypoint.Name != "Camp Cache" || backend.lastWaypoint.Latitude != 39.02 {
		t.Fatalf("POST /api/waypoint: %d %v wp=%+v", rec.Code, out, backend.lastWaypoint)
	}
	if rec, _ := doJSON(t, h, http.MethodPost, "/api/waypoint", `{"latitude":39}`); rec.Code != http.StatusBadRequest {
		t.Errorf("empty waypoint name status = %d", rec.Code)
	}

	rec, out = doJSON(t, h, http.MethodPost, "/api/waypoint/delete", `{"id":7001,"channel":1}`)
	if rec.Code != http.StatusOK || out["ok"] != true || backend.lastDeleteWaypoint.ID != 7001 || backend.lastDeleteWaypoint.Channel != 1 {
		t.Fatalf("POST /api/waypoint/delete: %d %v del=%+v", rec.Code, out, backend.lastDeleteWaypoint)
	}
	if rec, _ := doJSON(t, h, http.MethodPost, "/api/waypoint/delete", `{"channel":1}`); rec.Code != http.StatusBadRequest {
		t.Errorf("empty waypoint delete id status = %d", rec.Code)
	}

	rec, out = doJSON(t, h, http.MethodGet, "/api/channel-share", "")
	if rec.Code != http.StatusOK || out["url"] != "https://meshtastic.org/e/#demo" {
		t.Fatalf("GET /api/channel-share: %d %v", rec.Code, out)
	}
	if chs, ok := out["channels"].([]any); !ok || len(chs) != 2 || chs[0] != "Primary" {
		t.Errorf("share channels = %v", out["channels"])
	}
	pngB64, _ := out["qr_png_base64"].(string)
	png, err := base64.StdEncoding.DecodeString(pngB64)
	if err != nil || len(png) < 100 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Errorf("share QR is not a valid PNG: len=%d err=%v", len(png), err)
	}
	backend.shareErr = mesh.ErrNotReady
	if rec, _ := doJSON(t, h, http.MethodGet, "/api/channel-share", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("share not ready status = %d", rec.Code)
	}
	backend.shareErr = nil

	// Single-channel share via ?index=.
	rec, out = doJSON(t, h, http.MethodGet, "/api/channel-share?index=1", "")
	if rec.Code != http.StatusOK || out["url"] != "https://meshtastic.org/e/#demo?single=1" || backend.lastShareIndex != 1 {
		t.Fatalf("GET /api/channel-share?index=1: %d %v last=%d", rec.Code, out, backend.lastShareIndex)
	}
	if chs, ok := out["channels"].([]any); !ok || len(chs) != 1 || chs[0] != "Ops" {
		t.Errorf("single share channels = %v", out["channels"])
	}
	for _, path := range []string{"/api/channel-share?index=8", "/api/channel-share?index=nope", "/api/channel-share?index=-1"} {
		if rec, _ := doJSON(t, h, http.MethodGet, path, ""); rec.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d, want 400", path, rec.Code)
		}
	}
	if rec, _ := doJSON(t, h, http.MethodGet, "/api/channel-share?index=7", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("single share not ready status = %d", rec.Code)
	}

	rec, out = doJSON(t, h, http.MethodPost, "/api/maintenance", `{"action":"clear_thread","thread":"ch:1"}`)
	if rec.Code != http.StatusOK || out["ok"] != true || backend.lastThread != "ch:1" {
		t.Fatalf("clear_thread: %d %v last=%q", rec.Code, out, backend.lastThread)
	}
	if rec, _ := doJSON(t, h, http.MethodPost, "/api/maintenance", `{"action":"clear_thread"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("clear_thread without thread status = %d", rec.Code)
	}
}

func TestChannelSharePNGNotEmpty(t *testing.T) {
	backend := &fakeBackend{shareInfo: mesh.ChannelShareInfo{URL: "https://meshtastic.org/e/#" + strings.Repeat("A", 40), Channels: []string{"Ops"}}}
	srv, _ := newTestServer(backend)
	rec, out := doJSON(t, srv.Handler(), http.MethodGet, "/api/channel-share", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	png, err := base64.StdEncoding.DecodeString(out["qr_png_base64"].(string))
	if err != nil || len(png) == 0 {
		t.Fatalf("png decode: %v len=%d", err, len(png))
	}
}
