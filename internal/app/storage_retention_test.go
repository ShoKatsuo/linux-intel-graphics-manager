package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSourceRetentionPreservesActivePreviousAndUnknown(t *testing.T) {
	root := t.TempDir()
	mk := func(name string) {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(p+"/lib", 0700); err != nil {
			t.Fatal(err)
		}
		for n, v := range map[string]string{".validated": "26.3.3 1.4.372\n", ".sources": "https://github.com/KhronosGroup/Vulkan-Headers.git v1.4.372 0123456789012345678901234567890123456789\nhttps://github.com/KhronosGroup/Vulkan-Loader.git v1.4.372 0123456789012345678901234567890123456789\nhttps://gitlab.freedesktop.org/mesa/mesa.git mesa-26.3.3 0123456789012345678901234567890123456789\n", "lib/libGLX_mesa.so.0": "lib", "lib/libvulkan.so.1": "lib"} {
			if err := os.WriteFile(filepath.Join(p, n), []byte(v), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	active, previous, old, busy := "source-26.3.3-40", "source-26.3.3-30", "source-26.3.3-10", "source-26.3.3-20"
	for _, n := range []string{active, previous, old, busy} {
		mk(n)
	}
	unknown := "source-26.3.3-5"
	os.Mkdir(filepath.Join(root, unknown), 0700)
	os.Symlink(filepath.Join(root, active), filepath.Join(root, "source-26.3.3-50"))
	if err := os.WriteFile(filepath.Join(root, "source-current"), []byte(active), 0600); err != nil {
		t.Fatal(err)
	}
	n, err := retainSources(root, "graphics", previous, func(p string) bool { return filepath.Base(p) == busy })
	if err != nil || n != 1 || exists(filepath.Join(root, old)) || read(filepath.Join(root, "source-previous")) != previous {
		t.Fatal(n, err)
	}
	for _, p := range []string{active, previous, busy, unknown, "source-26.3.3-50"} {
		if !exists(filepath.Join(root, p)) {
			t.Fatal("removed", p)
		}
	}
	n, err = retainSources(root, "graphics", "", func(string) bool { return false })
	if n != 1 || err != nil || exists(filepath.Join(root, busy)) {
		t.Fatal(n, err)
	}
}
func TestLogRetention(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	for _, n := range []string{"20260101-000000.000001.log", "20260102-000000.000001.log", "20260103-000000.000001.log", "20260104-000000.000001.log", "other.log"} {
		p := filepath.Join(root, n)
		os.WriteFile(p, []byte("x"), 0600)
		os.Chtimes(p, now.Add(-8*24*time.Hour), now.Add(-8*24*time.Hour))
	}
	lock, err := takeLock(filepath.Join(root, "20260101-000000.000001.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	pruneOperationLogs(root, now)
	if exists(filepath.Join(root, "20260102-000000.000001.log")) || !exists(filepath.Join(root, "20260101-000000.000001.log")) || !exists(filepath.Join(root, "other.log")) || !exists(filepath.Join(root, "20260103-000000.000001.log")) {
		t.Fatal("unsafe log pruning")
	}
}

func TestRecentLogRetentionIsBounded(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	for i := 1; i <= 12; i++ {
		path := filepath.Join(root, fmt.Sprintf("20261227-1400%02d.000001.log", i))
		if err := os.WriteFile(path, []byte("diagnostic"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, now, now); err != nil {
			t.Fatal(err)
		}
	}
	busy := filepath.Join(root, "20261227-140001.000001.log")
	lock, err := takeLock(busy)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	unknown := filepath.Join(root, "manual.log")
	if err := os.WriteFile(unknown, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "20200101-000000.000001.log")
	if err := os.Symlink(unknown, link); err != nil {
		t.Fatal(err)
	}
	if got := pruneOperationLogs(root, now); got != 6 {
		t.Fatalf("removed %d, want 6", got)
	}
	for i := 8; i <= 12; i++ {
		if !exists(filepath.Join(root, fmt.Sprintf("20261227-1400%02d.000001.log", i))) {
			t.Fatal("recent log lost", i)
		}
	}
	for _, path := range []string{busy, unknown, link} {
		if _, err := os.Lstat(path); err != nil {
			t.Fatal(path, err)
		}
	}
	lock.Close()
	if got := pruneOperationLogs(root, now); got != 1 {
		t.Fatalf("after release removed %d, want 1", got)
	}
}
