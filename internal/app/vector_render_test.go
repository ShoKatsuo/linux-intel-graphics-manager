package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestVectorPixelValidation(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			c := color.RGBA{R: 255, A: 255}
			if x >= 16 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	if r := vectorImageResult(b.Bytes()); r.State != healthPass || !strings.Contains(r.Detail, "no demuestra") {
		t.Fatal(r)
	}
	img.Set(4, 4, color.Black)
	b.Reset()
	png.Encode(&b, img)
	if vectorImageResult(b.Bytes()).State != healthFail {
		t.Fatal("bad pixel accepted")
	}
	if vectorImageResult([]byte("invalid")).State != healthSkip {
		t.Fatal("invalid image accepted")
	}
}
func TestVectorPackageCommand(t *testing.T) {
	apps := discoverGraphicsApps(map[string]map[string]bool{"Linglong": {"io.github.inkscape": true}}, func(string) (string, bool, bool) { return "", false, false })
	if len(apps) != 1 {
		t.Fatal(apps)
	}
	tool, args, ok := vectorProbeCommand(apps[0])
	if !ok || tool != "ll-cli" || args[1] != "io.github.inkscape" {
		t.Fatal(tool, args, ok)
	}
	apps[0].id = "org.unknown.App"
	if _, _, ok := vectorProbeCommand(apps[0]); ok {
		t.Fatal("unknown app launched")
	}
}
