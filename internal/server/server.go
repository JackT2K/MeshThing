// Package server exposes the kiosk web UI and a small JSON/SSE API.
package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"

	"meshthing/internal/app"
	"meshthing/internal/bus"
	"meshthing/internal/display"
	"meshthing/internal/mesh"
	"meshthing/internal/transport"
	"meshthing/web"
)

// Backend is implemented by *app.App.
type Backend interface {
	State() mesh.State
	SendText(req mesh.SendRequest) (uint32, error)
	Connect(address, pin string) error
	Disconnect() error
	Scan(ctx context.Context, timeout time.Duration) ([]transport.DeviceInfo, error)
	ListNodeBackups() ([]app.NodeBackupMeta, error)
	CreateNodeBackup() (app.NodeBackupMeta, error)
	ApplyNodeBackup(ctx context.Context, id string) error
	DeleteNodeBackup(id string) error
	AdminSetupInfo() (app.AdminSetupInfo, error)
	AdminSetupScan(ctx context.Context, timeout time.Duration) ([]transport.DeviceInfo, error)
	SetupAdminOnNode(ctx context.Context, targetAddr, targetPIN string) (app.AdminSetupResult, error)
	Settings() app.SettingsInfo
	UpdateDisplay(req display.UpdateRequest) (app.SettingsInfo, error)
	ClearHistory() error
	ForgetNode() error
	Reboot() error
	Prefs() app.Prefs
	UpdatePrefs(patch app.PrefsPatch) (app.Prefs, error)
	SetIdle(idle bool) app.SettingsInfo
	SetSleep(asleep bool) app.SettingsInfo
	NodeSettings() mesh.NodeSettingsInfo
	UpdateNodeSettings(ctx context.Context, section string, values map[string]any) (mesh.NodeSettingsInfo, error)
	RemoteNodeSettings(ctx context.Context, nodeNum uint32, section string, force bool) (mesh.NodeSettingsInfo, error)
	UpdateRemoteNodeSettings(ctx context.Context, nodeNum uint32, section string, values map[string]any) (mesh.NodeSettingsInfo, error)
	RunRemoteNodeAction(ctx context.Context, nodeNum uint32, action string) error
	UpdateNodeChannel(ctx context.Context, upd mesh.ChannelUpdate) (mesh.NodeSettingsInfo, error)
	RequestNodeTool(nodeNum uint32, tool string) (uint32, error)
	RunNodeAction(ctx context.Context, action string) error
	ClearThread(thread string) error
	ResendMessage(id uint32) (uint32, error)
	SendWaypoint(req mesh.SendWaypointRequest) (uint32, error)
	DeleteWaypoint(req mesh.DeleteWaypointRequest) error
	ShareChannels() (mesh.ChannelShareInfo, error)
	ShareChannel(index int32) (mesh.ChannelShareInfo, error)
	RestartBluetooth() error
	FactoryReset() error
}

// Server wires HTTP handlers to a Backend and the event bus.
type Server struct {
	backend Backend
	bus     *bus.Bus
	log     *slog.Logger
	mux     *http.ServeMux
}

