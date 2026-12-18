// Package display manages the Car Thing backlight and ambient-light based
// auto brightness. On systems without a sysfs backlight it reports Supported
// false and all operations are no-ops / errors.
package display

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// MinBrightness / MaxBrightness bound the manual percentage slider.
	MinBrightnessPercent = 5
	MaxBrightnessPercent = 100
	// DefaultBrightnessPercent is used when no settings file exists.
	DefaultBrightnessPercent = 70

	// ALS raw clear-channel value treated as "full brightness" for the auto
	// curve. The Car Thing's TMD2772 reports roughly 0..3000+ indoors/outdoors.
	autoAlsFullScale = 3000.0
	autoMinPercent   = 15.0
)

// ErrUnsupported is returned when no backlight device is available.
var ErrUnsupported = errors.New("display: no backlight device found")

// Settings is persisted to JSON.
type Settings struct {
	AutoBrightness bool `json:"auto_brightness"`
	Brightness     int  `json:"brightness"` // manual brightness percentage, 5..100
}

// UpdateRequest is the partial update accepted by Update.
type UpdateRequest struct {
	AutoBrightness *bool `json:"auto_brightness,omitempty"`
	Brightness     *int  `json:"brightness,omitempty"`
}

// Info is the UI/API view of the display state.
type Info struct {
	Supported      bool   `json:"supported"`
	Backlight      string `json:"backlight,omitempty"`
	MaxBrightness  int    `json:"max_brightness,omitempty"`
	RawBrightness  int    `json:"raw_brightness,omitempty"`
	Brightness     int    `json:"brightness"` // manual target percentage
	Current        int    `json:"current"`    // actual current percentage
	AutoBrightness bool   `json:"auto_brightness"`
	HasAmbient     bool   `json:"has_ambient"`
	Ambient        *int   `json:"ambient,omitempty"`     // raw clear-channel ALS value
	AmbientLux     *int   `json:"ambient_lux,omitempty"` // computed lux if available
	Idle           bool   `json:"idle,omitempty"`        // dimmed by the screen timeout
	Asleep         bool   `json:"asleep,omitempty"`      // screen powered off by sleep timeout
}

// Manager owns backlight and ALS state.
type Manager struct {
	mu sync.Mutex

	supported     bool
	blDir         string
	blName        string
	maxBrightness int
	powerPath     string
	alsRawPath    string
	alsLuxPath    string
	settingsPath  string

	settings Settings

	idle   bool
	asleep bool

	currentRaw int
	ambientRaw int
	hasAmbient bool
	ambientLux int
}

// New discovers the display hardware under sysfsRoot (use "" for the real
// system) and loads settings from settingsPath (optional).
func New(settingsPath string, log *slog.Logger) *Manager {
	if log == nil {
		log = slog.Default()
	}
	m := &Manager{settingsPath: strings.TrimSpace(settingsPath), settings: Settings{
		AutoBrightness: true,
		Brightness:     DefaultBrightnessPercent,
	}}
	sysRoot := strings.TrimSpace(os.Getenv("MESHTHING_SYSFS_ROOT"))
	if sysRoot == "" {
		sysRoot = "/"
	}
	m.discover(sysRoot)
	if m.supported {
		if raw, ok := m.readRawBrightness(); ok {
			m.currentRaw = raw
			m.settings.Brightness = percentOf(m.currentRaw, m.maxBrightness)
		}
		m.refreshAmbientLocked()
	}
	m.loadSettings()
	m.clampSettingsLocked()
	// Make sure a previous sleep left the panel powered on at startup.
	if m.supported && m.powerPath != "" {
		m.writeBlPowerLocked(false)
	}
	// Re-apply a saved manual brightness to the hardware at startup; otherwise
	// the backlight stays at whatever the firmware/boot default was until the
	// user touches the slider or +/- buttons.
	if m.supported && !m.settings.AutoBrightness {
		raw := rawFromPercent(m.settings.Brightness, m.maxBrightness)
		if m.writeBrightnessLocked(raw) {
			m.currentRaw = raw
		}
	}
	// Recover if the previous run exited while the panel was asleep (raw 0).
	if m.supported && m.currentRaw == 0 {
		m.restoreBrightnessLocked()
	}
	return m
}

