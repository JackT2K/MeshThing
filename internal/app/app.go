// Package app supervises the BLE/mock connection lifecycle and exposes the
// backend used by the HTTP server and kiosk UI.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"meshthing/internal/bus"
	"meshthing/internal/display"
	"meshthing/internal/mesh"
	"meshthing/internal/sysinfo"
	"meshthing/internal/transport"
)

// Config holds startup options for the supervisor.
type Config struct {
	Mock        bool
	AdapterID   string
	Address     string
	Pin         string
	BTName      string
	ScanTimeout time.Duration
	// StateFile, when set, remembers the last BLE address/PIN so the daemon
	// reconnects after a reboot (useful for a kiosk appliance). An explicit
	// Address flag always wins over the stored value.
	StateFile string
	// HistoryFile, when set, persists a rolling log of messages (JSON).
	HistoryFile  string
	HistoryLimit int
	// SettingsFile persists display settings (auto brightness + manual level).
	SettingsFile string
	// PrefsFile persists local UI preferences (timezone, timeouts, chat layout...).
	PrefsFile string
	// Version is the daemon/build version shown in the Settings page.
	Version string
}

type persistedState struct {
	Address string `json:"address"`
	Pin     string `json:"pin,omitempty"`
}

func loadPersistedState(path string) (persistedState, bool) {
	if strings.TrimSpace(path) == "" {
		return persistedState{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return persistedState{}, false
	}
	var st persistedState
	if err := json.Unmarshal(data, &st); err != nil {
		return persistedState{}, false
	}
	st.Address = strings.ToUpper(strings.TrimSpace(st.Address))
	if _, err := net.ParseMAC(st.Address); err != nil {
		return persistedState{}, false
	}
	return st, true
}

// App owns the current Meshtastic client session and reconnects as needed.
type App struct {
	cfg Config
	bus *bus.Bus
	log *slog.Logger

	mu      sync.Mutex
	clockMu sync.Mutex // guards lastNodeTime
	target  string     // MAC address, "mock", or ""
	pin     string
	paused  bool // set by Disconnect in mock mode
	link    string
	linkErr string
	client  *mesh.Client
	cancel  context.CancelFunc

	dirty        chan struct{}
	wake         chan struct{}
	clockSynced  atomic.Bool
	lastNodeTime int64
	display      *display.Manager
	sys          *sysinfo.Sampler
	prefs        Prefs
	version      string
	startedAt    time.Time

	storageMu          sync.Mutex
	storageHistory     []StorageSample
	storageHistoryPath string
}

// New creates an App. Call Run to start supervising connections.
func New(cfg Config, b *bus.Bus, log *slog.Logger) *App {
	if cfg.AdapterID == "" {
		cfg.AdapterID = "hci0"
	}
	if cfg.Pin == "" {
		cfg.Pin = "123456"
	}
	if cfg.BTName == "" {
		cfg.BTName = "MeshThing"
	}
	if cfg.ScanTimeout <= 0 {
		cfg.ScanTimeout = transport.ScanTimeout
	}
	if log == nil {
		log = slog.Default()
	}
	a := &App{
		cfg:   cfg,
		bus:   b,
		log:   log,
		pin:   cfg.Pin,
		link:  "disconnected",
		dirty: make(chan struct{}, 1),
		wake:  make(chan struct{}, 1),
	}
	a.display = display.New(cfg.SettingsFile, log)
	a.sys = sysinfo.NewSampler()
	a.prefs = loadPrefs(cfg.PrefsFile, cfg.HistoryLimit)
	a.prefs, _ = normalizePrefs(a.prefs, cfg.HistoryLimit)
	a.version = cfg.Version
	if a.version == "" {
		a.version = "dev"
	}
	a.startedAt = time.Now()
	a.storageHistoryPath = storageHistoryPath(cfg)
	a.storageHistory = loadStorageHistory(a.storageHistoryPath)
	if cfg.Mock {
		a.target = "mock"
	} else {
		a.target = strings.ToUpper(strings.TrimSpace(cfg.Address))
		if a.target == "" {
			if st, ok := loadPersistedState(cfg.StateFile); ok {
				a.target = st.Address
				if pin := strings.TrimSpace(st.Pin); pin != "" {
					a.pin = pin
				}
				if a.target != "" && !a.prefs.AutoConnect {
					a.paused = true
				}
			}
		}
	}
	return a
}

func (a *App) persistState(address, pin string) {
	if a.cfg.Mock || strings.TrimSpace(a.cfg.StateFile) == "" {
		return
	}
	data, err := json.MarshalIndent(persistedState{Address: address, Pin: pin}, "", "  ")
	if err != nil {
		return
	}
	if dir := filepath.Dir(a.cfg.StateFile); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	if err := os.WriteFile(a.cfg.StateFile, data, 0o600); err != nil {
		a.log.Warn("could not persist connection settings", "path", a.cfg.StateFile, "err", err)
	}
}

func (a *App) mode() string {
	if a.cfg.Mock {
		return "mock"
	}
	return "ble"
}

func (a *App) notify() {
	select {
	case a.dirty <- struct{}{}:
	default:
	}
}

func (a *App) wakeup() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

func (a *App) setLink(link, errMsg string) {
	a.mu.Lock()
	if a.link == link && a.linkErr == errMsg {
		a.mu.Unlock()
		return
	}
	a.link = link
	a.linkErr = errMsg
	a.mu.Unlock()
	a.notify()
}

// State returns the full UI snapshot, combining supervisor link state with the
// active client's mesh state.
func (a *App) State() mesh.State {
	a.mu.Lock()
	client := a.client
	link := a.link
	linkErr := a.linkErr
	target := a.target
	a.mu.Unlock()

	var st mesh.State
	if client != nil {
		st = client.Snapshot()
	} else {
		st = mesh.State{
			Channels:        []mesh.Channel{{Index: 0, Name: "Primary", Role: "primary", Primary: true}},
			Nodes:           []mesh.Node{},
			Messages:        []mesh.Message{},
			MaxMessageBytes: mesh.MaxMessageBytes,
		}
	}
	st.Mode = a.mode()
	st.Link = link
	if st.Link == "" {
		st.Link = "disconnected"
	}
	if st.Link == "configuring" && client != nil && client.Ready() {
		st.Link = "ready"
	}
	st.LinkError = linkErr
	if st.Mode == "mock" {
		st.TargetAddr = ""
	} else {
		st.TargetAddr = target
	}
	if st.Channels == nil {
		st.Channels = []mesh.Channel{}
	}
	if len(st.Channels) == 0 {
		st.Channels = []mesh.Channel{{Index: 0, Name: "Primary", Role: "primary", Primary: true}}
	}
	if st.Nodes == nil {
		st.Nodes = []mesh.Node{}
	}
	if st.Messages == nil {
		st.Messages = []mesh.Message{}
	}
	if !a.cfg.Mock && client != nil && client.Ready() {
		a.maybeSyncClock(st.Nodes)
	}
	return st
}

// maybeSyncClock is a coarse fallback for a badly wrong system clock (the Car
// Thing has no working RTC battery and boots at 2015-01-01 after a cold boot).
// It uses the freshest timestamp in the node database (which may be minutes
// old on a quiet mesh); live packet rx_time samples then refine the clock.
func (a *App) maybeSyncClock(nodes []mesh.Node) {
	if a.clockSynced.Load() {
		return
	}
	var newest uint32
	for _, n := range nodes {
		if n.LastHeard > newest {
			newest = n.LastHeard
		}
	}
	if newest < 1_600_000_000 { // ignore unset/implausible timestamps
		return
	}
	a.onNodeTime(int64(newest) + 1)
	if !a.clockSynced.Load() {
		// If the fallback timestamp is within a few minutes of the current
		// clock, don't keep retrying; live rx_time samples still refine it.
		now := time.Now().Unix()
		diff := now - int64(newest)
		if diff < 0 {
			diff = -diff
		}
		if diff < 300 {
			a.clockSynced.Store(true)
		}
	}
}

// onNodeTime updates the system clock from a node wall-clock timestamp
// (seconds) carried in incoming packet rx_time values. Samples are monotonic:
// old replay packets cannot move the clock backwards.
func (a *App) onNodeTime(unix int64) {
	if a.cfg.Mock || unix < 1_600_000_000 {
		return
	}
	a.clockMu.Lock()
	defer a.clockMu.Unlock()
	if unix <= a.lastNodeTime {
		return
	}
	now := time.Now().Unix()
	if unix < now {
		// A packet rx_time older than our wall clock is usually a queued or
		// replay packet from before a reconnect; never step the clock
		// backwards for it. Future live samples can still move it forward.
		a.lastNodeTime = unix
		return
	}
	if unix-now >= 2 {
		if err := setSystemClock(unix); err != nil {
			a.log.Debug("could not sync system clock from node time", "err", err)
			return
		}
		a.log.Info("system clock synced from node time", "was", now, "now", unix)
	}
	a.lastNodeTime = unix
	a.clockSynced.Store(true)
}

// onClientReady asks a freshly linked node for a metadata response so its
// current wall clock (packet rx_time) corrects the coarse node-database sync.
func (a *App) onClientReady(client *mesh.Client) {
	if a.cfg.Mock || client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := client.RequestNodeTime(ctx); err != nil {
			a.log.Debug("request node time failed", "err", err)
		}
	}()
}