// New builds the HTTP server.
func New(backend Backend, b *bus.Bus, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}
	s := &Server{backend: backend, bus: b, log: log, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	static := http.FileServer(http.FS(web.FS))
	s.mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		static.ServeHTTP(w, r)
	}))
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/events", s.handleEvents)
	s.mux.HandleFunc("POST /api/send", s.handleSend)
	s.mux.HandleFunc("POST /api/connect", s.handleConnect)
	s.mux.HandleFunc("POST /api/disconnect", s.handleDisconnect)
	s.mux.HandleFunc("GET /api/scan", s.handleScan)
	s.mux.HandleFunc("GET /api/node-backups", s.handleNodeBackups)
	s.mux.HandleFunc("POST /api/node-backups", s.handleCreateNodeBackup)
	s.mux.HandleFunc("POST /api/node-backups/apply", s.handleApplyNodeBackup)
	s.mux.HandleFunc("POST /api/node-backups/delete", s.handleDeleteNodeBackup)
	s.mux.HandleFunc("GET /api/admin-setup/info", s.handleAdminSetupInfo)
	s.mux.HandleFunc("POST /api/admin-setup/scan", s.handleAdminSetupScan)
	s.mux.HandleFunc("POST /api/admin-setup/run", s.handleAdminSetupRun)
	s.mux.HandleFunc("GET /api/settings", s.handleSettings)
	s.mux.HandleFunc("POST /api/settings", s.handleUpdateSettings)
	s.mux.HandleFunc("POST /api/display/idle", s.handleDisplayIdle)
	s.mux.HandleFunc("POST /api/display/sleep", s.handleDisplaySleep)
	s.mux.HandleFunc("GET /api/prefs", s.handlePrefs)
	s.mux.HandleFunc("POST /api/prefs", s.handleUpdatePrefs)
	s.mux.HandleFunc("GET /api/node-settings", s.handleNodeSettings)
	s.mux.HandleFunc("POST /api/node-settings", s.handleUpdateNodeSettings)
	s.mux.HandleFunc("GET /api/remote-node-settings", s.handleRemoteNodeSettings)
	s.mux.HandleFunc("POST /api/remote-node-settings", s.handleUpdateRemoteNodeSettings)
	s.mux.HandleFunc("POST /api/remote-node/action", s.handleRemoteNodeAction)
	s.mux.HandleFunc("POST /api/node/tool", s.handleNodeTool)
	s.mux.HandleFunc("POST /api/node/action", s.handleNodeAction)
	s.mux.HandleFunc("POST /api/node-channels", s.handleUpdateNodeChannel)
	s.mux.HandleFunc("POST /api/resend", s.handleResend)
	s.mux.HandleFunc("POST /api/waypoint", s.handleWaypoint)
	s.mux.HandleFunc("POST /api/waypoint/delete", s.handleDeleteWaypoint)
	s.mux.HandleFunc("GET /api/channel-share", s.handleChannelShare)
	s.mux.HandleFunc("POST /api/maintenance", s.handleMaintenance)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64<<10))
	return dec.Decode(v)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.backend.State())
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, errors.New("streaming unsupported"))
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	ch, cancel := s.bus.Subscribe()
	defer cancel()

	sendState := func() {
		data, err := json.Marshal(map[string]any{"type": "state", "state": s.backend.State()})
		if err == nil {
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
	sendState()

	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-keepalive.C:
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleSend(w http.ResponseWriter, r *http.Request) {
	var req mesh.SendRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	id, err := s.backend.SendText(req)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleNodeBackups(w http.ResponseWriter, r *http.Request) {
	list, err := s.backend.ListNodeBackups()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"backups": list})
}

func (s *Server) handleCreateNodeBackup(w http.ResponseWriter, r *http.Request) {
	meta, err := s.backend.CreateNodeBackup()
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, meta)
}

func (s *Server) handleApplyNodeBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if err := s.backend.ApplyNodeBackup(r.Context(), strings.TrimSpace(req.ID)); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteNodeBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if err := s.backend.DeleteNodeBackup(strings.TrimSpace(req.ID)); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminSetupInfo(w http.ResponseWriter, r *http.Request) {
	info, err := s.backend.AdminSetupInfo()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleAdminSetupScan(w http.ResponseWriter, r *http.Request) {
	devices, err := s.backend.AdminSetupScan(r.Context(), 6*time.Second)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
}

func (s *Server) handleAdminSetupRun(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string `json:"address"`
		Pin     string `json:"pin"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	res, err := s.backend.SetupAdminOnNode(r.Context(), req.Address, req.Pin)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string `json:"address"`
		Pin     string `json:"pin"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if err := s.backend.Connect(req.Address, req.Pin); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if err := s.backend.Disconnect(); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	timeout := 6 * time.Second
	if v := r.URL.Query().Get("timeout"); v != "" {
		if secs, err := strconv.ParseFloat(v, 64); err == nil && secs > 0 && secs <= 25 {
			timeout = time.Duration(secs * float64(time.Second))
		}
	}
	devices, err := s.backend.Scan(r.Context(), timeout)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		writeErr(w, status, err)
		return
	}
	if devices == nil {
		devices = []transport.DeviceInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.backend.Settings())
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req display.UpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	info, err := s.backend.UpdateDisplay(req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleDisplayIdle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Idle bool `json:"idle"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	writeJSON(w, http.StatusOK, s.backend.SetIdle(req.Idle))
}

func (s *Server) handleDisplaySleep(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Asleep bool `json:"asleep"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	writeJSON(w, http.StatusOK, s.backend.SetSleep(req.Asleep))
}

func (s *Server) handlePrefs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.backend.Prefs())
}

func (s *Server) handleUpdatePrefs(w http.ResponseWriter, r *http.Request) {
	var patch app.PrefsPatch
	if err := decodeJSON(r, &patch); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	prefs, err := s.backend.UpdatePrefs(patch)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, prefs)
}

func (s *Server) handleNodeSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.backend.NodeSettings())
}

