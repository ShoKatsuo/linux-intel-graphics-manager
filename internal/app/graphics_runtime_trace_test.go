package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVulkanRuntimeTraceRequiresInitialization(t *testing.T) {
	root := t.TempDir()
	local := filepath.Join(root, "libvulkan.so.1")
	actual := local + ".4.371"
	if err := os.WriteFile(actual, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(actual, local); err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(root, "libvulkan_intel.so")
	if err := os.WriteFile(driver, nil, 0600); err != nil {
		t.Fatal(err)
	}
	output := "  123: trying file=" + local + "\n  123: calling init: " + actual + "\n  123: calling init: " + driver + "\nGPU: Arc B580 Mesa 26.3.2\n"
	info, loaded := vulkanRuntimeTrace(output)
	if strings.Contains(info, "trying file") || !strings.Contains(info, "Arc B580") || !vulkanLibraryLoaded(loaded, local) || !vulkanLibraryLoaded(loaded, driver) {
		t.Fatal(info, loaded)
	}
	_, attempted := vulkanRuntimeTrace("  123: trying file=" + local)
	if vulkanLibraryLoaded(attempted, local) {
		t.Fatal("search is not initialization")
	}
	other := filepath.Join(t.TempDir(), "libvulkan.so.1")
	if err := os.WriteFile(other, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if vulkanLibraryLoaded(append(loaded, other), local) {
		t.Fatal("mixed loaders accepted")
	}
}

func TestVulkanTraceWithRealDlopen(t *testing.T) {
	if !has("cc") {
		t.Skip("native compiler unavailable")
	}
	root := t.TempDir()
	lib := filepath.Join(root, "libvulkan.so.1")
	source := filepath.Join(root, "lib.c")
	main := filepath.Join(root, "main.c")
	bin := filepath.Join(root, "probe")
	if err := os.WriteFile(source, []byte("int fixture(void) { return 1; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte("#include <dlfcn.h>\n#include <stdio.h>\nint main(void) { void *h=dlopen(\"libvulkan.so.1\", RTLD_NOW); if (!h) return 1; puts(\"device fixture\"); dlclose(h); return 0; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := capture(root, nil, "cc", "-shared", "-fPIC", source, "-o", lib); err != nil {
		t.Fatal(out, err)
	}
	if out, err := capture(root, nil, "cc", main, "-ldl", "-o", bin); err != nil {
		t.Fatal(out, err)
	}
	out, err := capture(root, append(baseEnv(), "LD_LIBRARY_PATH="+root, "LD_DEBUG=libs"), bin)
	if err != nil {
		t.Fatal(out, err)
	}
	info, loaded := vulkanRuntimeTrace(out)
	if !strings.Contains(info, "device fixture") || !vulkanLibraryLoaded(loaded, lib) {
		t.Fatal(info, loaded)
	}
}
