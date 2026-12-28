package app

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"os/exec"
	"strings"
)

const vectorSample = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 32 32"><rect width="32" height="32" fill="#ff0000"/><rect x="16" width="16" height="32" fill="#0000ff"/></svg>`
const vectorProbeScript = `set -eu
root=$1; svg=$2; native=$3
if [ "$native" = yes ]; then bin=$root; else
 root=$(readlink -f "$root") || exit 92
 valid() { [ -f "$1" ] && [ -x "$1" ] && real=$(readlink -f "$1") && case "$real" in "$root"/*) true;; *) false;; esac; }
 bin=$(command -v inkscape || :)
 if ! valid "$bin"; then
  bin=''; for p in "$root/bin/inkscape" "$root/usr/bin/inkscape" "$root/bin/inkscape/inkscape"; do if valid "$p"; then bin=$p; break; fi; done
 fi
 [ -n "$bin" ] || { echo IGM_VECTOR_BINARY_NOT_FOUND; exit 92; }
fi
dir=$(mktemp -d "${TMPDIR:-/tmp}/igm-vector.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
trap 'exit 94' HUP INT TERM
mkdir -p "$dir/profile" "$dir/config" "$dir/cache" "$dir/data"
export INKSCAPE_PROFILE_DIR="$dir/profile" XDG_CONFIG_HOME="$dir/config" XDG_CACHE_HOME="$dir/cache" XDG_DATA_HOME="$dir/data"
printf '%s' "$svg" > "$dir/sample.svg"
timeout -k 2 25 "$bin" --export-type=png --export-filename="$dir/sample.png" "$dir/sample.svg" >&2
[ -f "$dir/sample.png" ] && [ "$(wc -c < "$dir/sample.png")" -le 262144 ] || exit 95
printf '\nIGM_VECTOR_PNG='; base64 -w0 "$dir/sample.png"; printf '\n'`

func vectorImageResult(b []byte) HealthCheck {
	r := healthResult(healthSkip, "No se obtuvo una imagen de prueba verificable.", "SVG → PNG · 32 × 32")
	r.Name = "Exportación de gráficos vectoriales"
	if len(b) == 0 || len(b) > 262144 {
		return r
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width != 32 || cfg.Height != 32 {
		return r
	}
	img, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return r
	}
	for _, p := range []struct {
		x, y int
		red  bool
	}{{4, 4, true}, {12, 24, true}, {20, 4, false}, {28, 24, false}} {
		rr, g, bb, a := img.At(p.x, p.y).RGBA()
		if a != 65535 || g != 0 || (p.red && (rr != 65535 || bb != 0)) || (!p.red && (rr != 0 || bb != 65535)) {
			r.State = healthFail
			r.Detail = "La exportación produjo píxeles diferentes de los esperados."
			return r
		}
	}
	r.State = healthPass
	r.Detail = "La aplicación exportó y verificó una imagen vectorial. Esta prueba no demuestra aceleración GPU."
	return r
}
func vectorProbeCommand(a appInstance) (string, []string, bool) {
	if a.app.probe != "vector" {
		return "", nil, false
	}
	if a.runtime == "Sistema" {
		p, ok := nativeProbeCommand(a)
		if !ok {
			return "", nil, false
		}
		return "/bin/sh", []string{"-c", vectorProbeScript, "igm-vector", p, vectorSample, "yes"}, true
	}
	var ids []string
	var tool, root string
	var args []string
	switch a.runtime {
	case "Linglong":
		ids = a.app.linglong
		tool = "ll-cli"
		root = "/opt/apps/" + a.id + "/files"
		args = []string{"run", a.id, "--", "/bin/sh", "-c"}
	case "Flatpak":
		ids = a.app.flatpak
		tool = "flatpak"
		root = "/app"
		args = []string{"run", "--command=sh", a.id, "-c"}
	default:
		return "", nil, false
	}
	for _, id := range ids {
		if id == a.id && installedPackageID(id) {
			return tool, append(args, vectorProbeScript, "igm-vector", root, vectorSample, "no"), true
		}
	}
	return "", nil, false
}
func (m *Application) healthVectorApp(a appInstance) HealthCheck {
	r := vectorImageResult(nil)
	tool, args, ok := vectorProbeCommand(a)
	if !ok || !has(tool) {
		return r
	}
	// Require a separate process, not an already running editor or sandbox.
	if !has("pgrep") {
		return r
	}
	out, e := isolatedProbe("pgrep", "-x", "inkscape")
	if e == nil || strings.TrimSpace(out) != "" {
		r.Detail = "Cierra el editor para realizar una exportación aislada."
		return r
	}
	if ee, ok := e.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		return r
	}
	if a.runtime != "Sistema" {
		ps := []string{"ps"}
		if a.runtime == "Flatpak" {
			ps = append(ps, "--columns=application")
		}
		out, e := isolatedProbe(tool, ps...)
		if e != nil || strings.Contains(out, a.id) {
			return r
		}
	}
	out, e = isolatedProbe(tool, args...)
	for _, line := range strings.Split(out, "\n") {
		if raw, ok := strings.CutPrefix(line, "IGM_VECTOR_PNG="); ok {
			if e == nil && len(raw) <= 350000 {
				b, err := base64.StdEncoding.DecodeString(raw)
				if err == nil {
					return vectorImageResult(b)
				}
			}
			return r
		}
		if len(line) < 1024 {
			m.log(line)
		}
	}
	return r
}
