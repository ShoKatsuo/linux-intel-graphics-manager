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
	Name, State, Detail, Evidence string
	Millis                        int64
}
type HealthReport struct {
	Action, CheckedAt string
	Checks            []HealthCheck
	Millis            int64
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
			return healthResult(healthPass, "La API enumera GPU Intel. No se ejecutó un kernel de cómputo.", fmt.Sprintf("%d GPU(s)", n))
		})
	}
}
func (m *Application) healthMedia() {
	m.healthStep("VA-API", func() HealthCheck {
		g, ok := arc()
		if !ok {
			return healthResult(healthSkip, "La comprobación de perfiles multimedia está validada únicamente para Arc B580.", "")
		}
		env := append(baseEnv(), "LIBVA_DRIVER_NAME=iHD")
		tool := "vainfo"
		scope := "Sistema"
		if dir, _ := currentSourceMedia(); dir != "" {
			env = mediaSourceEnv(dir)
			tool = dir + "/bin/vainfo"
			scope = "Perfil local"
		}
		if !has(tool) {
			return healthToolMissing("vainfo")
		}
		out, e := m.healthCommand(env, tool, "--display", "drm", "--device", g.Node)
		if e != nil || !arcMediaProfilesOK(out) {
			return healthResult(healthFail, "No se confirmaron todos los perfiles de vídeo esperados.", scope)
		}
		return healthResult(healthPass, "El controlador anuncia codificación y decodificación H.264, HEVC y AV1.", scope)
	})
}
func (m *Application) healthVideo() {
	g, ok := arc()
	if !ok || !has("ffmpeg") {
		m.healthStep("Vídeo por hardware", func() HealthCheck {
			if !ok {
				return healthResult(healthSkip, "Esta prueba de vídeo está validada únicamente para Arc B580.", "")
			}
			return healthToolMissing("ffmpeg")
		})
		return
	}
	env := append(baseEnv(), "LIBVA_DRIVER_NAME=iHD")
	scope := "Sistema"
	if dir, _ := currentSourceMedia(); dir != "" {
		env = mediaSourceEnv(dir)
		scope = "Perfil local"
	}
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
		m.healthStep(strings.ToUpper(codec)+" · Codificación", func() HealthCheck {
			var progress videoProgress
			e := m.runObserved("", env, progress.observe, "timeout", "120", "ffmpeg", "-nostdin", "-hide_banner", "-nostats", "-progress", "pipe:1", "-xerror", "-y", "-vaapi_device", g.Node, "-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=60", "-frames:v", "180", "-vf", "format=nv12,hwupload", "-c:v", codec+"_vaapi", file)
			info, statErr := os.Stat(file)
			encoded = e == nil && statErr == nil && info.Size() > 0 && progress.valid()
			if !encoded {
				return healthResult(healthFail, "No se pudo codificar el vídeo de prueba con la GPU.", scope)
			}
			return healthResult(healthPass, "Se generó un vídeo de prueba mediante VA-API.", scope+" · 1080p / 180 frames")
		})
		m.healthStep(strings.ToUpper(codec)+" · Decodificación", func() HealthCheck {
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
func (m *Application) healthCompatibility() {
	for _, p := range []struct {
		name, tool string
		args       []string
	}{{"Linglong", "ll-cli", []string{"list"}}, {"Flatpak", "flatpak", []string{"--gl-drivers"}}, {"Snap", "snap", []string{"connections"}}} {
		p := p
		if !has(p.tool) {
			continue
		}
		m.healthStep(p.name, func() HealthCheck {
			_, e := m.healthCommand(baseEnv(), p.tool, p.args...)
			if e != nil {
				return healthResult(healthFail, "No se pudo consultar el entorno de aplicaciones.", "")
			}
			return healthResult(healthInfo, "Entorno detectado. No se comprobó la aceleración de todas sus aplicaciones.", "")
		})
	}
	if has("ll-cli") {
		m.healthStep("Blender · oneAPI / RTAS", func() HealthCheck {
			if _, ok := arc(); !ok {
				return healthResult(healthSkip, "Esta prueba de render está validada únicamente para Arc B580.", "")
			}
			list, e := m.healthCommand(baseEnv(), "ll-cli", "list")
			if e != nil {
				return healthResult(healthFail, "No se pudo consultar Blender de la tienda.", "")
			}
			if !linglongHasApp(list, linglongBlender) {
				return healthResult(healthNA, "Blender de Linglong no está instalado.", "")
			}
			running, e := m.healthCommand(baseEnv(), "ll-cli", "ps")
			if e != nil || strings.Contains(running, linglongBlender) {
				return healthResult(healthSkip, "Cierra Blender de la tienda para realizar esta comprobación.", "")
			}
			if e = m.linglongProbe(); e != nil {
				return healthResult(healthFail, "Blender no completó el render de prueba con ray tracing.", "")
			}
			return healthResult(healthPass, "Blender renderizó con la Arc B580 y Embree activado.", "Cycles / oneAPI / RTAS")
		})
	}
	if !has("ll-cli") && !has("flatpak") && !has("snap") {
		m.healthStep("Aplicaciones aisladas", func() HealthCheck {
			return healthResult(healthNA, "No se detectaron entornos Linglong, Flatpak ni Snap.", "")
		})
	}
}
func (m *Application) runHealth(action string) error {
	started := time.Now()
	m.mu.Lock()
	m.r.Health = HealthReport{Action: action, Checks: []HealthCheck{}}
	m.mu.Unlock()
	switch action {
	case "health-all":
		m.healthGraphics()
		m.healthCompute()
		m.healthMedia()
		m.healthVideo()
		m.healthCompatibility()
	case "graphics":
		m.healthGraphics()
	case "compute":
		m.healthCompute()
	case "media":
		m.healthMedia()
	case "video":
		m.healthVideo()
	case "compatibility":
		m.healthCompatibility()
	}
	m.mu.Lock()
	m.r.Health.CheckedAt = time.Now().Format(time.RFC3339)
	m.r.Health.Millis = time.Since(started).Milliseconds()
	checks := append([]HealthCheck(nil), m.r.Health.Checks...)
	m.mu.Unlock()
	for _, c := range checks {
		if c.State == healthFail {
			return errors.New("Una o más comprobaciones no se completaron correctamente.")
		}
	}
	return nil
}
