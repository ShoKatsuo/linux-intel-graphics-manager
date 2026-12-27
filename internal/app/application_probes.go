package app

import (
	"context"
	"encoding/base64"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Only fixed, registered executables are launched; desktop metadata is never a command.
func nativeProbeCommand(a appInstance) (string, bool) {
	if a.runtime != "Sistema" || !filepath.IsAbs(a.id) {
		return "", false
	}
	allowed := false
	for _, name := range a.app.native {
		if filepath.Base(a.id) == name {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", false
	}
	real, e := filepath.EvalSymlinks(a.id)
	if e != nil {
		return "", false
	}
	if !(strings.HasPrefix(real, "/usr/bin/") || strings.HasPrefix(real, "/usr/lib/") || strings.HasPrefix(real, "/opt/google/chrome/")) {
		return "", false
	}
	if filepath.Base(real) == "snap" || filepath.Base(real) == "flatpak" || filepath.Base(real) == "ll-cli" {
		return "", false
	}
	st, e := os.Stat(real)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || st.Mode().Perm()&0111 == 0 {
		return "", false
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != 0 {
		return "", false
	}
	return a.id, true
}

const browserProbePage = `<!doctype html><meta charset="utf-8"><pre id="igm-result"></pre><script>
(()=>{const out=document.getElementById('igm-result');try{
 const canvas=document.createElement('canvas');canvas.width=4;canvas.height=4;
 const gl=canvas.getContext('webgl2',{preserveDrawingBuffer:true,antialias:false});
 if(!gl){out.textContent='NO_CONTEXT';return;}
 gl.clearColor(1,0,0,1);gl.clear(gl.COLOR_BUFFER_BIT);
 const pixel=new Uint8Array(4);gl.readPixels(0,0,1,1,gl.RGBA,gl.UNSIGNED_BYTE,pixel);
 if(gl.getError()!==gl.NO_ERROR||pixel[0]!==255||pixel[1]!==0||pixel[2]!==0||pixel[3]!==255){out.textContent='BAD_PIXEL';return;}
 const ext=gl.getExtension('WEBGL_debug_renderer_info');const renderer=ext?gl.getParameter(ext.UNMASKED_RENDERER_WEBGL):'';
 out.textContent='PIXEL_OK|'+renderer;
}catch(e){out.textContent='PROBE_ERROR';}})();</script>`

var browserResultPattern = regexp.MustCompile(`(?s)<pre id="igm-result">([^<]{1,512})</pre>`)

func browserProbeResult(out string, err error) HealthCheck {
	if err != nil {
		return healthResult(healthSkip, "No se pudo ejecutar la prueba aislada del navegador.", "WebGL 2 / headless")
	}
	match := browserResultPattern.FindStringSubmatch(out)
	if len(match) != 2 {
		return healthResult(healthSkip, "El navegador no devolvió un resultado verificable.", "WebGL 2 / headless")
	}
	result := match[1]
	if !strings.HasPrefix(result, "PIXEL_OK|") {
		return healthResult(healthFail, "El navegador no completó la prueba de dibujo WebGL 2.", "WebGL 2 / headless")
	}
	renderer := html.UnescapeString(strings.TrimPrefix(result, "PIXEL_OK|"))
	lower := strings.ToLower(renderer)
	for _, sw := range []string{"swiftshader", "llvmpipe", "softpipe", "software rasterizer", "software renderer", "lavapipe"} {
		if strings.Contains(lower, sw) {
			return healthResult(healthFail, "La prueba WebGL 2 dibujó mediante un renderizador por software.", renderer)
		}
	}
	if !strings.Contains(lower, "intel") {
		return healthResult(healthInfo, "El dibujo WebGL 2 funciona, pero no se confirmó aceleración Intel.", renderer)
	}
	return healthResult(healthPass, "El navegador dibujó y verificó píxeles WebGL 2 con un renderizador Intel.", renderer)
}

// A separate process group and bounded wait avoid leaving a probe running after timeout.
func isolatedProbe(tool string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Env = baseEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 3 * time.Second
	out, e := cmd.CombinedOutput()
	return string(out), e
}
func (m *Application) healthChromiumApp(a appInstance) HealthCheck {
	if a.runtime != "Sistema" {
		return m.healthSandboxBrowser(a)
	}
	tool, ok := nativeProbeCommand(a)
	if !ok {
		return healthResult(healthSkip, "Este formato del navegador todavía no tiene una prueba aislada compatible.", "")
	}
	dir, e := os.MkdirTemp("", "igm-browser-")
	if e != nil {
		return healthResult(healthSkip, "No se pudo preparar un perfil temporal de prueba.", "")
	}
	defer os.RemoveAll(dir)
	url := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(browserProbePage))
	out, e := isolatedProbe(tool, "--headless", "--enable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--disable-component-update", "--disable-sync", "--disable-extensions", "--user-data-dir="+dir, "--dump-dom", url)
	m.log(out)
	result := browserProbeResult(out, e)
	if result.State == healthPass {
		webgpu := m.healthNativeWebGPU(tool, dir)
		result.Subchecks = append(result.Subchecks, webgpu)
		if webgpu.State == healthFail {
			result.State = healthFail
			result.Detail = "WebGL 2 funciona, pero WebGPU produjo un resultado incorrecto."
		}
	}
	return result
}
func (m *Application) healthMPVApp(a appInstance) HealthCheck {
	tool, ok := nativeProbeCommand(a)
	if !ok {
		return healthResult(healthSkip, "Este formato del reproductor todavía no tiene una prueba aislada compatible.", "")
	}
	g, ok := accessibleMediaGPU()
	if !ok {
		return healthResult(healthSkip, "No hay una GPU Intel accesible para esta prueba.", "")
	}
	if !has("ffmpeg") {
		return healthToolMissing("ffmpeg")
	}
	dir, e := os.MkdirTemp("", "igm-player-")
	if e != nil {
		return healthResult(healthSkip, "No se pudo preparar una muestra temporal.", "")
	}
	defer os.RemoveAll(dir)
	sample := filepath.Join(dir, "sample.mkv")
	out, e := isolatedProbe("ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=320x240:rate=30", "-frames:v", "30", "-c:v", "libx264", "-pix_fmt", "yuv420p", sample)
	m.log(out)
	if e != nil {
		return healthResult(healthSkip, "No se pudo generar la muestra H.264 de prueba.", "")
	}
	out, e = isolatedProbe(tool, "--no-config", "--load-scripts=no", "--ytdl=no", "--vo=image", "--vo-image-format=png", "--vo-image-outdir="+dir, "--ao=null", "--no-audio", "--hwdec=vaapi-copy", "--vaapi-device="+g.Node, "--untimed", "--frames=30", sample)
	m.log(out)
	return mpvProbeResult(out, e, len(glob(filepath.Join(dir, "*.png"))))
}
func mpvProbeResult(out string, e error, frames int) HealthCheck {
	if e != nil {
		return healthResult(healthSkip, "No se pudo completar la prueba aislada del reproductor.", "H.264 / VA-API")
	}
	lower := strings.ToLower(out)
	if frames == 30 && strings.Contains(lower, "using hardware decoding (vaapi-copy)") && !strings.Contains(lower, "falling back to software") && !strings.Contains(lower, "using software decoding") && strings.Contains(lower, "exiting... (end of file)") {
		return healthResult(healthPass, "El reproductor completó la muestra con decodificación por hardware VA-API.", "H.264 / VA-API · 30 frames")
	}
	return healthResult(healthFail, "No se confirmó la decodificación por hardware de la muestra en el reproductor.", "H.264 / VA-API")
}