func (m *Manager) discover(sysRoot string) {
	// Backlight: prefer aml-bl, otherwise first directory with max+brightness.
	blDirs, _ := filepath.Glob(filepath.Join(sysRoot, "sys/class/backlight/*"))
	sort.Strings(blDirs)
	var chosen string
	for _, d := range blDirs {
		if filepath.Base(d) == "aml-bl" {
			chosen = d
			break
		}
	}
	if chosen == "" {
		for _, d := range blDirs {
			if fileExists(filepath.Join(d, "max_brightness")) && fileExists(filepath.Join(d, "brightness")) {
				chosen = d
				break
			}
		}
	}
	if chosen != "" {
		max := readIntFile(filepath.Join(chosen, "max_brightness"))
		if max > 0 && fileExists(filepath.Join(chosen, "brightness")) {
			m.supported = true
			m.blDir = chosen
			m.blName = filepath.Base(chosen)
			m.maxBrightness = max
			if p := filepath.Join(chosen, "bl_power"); fileExists(p) {
				m.powerPath = p
			}
		}
	}

	// ALS: prefer the TMD2772 clear raw channel, then illuminance input.
	iioDirs, _ := filepath.Glob(filepath.Join(sysRoot, "sys/bus/iio/devices/iio:device*"))
	sort.Strings(iioDirs)
	for _, d := range iioDirs {
		raw := filepath.Join(d, "in_intensity0_raw")
		lux := filepath.Join(d, "in_illuminance0_input")
		if m.alsRawPath == "" && fileExists(raw) {
			m.alsRawPath = raw
			m.hasAmbient = true
		}
		if m.alsLuxPath == "" && fileExists(lux) {
			m.alsLuxPath = lux
		}
	}
	if m.alsRawPath == "" && m.alsLuxPath != "" {
		// Only lux available: use it as the raw metric.
		m.alsRawPath = m.alsLuxPath
		m.hasAmbient = true
	}
}

func (m *Manager) brightnessPath() string { return filepath.Join(m.blDir, "brightness") }
func (m *Manager) blPowerPath() string    { return m.powerPath }

func (m *Manager) loadSettings() {
	if m.settingsPath == "" {
		return
	}
	data, err := os.ReadFile(m.settingsPath)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Warn("could not read display settings", "path", m.settingsPath, "err", err)
		}
		return
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		slog.Warn("ignoring corrupt display settings", "path", m.settingsPath, "err", err)
		return
	}
	m.settings = s
}

func (m *Manager) clampSettingsLocked() {
	if m.settings.Brightness < MinBrightnessPercent {
		m.settings.Brightness = MinBrightnessPercent
	}
	if m.settings.Brightness > MaxBrightnessPercent {
		m.settings.Brightness = MaxBrightnessPercent
	}
}

func (m *Manager) saveSettingsLocked() {
	if m.settingsPath == "" {
		return
	}
	data, err := json.MarshalIndent(m.settings, "", "  ")
	if err != nil {
		return
	}
	if dir := filepath.Dir(m.settingsPath); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	tmp := m.settingsPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		slog.Warn("could not save display settings", "path", m.settingsPath, "err", err)
		return
	}
	_ = os.Rename(tmp, m.settingsPath)
}

// Start runs the ambient-light control loop until ctx is cancelled.
func (m *Manager) Start(ctx context.Context) {
	if m == nil || !m.supported {
		return
	}
	ticker := time.NewTicker(1200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.Tick()
		}
	}
}

