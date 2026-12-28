package app

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFirefoxScreenshotEvidence(t *testing.T) {
	encode := func(msg string) []byte {
		im := image.NewRGBA(image.Rect(0, 0, 640, 480))
		for y := 0; y < 32; y++ {
			for x := 0; x < 256; x++ {
				im.Set(x, y, color.White)
			}
		}
		var payload [256]byte
		copy(payload[:4], "IGM1")
		binary.BigEndian.PutUint16(payload[4:6], uint16(len(msg)))
		copy(payload[6:], msg)
		for i := 0; i < 2048; i++ {
			if payload[i/8]&(128>>uint(i%8)) != 0 {
				for y := 0; y < 2; y++ {
					for x := 0; x < 2; x++ {
						im.Set((i%128)*2+x, (i/128)*2+y, color.Black)
					}
				}
			}
		}
		var b bytes.Buffer
		_ = png.Encode(&b, im)
		return b.Bytes()
	}
	for _, c := range []struct{ message, want string }{{"PIXEL_OK|Mesa Intel", healthPass}, {"PIXEL_OK|llvmpipe", healthInfo}, {"NO_CONTEXT", healthInfo}, {"BAD_PIXEL", healthInfo}, {"PIXEL_OK|", healthInfo}} {
		if got := firefoxImageResult(encode(c.message)); got.State != c.want {
			t.Fatalf("%q: %+v", c.message, got)
		}
	}
	if firefoxImageResult([]byte("PIXEL_OK|Intel")).State != healthSkip {
		t.Fatal("invalid screenshot accepted")
	}
}

func TestRegisteredSandboxBrowser(t *testing.T) {
	apps := discoverGraphicsApps(map[string]map[string]bool{"Linglong": {"org.mozilla.firefox-nal": true, "cn.google.chrome": true}, "Flatpak": {"org.mozilla.firefox": true}}, func(string) (string, bool, bool) { return "", false, false })
	if len(apps) != 3 {
		t.Fatal(apps)
	}
	for _, a := range apps {
		tool, args, ok := sandboxBrowserCommand(a)
		if !ok || len(args) < 8 || !strings.Contains(strings.Join(args, " "), a.id) || tool == "" {
			t.Fatal(a, tool, args, ok)
		}
		a.id = "unknown.invalid"
		if _, _, ok = sandboxBrowserCommand(a); ok {
			t.Fatal("unregistered package permitted")
		}
	}
	if out, e := exec.Command("sh", "-n", "-c", sandboxBrowserScript).CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
}

func TestSandboxBrowserResolver(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	write := func(path string) {
		t.Helper()
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); e != nil {
			t.Fatal(e)
		}
	}
	resolve := func() (string, error) {
		out, e := exec.Command("sh", "-c", `set -eu; root=$1; kind=firefox; `+sandboxBrowserResolver+`printf '%s\n' "$browser"`, "resolver", root).CombinedOutput()
		return strings.TrimSpace(string(out)), e
	}
	write(filepath.Join(outside, "firefox"))
	if e := os.MkdirAll(filepath.Join(root, "bin"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(filepath.Join(outside, "firefox"), filepath.Join(root, "bin", "firefox")); e != nil {
		t.Fatal(e)
	}
	if out, e := resolve(); e == nil || !strings.Contains(out, "IGM_BROWSER_BINARY_NOT_FOUND") {
		t.Fatal(out, e)
	}
	wanted := filepath.Join(root, "opt", "vendor", "browser", "firefox-nal")
	write(wanted)
	if out, e := resolve(); e != nil || out != wanted {
		t.Fatal(out, e)
	}
	write(filepath.Join(root, "other", "nested", "firefox-nal"))
	if out, e := resolve(); e == nil || !strings.Contains(out, "IGM_BROWSER_BINARY_AMBIGUOUS") {
		t.Fatal(out, e)
	}
}

func TestDeepinBrowserRuntimeResolver(t *testing.T) {
	apps := discoverGraphicsApps(map[string]map[string]bool{"Linglong": {"org.deepin.browser": true}}, func(string) (string, bool, bool) { return "", false, false })
	if len(apps) != 1 || apps[0].app.probe != "chromium" {
		t.Fatal(apps)
	}
	_, args, ok := sandboxBrowserCommand(apps[0])
	if !ok || args[len(args)-1] != "org.deepin.browser" {
		t.Fatal(args)
	}
	root := t.TempDir()
	if e := os.MkdirAll(filepath.Join(root, "bin"), 0700); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(root, "bin", "browser")
	if e := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0700); e != nil {
		t.Fatal(e)
	}
	out, e := exec.Command("sh", "-c", `set -eu; root=$1; kind=chromium; package_id=org.deepin.browser; `+sandboxBrowserResolver+`printf '%s\n' "$browser"`, "probe", root).CombinedOutput()
	if e != nil || strings.TrimSpace(string(out)) != p {
		t.Fatal(string(out), e)
	}
}
