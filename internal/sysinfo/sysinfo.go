// Package sysinfo samples lightweight host health statistics for the Settings
// page (CPU, memory, load average and a thermal sensor when available).
package sysinfo

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Stats is one snapshot of host resource usage.
type Stats struct {
	CPUPercent    float64  `json:"cpu_percent"`
	MemoryPercent float64  `json:"memory_percent"`
	MemoryUsedMB  int64    `json:"memory_used_mb"`
	MemoryTotalMB int64    `json:"memory_total_mb"`
	Load1         float64  `json:"load1"`
	TemperatureC  *float64 `json:"temperature_c,omitempty"`
}

type cpuTimes struct {
	total uint64
	idle  uint64
}

// Sampler keeps the previous CPU counters so successive Sample calls produce
// an interval CPU percentage.
type Sampler struct {
	mu   sync.Mutex
	root string
	prev cpuTimes
	has  bool
}

// NewSampler creates a sampler reading from the real /proc and /sys.
func NewSampler() *Sampler { return &Sampler{} }

// Sample collects a fresh statistics snapshot.
func (s *Sampler) Sample() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sampleRoot(s.root, s)
}

func sampleRoot(root string, state *Sampler) Stats {
	var st Stats
	prefix := root
	if prefix == "" {
		prefix = "/"
	}
	if ct, err := readCPU(filepath.Join(prefix, "proc/stat")); err == nil {
		if state.has && ct.total > state.prev.total {
			dt := ct.total - state.prev.total
			di := uint64(0)
			if ct.idle >= state.prev.idle {
				di = ct.idle - state.prev.idle
			}
			if dt > 0 {
				st.CPUPercent = round2(float64(dt-di) * 100 / float64(dt))
			}
		} else if ct.total > 0 {
			st.CPUPercent = round2(float64(ct.total-ct.idle) * 100 / float64(ct.total))
		}
		state.prev = ct
		state.has = true
	}
	if used, total, ok := readMem(filepath.Join(prefix, "proc/meminfo")); ok {
		st.MemoryTotalMB = total
		st.MemoryUsedMB = used
		if total > 0 {
			st.MemoryPercent = round2(float64(used) * 100 / float64(total))
		}
	}
	if v, err := os.ReadFile(filepath.Join(prefix, "proc/loadavg")); err == nil {
		fields := strings.Fields(string(v))
		if len(fields) > 0 {
			if f, err := strconv.ParseFloat(fields[0], 64); err == nil {
				st.Load1 = round2(f)
			}
		}
	}
	st.TemperatureC = readTemperature(filepath.Join(prefix, "sys/class/thermal"), filepath.Join(prefix, "sys/class/hwmon"))
	return st
}

func readCPU(path string) (cpuTimes, error) {
	f, err := os.Open(path)
	if err != nil {
		return cpuTimes{}, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		return parseCPUStat(line), nil
	}
	if err := sc.Err(); err != nil {
		return cpuTimes{}, err
	}
	return cpuTimes{}, os.ErrNotExist
}

func parseCPUStat(line string) cpuTimes {
	fields := strings.Fields(line)
	var t cpuTimes
	// user nice system idle iowait irq softirq steal; ignore guest fields.
	for i := 1; i < len(fields) && i <= 8; i++ {
		v, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			continue
		}
		t.total += v
		if i == 4 || i == 5 { // idle + iowait
			t.idle += v
		}
	}
	return t
}

func readMem(path string) (usedMB, totalMB int64, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	vals := map[string]int64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		v, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch key {
		case "MemTotal", "MemAvailable", "MemFree", "Buffers", "Cached", "SReclaimable":
			vals[key] = v
		}
	}
	total := vals["MemTotal"]
	if total <= 0 {
		return 0, 0, false
	}
	avail, hasAvail := vals["MemAvailable"]
	if !hasAvail {
		avail = vals["MemFree"] + vals["Buffers"] + vals["Cached"] + vals["SReclaimable"]
	}
	if avail < 0 {
		avail = 0
	}
	if avail > total {
		avail = total
	}
	return (total - avail) / 1024, total / 1024, true
}

func readTemperature(thermalDir, hwmonDir string) *float64 {
	paths, _ := filepath.Glob(filepath.Join(thermalDir, "thermal_zone*", "temp"))
	sort.Strings(paths)
	if len(paths) == 0 {
		paths, _ = filepath.Glob(filepath.Join(hwmonDir, "hwmon*", "temp1_input"))
		sort.Strings(paths)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		if err != nil {
			continue
		}
		if v > 1000 {
			v /= 1000
		}
		if v > -40 && v < 150 {
			v = round1(v)
			return &v
		}
	}
	return nil
}

func round1(v float64) float64 { return float64(int(v*10+0.5)) / 10 }
func round2(v float64) float64 { return float64(int(v*100+0.5)) / 100 }
