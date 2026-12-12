package app

import (
	"archive/tar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnsafeArchive(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "archive.tar")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	w := tar.NewWriter(f)
	if err = w.WriteHeader(&tar.Header{Name: "src/../../escape", Mode: 0600, Size: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err = w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "extract")
	if err = os.Mkdir(dest, 0700); err != nil {
		t.Fatal(err)
	}
	if err = untar(file, dest); err == nil {
		t.Fatal("traversal accepted")
	}
	if exists(filepath.Join(root, "escape")) {
		t.Fatal("archive escaped destination")
	}
}
func TestOriginAndHost(t *testing.T) {
	old := serverHost
	serverHost = "127.0.0.1:9999"
	defer func() { serverHost = old }()
	a := &Application{token: "test", quit: make(chan struct{})}
	for _, tc := range []struct {
		url, origin string
		code        int
	}{{"http://127.0.0.1:9999/test/quit", "https://example.org", 403}, {"http://example.org/test/quit", "http://127.0.0.1:9999", 404}, {"http://127.0.0.1:9999/wrong/quit", "http://127.0.0.1:9999", 404}} {
		r := httptest.NewRequest("POST", tc.url, strings.NewReader("{}"))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.serve(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s: %d", tc.url, w.Code)
		}
	}
}
func TestInstallManagerPayload(t *testing.T) {
	oldHome, oldPayload, oldRole := home, managerPayload, product
	defer func() { home, managerPayload, product = oldHome, oldPayload, oldRole }()
	home = t.TempDir()
	product = "installer"
	managerPayload = nil
	if err := installManager(); err == nil {
		t.Fatal("missing payload accepted")
	}
	managerPayload = []byte("test payload")
	if err := installManager(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(home, ".local/bin/intel-graphics-manager")
	if read(p) != "test payload" {
		t.Fatal("payload missing")
	}
	if i, e := os.Stat(p); e != nil || i.Mode().Perm() != 0755 {
		t.Fatal(i, e)
	}
	if !strings.Contains(read(filepath.Join(home, ".local/share/applications/intel-graphics-manager-community.desktop")), "Exec=") {
		t.Fatal("desktop missing")
	}
}
