package app

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// A local screenshot encodes only the output of the WebGL pixel check, not
// the user's screen. Firefox does not implement Chromium's --dump-dom.
const firefoxProbePage = `<!doctype html><meta charset="utf-8"><style>html,body{margin:0;background:white}canvas{display:block;image-rendering:pixelated}</style><canvas id="report" width="256" height="32"></canvas><script>
(()=>{const report=document.getElementById('report').getContext('2d');let result='PROBE_ERROR';try{
 const canvas=document.createElement('canvas');canvas.width=4;canvas.height=4;
 const gl=canvas.getContext('webgl2',{preserveDrawingBuffer:true,antialias:false});
 if(!gl)result='NO_CONTEXT';else{gl.clearColor(1,0,0,1);gl.clear(gl.COLOR_BUFFER_BIT);const pixel=new Uint8Array(4);gl.readPixels(0,0,1,1,gl.RGBA,gl.UNSIGNED_BYTE,pixel);
 if(gl.getError()!==gl.NO_ERROR||pixel[0]!==255||pixel[1]!==0||pixel[2]!==0||pixel[3]!==255)result='BAD_PIXEL';else{const ext=gl.getExtension('WEBGL_debug_renderer_info');result='PIXEL_OK|'+(ext?gl.getParameter(ext.UNMASKED_RENDERER_WEBGL):'');}}
 }catch(e){}const data=new TextEncoder().encode(result).slice(0,250);const payload=new Uint8Array(256);payload.set([73,71,77,49,data.length>>8,data.length&255]);payload.set(data,6);
 report.fillStyle='white';report.fillRect(0,0,256,32);report.fillStyle='black';for(let i=0;i<2048;i++)if(payload[i>>3]&(128>>(i&7)))report.fillRect((i%128)*2,Math.floor(i/128)*2,2,2);
})();</script>`

func probeDataURL(page string) string {
	return "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(page))
}

func firefoxImageResult(b []byte) HealthCheck {
	skip := healthResult(healthSkip, "El navegador no devolvió un resultado verificable.", "WebGL 2 / headless")
	if len(b) == 0 || len(b) > 2*1024*1024 {
		return skip
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width != 640 || cfg.Height != 480 {
		return skip
	}
	img, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return skip
	}
	payload, ok := decodeBrowserPixels(img)
	if !ok {
		return skip
	}
	// A headless Firefox context may deliberately lack hardware acceleration.
	// Do not infer failure of the normal desktop browser from that limitation.
	r := browserProbeResult(`<pre id="igm-result">`+payload+`</pre>`, nil)
	if r.State == healthFail {
		return healthResult(healthInfo, "La prueba sin ventana no confirmó aceleración; el navegador de escritorio sigue sin comprobar.", payload)
	}
	return r
}
func decodeBrowserPixels(img image.Image) (string, bool) {
	if img.Bounds().Dx() < 256 || img.Bounds().Dy() < 32 {
		return "", false
	}
	var data [256]byte
	for i := 0; i < 2048; i++ {
		x, y := (i%128)*2, (i/128)*2
		r, g, b, a := img.At(x, y).RGBA()
		if a != 65535 {
			return "", false
		}
		if r < 4096 && g < 4096 && b < 4096 {
			data[i/8] |= 128 >> uint(i%8)
		} else if r < 61440 || g < 61440 || b < 61440 {
			return "", false
		}
	}
	n := int(binary.BigEndian.Uint16(data[4:6]))
	if string(data[:4]) != "IGM1" || n < 1 || n > 250 {
		return "", false
	}
	return string(data[6 : 6+n]), true
}

const firefoxTestPrefs = `user_pref("layout.css.devPixelsPerPx", "1.0");
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("app.update.enabled", false);
user_pref("datareporting.healthreport.uploadEnabled", false);
user_pref("network.captive-portal-service.enabled", false);
user_pref("network.connectivity-service.enabled", false);
`