// Tick performs one auto-brightness/ALS refresh step. Exported for tests.
func (m *Manager) Tick() {
	if m == nil || !m.supported {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.idle || m.asleep || !m.hasAmbient {
		return
	}
	raw, ok := m.readAmbientRawLocked()
	if !ok {
		return
	}
	m.ambientRaw = raw
	if m.alsLuxPath != "" {
		m.ambientLux = m.readInt(m.alsLuxPath)
	}
	if !m.settings.AutoBrightness {
		return
	}
	target := autoTargetRaw(raw, m.maxBrightness)
	// Smooth and add hysteresis so small ALS noise does not flicker.
	diff := target - m.currentRaw
	if diff >= -3 && diff <= 3 {
		return
	}
	next := m.currentRaw + diff*35/100
	if next == m.currentRaw {
		if diff > 0 {
			next++
		} else {
			next--
		}
	}
	if next < 1 {
		next = 1
	}
	if next > m.maxBrightness {
		next = m.maxBrightness
	}
	if m.writeBrightnessLocked(next) {
		m.currentRaw = next
	}
}

func autoTargetRaw(ambientRaw, max int) int {
	f := float64(ambientRaw) / autoAlsFullScale
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	pct := autoMinPercent + (100-autoMinPercent)*math.Pow(f, 0.7)
	return rawFromPercent(int(math.Round(pct)), max)
}

// Update applies a settings change and persists it.
func (m *Manager) Update(req UpdateRequest) (Info, error) {
	if m == nil || !m.supported {
		return Info{}, ErrUnsupported
	}
	m.mu.Lock()
	wasAsleep := m.asleep
	m.idle = false
	m.asleep = false
	if wasAsleep {
		m.setPanelOnLocked()
	}
	if req.AutoBrightness != nil {
		want := *req.AutoBrightness
		if want && !m.hasAmbient {
			m.mu.Unlock()
			return Info{}, errors.New("no ambient light sensor available")
		}
		if want && !m.settings.AutoBrightness {
			// Start auto from the current on-screen brightness rather than
			// a stale manual value.
			m.refreshCurrentLocked()
		}
		if !want && m.settings.AutoBrightness {
			// Switching to manual: adopt the current actual brightness.
			m.refreshCurrentLocked()
			if m.currentRaw > 0 {
				m.settings.Brightness = percentOf(m.currentRaw, m.maxBrightness)
			}
		}
		m.settings.AutoBrightness = want
	}
	if req.Brightness != nil {
		v := *req.Brightness
		if v < MinBrightnessPercent {
			v = MinBrightnessPercent
		}
		if v > MaxBrightnessPercent {
			v = MaxBrightnessPercent
		}
		m.settings.Brightness = v
		m.settings.AutoBrightness = false
	}
	m.clampSettingsLocked()
	if !m.settings.AutoBrightness {
		raw := rawFromPercent(m.settings.Brightness, m.maxBrightness)
		if m.writeBrightnessLocked(raw) {
			m.currentRaw = raw
		}
	} else if m.hasAmbient {
		m.TickLocked()
	}
	m.saveSettingsLocked()
	info := m.infoLocked()
	m.mu.Unlock()
	return info, nil
}

// SetIdle dims the screen for the idle timeout and restores the configured
// brightness (manual or automatic) when woken.
func (m *Manager) SetIdle(idle bool) Info {
	if m == nil {
		return Info{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.supported {
		return m.infoLocked()
	}
	if m.asleep {
		return m.infoLocked()
	}
	if m.idle == idle {
		return m.infoLocked()
	}
	m.idle = idle
	if idle {
		raw := rawFromPercent(MinBrightnessPercent, m.maxBrightness)
		if m.writeBrightnessLocked(raw) {
			m.currentRaw = raw
		}
		return m.infoLocked()
	}
	m.restoreBrightnessLocked()
	return m.infoLocked()
}

// SetSleep powers the display/backlight off after the sleep timeout. Waking
// restores the configured manual or automatic brightness.
func (m *Manager) SetSleep(asleep bool) Info {
	if m == nil {
		return Info{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.asleep == asleep {
		return m.infoLocked()
	}
	m.asleep = asleep
	if !m.supported {
		if asleep {
			m.idle = false
		}
		return m.infoLocked()
	}
	if asleep {
		m.idle = false
		m.setPanelOffLocked()
		return m.infoLocked()
	}
	m.setPanelOnLocked()
	m.restoreBrightnessLocked()
	return m.infoLocked()
}

func (m *Manager) restoreBrightnessLocked() {
	if m.settings.AutoBrightness && m.hasAmbient {
		m.TickLocked()
		return
	}
	raw := rawFromPercent(m.settings.Brightness, m.maxBrightness)
	if m.writeBrightnessLocked(raw) {
		m.currentRaw = raw
	}
}

func (m *Manager) writeBlPowerLocked(off bool) bool {
	if m.powerPath == "" {
		return false
	}
	val := "0"
	if off {
		// Linux backlight class: 4 = FB_BLANK_POWERDOWN / display off.
		val = "4"
	}
	if err := os.WriteFile(m.powerPath, []byte(val), 0o644); err != nil {
		slog.Warn("could not set backlight power", "path", m.powerPath, "err", err)
		return false
	}
	return true
}

func (m *Manager) setPanelOffLocked() {
	// aml_bl only runs its power-off sequence when the requested brightness is
	// exactly 0 (bl_power is not honoured by this driver). Writing 0 clears
	// BL_STATE_BL_ON and turns the backlight truly off; writing any non-zero
	// level later runs bl_power_on again.
	if err := os.WriteFile(m.brightnessPath(), []byte("0"), 0o644); err != nil {
		slog.Warn("could not turn off backlight", "path", m.brightnessPath(), "err", err)
		return
	}
	m.currentRaw = 0
}

func (m *Manager) setPanelOnLocked() {
	if m.powerPath != "" {
		m.writeBlPowerLocked(false)
	}
}

// ResetSettings restores defaults (auto brightness on, default manual level).
func (m *Manager) ResetSettings() Info {
	if m == nil {
		return Info{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.idle = false
	m.asleep = false
	m.settings = Settings{AutoBrightness: true, Brightness: DefaultBrightnessPercent}
	m.clampSettingsLocked()
	m.saveSettingsLocked()
	if m.supported {
		m.setPanelOnLocked()
		m.restoreBrightnessLocked()
	}
	return m.infoLocked()
}

// TickLocked is Tick without locking; caller holds m.mu.
func (m *Manager) TickLocked() {
	if m.idle || m.asleep {
		return
	}
	raw, ok := m.readAmbientRawLocked()
	if !ok {
		return
	}
	m.ambientRaw = raw
	if m.alsLuxPath != "" {
		m.ambientLux = m.readInt(m.alsLuxPath)
	}
	if !m.settings.AutoBrightness {
		return
	}
	target := autoTargetRaw(raw, m.maxBrightness)
	diff := target - m.currentRaw
	if diff >= -3 && diff <= 3 {
		return
	}
	next := m.currentRaw + diff*35/100
	if next == m.currentRaw {
		if diff > 0 {
			next++
		} else {
			next--
		}
	}
	if next < 1 {
		next = 1
	}
	if next > m.maxBrightness {
		next = m.maxBrightness
	}
	if m.writeBrightnessLocked(next) {
		m.currentRaw = next
	}
}

// Info returns the current state.
func (m *Manager) Info() Info {
	if m == nil {
		return Info{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshCurrentLocked()
	if m.hasAmbient {
		m.refreshAmbientLocked()
	}
	return m.infoLocked()
}

func (m *Manager) infoLocked() Info {
	info := Info{
		Supported:      m.supported,
		Backlight:      m.blName,
		AutoBrightness: m.settings.AutoBrightness,
		Brightness:     m.settings.Brightness,
		Idle:           m.idle,
		Asleep:         m.asleep,
		HasAmbient:     m.hasAmbient,
	}
	if !m.supported {
		return info
	}
	info.MaxBrightness = m.maxBrightness
	info.RawBrightness = m.currentRaw
	info.Current = percentOf(m.currentRaw, m.maxBrightness)
	if m.asleep {
		info.Current = 0
	}
	if m.hasAmbient {
		a := m.ambientRaw
		info.Ambient = &a
		if m.alsLuxPath != "" {
			l := m.ambientLux
			info.AmbientLux = &l
		}
	}
	return info
}

func (m *Manager) readRawBrightness() (int, bool) {
	if !m.supported {
		return 0, false
	}
	return readIntOk(m.brightnessPath())
}

func (m *Manager) refreshCurrentLocked() {
	if raw, ok := m.readRawBrightness(); ok {
		m.currentRaw = raw
	}
}

func (m *Manager) refreshAmbientLocked() {
	if !m.hasAmbient {
		return
	}
	if raw, ok := m.readAmbientRawLocked(); ok {
		m.ambientRaw = raw
	}
	if m.alsLuxPath != "" {
		m.ambientLux = m.readInt(m.alsLuxPath)
	}
}

func (m *Manager) readAmbientRawLocked() (int, bool) {
	if m.alsRawPath == "" {
		return 0, false
	}
	v, ok := readIntOk(m.alsRawPath)
	if !ok {
		return 0, false
	}
	return v, true
}

func (m *Manager) readInt(path string) int {
	if path == "" {
		return 0
	}
	v, _ := readIntOk(path)
	return v
}

func (m *Manager) writeBrightnessLocked(raw int) bool {
	if !m.supported {
		return false
	}
	if raw < 1 {
		raw = 1
	}
	if raw > m.maxBrightness {
		raw = m.maxBrightness
	}
	if err := os.WriteFile(m.brightnessPath(), []byte(strconv.Itoa(raw)), 0o644); err != nil {
		slog.Warn("could not set backlight brightness", "path", m.brightnessPath(), "err", err)
		return false
	}
	return true
}

// The Car Thing's aml-bl backlight is wired inverted: a lower sysfs value is
// brighter (0/1 = maximum light, max_brightness = dimmest). percentOf and
// rawFromPercent convert between the UI's intuitive 0..100 % (higher =
// brighter) and the raw sysfs value.
func percentOf(raw, max int) int {
	if max <= 0 {
		return 0
	}
	p := int(math.Round(float64(max-raw) * 100 / float64(max)))
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return p
}

func rawFromPercent(pct, max int) int {
	if max <= 0 {
		return 0
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	raw := max - int(math.Round(float64(pct)*float64(max)/100))
	if raw < 1 { // avoid 0, which some backlight drivers treat as "off"
		raw = 1
	}
	if raw > max {
		raw = max
	}
	return raw
}

func readIntOk(path string) (int, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return 0, false
	}
	return v, true
}

func readIntFile(path string) int {
	v, _ := readIntOk(path)
	return v
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
