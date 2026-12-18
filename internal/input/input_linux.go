//go:build linux

// Package input bridges the Car Thing's rotary knob and hardware buttons
// (Linux evdev devices) to the web UI as navigation actions.
package input

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	evKey = 1
	evRel = 2

	ioctlGetName = 0x81004506 // EVIOCGNAME(256)
	ioctlGrab    = 0x40044590 // EVIOCGRAB
)

type inputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

// DefaultMapping maps Linux evdev "type:code" pairs to UI actions.
//
//	1 = EV_KEY, 2 = EV_REL
//
// Actions: up, down, left, right, select, back, preset1..preset4, sleep.
// "rot:down" means a positive rotation emits "down", a negative one "up".
func DefaultMapping() map[string]string {
	return map[string]string{
		"1:103": "up",       // KEY_UP
		"1:108": "down",     // KEY_DOWN
		"1:105": "left",     // KEY_LEFT
		"1:106": "right",    // KEY_RIGHT
		"1:28":  "select",   // KEY_ENTER
		"1:352": "select",   // KEY_OK
		"1:353": "select",   // KEY_SELECT
		"1:1":   "back",     // KEY_ESC
		"1:158": "back",     // KEY_BACK
		"1:2":   "preset1",  // KEY_1
		"1:3":   "preset2",  // KEY_2
		"1:4":   "preset3",  // KEY_3
		"1:5":   "preset4",  // KEY_4
		"1:50":  "sleep",    // KEY_M (fifth top "mute" button -> screen sleep/wake)
		"2:6":   "rot:down", // REL_HWHEEL (Car Thing rotary@0)
		"2:7":   "rot:down", // REL_DIAL
		"2:8":   "rot:up",   // REL_WHEEL
	}
}

// LoadMapping returns the default mapping overlaid with a JSON file of
// {"type:code": "action"} entries.
func LoadMapping(path string) (map[string]string, error) {
	m := DefaultMapping()
	if strings.TrimSpace(path) == "" {
		return m, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var overrides map[string]string
	if err := json.Unmarshal(data, &overrides); err != nil {
		return nil, fmt.Errorf("parse input map %s: %w", path, err)
	}
	for k, v := range overrides {
		m[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return m, nil
}

// Reader reads input devices and invokes onAction for mapped events.
type Reader struct {
	devices  []string // explicit device paths; empty = auto-discover
	mapping  map[string]string
	grab     bool
	onAction func(string)
	log      *slog.Logger

	stop chan struct{}
	once sync.Once
	wg   sync.WaitGroup
}

// NewReader builds a Reader. Pass an empty devices slice to auto-discover
// /dev/input/event* devices (keyboards, mice and touchscreens are skipped).
func NewReader(devices []string, mapping map[string]string, grab bool, onAction func(string), log *slog.Logger) *Reader {
	if mapping == nil {
		mapping = DefaultMapping()
	}
	if onAction == nil {
		onAction = func(string) {}
	}
	if log == nil {
		log = slog.Default()
	}
	return &Reader{devices: devices, mapping: mapping, grab: grab, onAction: onAction, log: log, stop: make(chan struct{})}
}

// Start opens devices and starts reader goroutines. It never fails: missing
// devices are logged and skipped, and the UI remains usable by touch.
func (r *Reader) Start() {
	devs := r.devices
	auto := len(devs) == 0
	if auto {
		devs = discover()
	}
	for _, path := range devs {
		f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			if !auto {
				r.log.Warn("open input device", "path", path, "err", err)
			}
			continue
		}
		name := deviceName(int(f.Fd()))
		if auto && skipDevice(name) {
			_ = f.Close()
			continue
		}
		if r.grab {
			if err := grab(int(f.Fd())); err != nil {
				r.log.Warn("grab input device (continuing without grab)", "path", path, "err", err)
			}
		}
		r.log.Info("bridging input device", "path", path, "name", name)
		r.wg.Add(1)
		go func(path string, f *os.File) {
			defer r.wg.Done()
			defer f.Close()
			r.loop(path, f)
		}(path, f)
	}
}

// Stop closes the stop channel and waits briefly for reader goroutines.
func (r *Reader) Stop() {
	r.once.Do(func() { close(r.stop) })
	done := make(chan struct{})
	go func() { r.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

func (r *Reader) loop(path string, f *os.File) {
	fd := int(f.Fd())
	for {
		select {
		case <-r.stop:
			return
		default:
		}
		pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(pfd, 200)
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return
		}
		if n <= 0 {
			continue
		}
		if pfd[0].Revents&(unix.POLLHUP|unix.POLLERR|unix.POLLNVAL) != 0 {
			r.log.Debug("input device went away", "path", path)
			return
		}
		var ev inputEvent
		buf := unsafe.Slice((*byte)(unsafe.Pointer(&ev)), int(unsafe.Sizeof(ev)))
		nn, err := f.Read(buf)
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EINTR) {
				continue
			}
			return
		}
		if nn == len(buf) {
			r.handle(ev)
		}
	}
}

func (r *Reader) handle(ev inputEvent) {
	act, ok := r.mapping[fmt.Sprintf("%d:%d", ev.Type, ev.Code)]
	if !ok {
		return
	}
	switch ev.Type {
	case evKey:
		if ev.Value == 0 {
			return
		}
		if ev.Value == 2 && act != "up" && act != "down" && act != "left" && act != "right" {
			return // only arrows repeat
		}
		r.onAction(act)
	case evRel:
		if ev.Value == 0 {
			return
		}
		base := strings.TrimPrefix(act, "rot:")
		if ev.Value < 0 {
			base = opposite(base)
		}
		r.onAction(base)
	}
}

func opposite(action string) string {
	switch action {
	case "up":
		return "down"
	case "down":
		return "up"
	case "left":
		return "right"
	case "right":
		return "left"
	}
	return action
}

func discover() []string {
	matches, _ := filepath.Glob("/dev/input/event*")
	sort.Slice(matches, func(i, j int) bool {
		a, _ := strconv.Atoi(strings.TrimPrefix(matches[i], "/dev/input/event"))
		b, _ := strconv.Atoi(strings.TrimPrefix(matches[j], "/dev/input/event"))
		return a < b
	})
	return matches
}

func skipDevice(name string) bool {
	n := strings.ToLower(name)
	for _, bad := range []string{"keyboard", "kbd", "mouse", "touchpad", "trackpad", "touchscreen", "touch screen", "goodix", "tlsc", "synaptics", "ft5x", "edt-ft"} {
		if strings.Contains(n, bad) {
			return true
		}
	}
	return false
}

func deviceName(fd int) string {
	var buf [256]byte
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(ioctlGetName), uintptr(unsafe.Pointer(&buf[0])))
	if errno != 0 {
		return ""
	}
	s := buf[:]
	if i := bytes.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	return string(s)
}