func (a *App) sessionParams() (mock bool, target, pin string, paused bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Mock, a.target, a.pin, a.paused
}

// Run supervises the connection until ctx is cancelled.
func (a *App) Run(ctx context.Context) error {
	go a.publishLoop(ctx)
	go a.storageHistoryLoop(ctx)
	if a.display != nil {
		go a.display.Start(ctx)
	}
	defer a.setLink("disconnected", "")

	for {
		if ctx.Err() != nil {
			return nil
		}
		// Discard a wake token left over from a previous iteration.
		select {
		case <-a.wake:
		default:
		}

		mock, target, pin, paused := a.sessionParams()
		if mock {
			if paused {
				a.setLink("disconnected", "")
				if !a.wait(ctx, 0) {
					return nil
				}
				continue
			}
			sctx, cancel := context.WithCancel(ctx)
			a.mu.Lock()
			a.cancel = cancel
			a.mu.Unlock()
			a.serve(ctx, sctx, transport.NewMock(), "mock")
			cancel()
			if ctx.Err() != nil {
				return nil
			}
			continue
		}

		if target == "" || paused {
			a.setLink("disconnected", "")
			if !a.wait(ctx, 0) {
				return nil
			}
			continue
		}

		a.setLink("connecting", "")
		sctx, cancel := context.WithCancel(ctx)
		a.mu.Lock()
		a.cancel = cancel
		a.mu.Unlock()

		dialStart := time.Now()
		a.log.Debug("dialing Meshtastic node", "addr", target)
		dctx, dcancel := context.WithTimeout(sctx, 45*time.Second)
		tr, err := transport.Dial(dctx, transport.BLEOptions{
			AdapterID: a.cfg.AdapterID,
			Address:   target,
			Pin:       pin,
			LocalName: a.cfg.BTName,
		})
		dcancel()
		a.log.Debug("dial finished", "addr", target, "took", time.Since(dialStart).Round(time.Millisecond), "err", err)
		if err != nil {
			// Check for cancellation *before* cancel(): otherwise every dial
			// failure would look "superseded" and spin in a tight retry loop.
			superseded := sctx.Err() != nil
			cancel()
			if ctx.Err() != nil {
				return nil
			}
			if superseded {
				// Superseded by a newer Connect() or Disconnect().
				continue
			}
			a.setLink("error", err.Error())
			if !a.wait(ctx, 5*time.Second) {
				return nil
			}
			continue
		}
		if sctx.Err() != nil {
			tr.Close()
			cancel()
			continue
		}
		a.serve(ctx, sctx, tr, "ble")
		cancel()
		if ctx.Err() != nil {
			return nil
		}
	}
}

