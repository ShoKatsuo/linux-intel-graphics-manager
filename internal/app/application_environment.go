package app

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// Application evidence is tied to an exact executable or a verified package
// identity. Opening a DRM descriptor does not prove hardware rendering.
type appLiveGraphics struct {
	activeEngines               map[string]bool
	running, access, comparable bool
	libraries                   string
	clients                     map[string]drmEngineSample
	activity                    drmActivity
	interval                    time.Duration
}

func applicationKey(a appInstance) string { return a.runtime + "\x00" + a.id }
func installedPackageID(id string) bool {
	return iconNamePattern.MatchString(id) && strings.Contains(id, ".") && !strings.HasPrefix(id, "-")
}
func packageExecutable(exe, id string) bool {
	return installedPackageID(id) && strings.HasPrefix(exe, "/opt/apps/"+id+"/files/")
}
func flatpakInstanceID(text string) string {
	section := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = line
		}
		if section == "[Application]" && strings.HasPrefix(line, "name=") {
			id := strings.TrimPrefix(line, "name=")
			if installedPackageID(id) {
				return id
			}
		}
	}
	return ""
}
func liveLibraries(text string) string {
	found := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 || !strings.HasPrefix(f[5], "/") {
			continue
		}
		name := filepath.Base(f[5])
		for _, p := range []struct{ prefix, label string }{{"libEGL.so", "EGL"}, {"libGLX.so", "GLX"}, {"libGL.so", "OpenGL"}, {"libvulkan.so", "Vulkan"}, {"libva.so", "VA-API"}, {"iHD_drv_video.so", "Intel Media"}, {"libOpenCL.so", "OpenCL"}, {"libze_loader.so", "Level Zero"}, {"libvulkan_intel.so", "Intel Vulkan"}, {"iris_dri.so", "Mesa Iris"}} {
			if strings.HasPrefix(name, p.prefix) {
				found[p.label] = true
			}
		}
	}
	var labels []string
	for l := range found {
		labels = append(labels, l)
	}
	sort.Strings(labels)
	return strings.Join(labels, ", ")
}
func readApplicationGraphics(apps []appInstance, desktops []graphicsDesktop) map[string]appLiveGraphics {
	result := map[string]appLiveGraphics{}
	native := desktopActivityPaths(apps, desktops)
	for _, a := range apps {
		if a.runtime == "Sistema" && filepath.IsAbs(a.id) {
			if p, e := filepath.EvalSymlinks(a.id); e == nil {
				native[p] = applicationKey(a)
			}
		}
	}
	// Known binary paths resolve script launchers without attributing unrelated processes.
	for _, a := range apps {
		for _, p := range knownApplicationBinaries(a) {
			if real, e := filepath.EvalSymlinks(p); e == nil {
				if old, ok := native[real]; !ok || old == applicationKey(a) {
					native[real] = applicationKey(a)
				} else {
					native[real] = ""
				}
			}
		}
	}
	// The JVM belongs to the IDE only when it is inside its discovered Toolbox tree.
	ideRoots := map[string]string{}
	for _, d := range desktops {
		if d.id != "toolbox:AI" || !filepath.IsAbs(d.executablePath) {
			continue
		}
		root := filepath.Dir(filepath.Dir(d.executablePath))
		if !underIconRoot(root, filepath.Join(home, ".local/share/JetBrains/Toolbox/apps")) {
			continue
		}
		for _, a := range apps {
			if a.runtime == "Sistema" && a.app.name == "Android Studio" {
				ideRoots[root] = applicationKey(a)
			}
		}
	}
	ns, _ := os.Readlink("/proc/self/ns/mnt")
	for _, dir := range glob("/proc/[0-9]*") {
		st, e := os.Stat(dir)
		if e != nil {
			continue
		}
		owner, ok := st.Sys().(*syscall.Stat_t)
		if !ok || owner.Uid != uint32(os.Geteuid()) {
			continue
		}
		exe, e := os.Readlink(filepath.Join(dir, "exe"))
		if e != nil || !filepath.IsAbs(exe) {
			continue
		}
		key := ""
		mount, _ := os.Readlink(filepath.Join(dir, "ns/mnt"))
		if mount == ns && ns != "" {
			key = native[exe]
			if key == "" {
				for root, k := range ideRoots {
					if underIconRoot(exe, root) {
						key = k
						break
					}
				}
			}
		} else if mount != "" {
			flat := flatpakInstanceID(read(filepath.Join(dir, "root/.flatpak-info")))
			for _, a := range apps {
				if (a.runtime == "Linglong" && packageExecutable(exe, a.id)) || (a.runtime == "Flatpak" && flat == a.id && flat != "") {
					key = applicationKey(a)
					break
				}
			}
		}
		if key == "" {
			continue
		}
		v := result[key]
		v.running = true
		for _, fd := range glob(filepath.Join(dir, "fd/*")) {
			if target, e := os.Readlink(fd); e == nil && strings.HasPrefix(target, "/dev/dri/renderD") {
				v.access = true
				id, engines := parseDRMEngines(read(filepath.Join(dir, "fdinfo", filepath.Base(fd))))
				if start := processStart(read(filepath.Join(dir, "stat"))); id != "" && start != "" && len(engines) > 0 {
					if v.clients == nil {
						v.clients = map[string]drmEngineSample{}
					}
					sample := drmEngineSample{exe: exe + "\x00" + filepath.Base(dir) + "\x00" + start, engines: engines}
					if old, exists := v.clients[id]; exists && old.exe != sample.exe {
						v.clients[id] = drmEngineSample{}
					} else {
						v.clients[id] = sample
					}
				}
			}
		}
		if v.libraries == "" {
			v.libraries = liveLibraries(read(filepath.Join(dir, "maps")))
		}
		result[key] = v
	}
	removeSharedApplicationClients(result)
	return result
}
func sampleApplicationGraphics(apps []appInstance, desks []graphicsDesktop) map[string]appLiveGraphics {
	first := readApplicationGraphics(apps, desks)
	if len(first) == 0 {
		return first
	}
	start := time.Now()
	time.Sleep(600 * time.Millisecond)
	second := readApplicationGraphics(apps, desks)
	duration := time.Since(start)
	for key, b := range second {
		a, ok := first[key]
		if !ok {
			continue
		}
		for _, n := range measuredNativeActivity(a.clients, b.clients) {
			if ^uint64(0)-b.activity.nanos >= n.nanos {
				b.activity.nanos += n.nanos
			}
			if ^uint64(0)-b.activity.cycles >= n.cycles {
				b.activity.cycles += n.cycles
			}
		}
		b.interval = duration
		second[key] = b
	}
	return second
}
func liveApplicationCheck(v appLiveGraphics) HealthCheck {
	r := healthResult(healthInfo, "Aplicación en ejecución. No se observó acceso directo a un dispositivo DRM en los procesos identificados.", v.libraries)
	if v.access {
		r.Detail = "Se observó un dispositivo DRM abierto por la aplicación. Las bibliotecas y el acceso no demuestran renderizado correcto."
	}
	if v.activity.active() {
		a := activityCheck(v.activity, v.interval)
		r.Detail = "Se observó actividad de motores GPU durante el muestreo. No es una certificación del renderizado de la aplicación."
		r.Evidence = strings.Trim(strings.Join([]string{r.Evidence, a.Evidence}, " · "), " ·")
	}
	r.Name = "Proceso y bibliotecas gráficas"
	return r
}

