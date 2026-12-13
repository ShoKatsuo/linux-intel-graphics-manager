package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyBinary(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "system-manager")
	local := filepath.Join(home, ".local/bin/intel-graphics-manager")
	if err := os.MkdirAll(filepath.Dir(local), 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{target, local} {
		if err := os.WriteFile(path, []byte("binary"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	launcher := filepath.Join(home, ".local/share/applications/intel-graphics-manager-community.desktop")
	if err := os.MkdirAll(filepath.Dir(launcher), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(launcher, []byte(legacyLauncher(local)), 0644); err != nil {
		t.Fatal(err)
	}
	known := func(string) bool { return true }
	if err := migrate(home, target, known); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(launcher); !os.IsNotExist(err) {
		t.Fatal("legacy launcher not removed", err)
	}
	if link, err := os.Readlink(local); err != nil || link != target {
		t.Fatal(link, err)
	}
	if err := migrate(home, target, known); err != nil {
		t.Fatal(err)
	}
}
func TestPreserveUnknown(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "system-manager")
	local := filepath.Join(home, ".local/bin/intel-graphics-manager")
	if err := os.MkdirAll(filepath.Dir(local), 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{target, local} {
		if err := os.WriteFile(path, []byte("custom"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := MigrateManager(home, target); err == nil {
		t.Fatal("unknown accepted")
	}
	if value, err := os.ReadFile(local); err != nil || string(value) != "custom" {
		t.Fatal(string(value), err)
	}
}