// serve runs one client session on an established transport and blocks until
// it ends. On an unexpected end it records the error and waits before the
// supervisor retries.
func (a *App) serve(parent, sctx context.Context, tr transport.Transport, mode string) {
	a.mu.Lock()
	histLimit := a.prefs.HistoryLimit
	a.mu.Unlock()
	var client *mesh.Client
	client = mesh.New(tr, mesh.Options{
		Mode:         mode,
		OnChange:     a.notify,
		OnNodeTime:   a.onNodeTime,
		OnReady:      func() { a.onClientReady(client) },
		HistoryPath:  a.cfg.HistoryFile,
		HistoryLimit: histLimit,
	})
	a.mu.Lock()
	a.client = client
	a.mu.Unlock()
	a.setLink("configuring", "")

	errCh := make(chan error, 1)
	go func() { errCh <- client.Run(sctx) }()
	var err error
	select {
	case err = <-errCh:
	case <-sctx.Done():
		err = <-errCh
	}
	a.log.Debug("session ended", "mode", mode, "err", err)
	_ = tr.Close()

	a.mu.Lock()
	if a.client == client {
		a.client = nil
	}
	a.mu.Unlock()

	if parent.Err() != nil {
		return
	}
	if sctx.Err() != nil {
		// Cancelled by Connect()/Disconnect(); let the supervisor loop decide
		// what to do next without reporting an error or waiting.
		return
	}
	if err == nil {
		err = errors.New("connection closed")
	}
	a.setLink("error", err.Error())
	_ = a.wait(parent, 5*time.Second)
}

