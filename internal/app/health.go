package app

import (
	"errors"
	"fmt"
	adapter "graphicsmanager.local/community/internal/adapters/outbound/compute"
	"os"
	"strconv"
	"strings"
	"time"
)

// Health results describe evidence, never general PC health or a performance score.
type HealthCheck struct {
	Name, State, Detail, Evidence        string
	Millis                               int64
	Subchecks                            []HealthCheck `json:",omitempty"`
	Application                          bool          `json:",omitempty"`
	Category, Runtime, Icon              string
	Assessment                           string `json:",omitempty"`
	ApplicationID, Observation, Workload string `json:",omitempty"`
}
type HealthReport struct {
	Action, CheckedAt    string
	Checks               []HealthCheck
	Millis               int64
	ObservationRemaining int `json:",omitempty"`
}

const (
	healthPass = "pass"
	healthFail = "fail"
	healthSkip = "skip"
	healthInfo = "info"
	healthNA   = "na"
)

func healthResult(state, detail, evidence string) HealthCheck {
	return HealthCheck{State: state, Detail: detail, Evidence: evidence}
}
func (m *Application) healthStep(name string, fn func() HealthCheck) {
	m.status("Comprobando: " + name)
	start := time.Now()
	c := fn()
	c.Name = name
	c.Millis = time.Since(start).Milliseconds()
	m.mu.Lock()
	m.r.Health.Checks = append(m.r.Health.Checks, c)
	m.mu.Unlock()
	m.log(fmt.Sprintf("%s: %s (%s)", name, c.State, c.Evidence))
}
func (m *Application) healthCommand(env []string, tool string, args ...string) (string, error) {
	if !has(tool) {
		return "", fmt.Errorf("Herramienta no disponible: %s", tool)
	}
	out, err := capture("", env, tool, args...)
	m.log(out)
	return out, err
}
func healthToolMissing(tool string) HealthCheck {
	return healthResult(healthSkip, "Falta una herramienta de diagnóstico. No se ha comprobado esta función.", tool)
}
func (m *Application) healthGraphics() {
	gs := gpus()
	if len(gs) == 0 {
		m.healthStep("GPU Intel", func() HealthCheck {
			return healthResult(healthSkip, "No se detectaron GPU Intel compatibles con esta prueba.", "")
		})
		return
	}
	for _, g := range gs {
		g := g
		m.healthStep("OpenGL · "+g.Name, func() HealthCheck {
			if !has("glxinfo") {
				return healthToolMissing("glxinfo")
			}
			if os.Getenv("DISPLAY") == "" {
				return healthResult(healthNA, "No hay una pantalla X11 o Xwayland disponible.", "")
			}
			env := append(baseEnv(), "DRI_PRIME=pci-"+strings.NewReplacer(":", "_", ".", "_").Replace(g.PCI))
			out, e := m.healthCommand(env, "glxinfo", "-B")
			if e != nil || !strings.Contains(out, "Accelerated: yes") || parseOpenGLAPI(out, g.ID) == "" {
				return healthResult(healthFail, "No se confirmó OpenGL acelerado en esta GPU.", "")
			}
			return healthResult(healthPass, "La GPU puede crear un contexto OpenGL acelerado.", graphicsEvidence(out, "OpenGL core profile version string:"))
		})
	}
	for _, platform := range []string{"x11", "wayland", "gbm"} {
		p := platform
		m.healthStep("EGL · "+strings.ToUpper(p), func() HealthCheck {
			if (p == "x11" && os.Getenv("DISPLAY") == "") || (p == "wayland" && os.Getenv("WAYLAND_DISPLAY") == "") {
				return healthResult(healthNA, "Esta plataforma gráfica no está activa en la sesión.", "")
			}
			if !has("eglinfo") {
				return healthToolMissing("eglinfo")
			}
			out, e := m.healthCommand(baseEnv(), "eglinfo", "-B", "-p", p)
			if e != nil || !intelEGL(out) {
				return healthResult(healthFail, "No se confirmó un contexto EGL acelerado por Intel.", "")
			}
			return healthResult(healthPass, "Se pudo inicializar EGL con aceleración Intel.", graphicsEvidence(out, "OpenGL core profile version:"))
		})
	}
	var vkout string
	var vkerr error
	if has("vulkaninfo") {
		vkout, vkerr = m.healthCommand(baseEnv(), "vulkaninfo", "--summary")
	}
	for _, g := range gs {
		g := g
		m.healthStep("Vulkan · "+g.Name, func() HealthCheck {
			if !has("vulkaninfo") {
				return healthToolMissing("vulkaninfo")
			}
			v := parseVulkanAPI(vkout, g.ID)
			if vkerr != nil || v == "" {
				return healthResult(healthFail, "Vulkan no enumeró esta GPU Intel.", "")
			}
			return healthResult(healthPass, "Vulkan reconoce la GPU. No es una prueba de rendimiento 3D.", "Vulkan "+v)
		})
	}
}
func graphicsEvidence(out, prefix string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), prefix))
		}
	}
	return ""
}

