package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// Only registered probes may launch an application. Inventory is not proof of acceleration.
type graphicsApp struct {
	name                            string
	native, linglong, flatpak, snap []string
	probe                           string
}

var graphicsApps = []graphicsApp{
	{"Blender", []string{"blender"}, []string{"org.blender", "org.blender.Blender"}, []string{"org.blender.Blender"}, []string{"blender"}, "blender"},
	{"FFmpeg", []string{"ffmpeg"}, nil, nil, nil, "ffmpeg"},
	{"OBS Studio", []string{"obs"}, []string{"com.obsproject.Studio"}, []string{"com.obsproject.Studio"}, []string{"obs-studio"}, ""},
	{"Kdenlive", []string{"kdenlive"}, []string{"org.kde.kdenlive"}, []string{"org.kde.kdenlive"}, []string{"kdenlive"}, ""},
	{"VLC", []string{"vlc"}, []string{"org.videolan.VLC"}, []string{"org.videolan.VLC"}, []string{"vlc"}, ""},
	{"mpv", []string{"mpv"}, []string{"io.mpv.Mpv"}, []string{"io.mpv.Mpv"}, []string{"mpv"}, "mpv"},
	{"Steam", []string{"steam"}, []string{"com.valvesoftware.Steam"}, []string{"com.valvesoftware.Steam"}, []string{"steam"}, ""},
	{"Firefox", []string{"firefox", "firefox-esr"}, []string{"org.mozilla.firefox", "org.mozilla.Firefox", "com.mozilla.firefox", "org.mozilla.firefox-nal"}, []string{"org.mozilla.firefox"}, []string{"firefox"}, "firefox"},
	{"Chromium", []string{"chromium", "chromium-browser"}, []string{"org.chromium.Chromium"}, []string{"org.chromium.Chromium"}, []string{"chromium"}, "chromium"},
	{"Google Chrome", []string{"google-chrome", "google-chrome-stable"}, []string{"cn.google.chrome", "com.google.Chrome"}, []string{"com.google.Chrome"}, nil, "chromium"},
	{"Godot", []string{"godot", "godot4", "godot3"}, []string{"org.godotengine.Godot"}, []string{"org.godotengine.Godot"}, []string{"godot-4", "godot"}, ""},
	{"Krita", []string{"krita"}, []string{"org.kde.krita"}, []string{"org.kde.krita"}, []string{"krita"}, ""},
	{"GIMP", []string{"gimp"}, []string{"org.gimp.GIMP"}, []string{"org.gimp.GIMP"}, []string{"gimp"}, ""},
	{"Inkscape", []string{"inkscape"}, []string{"org.inkscape.Inkscape", "org.inkscape.inkscape", "io.github.inkscape"}, []string{"org.inkscape.Inkscape"}, []string{"inkscape"}, "vector"},
	{"Android Studio", []string{"android-studio", "jetbrains-studio", "jetbrains-android-studio"}, []string{"cn.androidgoogle.studio", "com.google.AndroidStudio"}, []string{"com.google.AndroidStudio"}, []string{"android-studio"}, ""},
	{"Deepin Browser", []string{"deepin-browser", "dde-browser"}, []string{"org.deepin.browser", "com.deepin.browser"}, nil, nil, "chromium"},
	{"ONLYOFFICE", []string{"desktopeditors", "onlyoffice-desktopeditors"}, []string{"org.onlyoffice.desktopeditors", "com.onlyoffice.desktopeditors"}, []string{"org.onlyoffice.desktopeditors"}, []string{"onlyoffice-desktopeditors"}, ""},
	{"AnyDesk", []string{"anydesk"}, []string{"com.anydesk.Anydesk", "com.anydesk.AnyDesk"}, []string{"com.anydesk.Anydesk"}, []string{"anydesk"}, ""},
}

type appRuntime struct {
	name, tool string
	args       []string
}

var graphicsAppRuntimes = []appRuntime{
	{"Linglong", "ll-cli", []string{"list"}},
	{"Flatpak", "flatpak", []string{"list", "--app", "--columns=application"}},
	{"Snap", "snap", []string{"list"}},
}

type appInstance struct {
	app         graphicsApp
	runtime, id string
	direct      bool
}