func (a *App) wait(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-ctx.Done():
			return false
		case <-a.wake:
			return true
		}
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-a.wake:
		return true
	case <-timer.C:
		return true
	}
}

func (a *App) publishLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.dirty:
		}
		// Coalesce aggressively while a big node DB is streaming in so the
		// kiosk is not flooded with large JSON snapshots during config sync.
		delay := 45 * time.Millisecond
		a.mu.Lock()
		if a.client != nil && !a.client.Ready() {
			delay = 300 * time.Millisecond
		}
		a.mu.Unlock()
	debounce:
		for {
			select {
			case <-ctx.Done():
				return
			case <-a.dirty:
				continue
			case <-time.After(delay):
				break debounce
			}
		}
		a.bus.Emit("state", map[string]any{"state": a.State()})
	}
}

// Connect requests a (re)connection to a BLE address, or resumes mock mode.
func (a *App) Connect(address, pin string) error {
	address = strings.ToUpper(strings.TrimSpace(address))
	pin = strings.TrimSpace(pin)
	if pin == "" {
		pin = a.cfg.Pin
	}
	if !a.cfg.Mock {
		if address == "" {
			return errors.New("enter a Bluetooth address or pick a node from Scan")
		}
		if _, err := net.ParseMAC(address); err != nil {
			return fmt.Errorf("invalid Bluetooth address %q", address)
		}
	}
	a.log.Info("connect requested", "address", address, "mock", a.cfg.Mock)
	a.mu.Lock()
	if a.cfg.Mock {
		a.target = "mock"
	} else {
		a.target = address
	}
	a.pin = pin
	a.paused = false
	cancel := a.cancel
	a.mu.Unlock()
	if !a.cfg.Mock {
		a.persistState(address, pin)
	}
	if cancel != nil {
		cancel()
	}
	a.wakeup()
	a.mu.Lock()
	if a.link == "error" {
		a.link = "connecting"
		a.linkErr = ""
	}
	a.mu.Unlock()
	a.notify()
	return nil
}

// Disconnect drops the current link and prevents automatic reconnection until
// Connect is called again.
func (a *App) Disconnect() error {
	a.log.Info("disconnect requested")
	a.mu.Lock()
	a.target = ""
	a.paused = true
	cancel := a.cancel
	a.mu.Unlock()
	if !a.cfg.Mock {
		a.persistState("", "")
	}
	if cancel != nil {
		cancel()
	}
	a.wakeup()
	a.setLink("disconnected", "")
	return nil
}

// Scan performs a BLE scan for nearby devices.
func (a *App) Scan(ctx context.Context, timeout time.Duration) ([]transport.DeviceInfo, error) {
	if a.cfg.Mock {
		return nil, errors.New("scanning is only available in Bluetooth mode")
	}
	if timeout <= 0 || timeout > 30*time.Second {
		timeout = a.cfg.ScanTimeout
	}
	return transport.ScanBLE(ctx, a.cfg.AdapterID, timeout)
}

// SendText sends a message through the current session.
func (a *App) SendText(req mesh.SendRequest) (uint32, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return 0, mesh.ErrNotReady
	}
	return client.SendText(req)
}

// SettingsInfo is the JSON payload returned by /api/settings.
type SettingsInfo struct {
	display.Info
	Version        string             `json:"version"`
	Mode           string             `json:"mode"`
	UptimeSeconds  int64              `json:"uptime_seconds"`
	SavedAddress   string             `json:"saved_address,omitempty"`
	Mock           bool               `json:"mock"`
	Prefs          Prefs              `json:"prefs"`
	Link           string             `json:"link"`
	LinkError      string             `json:"link_error,omitempty"`
	ClockSynced    bool               `json:"clock_synced"`
	HistoryCount   int                `json:"history_count"`
	HistoryBytes   int64              `json:"history_bytes,omitempty"`
	StorageFreeMB  int64              `json:"storage_free_mb,omitempty"`
	Storage        []StoragePartition `json:"storage,omitempty"`
	StorageSummary *StorageSummary    `json:"storage_summary,omitempty"`
	StorageHistory []StorageSample    `json:"storage_history,omitempty"`
	CPUPercent     float64            `json:"cpu_percent"`
	MemoryPercent  float64            `json:"memory_percent"`
	MemoryUsedMB   int64              `json:"memory_used_mb"`
	MemoryTotalMB  int64              `json:"memory_total_mb"`
	Load1          float64            `json:"load1"`
	TemperatureC   *float64           `json:"temperature_c,omitempty"`
}