// Run only fixed read-only diagnostic commands inside an installed package;
// never execute a desktop entry or start an unknown application executable.
const runtimeGraphicsScript = `if command -v glxinfo >/dev/null 2>&1 && [ -n "${DISPLAY:-}" ]; then timeout 5 glxinfo -B 2>/dev/null || :; fi
if command -v eglinfo >/dev/null 2>&1; then timeout 5 eglinfo -B -p gbm 2>/dev/null || :; fi
if command -v vulkaninfo >/dev/null 2>&1; then timeout 5 vulkaninfo --summary 2>/dev/null || :; fi
if command -v vainfo >/dev/null 2>&1; then for node in /dev/dri/renderD*; do [ -c "$node" ] || continue; timeout 5 vainfo --display drm --device "$node" 2>&1 || :; done; fi
for node in /dev/dri/renderD*; do [ -c "$node" ] && [ -r "$node" ] && [ -w "$node" ] && printf 'IGM_RUNTIME_DRM=%s\n' "$node"; done
exit 0`

func runtimeGraphicsCommand(a appInstance, inventory map[string]map[string]bool) (string, []string, bool) {
	if !installedPackageID(a.id) || !inventory[a.runtime][a.id] {
		return "", nil, false
	}
	switch a.runtime {
	case "Linglong":
		return "ll-cli", []string{"run", a.id, "--", "/bin/sh", "-c", runtimeGraphicsScript}, true
	case "Flatpak":
		return "flatpak", []string{"run", "--command=sh", a.id, "-c", runtimeGraphicsScript}, true
	}
	return "", nil, false
}
func runtimeGraphicsResult(out string) HealthCheck {
	var evidence []string
	if strings.Contains(out, "Accelerated: yes") && strings.Contains(strings.ToLower(out), "intel") {
		evidence = append(evidence, "OpenGL")
	}
	if intelEGL(out) {
		evidence = append(evidence, "EGL")
	}
	if strings.Contains(out, "vendorID") && strings.Contains(out, "0x8086") {
		evidence = append(evidence, "Vulkan (dispositivo detectado)")
	}
	if strings.Contains(out, "va_openDriver() returns 0") && strings.Contains(out, "Intel iHD") {
		evidence = append(evidence, "VA-API (inicialización)")
	}
	if strings.Contains(out, "IGM_RUNTIME_DRM=/dev/dri/renderD") {
		evidence = append(evidence, "Acceso DRM")
	}
	if len(evidence) == 0 {
		return healthResult(healthSkip, "El entorno no expuso herramientas o evidencia gráfica verificable.", "")
	}
	return healthResult(healthInfo, "Se comprobó el entorno de esta instalación, no el renderizado de la aplicación.", strings.Join(evidence, " · "))
}
func (m *Application) healthApplicationEnvironment(a appInstance, inventory map[string]map[string]bool, live appLiveGraphics) HealthCheck {
	if live.running {
		return healthResult(healthInfo, "Aplicación en ejecución: consulta el resultado de sus procesos y bibliotecas gráficas.", "")
	}
	tool, args, ok := runtimeGraphicsCommand(a, inventory)
	if ok && has(tool) {
		ps := []string{"ps"}
		if a.runtime == "Flatpak" {
			ps = append(ps, "--columns=application")
		}
		out, e := isolatedProbe(tool, ps...)
		if e == nil && !inventoryIDs(out)[a.id] {
			out, e = isolatedProbe(tool, args...)
			if len(out) > 16384 {
				out = out[:16384]
			}
			m.log(out)
			if e == nil {
				return runtimeGraphicsResult(out)
			}
		}
		return healthResult(healthSkip, "No se pudo consultar el entorno aislado sin interferir con la aplicación.", "")
	}
	return healthResult(healthSkip, "Abre y utiliza la aplicación y repite la comprobación para observar su acceso y actividad GPU. No hay una prueba autónoma segura para esta aplicación.", "")
}

