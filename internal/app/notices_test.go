package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreserveNotices(t *testing.T) {
	source, destination := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"LICENSE", "nested/COPYING.txt", "nested/file.c"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := preserveNotices(source, destination); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"LICENSE", "nested/COPYING.txt"} {
		if got := read(filepath.Join(destination, name)); got != name {
			t.Fatalf("notice %s: %q", name, got)
		}
	}
	if exists(filepath.Join(destination, "nested/file.c")) {
		t.Fatal("copied non-notice")
	}
	if err := preserveNotices(t.TempDir(), destination); err == nil {
		t.Fatal("missing notices accepted")
	}
}

func TestDebCopyright(t *testing.T) {
	root, destination := t.TempDir(), t.TempDir()
	dir := filepath.Join(root, "usr/share/doc/example")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "copyright"), []byte("notice"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := preserveDebCopyright(root, "example", destination); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(destination, "copyright")) != "notice" {
		t.Fatal("missing notice")
	}
	if err := os.Remove(filepath.Join(dir, "copyright")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(destination, "copyright"), filepath.Join(dir, "copyright")); err != nil {
		t.Fatal(err)
	}
	if err := preserveDebCopyright(root, "example", destination); err == nil {
		t.Fatal("external symlink accepted")
	}
}
