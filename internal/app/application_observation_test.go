package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestObservationNeverClaimsFunctionalSuccess(t *testing.T) {
	for _, c := range []struct {
		v     appLiveGraphics
		want  string
		state string
	}{
		{appLiveGraphics{}, "not-observed", healthSkip},
		{appLiveGraphics{running: true}, "running", healthInfo},
		{appLiveGraphics{running: true, access: true}, "access", healthInfo},
		{appLiveGraphics{running: true, access: true, comparable: true}, "idle", healthInfo},
		{appLiveGraphics{running: true, access: true, comparable: true, activity: drmActivity{nanos: 1200000}, interval: time.Second}, "active", healthInfo},
	} {
		got := observationResult(c.v)
		if got.Observation != c.want || got.State != c.state {
			t.Fatal(got)
		}
	}
}
func TestObservationComparableCounters(t *testing.T) {
	a := map[string]drmEngineSample{"client": {exe: "/app\x001\x002", engines: map[string]uint64{"drm-engine-render": 100}}}
	for _, c := range []struct {
		exe   string
		value uint64
		want  bool
	}{{"/app\x001\x002", 100, true}, {"/app\x001\x002", 101, true}, {"/app\x001\x002", 99, false}, {"/app\x001\x003", 101, false}, {"", 101, false}} {
		b := map[string]drmEngineSample{"client": {exe: c.exe, engines: map[string]uint64{"drm-engine-render": c.value}}}
		if comparableDRMClients(a, b) != c.want {
			t.Fatal(c)
		}
	}
}
func TestObservationPreviousEvidenceIsSeparate(t *testing.T) {
	before := healthResult(healthPass, "render passed", "device")
	got := observationResult(appLiveGraphics{})
	got.Subchecks = append(got.Subchecks, previousApplicationResult(before, "2025-01-01T00:00:00Z"))
	if got.State != healthSkip || got.Subchecks[0].State != healthPass || got.Observation != "not-observed" {
		t.Fatal(got)
	}
	a := appInstance{runtime: "Sistema", id: "/usr/bin/example"}
	b := appInstance{runtime: "Flatpak", id: "org.example.App"}
	if applicationID(a) == applicationID(b) || len(applicationID(a)) != 64 {
		t.Fatal("ambiguous id")
	}
}
func TestAndroidEmulatorInventory(t *testing.T) {
	root := t.TempDir()
	sdk := filepath.Join(root, "Android", "Sdk")
	emulator := filepath.Join(sdk, "emulator")
	qemu := filepath.Join(emulator, "qemu", "linux-x86_64", "qemu-system-x86_64")
	if err := os.MkdirAll(filepath.Dir(qemu), 0700); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(emulator, "emulator"), qemu} {
		if err := os.WriteFile(p, []byte("fixture"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a := discoverAndroidEmulators(root, sdk, sdk)
	if len(a) != 1 || a[0].app.name != "Android Emulator" || len(androidEmulatorBinaries(a[0].id)) != 2 {
		t.Fatal(a)
	}
}
func TestObservationRetainsInitialProcess(t *testing.T) {
	result := map[string]appLiveGraphics{}
	first := map[string]appLiveGraphics{"app": {running: true, access: true}}
	mergeLiveSamples(result, nil, first)
	mergeLiveSamples(result, first, nil)
	if !result["app"].running || !result["app"].access || result["app"].activity.active() {
		t.Fatal(result)
	}
}

func TestObservationRejectsSharedClients(t *testing.T) {
	id := "xe/0000:03:00.0/42"
	sample := func(v uint64) drmEngineSample {
		return drmEngineSample{exe: "/app\x001\x002", engines: map[string]uint64{"drm-cycles-rcs": v}}
	}
	a := map[string]drmEngineSample{id: sample(1)}
	b := map[string]drmEngineSample{id: sample(2)}
	if got := activeDRMEngines(a, b); len(got) != 1 || got[0] != "0000:03:00.0 / rcs" {
		t.Fatal(got)
	}
	apps := map[string]appLiveGraphics{"first": {clients: a}, "second": {clients: b}}
	removeSharedApplicationClients(apps)
	if len(a) != 0 || len(b) != 0 {
		t.Fatal("ambiguous client retained")
	}
}
