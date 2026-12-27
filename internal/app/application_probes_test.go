package app

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestBrowserProbeEvidence(t *testing.T) {
	for _, tc := range []struct {
		body string
		err  error
		want string
	}{
		{"PIXEL_OK|ANGLE (Intel, Mesa Intel Graphics)", nil, healthPass},
		{"PIXEL_OK|ANGLE (Intel, SwiftShader)", nil, healthFail},
		{"PIXEL_OK|llvmpipe", nil, healthFail},
		{"PIXEL_OK|", nil, healthInfo},
		{"BAD_PIXEL", nil, healthFail},
		{"NO_CONTEXT", nil, healthFail},
		{"PIXEL_OK|Intel", errors.New("timeout"), healthSkip},
	} {
		if got := browserProbeResult(`<pre id="igm-result">`+tc.body+`</pre>`, tc.err); got.State != tc.want {
			t.Fatal(tc, got)
		}
	}
	if browserProbeResult(`out.textContent='PIXEL_OK|Intel'`, nil).State != healthSkip {
		t.Fatal("script source accepted")
	}
}
func TestMPVProbeEvidence(t *testing.T) {
	out := "Using hardware decoding (vaapi-copy).\nExiting... (End of file)"
	if mpvProbeResult(out, nil, 30).State != healthPass {
		t.Fatal("valid sample rejected")
	}
	for _, tc := range []struct {
		out    string
		frames int
	}{{out, 29}, {out + "\nFalling back to software", 30}, {"Exiting... (End of file)", 30}} {
		if mpvProbeResult(tc.out, nil, tc.frames).State != healthFail {
			t.Fatal(tc)
		}
	}
}
func TestDesktopMetadataAndObservedAccess(t *testing.T) {
	d := graphicsDesktop{id: "demo.desktop", name: "Demo", runtime: "Sistema", categories: []string{"Game"}}
	a := appInstance{app: graphicsApp{name: "Demo"}, runtime: "Sistema", id: d.id}
	if appCategory(a, []graphicsDesktop{d}) != "Juegos" {
		t.Fatal("category lost")
	}
	if observedNativeApp(a, map[string]bool{"Demo": true}) {
		t.Fatal("matched display name")
	}
	if _, ok := nativeProbeCommand(a); ok {
		t.Fatal("desktop metadata granted execution")
	}
	dir := filepath.Join(t.TempDir(), "icons")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "test.png")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 16, 16))); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if readAppPNG(path) == "" {
		t.Fatal("valid icon rejected")
	}
	if e = os.WriteFile(path, []byte("invalid"), 0600); e != nil {
		t.Fatal(e)
	}
	if readAppPNG(path) != "" {
		t.Fatal("invalid icon accepted")
	}
}
