package compute

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpectedDevice(t *testing.T) {
	out := "LEVEL_ZERO_GPU 8086:a780 API 1.12 Integrated\nLEVEL_ZERO_GPU 8086:e20b API 1.12 Arc\n"
	if !hasDevice(out, "0xe20b") || hasDevice(out, "0xffff") || hasDevice("unrelated 8086:e20b", "0xe20b") {
		t.Fatal("incorrect device matching")
	}
}
func TestStagingRejectsLinks(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "iga-compute-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	if e = os.Symlink("/etc/passwd", filepath.Join(dir, artifacts()[0].Name)); e != nil {
		t.Fatal(e)
	}
	if e = copyStaged(dir, t.TempDir(), uint32(os.Getuid())); e == nil {
		t.Fatal("symbolic link accepted")
	}
	if e = copyStaged("/etc", t.TempDir(), uint32(os.Getuid())); e == nil {
		t.Fatal("invalid root accepted")
	}
}
func TestPinnedCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range artifacts() {
		if seen[a.Name] || !hashPattern.MatchString(a.SHA256) || filepath.Base(a.Name) != a.Name {
			t.Fatalf("invalid artifact: %s", a.Name)
		}
		seen[a.Name] = true
	}
}

func TestPreserveNewerLoader(t *testing.T) {
	a := artifacts()
	got := selectAssets(map[string]string{"libze1:amd64": "1.37.0"}, a)
	if len(got) != len(a)-1 {
		t.Fatal(got)
	}
	for _, v := range got {
		if v.Name == a[len(a)-1].Name {
			t.Fatal("downgrade staged")
		}
	}
}