func (m *Application) healthFirefoxApp(a appInstance) HealthCheck {
	if a.runtime != "Sistema" {
		return m.healthSandboxBrowser(a)
	}
	tool, ok := nativeProbeCommand(a)
	if !ok {
		return healthResult(healthSkip, "Este formato del navegador todavía no tiene una prueba aislada compatible.", "")
	}
	dir, e := os.MkdirTemp("", "igm-firefox-")
	if e != nil {
		return healthResult(healthSkip, "No se pudo preparar un perfil temporal de prueba.", "")
	}
	defer os.RemoveAll(dir)
	if e = os.WriteFile(filepath.Join(dir, "user.js"), []byte(firefoxTestPrefs), 0600); e != nil {
		return healthResult(healthSkip, "No se pudo preparar un perfil temporal de prueba.", "")
	}
	screenshot := filepath.Join(dir, "result.png")
	out, e := isolatedProbe(tool, "--headless", "--no-remote", "--profile", dir, "--window-size", "640,480", "--screenshot", screenshot, probeDataURL(firefoxProbePage))
	m.log(out)
	if e != nil {
		return healthResult(healthSkip, "No se pudo ejecutar la prueba aislada del navegador.", "WebGL 2 / headless")
	}
	st, e := os.Stat(screenshot)
	if e != nil || st.Size() > 2*1024*1024 {
		return firefoxImageResult(nil)
	}
	b, e := os.ReadFile(screenshot)
	if e != nil {
		return firefoxImageResult(nil)
	}
	return firefoxImageResult(b)
}

