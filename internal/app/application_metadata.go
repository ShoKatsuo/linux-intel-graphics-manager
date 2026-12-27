package app

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

// Metadata is display-only; it cannot authorize executable probes.
func appDesktopMatch(a appInstance, d graphicsDesktop) bool {
	if a.runtime != d.runtime {
		return false
	}
	if a.id == d.id || a.id == d.packageID {
		return true
	}
	known, ok := knownDesktopApp(d)
	return ok && known.name == a.app.name
}
func appCategory(a appInstance, desks []graphicsDesktop) string {
	switch a.app.name {
	case "FFmpeg", "mpv", "VLC", "OBS Studio", "Kdenlive":
		return "Multimedia"
	case "Google Chrome", "Chromium", "Firefox", "Deepin Browser":
		return "Navegación"
	case "Blender", "Krita", "GIMP", "Inkscape":
		return "Gráficos"
	case "Android Studio", "Godot":
		return "Desarrollo"
	case "Steam":
		return "Juegos"
	}
	for _, d := range desks {
		if !appDesktopMatch(a, d) {
			continue
		}
		for _, pair := range []struct {
			category string
			tags     []string
		}{{"Juegos", []string{"Game", "Emulator"}}, {"Navegación", []string{"WebBrowser"}}, {"Multimedia", []string{"AudioVideo", "Video", "Player", "Recorder"}}, {"Gráficos", []string{"Graphics", "2DGraphics", "3DGraphics", "VectorGraphics", "Photography"}}, {"Desarrollo", []string{"IDE", "Development"}}, {"Ofimática", []string{"Office"}}} {
			for _, tag := range pair.tags {
				for _, c := range d.categories {
					if c == tag {
						return pair.category
					}
				}
			}
		}
	}
	return "Otras aplicaciones"
}

var iconNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,160}$`)

func appIcon(a appInstance, desks []graphicsDesktop) string {
	for _, d := range desks {
		if !appDesktopMatch(a, d) || !iconNamePattern.MatchString(d.icon) {
			continue
		}
		name := strings.TrimSuffix(d.icon, ".png") + ".png"
		for _, root := range []string{filepath.Join(home, ".local/share/icons"), "/usr/share/icons", "/usr/local/share/icons", "/var/lib/flatpak/exports/share/icons", filepath.Join(home, ".local/share/flatpak/exports/share/icons"), "/var/lib/linglong/entries/share/icons", "/var/lib/linyaps/entries/share/icons"} {
			for _, size := range []string{"48x48", "64x64", "32x32", "128x128"} {
				if icon := readAppPNG(filepath.Join(root, "hicolor", size, "apps", name)); icon != "" {
					return icon
				}
			}
		}
		if icon := readAppPNG(filepath.Join("/usr/share/pixmaps", name)); icon != "" {
			return icon
		}
	}
	return ""
}
func readAppPNG(path string) string {
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 32768 {
		return ""
	}
	// Only named icons in icon directories; never allow symlinks to unrelated files.
	real, e := filepath.EvalSymlinks(path)
	if e != nil || !strings.HasSuffix(real, ".png") {
		return ""
	}
	if !strings.Contains(real, "/icons/") && !strings.Contains(real, "/pixmaps/") {
		return ""
	}
	b, e := os.ReadFile(real)
	if e != nil || len(b) > 32768 {
		return ""
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 256 || cfg.Height > 256 {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}

func appDisplayRuntime(a appInstance, desks []graphicsDesktop) string {
	for _, d := range desks {
		if strings.HasPrefix(d.id, "toolbox:") && appDesktopMatch(a, d) {
			return "JetBrains Toolbox"
		}
	}
	return a.runtime
}

// Attribute access only to the same executable in the native mount namespace.
// A DRM descriptor is not evidence of active rendering or performance.
func observedNativeExecutables() map[string]bool {
	result := map[string]bool{}
	ns, err := os.Readlink("/proc/self/ns/mnt")
	if err != nil {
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
		for _, fd := range glob(filepath.Join(dir, "fd", "*")) {
			target, e := os.Readlink(fd)
			if e == nil && strings.HasPrefix(target, "/dev/dri/renderD") {
				result[exe] = true
				break
			}
		}
	}
	return result
}
func observedNativeApp(a appInstance, observed map[string]bool) bool {
	if a.runtime != "Sistema" || !filepath.IsAbs(a.id) {
		return false
	}
	real, e := filepath.EvalSymlinks(a.id)
	if e != nil {
		return false
	}
	if observed[real] {
		return true
	}
	// The registered Chrome launcher is a shell wrapper for the adjacent chrome ELF.
	return a.app.probe == "chromium" && real == "/opt/google/chrome/google-chrome" && observed["/opt/google/chrome/chrome"]
}
