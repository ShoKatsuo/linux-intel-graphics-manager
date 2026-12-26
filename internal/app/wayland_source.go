package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var waylandVersionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
var waylandBackendABI = regexp.MustCompile(`(?m)^\s*#define\s+WL_EGL_WINDOW_VERSION\s+([0-9]+)\s*$`)

// The upstream EGL backend is a header-only interface. Use the same release
// as the installed Wayland client to avoid replacing its runtime libraries.
func (m *Application) ensureWaylandEGL(work, prefix string, env []string, clone func(string, string, string) error) error {
	if _, err := capture(work, env, "pkg-config", "--atleast-version=3", "wayland-egl-backend"); err == nil {
		return nil
	}
	out, err := capture(work, env, "pkg-config", "--modversion", "wayland-client")
	version := strings.TrimSpace(out)
	if err != nil || !waylandVersionPattern.MatchString(version) {
		return fmt.Errorf("Mesa: no se pudo identificar la versión de Wayland instalada: %s", version)
	}
	m.status("Preparando interfaz EGL de Wayland " + version + " desde fuentes oficiales…")
	src := filepath.Join(work, "wayland-egl-source")
	if err = clone("https://gitlab.freedesktop.org/wayland/wayland.git", version, src); err != nil {
		return fmt.Errorf("Mesa: fuentes de Wayland EGL: %w", err)
	}
	if err = installWaylandBackendHeader(src, prefix); err != nil {
		return fmt.Errorf("Mesa: Wayland EGL: %w", err)
	}
	if _, err = capture(work, env, "pkg-config", "--atleast-version=3", "wayland-egl-backend"); err != nil {
		return fmt.Errorf("Mesa: pkg-config no reconoce el backend EGL de Wayland: %w", err)
	}
	return nil
}
func installWaylandBackendHeader(src, prefix string) error {
	header := filepath.Join(src, "egl", "wayland-egl-backend.h")
	data, err := os.ReadFile(header)
	if err != nil {
		return err
	}
	match := waylandBackendABI.FindSubmatch(data)
	if len(match) != 2 {
		return fmt.Errorf("no se encontró la versión ABI en la cabecera oficial")
	}
	abi, err := strconv.Atoi(string(match[1]))
	if err != nil || abi < 3 {
		return fmt.Errorf("ABI de Wayland EGL incompatible")
	}
	include := filepath.Join(prefix, "include")
	pcdir := filepath.Join(prefix, "lib", "pkgconfig")
	for _, dir := range []string{include, pcdir} {
		if err = os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(include, "wayland-egl-backend.h"), data, 0644); err != nil {
		return err
	}
	// Like upstream egl/meson.build, this module has no link libraries.
	pc := fmt.Sprintf("prefix=${pcfiledir}/../..\nincludedir=${prefix}/include\n\nName: wayland-egl-backend\nDescription: Wayland EGL backend interface\nVersion: %d\nCflags: -I${includedir}\n", abi)
	return os.WriteFile(filepath.Join(pcdir, "wayland-egl-backend.pc"), []byte(pc), 0644)
}
