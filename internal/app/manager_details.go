package app

import (
	hw "graphicsmanager.local/community/internal/adapters/outbound/hardware"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type cpuCounters struct{ Total, Idle uint64 }

func parseCPUStats(value string) cpuCounters {
	fields := strings.Fields(strings.SplitN(value, "\n", 2)[0])
	if len(fields) < 5 || fields[0] != "cpu" {
		return cpuCounters{}
	}
	var out cpuCounters
	for i, field := range fields[1:] {
		if i >= 8 {
			break
		}
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return cpuCounters{}
		}
		out.Total += n
		if i == 3 || i == 4 {
			out.Idle += n
		}
	}
	return out
}
func numberAt(paths ...string) *float64 {
	for _, p := range paths {
		if v, e := strconv.ParseFloat(read(p), 64); e == nil && v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			return &v
		}
	}
	return nil
}
func scaled(v *float64, factor float64) *float64 {
	if v == nil {
		return nil
	}
	n := *v / factor
	return &n
}
func gpuClock(device string) *float64 {
	paths := glob(device + "/tile*/gt*/freq0/act_freq")
	paths = append(paths, glob(device+"/gt/gt*/freq0/act_freq")...)
	paths = append(paths, glob(device+"/drm/card*/gt/gt*/freq0/act_freq")...)
	paths = append(paths, glob(device+"/drm/card*/gt/gt*/rps_act_freq_mhz")...)
	paths = append(paths, glob(device+"/drm/card*/gt_act_freq_mhz")...)
	return numberAt(paths...)
}
func gpuDetails(g *GPU, device string) {
	g.Vendor = read(device + "/vendor")
	g.Revision = read(device + "/revision")
	g.Subsystem = read(device + "/subsystem_device")
	g.SubsystemVendor = read(device + "/subsystem_vendor")
	g.Clock = gpuClock(device)

	if g.Driver == "xe" {
		if m, e := hw.ReadXeMemory(g.Node); e == nil {
			g.Kind = "Dedicados"
			g.VRAM = gib(m.Total)
			if sample, ok := hw.ReadMemorySample().Devices[g.PCI]; ok && sample.Total == m.Total {
				m.Used = sample.Used
				g.VRAMUsed = gib(m.Used)
				if f, ok := m.Free(); ok {
					g.VRAMFree = gib(f)
				}
			} else if hw.CanReadXeUsage() {
				g.VRAMUsed = gib(m.Used)
				if f, ok := m.Free(); ok {
					g.VRAMFree = gib(f)
				}
			}
			return
		}
	}
	if v := numberAt(device + "/mem_info_vram_total"); v != nil && *v > 0 {
		g.Kind = "Dedicados"
		g.VRAM = strconv.FormatFloat(*v/(1<<30), 'f', 1, 64) + " GiB"
		if u := numberAt(device + "/mem_info_vram_used"); u != nil && *u <= *v {
			g.VRAMUsed = gib(uint64(*u))
			g.VRAMFree = gib(uint64(*v - *u))
		}
	}
}

func gib(n uint64) string { return strconv.FormatFloat(float64(n)/(1<<30), 'f', 1, 64) + " GiB" }

type gpuMetrics struct {
	Clock, Power, Voltage, Temperature, Memory, MemoryFree, Fan, Utilization, SessionBusy, SessionRender *float64
	PowerSource                                                                                          string
	XeMemoryUnavailable                                                                                  bool
}
type metricsReport struct {
	CPU  cpuCounters
	GPUs map[string]gpuMetrics
}

func currentMetrics() metricsReport {
	sample := hw.ReadMemorySample()
	session := currentSessionMetrics()
	now := time.Now()
	result := metricsReport{CPU: parseCPUStats(read("/proc/stat")), GPUs: map[string]gpuMetrics{}}
	for _, p := range glob("/sys/class/drm/renderD*") {
		d := filepath.Join(p, "device")
		if read(d+"/vendor") != "0x8086" {
			continue
		}
		real, e := filepath.EvalSymlinks(d)
		if e != nil {
			continue
		}
		g := gpuMetrics{Clock: gpuClock(d), Memory: scaled(numberAt(d+"/mem_info_vram_used"), 1<<30), Utilization: numberAt(d + "/gpu_busy_percent")}
		if v, ok := session[filepath.Base(real)]; ok {
			g.SessionBusy = v.busiest
			g.SessionRender = v.render
		}
		if total := numberAt(d + "/mem_info_vram_total"); total != nil && g.Memory != nil && *g.Memory <= *total/(1<<30) {
			n := *total/(1<<30) - *g.Memory
			g.MemoryFree = &n
		}
		if g.Utilization != nil && *g.Utilization > 100 {
			g.Utilization = nil
		}
		if driver, _ := filepath.EvalSymlinks(d + "/driver"); filepath.Base(driver) == "xe" {
			if m, ok := sample.Devices[filepath.Base(real)]; ok {
				n := float64(m.Used) / (1 << 30)
				g.Memory = &n
				if free, ok := m.Free(); ok {
					v := float64(free) / (1 << 30)
					g.MemoryFree = &v
				}
			} else if m, e := hw.ReadXeMemory("/dev/dri/" + filepath.Base(p)); e == nil && hw.CanReadXeUsage() {
				n := float64(m.Used) / (1 << 30)
				g.Memory = &n
				if free, ok := m.Free(); ok {
					v := float64(free) / (1 << 30)
					g.MemoryFree = &v
				}
			}
		}
		if driver, _ := filepath.EvalSymlinks(d + "/driver"); filepath.Base(driver) == "xe" && g.Memory == nil {
			g.XeMemoryUnavailable = true
		}
		for _, h := range glob(d + "/hwmon/hwmon*") {
			if g.Power == nil {
				g.Power = scaled(numberAt(h+"/power1_average", h+"/power1_input"), 1e6)
				if g.Power != nil {
					g.PowerSource = "hwmon"
				} else if g.Power = energyPower(h, now); g.Power != nil {
					g.PowerSource = "energy"
				}
			}
			if g.Voltage == nil {
				g.Voltage = gpuVoltage(h)
			}
			if g.Fan == nil {
				g.Fan = numberAt(glob(h + "/fan*_input")...)
			}
			if g.Temperature == nil {
				g.Temperature = gpuTemperature(h)
			}
		}
		result.GPUs[filepath.Base(real)] = g
	}
	return result
}