// Settings returns display + system info for the Settings page.
func (a *App) Settings() SettingsInfo {
	a.mu.Lock()
	target := a.target
	prefs := a.prefs
	link := a.link
	linkErr := a.linkErr
	client := a.client
	a.mu.Unlock()
	if a.cfg.Mock {
		target = ""
	}
	var info display.Info
	if a.display != nil {
		info = a.display.Info()
	}
	histCount := 0
	if client != nil {
		snap := client.Snapshot()
		link = snap.Link
		linkErr = snap.LinkError
		histCount = len(snap.Messages)
	}
	var stats sysinfo.Stats
	if a.sys != nil {
		stats = a.sys.Sample()
	}
	storage := a.storageInfo()
	var storageFree int64
	if len(storage) > 0 {
		storageFree = int64(storage[0].FreeBytes / (1024 * 1024))
	}
	summary := summarizeStorage(storage)
	var summaryPtr *StorageSummary
	if summary.TotalBytes > 0 {
		summaryPtr = &summary
	}
	history := a.storageHistorySnapshot()
	var historyBytes int64
	if p := strings.TrimSpace(a.cfg.HistoryFile); p != "" {
		if fi, err := os.Stat(p); err == nil {
			historyBytes = fi.Size()
		}
	}
	return SettingsInfo{
		Info:           info,
		Version:        a.version,
		Mode:           a.mode(),
		UptimeSeconds:  int64(time.Since(a.startedAt).Seconds()),
		SavedAddress:   target,
		Mock:           a.cfg.Mock,
		Prefs:          prefs,
		Link:           link,
		LinkError:      linkErr,
		ClockSynced:    a.clockSynced.Load(),
		HistoryCount:   histCount,
		HistoryBytes:   historyBytes,
		StorageFreeMB:  storageFree,
		Storage:        storage,
		StorageSummary: summaryPtr,
		StorageHistory: history,
		CPUPercent:     stats.CPUPercent,
		MemoryPercent:  stats.MemoryPercent,
		MemoryUsedMB:   stats.MemoryUsedMB,
		MemoryTotalMB:  stats.MemoryTotalMB,
		Load1:          stats.Load1,
		TemperatureC:   stats.TemperatureC,
	}
}

// Prefs returns the current local UI preferences.
func (a *App) Prefs() Prefs {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.prefs
}