func inventoryIDs(out string) map[string]bool {
	ids := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			ids[fields[0]] = true
		}
	}
	return ids
}

// Testable discovery: match exact known IDs, not partial names or arbitrary commands.
func discoverGraphicsApps(inventory map[string]map[string]bool, lookup func(string) (string, bool, bool)) []appInstance {
	var found []appInstance
	for _, a := range graphicsApps {
		isolated := false
		for _, r := range []struct {
			name string
			ids  []string
		}{{"Linglong", a.linglong}, {"Flatpak", a.flatpak}, {"Snap", a.snap}} {
			for _, id := range r.ids {
				if inventory[r.name][id] {
					found = append(found, appInstance{a, r.name, id, false})
					isolated = true
				}
			}
		}
		for _, command := range a.native {
			if path, present, direct := lookup(command); present {
				// A launcher script can point at a store package. Avoid duplicate or mislabelled checks.
				if direct || !isolated {
					found = append(found, appInstance{a, "Sistema", path, direct})
				}
				break
			}
		}
	}
	return found
}

func graphicsAppLookup(command string) (string, bool, bool) {
	p, e := exec.LookPath(command)
	if e != nil {
		return "", false, false
	}
	p, e = filepath.Abs(p)
	if e != nil {
		return "", false, false
	}
	real, e := filepath.EvalSymlinks(p)
	if e != nil {
		return p, true, false
	}
	// Snap/Flatpak exports are launchers even when the executable itself is ELF.
	if strings.HasPrefix(p, "/snap/") || strings.HasPrefix(real, "/snap/") || filepath.Base(real) == "snap" || filepath.Base(real) == "flatpak" || filepath.Base(real) == "ll-cli" {
		return p, true, false
	}
	info, e := os.Stat(real)
	if e != nil || !info.Mode().IsRegular() {
		return p, true, false
	}
	f, e := os.Open(real)
	if e != nil {
		return p, true, false
	}
	defer f.Close()
	var magic [4]byte
	_, e = io.ReadFull(f, magic[:])
	return p, true, e == nil && string(magic[:]) == "\x7fELF"
}

