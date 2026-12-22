package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"meshthing/internal/mesh"
)

// StoragePartition describes live space usage on one filesystem that matters
// to MeshThing (its data directory, the writable data partition, and root).
type StoragePartition struct {
	Key         string  `json:"key"`
	Label       string  `json:"label"`
	Path        string  `json:"path"`
	TotalBytes  uint64  `json:"total_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

func statStorage(key, label, path string) (StoragePartition, bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return StoragePartition{}, false
	}
	bsize := uint64(0)
	if st.Bsize > 0 {
		bsize = uint64(st.Bsize)
	}
	total := st.Blocks * bsize
	free := st.Bavail * bsize
	used := uint64(0)
	if st.Blocks >= st.Bfree {
		used = (st.Blocks - st.Bfree) * bsize
	}
	if used > total {
		used = total
	}
	pct := 0.0
	if total > 0 {
		pct = float64(int(float64(used)*1000/float64(total)+0.5)) / 10
	}
	return StoragePartition{
		Key:         key,
		Label:       label,
		Path:        path,
		TotalBytes:  total,
		UsedBytes:   used,
		FreeBytes:   free,
		UsedPercent: pct,
	}, true
}

func sameFilesystem(a, b string) bool {
	sa, err := os.Stat(a)
	if err != nil {
		return false
	}
	sb, err := os.Stat(b)
	if err != nil {
		return false
	}
	da, oka := sa.Sys().(*syscall.Stat_t)
	db, okb := sb.Sys().(*syscall.Stat_t)
	return oka && okb && da.Dev == db.Dev
}

// storageInfo reports live used/free space for the filesystems MeshThing
// actually uses. On the Car Thing this is the MeshThing data directory
// (/var/lib/meshthing on /dev/settings), the writable data partition
// (/var and /home on /dev/data), and the system rootfs (/).
func (a *App) storageInfo() []StoragePartition {
	dir := ""
	for _, f := range []string{a.cfg.SettingsFile, a.cfg.PrefsFile, a.cfg.HistoryFile, a.cfg.StateFile} {
		if strings.TrimSpace(f) != "" {
			dir = filepath.Dir(f)
			break
		}
	}
	if dir == "" || dir == "." {
		dir = "/var/lib/meshthing"
	}
	type candidate struct {
		key, label, path string
	}
	cands := []candidate{{"meshthing", "MeshThing data", dir}}
	if fi, err := os.Stat("/var"); err == nil && fi.IsDir() && !sameFilesystem(dir, "/var") {
		label := "Data partition (/var)"
		if hi, err := os.Stat("/home"); err == nil && hi.IsDir() && sameFilesystem("/var", "/home") {
			label = "Data partition (/var & /home)"
		}
		cands = append(cands, candidate{"data", label, "/var"})
	}
	if !sameFilesystem(dir, "/") {
		already := false
		for _, c := range cands {
			if sameFilesystem(c.path, "/") {
				already = true
				break
			}
		}
		if !already {
			cands = append(cands, candidate{"system", "System (/)", "/"})
		}
	}
	out := make([]StoragePartition, 0, len(cands))
	for _, c := range cands {
		if p, ok := statStorage(c.key, c.label, c.path); ok {
			out = append(out, p)
		}
	}
	return out
}

// NodeSettings returns the current Meshtastic node configuration form schema.
func (a *App) NodeSettings() mesh.NodeSettingsInfo {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.NodeSettingsInfo{Reason: "Connect to a Meshtastic node to view and edit its settings."}
	}
	return client.NodeSettings()
}

// UpdateNodeSettings writes one Meshtastic node configuration section via admin messages.
func (a *App) UpdateNodeSettings(ctx context.Context, section string, values map[string]any) (mesh.NodeSettingsInfo, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.NodeSettingsInfo{Reason: "Not connected to a Meshtastic node."}, errors.New("not connected to a Meshtastic node")
	}
	info, err := client.UpdateNodeSettings(ctx, section, values)
	if err != nil {
		a.log.Warn("node settings update failed", "section", section, "err", err)
	}
	return info, err
}

// RemoteNodeSettings fetches a remote node's admin configuration over the mesh.
func (a *App) RemoteNodeSettings(ctx context.Context, nodeNum uint32, section string, force bool) (mesh.NodeSettingsInfo, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.NodeSettingsInfo{Reason: "Not connected to a Meshtastic node."}, errors.New("not connected to a Meshtastic node")
	}
	info, err := client.RemoteNodeSettings(ctx, nodeNum, section, force)
	if err != nil {
		a.log.Warn("remote node settings fetch failed", "node", nodeNum, "err", err)
	}
	return info, err
}

// UpdateRemoteNodeSettings writes one settings section on a remote node.
func (a *App) UpdateRemoteNodeSettings(ctx context.Context, nodeNum uint32, section string, values map[string]any) (mesh.NodeSettingsInfo, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.NodeSettingsInfo{Reason: "Not connected to a Meshtastic node."}, errors.New("not connected to a Meshtastic node")
	}
	info, err := client.UpdateRemoteNodeSettings(ctx, nodeNum, section, values)
	if err != nil {
		a.log.Warn("remote node settings update failed", "node", nodeNum, "section", section, "err", err)
	}
	return info, err
}

// RunRemoteNodeAction sends a one-shot admin action to a remote node.
func (a *App) RunRemoteNodeAction(ctx context.Context, nodeNum uint32, action string) error {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return errors.New("not connected to a Meshtastic node")
	}
	err := client.RunRemoteNodeAction(ctx, nodeNum, action)
	if err != nil {
		a.log.Warn("remote node action failed", "node", nodeNum, "action", action, "err", err)
	}
	return err
}

// RestartBluetooth power-cycles the local BlueZ adapter with the same LE
// settings MeshThing needs (LE enabled, Secure Connections off for passkey
// pairing), then reconnects to the saved node.
func (a *App) RestartBluetooth() error {
	if a.cfg.Mock {
		return errors.New("Bluetooth restart is not available in mock mode")
	}
	a.log.Info("restart bluetooth adapter requested", "adapter", a.cfg.AdapterID)
	idx := strings.TrimPrefix(a.cfg.AdapterID, "hci")
	if _, err := strconv.Atoi(idx); err != nil {
		idx = "0"
	}
	a.mu.Lock()
	prevPaused := a.paused
	a.paused = true
	cancel := a.cancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	time.Sleep(400 * time.Millisecond)
	defer func() {
		a.mu.Lock()
		a.paused = prevPaused
		a.mu.Unlock()
		a.wakeup()
	}()

	steps := [][]string{
		{"--index", idx, "power", "off"},
		{"--index", idx, "le", "on"},
		{"--index", idx, "sc", "off"},
		{"--index", idx, "power", "on"},
	}
	for _, args := range steps {
		ctx, c := context.WithTimeout(context.Background(), 4*time.Second)
		out, err := exec.CommandContext(ctx, "btmgmt", args...).CombinedOutput()
		c()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg != "" {
				return fmt.Errorf("btmgmt %s: %v (%s)", strings.Join(args, " "), err, msg)
			}
			return fmt.Errorf("btmgmt %s: %w", strings.Join(args, " "), err)
		}
		time.Sleep(150 * time.Millisecond)
	}
	return nil
}

// FactoryReset clears MeshThing's local state: pairing, saved node, message
// history, display settings and UI preferences. The caller normally reboots
// afterwards (the HTTP server schedules that).
func (a *App) FactoryReset() error {
	a.log.Info("factory reset requested")
	if err := a.ForgetNode(); err != nil {
		a.log.Warn("factory reset: could not forget node", "err", err)
	}
	if err := a.ClearHistory(); err != nil {
		a.log.Warn("factory reset: could not clear history", "err", err)
	}
	a.mu.Lock()
	a.prefs = defaultPrefs(a.cfg.HistoryLimit)
	a.mu.Unlock()
	if err := savePrefsFile(a.cfg.PrefsFile, a.prefs); err != nil {
		a.log.Warn("factory reset: could not reset preferences", "err", err)
	}
	if a.display != nil {
		a.display.ResetSettings()
	}
	return nil
}

// RequestNodeTool asks a mesh node for position, telemetry, or traceroute data.
func (a *App) RequestNodeTool(nodeNum uint32, tool string) (uint32, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return 0, errors.New("not connected to a Meshtastic node")
	}
	id, err := client.RequestNodeTool(nodeNum, tool)
	if err != nil {
		a.log.Warn("node tool request failed", "node", nodeNum, "tool", tool, "err", err)
	}
	return id, err
}

// UpdateNodeChannel adds, edits, or disables a Meshtastic channel.
func (a *App) UpdateNodeChannel(ctx context.Context, upd mesh.ChannelUpdate) (mesh.NodeSettingsInfo, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.NodeSettingsInfo{Reason: "Not connected to a Meshtastic node."}, errors.New("not connected to a Meshtastic node")
	}
	info, err := client.UpdateNodeChannel(ctx, upd)
	if err != nil {
		a.log.Warn("node channel update failed", "action", upd.Action, "index", upd.Index, "err", err)
	}
	return info, err
}

// RunNodeAction sends a one-shot admin action (reboot, shutdown, resets) to
// the connected node.
func (a *App) RunNodeAction(ctx context.Context, action string) error {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return errors.New("not connected to a Meshtastic node")
	}
	err := client.RunNodeAction(ctx, action)
	if err != nil {
		a.log.Warn("node action failed", "action", action, "err", err)
	}
	return err
}

// ClearThread removes one channel or direct-message conversation from history.
func (a *App) ClearThread(thread string) error {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return errors.New("not connected to a Meshtastic node")
	}
	return client.ClearThread(thread)
}

// ResendMessage retries a failed outgoing message.
func (a *App) ResendMessage(id uint32) (uint32, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return 0, errors.New("not connected to a Meshtastic node")
	}
	return client.ResendMessage(id)
}

// SendWaypoint broadcasts a waypoint on the mesh.
func (a *App) SendWaypoint(req mesh.SendWaypointRequest) (uint32, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return 0, errors.New("not connected to a Meshtastic node")
	}
	id, err := client.SendWaypoint(req)
	if err != nil {
		a.log.Warn("send waypoint failed", "err", err)
	}
	return id, err
}

// DeleteWaypoint broadcasts a waypoint deletion on the waypoint's channel.
func (a *App) DeleteWaypoint(req mesh.DeleteWaypointRequest) error {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return errors.New("not connected to a Meshtastic node")
	}
	if err := client.DeleteWaypoint(req); err != nil {
		a.log.Warn("delete waypoint failed", "err", err)
		return err
	}
	return nil
}

// ShareChannels returns the Meshtastic channel share URL and channel names.
func (a *App) ShareChannels() (mesh.ChannelShareInfo, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.ChannelShareInfo{}, errors.New("not connected to a Meshtastic node")
	}
	return client.ShareChannels()
}

// ShareChannel returns a single-channel Meshtastic share URL and channel name.
func (a *App) ShareChannel(index int32) (mesh.ChannelShareInfo, error) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.ChannelShareInfo{}, errors.New("not connected to a Meshtastic node")
	}
	return client.ShareChannel(index)
}
