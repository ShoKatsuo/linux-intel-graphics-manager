package app

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLinglongVersionGate(t *testing.T) {
	for _, v := range []string{"ll-cli version 1.14.0", "1.15.2"} {
		if !linglongDropInsSupported(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"1.12.2", "1.13.9", "2.0.0", "unknown"} {
		if linglongDropInsSupported(v) {
			t.Fatal(v)
		}
	}
}
func TestLinglongPackageScope(t *testing.T) {
	in := strings.Join([]string{"/usr/local/lib/libigc.so.2", "/usr/lib/x86_64-linux-gnu/libze_loader.so.1", "/usr/lib/x86_64-linux-gnu/libc.so.6", "/usr/lib/x86_64-linux-gnu/libstdc++.so.6", "/usr/lib/libEGL.so.1", "/tmp/libigc.so.2", "/usr/lib/../lib/libigc.so.2", "/usr/local/lib/libigc-clang.so.23.0git"}, "\n")
	want := []string{"/usr/local/lib/libigc.so.2", "/usr/lib/x86_64-linux-gnu/libze_loader.so.1", "/usr/local/lib/libigc-clang.so.23.0git"}
	if got := packageLibraries(in); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
func TestLinglongConfigOwnership(t *testing.T) {
	root := t.TempDir()
	bundle := filepath.Join(root, "bundle-test")
	c := bridgeConfig(bundle, "/runtime/lib", true)
	if c.Env["LD_LIBRARY_PATH"] != linglongMount+"/lib:/runtime/lib" || c.Env["OCL_ICD_VENDORS"] != linglongMount+"/icd" || len(c.Mounts) != 1 || !reflect.DeepEqual(c.Mounts[0].Options, []string{"rbind", "ro", "nosuid", "nodev"}) {
		t.Fatal(c)
	}
	b, _ := json.Marshal(c)
	if got, ok := bridgeOwned(b, root); !ok || got != bundle {
		t.Fatal(got, ok)
	}
	c.Mounts[0].Source = "/tmp/bundle-test"
	b, _ = json.Marshal(c)
	if _, ok := bridgeOwned(b, root); ok {
		t.Fatal("foreign bundle accepted")
	}
	if _, e := linglongConfigDir("../outside"); e == nil {
		t.Fatal("invalid app id")
	}
	if !linglongHasApp("org.blender Blender 5.3\n", linglongBlender) || linglongHasApp("org.blender.fake Blender\n", linglongBlender) {
		t.Fatal("app ID detection")
	}
}

func TestRTASProbeRequiresRender(t *testing.T) {
	for _, output := range []string{"\nIGM_ONEAPI_OK\n", "\nIGM_ONEAPI_RTAS_OK\nHardware Raytracing is not available", "IGM_ONEAPI_RTAS_OK", "\nIGM_DEVICES Arc\n"} {
		if rtasProbePassed([]byte(output), nil) {
			t.Fatal("false pass", output)
		}
	}
	if !rtasProbePassed([]byte("Blender\nIGM_ONEAPI_RTAS_OK\nBlender quit\n"), nil) {
		t.Fatal("real success marker rejected")
	}
}
