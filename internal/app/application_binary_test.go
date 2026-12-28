package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGraphicsImports(t *testing.T) {
	got := graphicsImports([]string{"libQt6Gui.so.6", "libGL.so.1", "libvulkan.so.1", "libGL.so.1", "libc.so.6", "libGL.so.fake"})
	want := []string{"OpenGL", "Qt GUI", "Vulkan"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
func TestInspectExecutableWithoutRunning(t *testing.T) {
	p := filepath.Join(t.TempDir(), "script")
	if e := os.WriteFile(p, []byte("#!/bin/sh\nexit 1\n"), 0700); e != nil {
		t.Fatal(e)
	}
	if _, ok := inspectApplicationELF(p); ok {
		t.Fatal("script treated as ELF")
	}
	if _, ok := inspectApplicationELF("/bin/sh"); !ok {
		t.Fatal("expected ELF shell")
	}
}