type legalDocument struct{ Name, Homepage, License, Text string }

func readNotice(path string) string {
	info, e := os.Stat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
		return ""
	}
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	s, e := f.Stat()
	if e != nil || !s.Mode().IsRegular() || s.Size() > 2<<20 {
		return ""
	}
	b, e := io.ReadAll(io.LimitReader(f, 2<<20))
	if e != nil {
		return ""
	}
	return string(b)
}
func legalDocuments(docRoot, systemRoot string) map[string][]legalDocument {
	result := map[string][]legalDocument{"project": {}, "third-party": {}, "drivers": {}}
	add := func(group, name, url, license, path string) {
		if content := readNotice(path); content != "" {
			result[group] = append(result[group], legalDocument{name, url, license, content})
		}
	}
	add("project", "Linux Graphics Assistant", "", "Apache-2.0", filepath.Join(docRoot, "LICENSE"))
	add("project", "Términos y condiciones", "", "", filepath.Join(docRoot, "terms-of-use.md"))
	add("project", "NOTICE", "", "", filepath.Join(docRoot, "NOTICE"))
	for _, p := range []struct{ group, name, url, pkg string }{
		{"drivers", "Mesa", "https://mesa3d.org/", "libgl1-mesa-dri"}, {"third-party", "Vulkan Loader", "https://github.com/KhronosGroup/Vulkan-Loader", "libvulkan1"}, {"drivers", "Intel Media Driver", "https://github.com/intel/media-driver", "intel-media-va-driver-non-free"}, {"drivers", "Intel Media Driver", "https://github.com/intel/media-driver", "intel-media-va-driver"}, {"drivers", "Intel Compute Runtime", "https://github.com/intel/compute-runtime", "intel-opencl-icd"}, {"drivers", "Intel Level Zero GPU", "https://github.com/intel/compute-runtime", "libze-intel-gpu1"}, {"drivers", "Intel Graphics Compiler", "https://github.com/intel/intel-graphics-compiler", "intel-igc-core-2"}, {"drivers", "Intel Graphics Compiler OpenCL", "https://github.com/intel/intel-graphics-compiler", "intel-igc-opencl-2"}, {"drivers", "Intel offline compiler", "https://github.com/intel/compute-runtime", "intel-ocloc"}, {"third-party", "Intel GmmLib", "https://github.com/intel/gmmlib", "libigdgmm12"}, {"third-party", "OpenCL ICD Loader", "https://github.com/OCL-dev/ocl-icd", "ocl-icd-libopencl1"}, {"third-party", "Level Zero", "https://github.com/oneapi-src/level-zero", "libze1"}, {"third-party", "LibVA", "https://github.com/intel/libva", "libva2"}, {"third-party", "libdrm", "https://gitlab.freedesktop.org/mesa/drm", "libdrm2"}, {"third-party", "libdrm Intel", "https://gitlab.freedesktop.org/mesa/drm", "libdrm-intel1"}, {"third-party", "GLVND", "https://github.com/NVIDIA/libglvnd", "libglvnd0"}, {"drivers", "Intel Microcode", "https://github.com/intel/Intel-Linux-Processor-Microcode-Data-Files", "intel-microcode"}, {"drivers", "Firmware Intel", "https://gitlab.com/kernel-firmware/linux-firmware", "firmware-intel-graphics"},
	} {
		add(p.group, p.name+" ("+p.pkg+")", p.url, "Original package copyright / licenses", filepath.Join(systemRoot, p.pkg, "copyright"))
	}
	for _, p := range []struct{ name, url, path string }{{"Intel Compute Runtime", "https://github.com/intel/compute-runtime", compute}, {"Intel Media Driver", "https://github.com/intel/media-driver", media}} {
		root := filepath.Join(p.path, "licenses")
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, e error) error {
			if e == nil && entry.Type().IsRegular() {
				rel, _ := filepath.Rel(root, path)
				add("drivers", p.name+" / "+rel, p.url, "Original notice", path)
			}
			return nil
		})
	}
	add("third-party", "Level Zero Loader local", "https://github.com/oneapi-src/level-zero/releases/tag/v1.36.0", "Original package copyright / licenses", filepath.Join(home, ".local/opt/intel-level-zero/1.36.0/usr/share/doc/libze1/copyright"))
	return result
}
