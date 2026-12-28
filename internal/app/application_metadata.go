package app

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/png"
	"io"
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
	case "Android Studio", "Android Emulator", "Godot":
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
	names := []string{}
	for _, d := range desks {
		if !appDesktopMatch(a, d) {
			continue
		}
		if filepath.IsAbs(d.icon) {
			if icon := readManagedAbsoluteIcon(d.icon, a); icon != "" {
				return icon
			}
		} else if iconNamePattern.MatchString(d.icon) {
			names = append(names, strings.TrimSuffix(strings.TrimSuffix(d.icon, ".png"), ".svg"))
		}
	}
	if iconNamePattern.MatchString(a.id) {
		names = append(names, a.id)
	}
	// Search exported icon roots and XDG data dirs, without recursive scans.
	roots := []string{filepath.Join(home, ".local/share/icons"), "/usr/share/icons", "/usr/local/share/icons", "/var/lib/flatpak/exports/share/icons", filepath.Join(home, ".local/share/flatpak/exports/share/icons"), "/var/lib/linglong/entries/share/icons", "/var/lib/linyaps/entries/share/icons", "/var/lib/snapd/desktop/icons"}
	for _, d := range graphicsDesktopRoots(home, os.Getenv("XDG_DATA_HOME"), os.Getenv("XDG_DATA_DIRS")) {
		roots = append(roots, filepath.Join(filepath.Dir(d.dir), "icons"))
	}
	for _, name := range names {
		for _, root := range roots {
			for _, size := range []string{"48x48", "64x64", "32x32", "128x128", "256x256", "512x512", "scalable"} {
				for _, ext := range []string{".png", ".svg"} {
					if icon := readAppPNG(filepath.Join(root, "hicolor", size, "apps", name+ext)); icon != "" {
						return icon
					}
				}
			}
			if icon := readAppPNG(filepath.Join(root, name+".png")); icon != "" {
				return icon
			}
		}
		if icon := readAppPNG(filepath.Join("/usr/share/pixmaps", name+".png")); icon != "" {
			return icon
		}
	}
	return ""
}
func underIconRoot(path, root string) bool {
	rel, e := filepath.Rel(root, path)
	return e == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, "../")
}
func readManagedAbsoluteIcon(path string, a appInstance) string {
	real, e := filepath.EvalSymlinks(path)
	if e != nil {
		return ""
	}
	for _, root := range []string{"/usr/share/icons", "/usr/share/pixmaps", "/usr/local/share/icons", filepath.Join(home, ".local/share/icons"), filepath.Join(home, ".local/share/JetBrains/Toolbox/apps")} {
		if underIconRoot(real, root) {
			return encodeManagedIcon(real)
		}
	}
	if a.runtime == "Linglong" && iconNamePattern.MatchString(a.id) && (underIconRoot(real, "/opt/apps/"+a.id+"/files") || underIconRoot(real, "/var/lib/linglong/entries/share/icons") || underIconRoot(real, "/var/lib/linyaps/entries/share/icons")) {
		return encodeManagedIcon(real)
	}
	return ""
}
func readAppPNG(path string) string {
	real, e := filepath.EvalSymlinks(path)
	if e != nil || (!strings.Contains(real, "/icons/") && !strings.Contains(real, "/pixmaps/")) {
		return ""
	}
	return encodeManagedIcon(real)
}

// SVG is used only as an <img> data URI. Reject active content and external
// references even in that restricted image context. Complex unsupported icons
// fall back to the category icon rather than being loaded as a document.
var svgLocalURL = regexp.MustCompile(`(?i)url\(\s*#[A-Za-z0-9_.:-]+\s*\)`)

func safeSVG(b []byte) bool {
	if len(b) == 0 || len(b) > 128*1024 {
		return false
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	depth, n := 0, 0
	root := false
	for {
		tok, e := dec.Token()
		if e == io.EOF {
			return root && depth == 0
		}
		if e != nil {
			return false
		}
		switch v := tok.(type) {
		case xml.Directive:
			return false
		case xml.ProcInst:
			if v.Target != "xml" || root {
				return false
			}
		case xml.StartElement:
			if depth == 0 {
				if root || v.Name.Local != "svg" {
					return false
				}
				root = true
			}
			depth++
			n++
			if depth > 32 || n > 2000 {
				return false
			}
			switch strings.ToLower(v.Name.Local) {
			case "script", "foreignobject", "image", "feimage", "a", "animate", "animatemotion", "animatetransform", "set", "style":
				return false
			}
			for _, attr := range v.Attr {
				key := strings.ToLower(attr.Name.Local)
				value := strings.ToLower(strings.TrimSpace(attr.Value))
				if strings.HasPrefix(key, "on") || key == "base" || key == "href" && !strings.HasPrefix(value, "#") || strings.Contains(value, "@import") || strings.Contains(value, "javascript:") || strings.Contains(svgLocalURL.ReplaceAllString(value, ""), "url(") {
					return false
				}
			}
		case xml.EndElement:
			depth--
			if depth < 0 {
				return false
			}
		}
	}
}
func encodeManagedIcon(path string) string {
	if strings.HasSuffix(strings.ToLower(path), ".svg") {
		st, e := os.Stat(path)
		if e != nil || !st.Mode().IsRegular() || st.Size() > 128*1024 {
			return ""
		}
		b, e := os.ReadFile(path)
		if e != nil || !safeSVG(b) {
			return ""
		}
		return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(b)
	}
	return encodeIconPNG(path)
}
func encodeIconPNG(path string) string {
	if !strings.HasSuffix(strings.ToLower(path), ".png") {
		return ""
	}
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 1024*1024 {
		return ""
	}
	b, e := os.ReadFile(path)
	if e != nil || len(b) > 1024*1024 {
		return ""
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 1024 || cfg.Height > 1024 {
		return ""
	}
	img, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return ""
	}
	// Resample to bound every icon payload, even large exported PNGs.
	w, h := cfg.Width, cfg.Height
	if w > 64 || h > 64 {
		if w >= h {
			h = max(1, h*64/w)
			w = 64
		} else {
			w = max(1, w*64/h)
			h = 64
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, img.At(x*cfg.Width/w, y*cfg.Height/h))
		}
	}
	var out bytes.Buffer
	if png.Encode(&out, dst) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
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
