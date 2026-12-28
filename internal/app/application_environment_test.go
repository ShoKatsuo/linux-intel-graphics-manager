package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageEnvironmentEvidence(t *testing.T) {
	a := appInstance{runtime: "Linglong", id: "org.example.player"}
	if _, _, ok := runtimeGraphicsCommand(a, nil); ok {
		t.Fatal("uninstalled package")
	}
	tool, args, ok := runtimeGraphicsCommand(a, map[string]map[string]bool{"Linglong": {a.id: true}})
	if !ok || tool != "ll-cli" || args[1] != a.id || args[3] != "/bin/sh" {
		t.Fatal(tool, args, ok)
	}
	r := runtimeGraphicsResult("IGM_RUNTIME_DRM=/dev/dri/renderD128\n")
	if r.State != healthInfo || !strings.Contains(r.Evidence, "DRM") {
		t.Fatal(r)
	}
	if runtimeGraphicsResult("nothing").State != healthSkip {
		t.Fatal("empty evidence")
	}
	if packageExecutable("/opt/apps/org.example.player-other/files/bin/player", a.id) {
		t.Fatal("prefix collision")
	}
	if flatpakInstanceID("[Application]\nname=org.example.Player\n") != "org.example.Player" {
		t.Fatal("metadata")
	}
	if flatpakInstanceID("[Instance]\nname=org.example.Player\n") != "" {
		t.Fatal("wrong section")
	}
}
func TestAndroidGraphicsConfigurationModes(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.ini")
	for _, c := range []struct{ text, want string }{{"hw.gpu.enabled=yes\nhw.gpu.mode=host\n", "host"}, {"hw.gpu.enabled=no\nhw.gpu.mode=host\n", "disabled"}, {"hw.gpu.mode=swiftshader_indirect\n", "swiftshader_indirect"}} {
		if e := os.WriteFile(p, []byte(c.text), 0600); e != nil {
			t.Fatal(e)
		}
		if got := avdGraphicsMode(p); got != c.want {
			t.Fatal(got, c.want)
		}
	}
}
func TestJavaGraphicsEvidence(t *testing.T) {
	if r := javaGraphicsResult("IGM_JAVA_ACCELERATED\n", nil); r.State != healthInfo {
		t.Fatal(r)
	}
	if r := javaGraphicsResult("IGM_JAVA_SOFTWARE\n", nil); r.State != healthInfo {
		t.Fatal(r)
	}
	if r := javaGraphicsResult("unknown", nil); r.State != healthSkip {
		t.Fatal(r)
	}
}

func TestObservationKeepsActivityAcrossSnapshots(t *testing.T) {
	sample := func(n uint64, id string) map[string]appLiveGraphics {
		return map[string]appLiveGraphics{"app": {running: true, access: true, clients: map[string]drmEngineSample{"client": {exe: "/bin/app\x00" + id, engines: map[string]uint64{"drm-engine-render": n}}}}}
	}
	out := map[string]appLiveGraphics{}
	a, b, c := sample(100, "1"), sample(150, "1"), sample(900, "2")
	mergeLiveSamples(out, a, b)
	mergeLiveSamples(out, b, c)
	if out["app"].activity.nanos != 50 || !out["app"].access {
		t.Fatal(out)
	}
	mergeLiveSamples(out, c, map[string]appLiveGraphics{})
	if out["app"].activity.nanos != 50 {
		t.Fatal("lost evidence")
	}
}