// UpdatePrefs validates and persists a partial preference change.
func (a *App) UpdatePrefs(patch PrefsPatch) (Prefs, error) {
	a.mu.Lock()
	next := a.prefs
	if patch.ScreenTimeoutSecs != nil {
		next.ScreenTimeoutSecs = *patch.ScreenTimeoutSecs
	}
	if patch.SleepTimeoutSecs != nil {
		next.SleepTimeoutSecs = *patch.SleepTimeoutSecs
	}
	if patch.WakeOnMessage != nil {
		next.WakeOnMessage = *patch.WakeOnMessage
	}
	if patch.Theme != nil {
		next.Theme = *patch.Theme
	}
	if patch.ClockFormat != nil {
		next.ClockFormat = *patch.ClockFormat
	}
	if patch.UtcOffsetMinutes != nil {
		next.UtcOffsetMinutes = *patch.UtcOffsetMinutes
	}
	if patch.HistoryLimit != nil {
		next.HistoryLimit = *patch.HistoryLimit
	}
	if patch.AutoConnect != nil {
		next.AutoConnect = *patch.AutoConnect
	}
	if patch.KnobReverse != nil {
		next.KnobReverse = *patch.KnobReverse
	}
	if patch.ShowMetadata != nil {
		next.ShowMetadata = *patch.ShowMetadata
	}
	if patch.CompactChat != nil {
		next.CompactChat = *patch.CompactChat
	}
	if patch.FontScale != nil {
		next.FontScale = *patch.FontScale
	}
	if patch.NodesSort != nil {
		next.NodesSort = *patch.NodesSort
	}
	if patch.NodesHeardSecs != nil {
		next.NodesHeardSecs = *patch.NodesHeardSecs
	}
	if patch.NodesDirectOnly != nil {
		next.NodesDirectOnly = *patch.NodesDirectOnly
	}
	if patch.NodesHideMqtt != nil {
		next.NodesHideMqtt = *patch.NodesHideMqtt
	}
	if patch.FavoriteNodes != nil {
		next.FavoriteNodes = append([]uint32(nil), (*patch.FavoriteNodes)...)
	}
	if patch.IgnoredNodes != nil {
		next.IgnoredNodes = append([]uint32(nil), (*patch.IgnoredNodes)...)
	}
	if patch.MutedChannels != nil {
		next.MutedChannels = append([]uint32(nil), (*patch.MutedChannels)...)
	}
	if patch.WakeMode != nil {
		next.WakeMode = *patch.WakeMode
	} else if patch.WakeOnMessage != nil {
		if *patch.WakeOnMessage {
			next.WakeMode = "all"
		} else {
			next.WakeMode = "none"
		}
	}
	if patch.WakeKeepLocked != nil {
		next.WakeKeepLocked = *patch.WakeKeepLocked
	}
	if patch.QuietHoursEnabled != nil {
		next.QuietHoursEnabled = *patch.QuietHoursEnabled
	}
	if patch.QuietStartMin != nil {
		next.QuietStartMin = *patch.QuietStartMin
	}
	if patch.QuietEndMin != nil {
		next.QuietEndMin = *patch.QuietEndMin
	}
	if patch.CannedMessages != nil {
		next.CannedMessages = append([]string(nil), (*patch.CannedMessages)...)
	}
	normalized, err := normalizePrefs(next, a.cfg.HistoryLimit)
	if err != nil {
		cur := a.prefs
		a.mu.Unlock()
		return cur, err
	}
	old := a.prefs
	a.prefs = normalized
	client := a.client
	wake := false
	if patch.AutoConnect != nil && *patch.AutoConnect && a.paused && a.target != "" {
		a.paused = false
		wake = true
	}
	a.mu.Unlock()

	if err := savePrefsFile(a.cfg.PrefsFile, normalized); err != nil {
		a.log.Warn("could not save preferences", "path", a.cfg.PrefsFile, "err", err)
		return normalized, err
	}
	if normalized.HistoryLimit != old.HistoryLimit && client != nil {
		client.SetHistoryLimit(normalized.HistoryLimit)
	}
	if wake {
		a.wakeup()
	}
	a.notify()
	return normalized, nil
}

// SetIdle dims/restores the screen for the idle timeout.
func (a *App) SetIdle(idle bool) SettingsInfo {
	if a.display != nil {
		a.display.SetIdle(idle)
	}
	return a.Settings()
}

// SetSleep powers the screen off/on for the sleep timeout.
func (a *App) SetSleep(asleep bool) SettingsInfo {
	if a.display != nil {
		a.display.SetSleep(asleep)
	}
	return a.Settings()
}

// UpdateDisplay applies a brightness / auto-brightness change.
func (a *App) UpdateDisplay(req display.UpdateRequest) (SettingsInfo, error) {
	if a.display == nil {
		return a.Settings(), display.ErrUnsupported
	}
	if _, err := a.display.Update(req); err != nil {
		return a.Settings(), err
	}
	return a.Settings(), nil
}

// ClearHistory wipes the rolling message log (RAM + disk).
func (a *App) ClearHistory() error {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return nil
	}
	client.ClearHistory()
	return nil
}

// ForgetNode disconnects, removes the saved address/PIN and asks BlueZ to
// remove the pairing (bond) for the last node.
func (a *App) ForgetNode() error {
	a.log.Info("forget saved node requested")
	a.mu.Lock()
	target := a.target
	a.mu.Unlock()
	if err := a.Disconnect(); err != nil {
		return err
	}
	if a.cfg.Mock || target == "" {
		return nil
	}
	if err := transport.Forget(a.cfg.AdapterID, target); err != nil {
		a.log.Warn("could not remove Bluetooth pairing", "addr", target, "err", err)
		return err
	}
	return nil
}

// Reboot restarts the host device (Car Thing) immediately.
func (a *App) Reboot() error {
	a.log.Info("reboot requested")
	return rebootSystem()
}