func grab(fd int) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(ioctlGrab), 1)
	if errno != 0 {
		return errno
	}
	return nil
}

// Probe lists /dev/input/event* devices and prints their events until ctx is
// cancelled. Use it to discover which evdev codes the Car Thing's knob and
// buttons emit, then put overrides in an --input-map JSON file.
func Probe(ctx context.Context, w io.Writer) error {
	type dev struct {
		path string
		name string
		f    *os.File
	}
	paths, _ := filepath.Glob("/dev/input/event*")
	sort.Strings(paths)
	var devs []*dev
	defer func() {
		for _, d := range devs {
			_ = d.f.Close()
		}
	}()
	for _, p := range paths {
		f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			continue
		}
		d := &dev{path: p, name: deviceName(int(f.Fd())), f: f}
		devs = append(devs, d)
		fmt.Fprintf(w, "%-22s %s\n", d.path, d.name)
	}
	fmt.Fprintln(w, "Press buttons and turn the knob; events are printed below. Ctrl+C to stop.")
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		fds := make([]unix.PollFd, 0, len(devs))
		byFD := map[int]*dev{}
		for _, d := range devs {
			fd := int(d.f.Fd())
			fds = append(fds, unix.PollFd{Fd: int32(fd), Events: unix.POLLIN})
			byFD[fd] = d
		}
		n, err := unix.Poll(fds, 250)
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return err
		}
		if n <= 0 {
			continue
		}
		for i := range fds {
			if fds[i].Revents&unix.POLLIN == 0 {
				continue
			}
			d := byFD[int(fds[i].Fd)]
			if d == nil {
				continue
			}
			var ev inputEvent
			buf := unsafe.Slice((*byte)(unsafe.Pointer(&ev)), int(unsafe.Sizeof(ev)))
			nn, err := d.f.Read(buf)
			if err != nil || nn != len(buf) {
				continue
			}
			if ev.Type == evKey || ev.Type == evRel || ev.Type == 3 {
				fmt.Fprintf(w, "%-22s %-28s type=%d code=%d value=%d\n", d.path, d.name, ev.Type, ev.Code, ev.Value)
			}
		}
	}
}