func (s *Server) handleUpdateNodeSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Section string         `json:"section"`
		Values  map[string]any `json:"values"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if req.Section == "" {
		writeErr(w, http.StatusBadRequest, errors.New("missing settings section"))
		return
	}
	info, err := s.backend.UpdateNodeSettings(r.Context(), req.Section, req.Values)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		writeJSON(w, status, map[string]any{"error": err.Error(), "node_settings": info})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleRemoteNodeSettings(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("node_num"))
	n, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || n == 0 {
		writeErr(w, http.StatusBadRequest, errors.New("missing or invalid node_num"))
		return
	}
	force := r.URL.Query().Get("force") == "1" || r.URL.Query().Get("force") == "true"
	section := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("section")))
	info, err := s.backend.RemoteNodeSettings(r.Context(), uint32(n), section, force)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleUpdateRemoteNodeSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NodeNum uint32         `json:"node_num"`
		Section string         `json:"section"`
		Values  map[string]any `json:"values"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if req.NodeNum == 0 || strings.TrimSpace(req.Section) == "" {
		writeErr(w, http.StatusBadRequest, errors.New("node_num and section are required"))
		return
	}
	info, err := s.backend.UpdateRemoteNodeSettings(r.Context(), req.NodeNum, req.Section, req.Values)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleRemoteNodeAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NodeNum uint32 `json:"node_num"`
		Action  string `json:"action"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if req.NodeNum == 0 || strings.TrimSpace(req.Action) == "" {
		writeErr(w, http.StatusBadRequest, errors.New("node_num and action are required"))
		return
	}
	if err := s.backend.RunRemoteNodeAction(r.Context(), req.NodeNum, req.Action); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleUpdateNodeChannel(w http.ResponseWriter, r *http.Request) {
	var upd mesh.ChannelUpdate
	if err := decodeJSON(r, &upd); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	info, err := s.backend.UpdateNodeChannel(r.Context(), upd)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		writeJSON(w, status, map[string]any{"error": err.Error(), "node_settings": info})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleNodeTool(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NodeNum uint32 `json:"node_num"`
		Action  string `json:"action"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	id, err := s.backend.RequestNodeTool(req.NodeNum, req.Action)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (s *Server) handleNodeAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if strings.TrimSpace(req.Action) == "" {
		writeErr(w, http.StatusBadRequest, errors.New("missing node action"))
		return
	}
	if err := s.backend.RunNodeAction(r.Context(), req.Action); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleResend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID uint32 `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	id, err := s.backend.ResendMessage(req.ID)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleWaypoint(w http.ResponseWriter, r *http.Request) {
	var req mesh.SendWaypointRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	id, err := s.backend.SendWaypoint(req)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleDeleteWaypoint(w http.ResponseWriter, r *http.Request) {
	var req mesh.DeleteWaypointRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	if err := s.backend.DeleteWaypoint(req); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleChannelShare(w http.ResponseWriter, r *http.Request) {
	var info mesh.ChannelShareInfo
	var err error
	if raw := strings.TrimSpace(r.URL.Query().Get("index")); raw != "" {
		idx, parseErr := strconv.Atoi(raw)
		if parseErr != nil || idx < 0 || idx > 7 {
			writeErr(w, http.StatusBadRequest, errors.New("channel index must be between 0 and 7"))
			return
		}
		info, err = s.backend.ShareChannel(int32(idx))
	} else {
		info, err = s.backend.ShareChannels()
	}
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mesh.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err)
		return
	}
	png, err := qrcode.Encode(info.URL, qrcode.Medium, 512)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, fmt.Errorf("generate QR code: %w", err))
		return
	}
	if info.Channels == nil {
		info.Channels = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"url":           info.URL,
		"channels":      info.Channels,
		"qr_png_base64": base64.StdEncoding.EncodeToString(png),
	})
}

func (s *Server) handleMaintenance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		Thread string `json:"thread,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}
	switch req.Action {
	case "clear_history":
		if err := s.backend.ClearHistory(); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "clear_thread":
		if err := s.backend.ClearThread(req.Thread); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "forget_node":
		if err := s.backend.ForgetNode(); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "restart_bluetooth":
		if err := s.backend.RestartBluetooth(); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "factory_reset":
		if err := s.backend.FactoryReset(); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		go func() {
			time.Sleep(1200 * time.Millisecond)
			if err := s.backend.Reboot(); err != nil {
				s.log.Warn("reboot after factory reset failed", "err", err)
			}
		}()
	case "reboot":
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		// Let the HTTP response flush before the device goes down.
		go func() {
			time.Sleep(800 * time.Millisecond)
			if err := s.backend.Reboot(); err != nil {
				s.log.Warn("reboot failed", "err", err)
			}
		}()
	default:
		writeErr(w, http.StatusBadRequest, fmt.Errorf("unknown maintenance action %q", req.Action))
	}
}
