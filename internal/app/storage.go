package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	storageHistoryFilename   = "storage-history.json"
	storageSampleInterval    = 15 * time.Minute
	storageHistoryRetention  = 30 * 24 * time.Hour
	storageHistoryMaxSamples = 2048
)

// StorageSample is one periodic snapshot of overall device storage use.
type StorageSample struct {
	Time       int64  `json:"time"`
	UsedBytes  uint64 `json:"used_bytes"`
	TotalBytes uint64 `json:"total_bytes"`
}

// StorageSummary is the general device storage total shown on the Settings
// page (used/capacity) and used as the top-line figure in the history popup.
type StorageSummary struct {
	UsedBytes   uint64  `json:"used_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	TotalBytes  uint64  `json:"total_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type persistedStorageHistory struct {
	Samples []StorageSample `json:"samples"`
}

func storageHistoryPath(cfg Config) string {
	for _, f := range []string{cfg.SettingsFile, cfg.PrefsFile, cfg.HistoryFile, cfg.StateFile} {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		dir := filepath.Dir(f)
		if dir == "" || dir == "." {
			return ""
		}
		return filepath.Join(dir, storageHistoryFilename)
	}
	return ""
}

func loadStorageHistory(path string) []StorageSample {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var h persistedStorageHistory
	if err := json.Unmarshal(data, &h); err != nil {
		return nil
	}
	cutoff := time.Now().Add(-storageHistoryRetention).Unix()
	out := make([]StorageSample, 0, len(h.Samples))
	for _, s := range h.Samples {
		if s.Time <= 0 || s.TotalBytes == 0 || s.UsedBytes > s.TotalBytes || s.Time < cutoff {
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	if len(out) > storageHistoryMaxSamples {
		out = out[len(out)-storageHistoryMaxSamples:]
	}
	return out
}

func persistStorageHistory(path string, samples []StorageSample) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.Marshal(persistedStorageHistory{Samples: samples})
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// physicalFlashBytes returns the capacity of the Car Thing's eMMC when the
// kernel exposes it (mmcblk0), or 0 on generic machines/tests.
func physicalFlashBytes() uint64 {
	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return 0
	}
	var best uint64
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "mmcblk") || strings.Contains(name, "boot") || strings.Contains(name, "rpmb") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("/sys/block", name, "size"))
		if err != nil {
			continue
		}
		sectors, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
		if err != nil {
			continue
		}
		if n := sectors * 512; n > best {
			best = n
		}
	}
	return best
}

func summarizeStorage(parts []StoragePartition) StorageSummary {
	var used, free, total uint64
	for _, p := range parts {
		if p.TotalBytes == 0 {
			continue
		}
		used += p.UsedBytes
		free += p.FreeBytes
		total += p.TotalBytes
	}
	if total == 0 {
		return StorageSummary{}
	}
	if phys := physicalFlashBytes(); phys > total {
		// The Car Thing has several small partitions that are not useful mount
		// points (inactive system slot, boot/recovery, etc). Report the physical
		// eMMC capacity and count everything except currently available space
		// as used, so the headline matches the device's ~4 GB flash.
		total = phys
		if free > total {
			free = total
		}
		used = total - free
	}
	var pct float64
	if total > 0 {
		pct = float64(int(float64(used)*1000/float64(total)+0.5)) / 10
	}
	return StorageSummary{UsedBytes: used, FreeBytes: free, TotalBytes: total, UsedPercent: pct}
}

// storageHistoryLoop records storage samples while the daemon is running.
func (a *App) storageHistoryLoop(ctx context.Context) {
	a.recordStorageSample(time.Now(), false)
	t := time.NewTicker(storageSampleInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			a.recordStorageSample(now, true)
		}
	}
}

// recordStorageSample appends one overall storage snapshot, prunes old
// samples, and persists the compact history file. force bypasses the minimum
// interval between samples (used by tests).
func (a *App) recordStorageSample(now time.Time, force bool) {
	summary := summarizeStorage(a.storageInfo())
	if summary.TotalBytes == 0 || summary.UsedBytes > summary.TotalBytes {
		return
	}
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	if n := len(a.storageHistory); n > 0 && !force {
		last := time.Unix(a.storageHistory[n-1].Time, 0)
		if age := now.Sub(last); age >= 0 && age < storageSampleInterval {
			return
		}
	}
	cutoff := now.Add(-storageHistoryRetention).Unix()
	kept := a.storageHistory[:0]
	for _, s := range a.storageHistory {
		if s.Time >= cutoff && s.Time <= now.Unix() {
			kept = append(kept, s)
		}
	}
	a.storageHistory = kept
	sample := StorageSample{Time: now.Unix(), UsedBytes: summary.UsedBytes, TotalBytes: summary.TotalBytes}
	if n := len(a.storageHistory); n > 0 {
		last := a.storageHistory[n-1]
		if now.Sub(time.Unix(last.Time, 0)) < 30*time.Second {
			a.storageHistory[n-1] = sample
		} else {
			a.storageHistory = append(a.storageHistory, sample)
		}
	} else {
		a.storageHistory = append(a.storageHistory, sample)
	}
	if len(a.storageHistory) > storageHistoryMaxSamples {
		a.storageHistory = a.storageHistory[len(a.storageHistory)-storageHistoryMaxSamples:]
	}
	if err := persistStorageHistory(a.storageHistoryPath, a.storageHistory); err != nil {
		a.log.Warn("could not persist storage history", "path", a.storageHistoryPath, "err", err)
	}
}

func (a *App) storageHistorySnapshot() []StorageSample {
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	if len(a.storageHistory) == 0 {
		return nil
	}
	out := make([]StorageSample, len(a.storageHistory))
	copy(out, a.storageHistory)
	return out
}
