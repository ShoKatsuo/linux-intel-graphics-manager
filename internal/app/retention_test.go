package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRetentionKeepsLatestAndUnknown(t *testing.T) {
	root := filepath.Join(t.TempDir(), "driver")
	old := root + ".backup-20261201-000000.000001"
	keep := root + ".backup-20261202-000000.000001"
	legacy := root + ".backup-20261101-000000.000001"
	link := root + ".backup-20261203-000000.000001"
	for _, p := range []string{old, keep, legacy} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{old, keep} {
		if err := markBackup(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(legacy, link); err != nil {
		t.Fatal(err)
	}
	if err := pruneBackups(root, keep); err != nil {
		t.Fatal(err)
	}
	if exists(old) || !exists(keep) || !exists(legacy) || !exists(link) {
		t.Fatal("unsafe retention")
	}
}
func TestInstallationRequiresTerms(t *testing.T) {
	old := product
	product = "installer"
	defer func() { product = old }()
	m := &Application{}
	if err := m.do(Request{Action: "install", InstallManager: true}); err == nil || err.Error() != "Debes aceptar los términos antes de instalar." {
		t.Fatal("terms not enforced", err)
	}
}

func TestCleanModeDoesNotReinstallSystemGraphics(t *testing.T) {
	clean := Request{Mode: "clean", Mesa: true, Compute: true, Media: true}
	graphics := graphicsRequest(clean)
	if graphics.Mode != "update" || !graphics.Mesa || clean.Mode != "clean" {
		t.Fatal("clean mode must be scoped to local components")
	}
}
