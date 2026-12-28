package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCPUStats(t *testing.T) {
	if got := parseCPUStats("cpu  100 10 20 40 5 3 4 2 9 8\ncpu0 1 2 3 4"); got.Total != 184 || got.Idle != 45 {
		t.Fatal(got)
	}
	if got := parseCPUStats("cpu bad 10 20 40"); got.Total != 0 {
		t.Fatal(got)
	}
}
func TestGPUDetails(t *testing.T) {
	dir := t.TempDir()
	for key, value := range map[string]string{"vendor": "0x8086", "revision": "0x04", "subsystem_device": "0x8027", "subsystem_vendor": "0x1e50", "mem_info_vram_total": "12884901888"} {
		if err := os.WriteFile(filepath.Join(dir, key), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	g := GPU{ID: "0x1234"}
	gpuDetails(&g, dir)
	if g.VRAM != "12.0 GiB" || g.Kind != "Dedicados" || g.Revision != "0x04" || g.Subsystem != "0x8027" || g.Clock != nil {
		t.Fatal(g)
	}
}
func TestReadLegalDocuments(t *testing.T) {
	doc, sys := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(doc, "LICENSE"), []byte("Original license\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got := legalDocuments(doc, sys)
	if len(got["project"]) != 1 || got["project"][0].Text != "Original license\n" {
		t.Fatal(got)
	}
}
func TestSelectDeepinModule(t *testing.T) {
	if got := selectDeepinModule("personalization Personalization\npersonalization/font Font size\npower Power", "font"); got != "personalization/font" {
		t.Fatal(got)
	}
	if got := selectDeepinModule("personalization Personalization\npower Power", "power"); got != "power" {
		t.Fatal(got)
	}
}

func TestGraphicsAPIParsers(t *testing.T) {
	s := "GPU0:\napiVersion = 1.3.1\nvendorID = 0x8086\ndeviceID = 0xa780\nGPU1:\napiVersion = 1.4.2\nvendorID = 0x8086\ndeviceID = 0xe20b\n"
	if got := parseVulkanAPI(s, "0xe20b"); got != "1.4.2" {
		t.Fatal(got)
	}
	if got := parseVulkanAPI(s, "0x0000"); got != "" {
		t.Fatal(got)
	}
	if got := parseOpenGLAPI("Device: Intel Arc B580 (0xe20b)\nOpenGL core profile version string: 4.6 (Core Profile) Mesa 26.1.6", "0xe20b"); got != "4.6" {
		t.Fatal(got)
	}
}

func TestGraphicsLegalViewExcludesToolchainNotices(t *testing.T) {
	doc, sys := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(doc, "GO-LICENSE"), []byte("Go notice"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, pkg := range []string{"libgl1-mesa-dri", "libjavascriptcoregtk-4.1-0", "libva2", "libze1", "libdrm2"} {
		if err := os.MkdirAll(filepath.Join(sys, pkg), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sys, pkg, "copyright"), []byte(pkg), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got := legalDocuments(doc, sys)
	if len(got["drivers"]) != 1 || len(got["third-party"]) != 3 {
		t.Fatal(got)
	}
}
