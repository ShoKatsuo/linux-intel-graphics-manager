package compute

import (
	"context"
	"graphicsmanager.local/community/internal/domain/aptplan"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestArchiveMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, pkg, version, arch string
		want                     bool
	}{
		{"intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-core-2", "2.43.9", "amd64", true},
		{"intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-core-2", "1:2.43.9+23453", "amd64", true},
		{"intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-core-2", "2.43.8", "amd64", false},
		{"intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-opencl-2", "2.43.9", "amd64", false},
		{"intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-core-2", "2.43.9", "i386", false},
		{"intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-core-2", "2.43.9+23454", "amd64", false},
		{"libze1_1.36.0+u22.04_amd64.deb", "libze1", "1.36.0", "amd64", true},
		{"intel-opencl-icd_26.44.40734.8-0_amd64.deb", "intel-opencl-icd", "26.44.40734.8", "amd64", false},
	} {
		if got := archiveMatches(tc.name, aptplan.Change{Package: tc.pkg, New: tc.version, Arch: tc.arch}); got != tc.want {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}

func TestReadArchiveControlVersion(t *testing.T) {
	if _, err := exec.LookPath("dpkg-deb"); err != nil {
		t.Skip("dpkg-deb unavailable")
	}
	root := t.TempDir()
	control := filepath.Join(root, "DEBIAN")
	if err := os.Mkdir(control, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(control, "control"), []byte("Package: intel-igc-core-2\nVersion: 2.43.9\nArchitecture: amd64\nMaintainer: Fixture <test@example.invalid>\nDescription: Metadata fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	name := "intel-igc-core-2_2.43.9+23453_amd64.deb"
	path := filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("dpkg-deb", "--build", root, path).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	c, err := metadata(context.Background(), path)
	if err != nil || c.New != "2.43.9" || !archiveMatches(name, c) {
		t.Fatalf("%+v: %v", c, err)
	}
}
