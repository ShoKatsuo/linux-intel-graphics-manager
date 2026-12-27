package app

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os/exec"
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
