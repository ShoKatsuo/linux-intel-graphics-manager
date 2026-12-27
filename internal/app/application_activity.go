package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type drmEngineSample struct {
	exe     string
	engines map[string]uint64
}

func parseDRMEngines(out string) (string, map[string]uint64) {
	fields := map[string]string{}
	engines := map[string]uint64{}
	for _, line := range strings.Split(out, "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "drm-driver", "drm-pdev", "drm-client-id":
			fields[key] = val
		}
		parts := strings.Fields(val)
		if strings.HasPrefix(key, "drm-engine-") {
			if len(parts) != 2 || parts[1] != "ns" {
				continue
			}
		} else if strings.HasPrefix(key, "drm-cycles-") {
			if len(parts) != 1 {
				continue
			}
		} else {
			continue
		}
		if n, e := strconv.ParseUint(parts[0], 10, 64); e == nil {
			engines[key] = n
		}
	}
	if (fields["drm-driver"] != "xe" && fields["drm-driver"] != "i915") || fields["drm-pdev"] == "" || fields["drm-client-id"] == "" {
		return "", nil
	}
	return fields["drm-driver"] + "/" + fields["drm-pdev"] + "/" + fields["drm-client-id"], engines
}
func nativeDRMSamples() map[string]drmEngineSample {
	result := map[string]drmEngineSample{}
	ns, e := os.Readlink("/proc/self/ns/mnt")
	if e != nil {
		return result
	}
	for _, dir := range glob("/proc/[0-9]*") {
		st, e := os.Stat(dir)
		if e != nil {
			continue
		}
		owner, ok := st.Sys().(*syscall.Stat_t)
		if !ok || owner.Uid != uint32(os.Geteuid()) {
			continue
		}
		if target, e := os.Readlink(filepath.Join(dir, "ns/mnt")); e != nil || target != ns {
			continue
		}
		exe, e := os.Readlink(filepath.Join(dir, "exe"))
		if e != nil || !filepath.IsAbs(exe) {
			continue
		}
		stat := read(filepath.Join(dir, "stat"))
		end := strings.LastIndex(stat, ")")
		if end < 0 {
			continue
		}
		parts := strings.Fields(stat[end+1:])
		if len(parts) < 20 {
			continue
		}
		start := parts[19]
		for _, fd := range glob(filepath.Join(dir, "fd", "*")) {
			dest, e := os.Readlink(fd)
			if e != nil || !strings.HasPrefix(dest, "/dev/dri/renderD") {
				continue
			}
			id, engines := parseDRMEngines(read(filepath.Join(dir, "fdinfo", filepath.Base(fd))))
			if id == "" || len(engines) == 0 {
				continue
			}
			// Same DRM client can be shared across processes. Only attribute clients
			// within one process; discard ambiguous cross-process ownership.
			key := id
			sample := drmEngineSample{exe: exe + "\x00" + filepath.Base(dir) + "\x00" + start, engines: engines}
			if old, exists := result[key]; exists && old.exe != sample.exe {
				result[key] = drmEngineSample{}
				continue
			}
			result[key] = sample
		}
	}
	return result
}

type drmActivity struct{ nanos, cycles uint64 }

func (a drmActivity) active() bool { return a.nanos > 0 || a.cycles > 0 }
func measuredNativeActivity(first, second map[string]drmEngineSample) map[string]drmActivity {
	result := map[string]drmActivity{}
	for key, a := range first {
		b, ok := second[key]
		if !ok || a.exe == "" || a.exe != b.exe {
			continue
		}
		exe, _, ok := strings.Cut(a.exe, "\x00")
		if !ok {
			continue
		}
		for engine, n := range a.engines {
			if end, ok := b.engines[engine]; ok && end > n {
				delta := end - n
				r := result[exe]
				if strings.HasPrefix(engine, "drm-engine-") {
					if ^uint64(0)-r.nanos >= delta {
						r.nanos += delta
					}
				} else if strings.HasPrefix(engine, "drm-cycles-") {
					if ^uint64(0)-r.cycles >= delta {
						r.cycles += delta
					}
				}
				result[exe] = r
			}
		}
	}
	return result
}
func activityForApp(a appInstance, activity map[string]drmActivity) drmActivity {
	if a.runtime != "Sistema" || !filepath.IsAbs(a.id) {
		return drmActivity{}
	}
	real, e := filepath.EvalSymlinks(a.id)
	if e != nil {
		return drmActivity{}
	}
	if n := activity[real]; n.active() {
		return n
	}
	if a.app.probe == "chromium" && real == "/opt/google/chrome/google-chrome" {
		return activity["/opt/google/chrome/chrome"]
	}
	return drmActivity{}
}

// Associate desktop-only candidates by exact executable identity, rejecting
// ambiguous ownership (several desktop entries referencing the same process).
func desktopActivityPaths(apps []appInstance, desks []graphicsDesktop) map[string]string {
	result := map[string]string{}
	ambiguous := map[string]bool{}
	for _, d := range desks {
		if d.runtime != "Sistema" || !filepath.IsAbs(d.executablePath) {
			continue
		}
		path, e := filepath.EvalSymlinks(d.executablePath)
		if e != nil {
			continue
		}
		for _, a := range apps {
			if !appDesktopMatch(a, d) {
				continue
			}
			key := a.runtime + "\x00" + a.id
			if old, ok := result[path]; ok && old != key {
				ambiguous[path] = true
			}
			result[path] = key
		}
	}
	for path := range ambiguous {
		delete(result, path)
	}
	return result
}
func observedDesktopActivity(a appInstance, paths map[string]string, activity map[string]drmActivity) drmActivity {
	key := a.runtime + "\x00" + a.id
	var result drmActivity
	for path, owner := range paths {
		if key != owner {
			continue
		}
		n := activity[path]
		if ^uint64(0)-result.nanos >= n.nanos {
			result.nanos += n.nanos
		}
		if ^uint64(0)-result.cycles >= n.cycles {
			result.cycles += n.cycles
		}
	}
	return result
}
func sampleNativeActivity() (map[string]drmActivity, time.Duration) {
	first := nativeDRMSamples()
	if len(first) == 0 {
		return nil, 0
	}
	start := time.Now()
	time.Sleep(600 * time.Millisecond)
	second := nativeDRMSamples()
	return measuredNativeActivity(first, second), time.Since(start)
}
func activityCheck(n drmActivity, d time.Duration) HealthCheck {
	evidence := []string{fmt.Sprintf("DRM · %.2f s", d.Seconds())}
	if n.nanos > 0 {
		evidence = append(evidence, fmt.Sprintf("%.2f ms (Σ)", float64(n.nanos)/1e6))
	}
	if n.cycles > 0 {
		evidence = append(evidence, fmt.Sprintf("%d cycles (Σ)", n.cycles))
	}
	r := healthResult(healthInfo, "Se observó actividad real en motores GPU durante el muestreo. No es una prueba de rendimiento ni de renderizado.", strings.Join(evidence, " · "))
	r.Name = "Actividad GPU observada"
	return r
}
