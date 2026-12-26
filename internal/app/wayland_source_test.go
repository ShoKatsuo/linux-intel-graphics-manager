package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallWaylandBackendHeader(t *testing.T) {
	src, prefix := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(src, "egl"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(src, "egl", "wayland-egl-backend.h")
	for _, text := range []string{"#define WL_EGL_WINDOW_VERSION 2\n", "#define WL_EGL_WINDOW_VERSION 3\n"} {
		if err := os.WriteFile(file, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		err := installWaylandBackendHeader(src, prefix)
		if strings.Contains(text, " 2") {
			if err == nil {
				t.Fatal("accepted old ABI")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := read(filepath.Join(prefix, "include", "wayland-egl-backend.h")); got != strings.TrimSpace(text) {
			t.Fatal(got)
		}
		if got := read(filepath.Join(prefix, "lib", "pkgconfig", "wayland-egl-backend.pc")); !strings.Contains(got, "Version: 3") || strings.Contains(got, "Libs:") {
			t.Fatal(got)
		}
	}
}
func TestBuildFailureLine(t *testing.T) {
	for _, line := range []string{"foo.cpp:44:10: fatal error: va/va.h: No such file", "mesa/meson.build:2260:22: ERROR: Dependency missing", "CMake Error at X", "ld: undefined reference to x", "c++: fatal error: Killed signal terminated program cc1plus"} {
		if !buildFailureLine(line) {
			t.Fatal(line)
		}
	}
	for _, line := range []string{"[44%] Building CXX object", "Run-time dependency foo found: NO", "warning: unused variable"} {
		if buildFailureLine(line) {
			t.Fatal(line)
		}
	}
}
