package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCPUStat(t *testing.T) {
	ct := parseCPUStat("cpu  100 20 30 850 10 2 3 5 40 50")
	if ct.total != 1020 {
		t.Errorf("total = %d, want 1020", ct.total)
	}
	if ct.idle != 860 {
		t.Errorf("idle = %d, want 860", ct.idle)
	}
}

func TestSampleRoot(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"proc", "sys/class/thermal/thermal_zone0"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("proc/stat", "cpu  100 0 0 900 0 0 0 0\n")
	write("proc/meminfo", "MemTotal: 1000000 kB\nMemAvailable: 250000 kB\n")
	write("proc/loadavg", "0.42 0.20 0.10 1/100 123\n")
	write("sys/class/thermal/thermal_zone0/temp", "45200\n")
	st := &Sampler{root: root}
	first := st.Sample()
	if first.CPUPercent != 10 {
		t.Errorf("first cpu = %v, want 10", first.CPUPercent)
	}
	if first.MemoryPercent != 75 || first.MemoryUsedMB != 732 || first.MemoryTotalMB != 976 {
		t.Errorf("memory = %+v", first)
	}
	if first.Load1 != 0.42 {
		t.Errorf("load1 = %v", first.Load1)
	}
	if first.TemperatureC == nil || *first.TemperatureC != 45.2 {
		t.Errorf("temperature = %v", first.TemperatureC)
	}
	// Second sample: 100 more busy ticks and 100 more idle ticks -> 50% CPU.
	write("proc/stat", "cpu  200 0 0 1000 0 0 0 0\n")
	second := st.Sample()
	if second.CPUPercent != 50 {
		t.Errorf("second cpu = %v, want 50", second.CPUPercent)
	}
}

func TestMissingProcReturnsZero(t *testing.T) {
	st := (&Sampler{root: t.TempDir()}).Sample()
	if st.CPUPercent != 0 || st.MemoryPercent != 0 || st.TemperatureC != nil {
		t.Errorf("stats for empty root = %+v", st)
	}
}
