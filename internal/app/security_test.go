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
