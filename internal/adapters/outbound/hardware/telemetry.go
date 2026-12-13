package hardware

import (
	"encoding/json"
	"graphicsmanager.local/community/internal/domain/hardware"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const TelemetryFile = "/run/intel-graphics-telemetry/memory.json"

type MemorySample struct {
	At      time.Time
	Devices map[string]hardware.Memory
}

// Sample only Intel Xe render nodes, with no input from clients.
func SampleMemory() MemorySample {
	s := MemorySample{At: time.Now(), Devices: map[string]hardware.Memory{}}
	if !CanReadXeUsage() {
		return s
	}
	nodes, _ := filepath.Glob("/sys/class/drm/renderD*")
	for _, node := range nodes {
		d := filepath.Join(node, "device")
		vendor, _ := os.ReadFile(filepath.Join(d, "vendor"))
		driver, _ := filepath.EvalSymlinks(filepath.Join(d, "driver"))
		if strings.TrimSpace(string(vendor)) != "0x8086" || filepath.Base(driver) != "xe" {
			continue
		}
		pci, e := filepath.EvalSymlinks(d)
		if e != nil {
			continue
		}
		if m, e := ReadXeMemory(filepath.Join("/dev/dri", filepath.Base(node))); e == nil {
			s.Devices[filepath.Base(pci)] = m
		}
	}
	return s
}
func DecodeSample(b []byte, now time.Time) MemorySample {
	var s MemorySample
	if json.Unmarshal(b, &s) != nil || s.At.After(now.Add(time.Second)) || now.Sub(s.At) > 6*time.Second {
		return MemorySample{}
	}
	for k, m := range s.Devices {
		if _, ok := m.Free(); !ok {
			delete(s.Devices, k)
		}
	}
	return s
}
func ReadMemorySample() MemorySample {
	b, e := os.ReadFile(TelemetryFile)
	if e != nil || len(b) > 65536 {
		return MemorySample{}
	}
	return DecodeSample(b, time.Now())
}