// Only exact registered package IDs and fixed commands inside the app's own
// runtime are eligible. Never execute a .desktop Exec line or a host browser.
func sandboxBrowserCommand(a appInstance) (string, []string, bool) {
	if a.app.probe != "firefox" && a.app.probe != "chromium" {
		return "", nil, false
	}
	var tool string
	var args, ids []string
	switch a.runtime {
	case "Linglong":
		tool = "ll-cli"
		ids = a.app.linglong
		args = []string{"run", a.id, "--", "/bin/sh", "-c"}
	case "Flatpak":
		tool = "flatpak"
		ids = a.app.flatpak
		args = []string{"run", "--command=sh", a.id, "-c"}
	default:
		return "", nil, false
	}
	allowed := false
	for _, id := range ids {
		if a.id == id {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", nil, false
	}
	root := "/app"
	if a.runtime == "Linglong" {
		root = "/opt/apps/" + a.id + "/files"
	}
	page := browserProbePage
	if a.app.probe == "firefox" {
		page = firefoxProbePage
	}
	return tool, append(args, sandboxBrowserScript, "igm-browser", root, a.app.probe, probeDataURL(page), firefoxTestPrefs, a.id), true
}

// Resolve only recognised executable names inside the registered package root.
// The fallback is bounded and never evaluates a desktop launch command.
const sandboxBrowserResolver = `
case "$kind" in firefox) names='firefox firefox-esr firefox-nal firefox-bin';; chromium) names='google-chrome google-chrome-stable chromium chromium-browser chrome';; *) exit 91;; esac
case "${package_id:-}" in org.deepin.browser|com.deepin.browser) names="browser deepin-browser dde-browser $names";; esac
root=$(readlink -f "$root") || exit 92
[ -d "$root" ] || { echo IGM_BROWSER_PACKAGE_ROOT_NOT_FOUND >&2; exit 92; }
valid_browser() {
 [ -f "$1" ] && [ -x "$1" ] || return 1
 real=$(readlink -f "$1") || return 1
 case "$real" in "$root"/*) return 0;; *) return 1;; esac
}
resolve_browser() {
 for name in $names; do
  candidate=$(command -v "$name" 2>/dev/null) || candidate=''
  if [ -n "$candidate" ] && valid_browser "$candidate"; then printf '%s\n' "$candidate"; return 0; fi
  for candidate in "$root/bin/$name" "$root/bin/$name/$name" "$root/$name/$name" "$root/lib/$name/$name" "$root/usr/bin/$name" "$root/usr/lib/$name/$name" "$root/opt/firefox/$name" "$root/opt/google/chrome/$name" "$root/lib/chromium/$name"; do
   if valid_browser "$candidate"; then printf '%s\n' "$candidate"; return 0; fi
  done
 done
 # Match exact basenames, do not follow symlink directories or scan outside the package.
 command -v find >/dev/null && command -v timeout >/dev/null || return 1
 for name in $names; do
  candidates=$(timeout 3 find "$root" -maxdepth 8 \( -type f -o -type l \) -name "$name" -print 2>/dev/null) || continue
  [ -n "$candidates" ] || continue
  chosen=''; chosen_real=''
  while IFS= read -r candidate; do
   if valid_browser "$candidate"; then
    if [ -n "$chosen_real" ] && [ "$chosen_real" != "$real" ]; then
     echo IGM_BROWSER_BINARY_AMBIGUOUS >&2; return 1
    fi
    chosen=$candidate; chosen_real=$real
   fi
  done <<EOF
$candidates
EOF
  if [ -n "$chosen" ]; then printf '%s\n' "$chosen"; return 0; fi
 done
 return 1
}
browser=$(resolve_browser) || { echo IGM_BROWSER_BINARY_NOT_FOUND >&2; exit 92; }
`

const sandboxBrowserScript = `set -eu
root=$1; kind=$2; url=$3; prefs=$4; package_id=${5:-}
` + sandboxBrowserResolver + `printf 'IGM_BROWSER_EXECUTABLE=%s\n' "$browser"
command -v timeout >/dev/null || exit 93
dir=$(mktemp -d "${TMPDIR:-/tmp}/igm-browser.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
trap 'exit 94' HUP INT TERM
if [ "$kind" = firefox ]; then
 printf '%s\n' "$prefs" > "$dir/user.js"
 timeout -k 3 30 "$browser" --headless --no-remote --profile "$dir" --window-size 640,480 --screenshot "$dir/result.png" "$url"
 [ -f "$dir/result.png" ] && [ "$(wc -c < "$dir/result.png")" -le 2097152 ] || exit 95
 printf '\nIGM_BROWSER_PNG='; base64 -w0 "$dir/result.png"; printf '\n'
else
 timeout -k 3 30 "$browser" --headless --enable-gpu --no-first-run --no-default-browser-check --disable-background-networking --disable-component-update --disable-sync --disable-extensions --user-data-dir="$dir" --dump-dom "$url"
fi`

func (m *Application) healthSandboxBrowser(a appInstance) HealthCheck {
	tool, args, ok := sandboxBrowserCommand(a)
	if !ok || !has(tool) {
		return healthResult(healthSkip, "Este formato del navegador todavía no tiene una prueba aislada compatible.", "")
	}
	ps := []string{"ps"}
	if a.runtime == "Flatpak" {
		ps = append(ps, "--columns=application")
	}
	running, e := isolatedProbe(tool, ps...)
	if e != nil || strings.Contains(running, a.id) {
		return healthResult(healthSkip, "No se pudo confirmar que la aplicación aislada esté cerrada.", "")
	}
	out, e := isolatedProbe(tool, args...)
	if a.app.probe == "firefox" {
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "IGM_BROWSER_EXECUTABLE=") {
				m.log(line)
			}
			if raw, ok := strings.CutPrefix(line, "IGM_BROWSER_PNG="); ok {
				if e == nil && len(raw) <= 3*1024*1024 {
					b, err := base64.StdEncoding.DecodeString(raw)
					if err == nil {
						return firefoxImageResult(b)
					}
				}
				return firefoxImageResult(nil)
			}
		}
	}
	// Keep diagnostic logs free of encoded screenshots.
	if len(out) > 8192 {
		out = out[:8192]
	}
	m.log(out)
	if strings.Contains(out, "IGM_BROWSER_BINARY_NOT_FOUND") || strings.Contains(out, "IGM_BROWSER_PACKAGE_ROOT_NOT_FOUND") {
		detail := "No se encontró un ejecutable compatible dentro del paquete del navegador."
		if strings.Contains(out, "IGM_BROWSER_BINARY_AMBIGUOUS") {
			detail = "Se encontraron varios ejecutables posibles; no se pudo elegir uno con seguridad."
		}
		return healthResult(healthSkip, detail, "WebGL 2 / headless")
	}
	if a.app.probe == "firefox" {
		return firefoxImageResult(nil)
	}
	r := browserProbeResult(out, e)
	if r.State == healthFail {
		return healthResult(healthInfo, "La prueba sin ventana no confirmó aceleración; el navegador de escritorio sigue sin comprobar.", r.Evidence)
	}
	return r
}
