package app

import (
	"graphicsmanager.local/community/internal/platform"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestWizardSeparate(t *testing.T) {
	serverHost = "127.0.0.1:9999"
	m := &Application{token: "test"}
	r := httptest.NewRequest("GET", "http://"+serverHost+"/test/", nil)
	w := httptest.NewRecorder()
	m.serve(w, r)
	b := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(b, "04 · Finalización") || strings.Contains(b, "Centro de pruebas") {
		t.Fatal("installer UI wrong")
	}
	r = httptest.NewRequest("GET", "http://"+serverHost+"/bad/", nil)
	w = httptest.NewRecorder()
	m.serve(w, r)
	if w.Code != 404 {
		t.Fatal("token not enforced")
	}
	if e := m.do(Request{Action: "launch"}); e == nil {
		t.Fatal("manager action accepted by installer")
	}
}
func TestDistroFamily(t *testing.T) {
	for _, id := range []string{"deepin", "debian", "ubuntu", "linuxmint", "neon"} {
		_, f := platform.ParseOS("ID=" + id)
		if !strings.Contains(f, "APT") {
			t.Fatal(id, f)
		}
	}
	_, f := platform.ParseOS("ID=manjaro")
	if !strings.Contains(f, "Pacman") {
		t.Fatal(f)
	}
}

func TestSeparateSessionLocks(t *testing.T) {
	dir := t.TempDir()
	a, e := takeLock(filepath.Join(dir, "installer.lock"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := takeLock(filepath.Join(dir, "manager.lock"))
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	if f, e := takeLock(filepath.Join(dir, "installer.lock")); e == nil {
		f.Close()
		t.Fatal("duplicate lock allowed")
	}
	a.Close()
	c, e := takeLock(filepath.Join(dir, "installer.lock"))
	if e != nil {
		t.Fatal("stale file blocked reopening", e)
	}
	c.Close()
}
func TestOperationLockAndClose(t *testing.T) {
	old := state
	state = t.TempDir()
	defer func() { state = old }()
	a, e := takeLock(filepath.Join(state, "session.lock"))
	if e != nil {
		t.Fatal(e)
	}
	m := &Application{quit: make(chan struct{}), r: Report{Busy: true}}
	if f, e := m.acquireOperation("install"); e == nil {
		if f != nil {
			f.Close()
		}
		t.Fatal("legacy lock bypass")
	}
	if m.requestCloseIfIdle() {
		t.Fatal("closed during operation")
	}
	a.Close()
	f, e := m.acquireOperation("install")
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	m.r.Busy = false
	if !m.requestCloseIfIdle() {
		t.Fatal("idle close failed")
	}
	if m.start(Request{Action: "scan"}) {
		t.Fatal("started while closing")
	}
}
func TestManagerDelegates(t *testing.T) {
	old := product
	product = "manager"
	defer func() { product = old }()
	m := &Application{}
	if e := m.do(Request{Action: "install", Mesa: true}); e == nil || !strings.Contains(e.Error(), "asistente") {
		t.Fatal("manager did not delegate", e)
	}
}