// Inspect only configuration keys related to graphics, without starting or
// modifying virtual devices, projects, or user settings.
func avdGraphicsMode(path string) string {
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 262144 {
		return ""
	}
	s := bufio.NewScanner(f)
	enabled, mode := "", ""
	for s.Scan() {
		k, v, ok := strings.Cut(s.Text(), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "hw.gpu.enabled":
			enabled = strings.ToLower(strings.TrimSpace(v))
		case "hw.gpu.mode":
			mode = strings.ToLower(strings.TrimSpace(v))
		}
	}
	if enabled == "no" || enabled == "false" {
		return "disabled"
	}
	switch mode {
	case "host", "auto", "software", "swiftshader", "swiftshader_indirect", "lavapipe", "angle", "angle_indirect", "guest":
		return mode
	}
	return "unknown"
}
func androidGraphicsConfiguration(userHome string) HealthCheck {
	root := os.Getenv("ANDROID_AVD_HOME")
	if !filepath.IsAbs(root) {
		root = filepath.Join(userHome, ".android/avd")
	}
	counts := map[string]int{}
	for _, p := range glob(filepath.Join(root, "*.avd/config.ini")) {
		if mode := avdGraphicsMode(p); mode != "" {
			counts[mode]++
		}
	}
	var values []string
	for k, n := range counts {
		values = append(values, fmt.Sprintf("%s: %d", k, n))
	}
	sort.Strings(values)
	r := healthResult(healthInfo, "Configuración gráfica de dispositivos virtuales; no se inició ningún emulador ni se verificó el renderizado.", strings.Join(values, " · "))
	if len(values) == 0 {
		r.State = healthSkip
		r.Detail = "No se encontraron dispositivos virtuales en la ubicación consultada. No se comprobó su aceleración."
	}
	r.Name = "Emulador Android · configuración gráfica"
	return r
}

// Repeated adjacent snapshots retain evidence from apps that open or close
// during the observation interval. Never infer activity from a single sample.
func observeApplicationGraphics(apps []appInstance, desks []graphicsDesktop, duration time.Duration, progress func(int)) map[string]appLiveGraphics {
	result := map[string]appLiveGraphics{}
	first := readApplicationGraphics(apps, desks)
	start := time.Now()
	deadline := start.Add(duration)
	mergeLiveSamples(result, nil, first)
	if progress != nil {
		progress(int((duration + time.Second - 1) / time.Second))
		defer progress(0)
	}
	for time.Now().Before(deadline) {
		time.Sleep(min(750*time.Millisecond, time.Until(deadline)))
		second := readApplicationGraphics(apps, desks)
		mergeLiveSamples(result, first, second)
		first = second
		if progress != nil {
			progress(max(0, int((time.Until(deadline)+time.Second-1)/time.Second)))
		}
	}
	for k, v := range result {
		v.interval = time.Since(start)
		result[k] = v
	}
	return result
}
func mergeLiveSamples(result, first, second map[string]appLiveGraphics) {
	for key, b := range second {
		v := result[key]
		v.running = v.running || b.running
		v.access = v.access || b.access
		if b.libraries != "" {
			v.libraries = b.libraries
		}
		if a, ok := first[key]; ok {
			v.comparable = v.comparable || comparableDRMClients(a.clients, b.clients)
			if v.activeEngines == nil {
				v.activeEngines = map[string]bool{}
			}
			for _, engine := range activeDRMEngines(a.clients, b.clients) {
				v.activeEngines[engine] = true
			}
			for _, n := range measuredNativeActivity(a.clients, b.clients) {
				if ^uint64(0)-v.activity.nanos >= n.nanos {
					v.activity.nanos += n.nanos
				}
				if ^uint64(0)-v.activity.cycles >= n.cycles {
					v.activity.cycles += n.cycles
				}
			}
		}
		result[key] = v
	}
}
