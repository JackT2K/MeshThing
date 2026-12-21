// Command meshthing is a Meshtastic client and kiosk UI for the Spotify Car
// Thing (and any Linux box with BlueZ + Chromium).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"meshthing/internal/app"
	"meshthing/internal/bus"
	"meshthing/internal/input"
	"meshthing/internal/server"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	var (
		listen       = flag.String("listen", "127.0.0.1:8787", "HTTP listen address for the UI/API")
		mock         = flag.Bool("mock", false, "use the built-in simulated node instead of BLE")
		addr         = flag.String("addr", "", "Meshtastic BLE address to connect to at startup (AA:BB:CC:DD:EE:FF)")
		pin          = flag.String("pin", "123456", "BLE pairing PIN/passkey (Meshtastic default 123456)")
		adapter      = flag.String("adapter", "hci0", "BlueZ adapter id")
		btName       = flag.String("bt-name", "MeshThing", "local name used for the BlueZ pairing agent")
		scanTimeout  = flag.Duration("scan-timeout", 6*time.Second, "default BLE scan duration")
		stateFile    = flag.String("state-file", "", "remember the last BLE address/PIN in this JSON file for auto-reconnect")
		historyFile  = flag.String("history-file", "", "persist a rolling message log to this JSON file (survives reboots)")
		historyLimit = flag.Int("history-limit", 1000, "number of messages kept in RAM and in the history file (50..50000)")
		settingsFile = flag.String("settings-file", "", "persist display settings (auto brightness, manual brightness) to this JSON file")
		prefsFile    = flag.String("prefs-file", "", "persist local UI preferences (timezone, idle timeout, chat layout, history limit) to this JSON file")
		enableInput  = flag.Bool("input", true, "bridge Linux evdev buttons/knob to the UI")
		inputDevices = flag.String("input-devices", "", "comma-separated evdev device paths (default: auto-discover)")
		inputMap     = flag.String("input-map", "", "JSON file mapping 'type:code' to UI actions")
		inputGrab    = flag.Bool("input-grab", false, "exclusively grab input devices (EVIOCGRAB)")
		inputProbe   = flag.Bool("input-probe", false, "print input device events and exit (Ctrl+C)")
		verbose      = flag.Bool("verbose", false, "enable debug logging")
		showVersion  = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("meshthing", version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if *inputProbe {
		if err := input.Probe(ctx, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "input probe:", err)
			os.Exit(1)
		}
		return
	}

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	b := bus.New()
	cfg := app.Config{
		Mock:         *mock,
		AdapterID:    *adapter,
		Address:      *addr,
		Pin:          *pin,
		BTName:       *btName,
		ScanTimeout:  *scanTimeout,
		StateFile:    *stateFile,
		HistoryFile:  *historyFile,
		HistoryLimit: *historyLimit,
		SettingsFile: *settingsFile,
		PrefsFile:    *prefsFile,
		Version:      version,
	}
	a := app.New(cfg, b, logger)
	srv := server.New(a, b, logger)
	httpSrv := &http.Server{Addr: *listen, Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}

	if *enableInput {
		mapping, err := input.LoadMapping(*inputMap)
		if err != nil {
			logger.Error("load input map", "err", err)
			os.Exit(1)
		}
		var devices []string
		if s := strings.TrimSpace(*inputDevices); s != "" {
			for _, d := range strings.Split(s, ",") {
				if d = strings.TrimSpace(d); d != "" {
					devices = append(devices, d)
				}
			}
		}
		reader := input.NewReader(devices, mapping, *inputGrab, func(action string) {
			logger.Debug("input action", "action", action)
			b.Emit("input", map[string]any{"action": action})
		}, logger.With("component", "input"))
		reader.Start()
		defer reader.Stop()
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("meshthing listening", "url", "http://"+*listen, "mode", a.State().Mode, "version", version)
		err := httpSrv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serverErr <- err
	}()
	appDone := make(chan struct{})
	go func() {
		defer close(appDone)
		_ = a.Run(ctx)
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			logger.Error("http server failed", "err", err)
			stop()
			<-appDone
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = httpSrv.Shutdown(shutdownCtx)
		cancel()
		<-appDone
	}
}