// FFmpeg progress must report completion and all expected frames, not merely exit 0.
type videoProgress struct {
	frames int
	ended  bool
}

func (p *videoProgress) observe(line string) {
	key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
	if !ok {
		return
	}
	switch key {
	case "frame":
		n, e := strconv.Atoi(strings.TrimSpace(value))
		if e == nil {
			p.frames = n
		}
	case "progress":
		p.ended = value == "end"
	}
}
func (p videoProgress) valid() bool { return p.ended && p.frames == 180 }
func intelEGL(out string) bool {
	for _, line := range strings.Split(out, "\n") {
		l := strings.ToLower(line)
		if strings.HasPrefix(l, "opengl core profile renderer:") && strings.Contains(l, "intel") && !strings.Contains(l, "llvmpipe") && !strings.Contains(l, "softpipe") {
			return strings.Contains(out, "EGL API version:") && !strings.Contains(out, "eglInitialize failed")
		}
	}
	return false
}
func (m *Application) healthCompute() {
	if len(gpus()) == 0 {
		m.healthStep("Level Zero / OpenCL", func() HealthCheck {
			return healthResult(healthSkip, "No se detectaron GPU Intel compatibles con esta prueba.", "")
		})
		return
	}
	var out string
	var err error
	if exists(adapter.Probe) {
		out, err = m.healthCommand(baseEnv(), adapter.Probe)
	}
	for _, item := range []struct{ name, marker string }{{"Level Zero", "LEVEL_ZERO_GPU "}, {"OpenCL", "OPENCL_GPU "}} {
		item := item
		m.healthStep(item.name, func() HealthCheck {
			if !exists(adapter.Probe) {
				return healthToolMissing("compute-probe")
			}
			n := 0
			for _, line := range strings.Split(out, "\n") {
				if strings.HasPrefix(line, item.marker) {
					n++
				}
			}
			if n == 0 {
				return healthResult(healthFail, "No se detectó una GPU Intel mediante esta API.", "")
			}
			if err != nil && !strings.Contains(out, "Level Zero Intel GPUs:") {
				return healthResult(healthFail, "La comprobación no terminó correctamente.", "")
			}
			return healthResult(healthPass, "La API enumera GPU Intel. La ejecución se comprueba por separado.", fmt.Sprintf("%d GPU(s)", n))
		})
	}
	if exists(adapter.Probe) {
		m.healthStep("OpenCL · Ejecución de kernel", func() HealthCheck {
			out, err := isolatedProbe(adapter.Probe, "--functional")
			m.log(out)
			return openCLKernelResult(out, err)
		})
		m.healthStep("Level Zero · Ejecución de kernel", func() HealthCheck {
			out, err := isolatedProbe(adapter.Probe, "--level-zero-kernel")
			m.log(out)
			return levelZeroKernelResult(out, err)
		})
		m.healthStep("Level Zero · Transferencia de memoria", func() HealthCheck {
			out, err := isolatedProbe(adapter.Probe, "--memory")
			m.log(out)
			return levelZeroMemoryResult(out, err)
		})
	}
}