// Observe only our own readable processes; an open DRM render node is evidence of
// access, not evidence of a successful render or current engine utilization.
func observedGraphicsProcesses() []string {
	result := map[string]bool{}
	for _, dir := range glob("/proc/[0-9]*") {
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		owner, ok := info.Sys().(*syscall.Stat_t)
		if !ok || owner.Uid != uint32(os.Geteuid()) {
			continue
		}
		comm := read(filepath.Join(dir, "comm"))
		if comm == "" {
			continue
		}
		for _, f := range glob(filepath.Join(dir, "fd", "*")) {
			dest, e := os.Readlink(f)
			if e == nil && strings.HasPrefix(dest, "/dev/dri/renderD") {
				result[comm] = true
				break
			}
		}
	}
	names := make([]string, 0, len(result))
	for name := range result {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func blenderAppCommand(a appInstance) (string, []string, bool) {
	args := []string{"-b", "--factory-startup", "--disable-autoexec", "--python-exit-code", "9", "--python-expr", blenderOneAPITest}
	switch a.runtime {
	case "Sistema":
		if a.direct {
			return a.id, args, true
		}
	case "Linglong":
		if a.id == linglongBlender {
			return "ll-cli", append([]string{"run", a.id, "--", "/opt/apps/org.blender/files/bin/blender/blender"}, args...), true
		}
	case "Flatpak":
		if a.id == "org.blender.Blender" {
			return "flatpak", append([]string{"run", a.id}, args...), true
		}
	case "Snap":
		if a.id == "blender" {
			return "snap", append([]string{"run", a.id}, args...), true
		}
	}
	return "", nil, false
}

func (m *Application) healthBlenderApp(a appInstance) HealthCheck {
	if _, ok := accessibleMediaGPU(); !ok {
		return healthResult(healthSkip, "No hay una GPU Intel accesible para esta prueba.", "")
	}
	tool, args, ok := blenderAppCommand(a)
	if !ok {
		return healthResult(healthSkip, "Se detectó la aplicación, pero su formato de instalación todavía no tiene una prueba compatible.", "")
	}
	// Do not start a second session inside a running application sandbox.
	if !has("pgrep") {
		return healthToolMissing("pgrep")
	}
	out, e := capture("", baseEnv(), "pgrep", "-x", "blender")
	if e == nil || strings.TrimSpace(out) != "" {
		return healthResult(healthSkip, "Cierra la aplicación para realizar su prueba sin interferir con tu trabajo.", "")
	}
	if ee, ok := e.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		return healthResult(healthSkip, "No se pudo comprobar si la aplicación está abierta.", "")
	}
	if a.runtime == "Linglong" || a.runtime == "Flatpak" {
		args := []string{"ps"}
		if a.runtime == "Flatpak" {
			args = append(args, "--columns=application")
		}
		running, err := m.healthCommand(baseEnv(), tool, args...)
		if err != nil || strings.Contains(running, a.id) {
			return healthResult(healthSkip, "No se pudo confirmar que la aplicación aislada esté cerrada.", "")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	c := exec.CommandContext(ctx, tool, args...)
	c.Env = baseEnv()
	b, err := c.CombinedOutput()
	m.log(string(b))
	if !rtasProbePassed(b, err) {
		return healthResult(healthFail, "La aplicación no completó el render de prueba con oneAPI y ray tracing.", "Cycles / oneAPI / RTAS")
	}
	return healthResult(healthPass, "La aplicación completó un render usando exclusivamente la GPU Intel y ray tracing.", "Cycles / oneAPI / RTAS · 64 × 64")
}

func (m *Application) healthFFmpegApp(a appInstance) HealthCheck {
	g, ok := accessibleMediaGPU()
	if !ok {
		return healthResult(healthSkip, "No hay una GPU Intel accesible para esta prueba.", "")
	}
	if !a.direct || a.runtime != "Sistema" {
		return healthResult(healthSkip, "Se detectó la aplicación, pero su formato de instalación todavía no tiene una prueba compatible.", "")
	}
	return m.healthFFmpegScope(a.id, g.Node, baseEnv(), "Sistema")
}

func ffmpegFailure(out string) string {
	lower := strings.ToLower(out)
	switch {
	case strings.Contains(lower, "unknown encoder") || strings.Contains(lower, "encoder not found"):
		return "FFmpeg no dispone del codificador H.264 VA-API."
	case strings.Contains(lower, "permission denied"):
		return "No se pudo acceder al dispositivo o a sus bibliotecas por permisos."
	case strings.Contains(lower, "vaapi") && (strings.Contains(lower, "device creation failed") || strings.Contains(lower, "failed to initialise") || strings.Contains(lower, "failed to initialize") || strings.Contains(lower, "no va display")):
		return "No se pudo inicializar el controlador de vídeo VA-API."
	case strings.Contains(lower, "not found") || strings.Contains(lower, "undefined symbol") || strings.Contains(lower, "cannot open shared object"):
		return "No se pudo cargar una dependencia necesaria para la prueba de vídeo."
	default:
		return "No se completó la codificación H.264 por hardware. Consulta los detalles técnicos."
	}
}
func (m *Application) healthFFmpegScope(tool, node string, env []string, scope string) HealthCheck {
	out, e := m.healthCommand(env, tool, "-nostdin", "-hide_banner", "-nostats", "-progress", "pipe:1", "-xerror", "-vaapi_device", node, "-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=30", "-frames:v", "12", "-vf", "format=nv12,hwupload", "-c:v", "h264_vaapi", "-f", "null", "-")
	var progress videoProgress
	for _, line := range strings.Split(out, "\n") {
		progress.observe(line)
	}
	if e != nil || !progress.ended || progress.frames != 12 {
		return healthResult(healthFail, ffmpegFailure(out), scope+" · H.264 / VA-API")
	}
	return healthResult(healthPass, "La aplicación codificó todos los fotogramas mediante la GPU.", scope+" · H.264 / VA-API · 1080p / 12 frames")
}

// A local success must not hide a native failure or count as a second app.
func combineFFmpegChecks(native HealthCheck, local *HealthCheck) HealthCheck {
	result := native
	if local == nil {
		return result
	}
	native.Name = "Bibliotecas del sistema"
	fallback := *local
	fallback.Name = "Perfil multimedia local"
	result.Subchecks = []HealthCheck{native, fallback}
	result.Evidence = ""
	if native.State == healthFail && local.State == healthPass {
		result.Detail = "La codificación funciona con el perfil local, pero no con las bibliotecas del sistema. La integración multimedia nativa requiere atención."
	}
	return result
}

func (m *Application) healthCompatibility() { m.healthApplications(false, "") }

func (m *Application) healthApplications(observe bool, target string) {
	inventory := map[string]map[string]bool{}
	for _, r := range graphicsAppRuntimes {
		if !has(r.tool) {
			continue
		}
		r := r
		m.healthStep(r.name, func() HealthCheck {
			out, e := m.healthCommand(baseEnv(), r.tool, r.args...)
			if e != nil {
				return healthResult(healthFail, "No se pudo consultar el entorno de aplicaciones.", "")
			}
			inventory[r.name] = inventoryIDs(out)
			return healthResult(healthInfo, "Entorno consultado. Se combinará con los lanzadores de escritorio.", "")
		})
	}
	apps := discoverGraphicsApps(inventory, graphicsAppLookup)
	roots := graphicsDesktopRoots(home, os.Getenv("XDG_DATA_HOME"), os.Getenv("XDG_DATA_DIRS"))
	desktops := scanGraphicsDesktops(roots)
	desktops = append(desktops, scanToolboxGraphicsApps(filepath.Join(home, ".local/share/JetBrains/Toolbox/apps"))...)
	apps = mergeGraphicsDesktops(apps, desktops)
	apps = append(apps, discoverAndroidEmulators(home, os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"))...)
	observationApps := apps
	if observe && target != "" {
		selected := []appInstance{}
		for _, a := range apps {
			if applicationID(a) == target {
				selected = append(selected, a)
			}
		}
		apps = selected
	}
	sort.SliceStable(apps, func(i, j int) bool { return strings.ToLower(apps[i].app.name) < strings.ToLower(apps[j].app.name) })
	m.log(fmt.Sprintf("Desktop inventory: %d entries, %d application candidates", len(desktops), len(apps)))
	if len(apps) == 0 {
		m.healthStep("Aplicaciones", func() HealthCheck {
			return healthResult(healthNA, "No se encontraron candidatos gráficos en los entornos y lanzadores consultados.", "")
		})
	}
	if len(apps) == 0 {
		return
	}
	var observed []string
	var nativeObserved map[string]bool
	var activity map[string]drmActivity
	var activityDuration time.Duration
	var activityPaths map[string]string
	if !observe {
		observed = observedGraphicsProcesses()
		nativeObserved = observedNativeExecutables()
		activity, activityDuration = sampleNativeActivity()
		activityPaths = desktopActivityPaths(apps, desktops)
	}
	var live map[string]appLiveGraphics
	if observe {
		m.status("Observación de GPU en curso")
		live = observeApplicationGraphics(observationApps, desktops, 30*time.Second, func(remaining int) {
			m.mu.Lock()
			m.r.Health.ObservationRemaining = remaining
			m.mu.Unlock()
		})
	} else {
		live = sampleApplicationGraphics(apps, desktops)
	}
	for _, a := range apps {
		a := a
		m.healthStep(fmt.Sprintf("%s · %s", a.app.name, a.runtime), func() HealthCheck {
			result := func() HealthCheck {
				if observe {
					r := observationResult(live[applicationKey(a)])
					m.mu.Lock()
					previous, ok := m.lastApplicationChecks[applicationID(a)]
					checkedAt := m.lastApplicationCheckedAt
					m.mu.Unlock()
					if ok {
						r.Subchecks = append(r.Subchecks, previousApplicationResult(previous, checkedAt))
					}
					return r
				}
				switch a.app.probe {
				case "vector":
					r := m.healthVectorApp(a)
					if r.State == healthPass {
						parent := healthResult(healthInfo, "Exportación vectorial verificada; aceleración GPU sin comprobar.", r.Evidence)
						parent.Subchecks = []HealthCheck{r}
						parent.Assessment = "Exportación verificada"
						return parent
					}
					if r.State == healthSkip {
						parent := m.healthApplicationEnvironment(a, inventory, live[applicationKey(a)])
						parent.Subchecks = append(parent.Subchecks, r)
						return parent
					}
					return r
				case "blender":
					return m.healthBlenderApp(a)
				case "chromium":
					return m.healthChromiumApp(a)
				case "firefox":
					return m.healthFirefoxApp(a)
				case "mpv":
					return m.healthMPVApp(a)
				case "ffmpeg":
					native := m.healthFFmpegApp(a)
					if native.State == healthFail {
						if dir, _ := currentSourceMedia(); dir != "" {
							if g, ok := accessibleMediaGPU(); ok {
								m.log("FFmpeg: comprobación alternativa con el perfil multimedia local")
								local := m.healthFFmpegScope(a.id, g.Node, mediaSourceEnv(dir), "Perfil local")
								return combineFFmpegChecks(native, &local)
							}
						}
					}
					return combineFFmpegChecks(native, nil)
				}
				return m.healthApplicationEnvironment(a, inventory, live[applicationKey(a)])
			}()
			if !observe && result.State == healthSkip && observedNativeApp(a, nativeObserved) {
				result = healthResult(healthInfo, "Se observó acceso a la GPU por esta aplicación. No se comprobó el renderizado.", "DRM")
			}
			n := activityForApp(a, activity)
			if !n.active() {
				n = observedDesktopActivity(a, activityPaths, activity)
			}
			if !observe && n.active() {
				observed := activityCheck(n, activityDuration)
				if result.State == healthSkip {
					result.State = healthInfo
					result.Detail = observed.Detail
				}
				result.Subchecks = append(result.Subchecks, observed)
			}
			if !observe && a.app.name == "Android Studio" {
				result.Subchecks = append(result.Subchecks, androidGraphicsConfiguration(home), m.healthToolboxJava(a, desktops))
				if result.State == healthSkip {
					for _, sub := range result.Subchecks {
						if sub.State == healthInfo {
							result.State = healthInfo
							result.Detail = "Se comprobaron aspectos del entorno del IDE; su renderizado y el del emulador aún no se han validado."
							break
						}
					}
				}
			}
			if !observe && a.runtime == "Sistema" {
				binary := nativeApplicationBinary(a, desktops)
				result.Subchecks = append(result.Subchecks, binary)
				if result.State == healthSkip && binary.State == healthInfo {
					result.State = healthInfo
					result.Detail = "Se inspeccionaron las dependencias del ejecutable. La aceleración GPU sigue sin comprobar."
					result.Assessment = "Dependencias analizadas"
				}
			}
			if evidence := live[applicationKey(a)]; !observe && evidence.running {
				result.Subchecks = append(result.Subchecks, liveApplicationCheck(evidence))
				if result.State == healthSkip {
					result.State = healthInfo
					result.Detail = "Se observó la aplicación durante su ejecución; consulta la evidencia disponible."
				}
			}
			if result.State == healthInfo && result.Assessment == "" {
				result.Assessment = "Entorno analizado"
				if evidence := live[applicationKey(a)]; evidence.running {
					result.Assessment = "En ejecución"
					if evidence.access {
						result.Assessment = "Acceso GPU observado"
					}
					if evidence.activity.active() {
						result.Assessment = "Actividad GPU observada"
					}
				}
				if !observe && n.active() {
					result.Assessment = "Actividad GPU observada"
				}
			}
			result.Application = true
			result.ApplicationID = applicationID(a)
			result.Category = appCategory(a, desktops)
			result.Workload = applicationWorkload(a.app.name, result.Category)
			result.Runtime = appDisplayRuntime(a, desktops)
			result.Icon = appIcon(a, desktops)
			return result
		})
	}
	// Process access is separate from installation and functional results. It can
	// include the compositor, helpers and applications not in the probe registry.
	if !observe && len(observed) > 0 {
		names := observed
		if len(names) > 24 {
			names = names[:24]
		}
		m.healthStep("Procesos con acceso GPU", func() HealthCheck {
			evidence := strings.Join(names, ", ")
			if len(observed) > len(names) {
				evidence += fmt.Sprintf(" … (%d)", len(observed))
			}
			return healthResult(healthInfo, "Estos procesos de tu sesión tienen abierto un dispositivo DRM. No demuestra actividad de renderizado ni identifica el formato de instalación.", evidence)
		})
	}
}
