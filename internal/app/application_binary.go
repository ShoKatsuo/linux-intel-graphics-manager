package app

import (
	"debug/elf"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Inspect ELF metadata without executing launchers or loading untrusted libraries.
func graphicsImports(names []string) []string {
	found := map[string]bool{}
	for _, n := range names {
		for _, p := range []struct{ prefix, label string }{
			{"libEGL.so", "EGL"}, {"libGL.so", "OpenGL"}, {"libGLX.so", "GLX"}, {"libGLES", "OpenGL ES"}, {"libvulkan.so", "Vulkan"}, {"libva.so", "VA-API"}, {"libOpenCL.so", "OpenCL"}, {"libze_loader.so", "Level Zero"}, {"libQt5Gui.so", "Qt GUI"}, {"libQt6Gui.so", "Qt GUI"}, {"libQt5WebEngine", "Qt WebEngine"}, {"libQt6WebEngine", "Qt WebEngine"}, {"libgtk-", "GTK"}, {"libgdk-", "GDK"}, {"libcairo.so", "Cairo"}, {"libSDL", "SDL"}, {"libX11.so", "X11"}, {"libwayland-client.so", "Wayland"}, {"libavcodec.so", "Multimedia"}, {"libgstreamer-", "GStreamer"},
		} {
			if strings.HasPrefix(n, p.prefix) {
				found[p.label] = true
			}
		}
	}
	var out []string
	for s := range found {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
func inspectApplicationELF(path string) ([]string, bool) {
	if !filepath.IsAbs(path) {
		return nil, false
	}
	path, e := filepath.EvalSymlinks(path)
	if e != nil {
		return nil, false
	}
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 512*1024*1024 || st.Mode().Perm()&0111 == 0 {
		return nil, false
	}
	f, e := elf.Open(path)
	if e != nil {
		return nil, false
	}
	defer f.Close()
	if f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN {
		return nil, false
	}
	libs, e := f.ImportedLibraries()
	if e != nil {
		return nil, false
	}
	return graphicsImports(libs), true
}
func nativeApplicationBinary(a appInstance, desks []graphicsDesktop) HealthCheck {
	r := healthResult(healthSkip, "No se encontró un ejecutable ELF directo para inspeccionar sin abrir la aplicación.", "")
	r.Name = "Dependencias gráficas del ejecutable"
	if a.runtime != "Sistema" {
		return r
	}
	paths := []string{a.id}
	for _, d := range desks {
		if appDesktopMatch(a, d) {
			paths = append(paths, d.executablePath)
		}
	}
	paths = append(paths, knownApplicationBinaries(a)...)
	seen := map[string]bool{}
	labels := map[string]bool{}
	checked := 0
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		if libs, ok := inspectApplicationELF(p); ok {
			checked++
			for _, l := range libs {
				labels[l] = true
			}
		}
	}
	if checked == 0 {
		return r
	}
	var names []string
	for l := range labels {
		names = append(names, l)
	}
	sort.Strings(names)
	r.State = healthInfo
	r.Detail = "Se inspeccionó el ejecutable sin iniciarlo. Las dependencias declaradas no prueban que la GPU esté activa."
	if len(names) == 0 {
		r.Detail = "Ejecutable inspeccionado. No declara dependencias gráficas directas; puede cargarlas dinámicamente."
	}
	r.Evidence = strings.Join(names, " · ")
	return r
}

// Exact known executables supplement script-based desktop launchers.
func knownApplicationBinaries(a appInstance) []string {
	if a.runtime != "Sistema" {
		return nil
	}
	switch a.app.name {
	case "Android Emulator":
		return androidEmulatorBinaries(a.id)
	case "ONLYOFFICE":
		return []string{"/opt/onlyoffice/desktopeditors/DesktopEditors"}
	case "Visual Studio Code":
		return []string{"/usr/share/code/code"}
	case "Google Chrome":
		return []string{"/opt/google/chrome/chrome"}
	}
	return nil
}