// Use the PCI inventory, not a reference board, for multimedia diagnostics.
func accessibleMediaGPU() (GPU, bool) {
	gs := gpus()
	for _, g := range gs {
		if g.Access && g.Driver == "xe" {
			return g, true
		}
	}
	for _, g := range gs {
		if g.Access {
			return g, true
		}
	}
	return GPU{}, false
}
func codecCapability(out, codec string, encode bool) bool {
	profiles := map[string]string{"h264": "VAProfileH264", "hevc": "VAProfileHEVC", "av1": "VAProfileAV1"}
	prefix, known := profiles[codec]
	if !known {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		p, e, ok := strings.Cut(line, ":")
		if !ok || !strings.HasPrefix(strings.TrimSpace(p), prefix) {
			continue
		}
		e = strings.TrimSpace(e)
		if encode && (e == "VAEntrypointEncSlice" || e == "VAEntrypointEncSliceLP") || !encode && e == "VAEntrypointVLD" {
			return true
		}
	}
	return false
}
func (m *Application) mediaScopes(g GPU, fn func([]string, string, string)) {
	native := baseEnv()
	// Prefer the installed system tool; a local executable with a built-in RPATH
	// cannot serve as evidence of native library resolution.
	if !has("vainfo") {
		m.healthStep("VA-API · "+g.Name+" · Sistema", func() HealthCheck { return healthToolMissing("vainfo") })
	} else {
		out, e := m.healthCommand(native, "vainfo", "--display", "drm", "--device", g.Node)
		m.healthStep("VA-API · "+g.Name+" · Sistema", func() HealthCheck {
			if e != nil || !strings.Contains(out, "VAEntrypointVLD") {
				return healthResult(healthFail, "No se pudo inicializar el controlador multimedia del sistema.", "Sistema")
			}
			return healthResult(healthPass, "El controlador multimedia nativo anuncia perfiles de decodificación.", "Sistema")
		})
		if e == nil && strings.Contains(out, "VAEntrypointVLD") {
			fn(native, "Sistema", out)
			return
		}
	}
	if dir, _ := currentSourceMedia(); dir != "" {
		env := mediaSourceEnv(dir)
		out, e := m.healthCommand(env, dir+"/bin/vainfo", "--display", "drm", "--device", g.Node)
		m.healthStep("VA-API · "+g.Name+" · Perfil local", func() HealthCheck {
			if e != nil || !strings.Contains(out, "VAEntrypointVLD") {
				return healthResult(healthFail, "No se pudo inicializar el perfil multimedia local.", "Perfil local")
			}
			return healthResult(healthPass, "El perfil multimedia local anuncia perfiles de decodificación; no sustituye el resultado nativo.", "Perfil local")
		})
		if e == nil && strings.Contains(out, "VAEntrypointVLD") {
			fn(env, "Perfil local", out)
		}
	}
}
func (m *Application) healthMedia() {
	gs := gpus()
	if len(gs) == 0 {
		m.healthStep("VA-API", func() HealthCheck { return healthResult(healthNA, "No se detectaron GPU Intel.", "") })
		return
	}
	for _, g := range gs {
		m.mediaScopes(g, func([]string, string, string) {})
	}
}
func (m *Application) healthVideo() {
	if !has("ffmpeg") {
		m.healthStep("Vídeo por hardware", func() HealthCheck { return healthToolMissing("ffmpeg") })
		return
	}
	gs := gpus()
	if len(gs) == 0 {
		m.healthStep("Vídeo por hardware", func() HealthCheck { return healthResult(healthNA, "No se detectaron GPU Intel.", "") })
		return
	}
	for _, g := range gs {
		m.mediaScopes(g, func(env []string, scope, profiles string) { m.healthVideoGPU(g, env, scope, profiles) })
	}
}
func (m *Application) healthVideoGPU(g GPU, env []string, scope, profiles string) {
	t, e := os.MkdirTemp(state, "video-")
	if e != nil {
		m.healthStep("Vídeo por hardware", func() HealthCheck {
			return healthResult(healthFail, "No se pudo crear el espacio temporal para la prueba.", "")
		})
		return
	}
	defer os.RemoveAll(t)
	for _, codec := range []string{"h264", "hevc", "av1"} {
		codec := codec
		encoded := false
		file := t + "/" + codec + ".mkv"
		m.healthStep(strings.ToUpper(codec)+" · Codificación · "+g.Name+" · "+scope, func() HealthCheck {
			if !codecCapability(profiles, codec, true) {
				return healthResult(healthNA, "El controlador no anuncia codificación para este códec.", scope)
			}
			var progress videoProgress
			e := m.runObserved("", env, progress.observe, "timeout", "120", "ffmpeg", "-nostdin", "-hide_banner", "-nostats", "-progress", "pipe:1", "-xerror", "-y", "-vaapi_device", g.Node, "-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=60", "-frames:v", "180", "-vf", "format=nv12,hwupload", "-c:v", codec+"_vaapi", file)
			info, statErr := os.Stat(file)
			encoded = e == nil && statErr == nil && info.Size() > 0 && progress.valid()
			if !encoded {
				return healthResult(healthFail, "No se pudo codificar el vídeo de prueba con la GPU.", scope)
			}
			return healthResult(healthPass, "Se generó un vídeo de prueba mediante VA-API.", scope+" · 1080p / 180 frames")
		})
		m.healthStep(strings.ToUpper(codec)+" · Decodificación · "+g.Name+" · "+scope, func() HealthCheck {
			if !codecCapability(profiles, codec, false) {
				return healthResult(healthNA, "El controlador no anuncia decodificación para este códec.", scope)
			}
			if !encoded {
				return healthResult(healthSkip, "No se generó el vídeo de prueba necesario.", scope)
			}
			var progress videoProgress
			e := m.runObserved("", env, progress.observe, "timeout", "120", "ffmpeg", "-nostdin", "-hide_banner", "-nostats", "-progress", "pipe:1", "-xerror", "-hwaccel", "vaapi", "-hwaccel_device", g.Node, "-hwaccel_output_format", "vaapi", "-i", file, "-vf", "hwdownload,format=nv12", "-f", "null", "-")
			if e != nil || !progress.valid() {
				return healthResult(healthFail, "No se pudo decodificar el vídeo de prueba con la GPU.", scope)
			}
			return healthResult(healthPass, "El vídeo de prueba se decodificó mediante VA-API.", scope+" · 1080p / 180 frames")
		})
	}
}

