package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"meshthing/internal/bus"
)

func TestStorageSummaryAndHistoryPersistence(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Mock: true, SettingsFile: filepath.Join(dir, "settings.json")}
	a := New(cfg, bus.New(), testLogger())

	info := a.Settings()
	if info.StorageSummary == nil {
		t.Fatal("Settings().StorageSummary is nil")
	}
	sum := *info.StorageSummary
	if sum.TotalBytes == 0 || sum.UsedBytes > sum.TotalBytes || sum.FreeBytes > sum.TotalBytes || sum.UsedPercent < 0 || sum.UsedPercent > 100 {
		t.Fatalf("invalid storage summary: %+v", sum)
	}
	if len(info.StorageHistory) != 0 {
		t.Fatalf("fresh app history = %+v, want empty", info.StorageHistory)
	}

	now := time.Now().Truncate(time.Second)
	a.recordStorageSample(now.Add(-35*24*time.Hour), true)
	a.recordStorageSample(now.Add(-29*24*time.Hour), true)
	a.recordStorageSample(now.Add(-2*time.Hour), true)
	a.recordStorageSample(now, true)
	hist := a.storageHistorySnapshot()
	if len(hist) != 3 {
		t.Fatalf("history length = %d, want 3 (old sample pruned): %+v", len(hist), hist)
	}
	for i := 1; i < len(hist); i++ {
		if hist[i].Time <= hist[i-1].Time {
			t.Fatalf("history not sorted ascending: %+v", hist)
		}
	}
	path := filepath.Join(dir, storageHistoryFilename)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("history file not persisted: %v", err)
	}

	reloaded := New(cfg, bus.New(), testLogger())
	info2 := reloaded.Settings()
	if len(info2.StorageHistory) != 3 {
		t.Fatalf("reloaded history length = %d, want 3", len(info2.StorageHistory))
	}
	if info2.StorageSummary == nil || info2.StorageSummary.TotalBytes != sum.TotalBytes {
		t.Fatalf("reloaded summary = %+v, want %+v", info2.StorageSummary, sum)
	}

	// A later sample prunes samples beyond the retention window.
	reloaded.recordStorageSample(now.Add(2*24*time.Hour), true)
	hist = reloaded.storageHistorySnapshot()
	if len(hist) != 3 {
		t.Fatalf("history after later sample = %d, want 3: %+v", len(hist), hist)
	}
	if hist[0].Time != now.Add(-2*time.Hour).Unix() {
		t.Fatalf("oldest retained sample = %d, want %d", hist[0].Time, now.Add(-2*time.Hour).Unix())
	}

	// Repeated calls inside the sampling interval do not add duplicates.
	reloaded.recordStorageSample(now.Add(2*24*time.Hour+time.Minute), false)
	if got := len(reloaded.storageHistorySnapshot()); got != 3 {
		t.Fatalf("early sample changed history length to %d, want 3", got)
	}
}