// Application compatibility is never implicitly triggered by the general check.
func healthPlan(action string) []string {
	switch action {
	case "health-all":
		return []string{"graphics", "compute", "media", "video"}
	case "graphics", "compute", "media", "video", "compatibility", "compatibility-live", "render-test":
		return []string{action}
	default:
		return nil
	}
}
func (m *Application) runHealth(action, target string) error {
	started := time.Now()
	m.mu.Lock()
	m.r.Health = HealthReport{Action: action, Checks: []HealthCheck{}}
	m.mu.Unlock()
	for _, step := range healthPlan(action) {
		switch step {
		case "graphics":
			m.healthGraphics()
		case "render-test":
			m.healthRender(target)
		case "compute":
			m.healthCompute()
		case "media":
			m.healthMedia()
		case "video":
			m.healthVideo()
		case "compatibility":
			m.healthCompatibility()
		case "compatibility-live":
			m.healthApplications(true, target)
		}
	}

	m.mu.Lock()
	m.r.Health.CheckedAt = time.Now().Format(time.RFC3339)
	m.r.Health.Millis = time.Since(started).Milliseconds()
	checks := append([]HealthCheck(nil), m.r.Health.Checks...)
	if action == "compatibility" {
		m.lastApplicationChecks = map[string]HealthCheck{}
		for _, c := range checks {
			if c.Application && c.ApplicationID != "" {
				m.lastApplicationChecks[c.ApplicationID] = c
			}
		}
		m.lastApplicationCheckedAt = m.r.Health.CheckedAt
	}
	m.mu.Unlock()
	for _, c := range checks {
		if c.State == healthFail {
			return errors.New("Una o más comprobaciones no se completaron correctamente.")
		}
	}
	return nil
}

func openCLKernelResult(out string, e error) HealthCheck {
	if e != nil && !strings.Contains(out, "Level Zero Intel GPUs:") {
		return healthResult(healthSkip, "La prueba no terminó dentro del límite o no pudo ejecutarse.", "")
	}
	pass, fail, skip := 0, 0, 0
	var children []HealthCheck
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "OPENCL_KERNEL ") {
			continue
		}
		fields := strings.SplitN(strings.TrimPrefix(line, "OPENCL_KERNEL "), " ", 2)
		if len(fields) != 2 {
			continue
		}
		var c HealthCheck
		switch fields[0] {
		case "PASS":
			pass++
			c = healthResult(healthPass, "Se verificaron los 256 resultados del kernel.", "OpenCL")
		case "FAIL":
			fail++
			c = healthResult(healthFail, "El kernel no completó los cálculos esperados.", "OpenCL")
		case "SKIP":
			skip++
			c = healthResult(healthSkip, "No están disponibles las funciones requeridas.", "OpenCL")
		default:
			continue
		}
		c.Name = fields[1]
		children = append(children, c)
	}
	r := healthResult(healthSkip, "No se ejecutó un kernel verificable.", "")
	if fail > 0 {
		r = healthResult(healthFail, "Una o más GPU no completaron el kernel de prueba.", fmt.Sprintf("%d correctas / %d con errores", pass, fail))
	} else if pass > 0 && skip == 0 {
		r = healthResult(healthPass, "Todas las GPU probadas completaron el kernel y devolvieron los resultados esperados.", fmt.Sprintf("%d GPU(s) · 256 valores", pass))
	} else if pass > 0 {
		r = healthResult(healthInfo, "Algunas GPU completaron el kernel; otras no pudieron comprobarse.", fmt.Sprintf("%d correctas / %d sin comprobar", pass, skip))
	}
	r.Subchecks = children
	return r
}
