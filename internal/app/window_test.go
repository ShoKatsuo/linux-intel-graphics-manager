package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFindManagedWindow(t *testing.T) {
	output := "0x01200001  0  42  chromium.chromium host Other window\n0x01400001  0  88  app.intel-graphics-installer host Graphics Installer\n0x01600001  0  99  app.intel-graphics-manager host Graphics Manager"
	for _, tc := range []struct {
		class string
		pid   int
		id    string
	}{{"intel-graphics-installer", 0, "0x01400001"}, {"intel-graphics-manager", 0, "0x01600001"}, {"unknown", 42, "0x01200001"}, {"unknown", 0, ""}} {
		got, ok := findWindow(output, tc.class, tc.pid)
		if ok != (tc.id != "") || got.ID != tc.id {
			t.Fatalf("got %+v %v", got, ok)
		}
	}
}
func TestWindowClosureRespectsOperation(t *testing.T) {
	m := &Application{quit: make(chan struct{}), r: Report{Busy: true}}
	m.markWindowClosed()
	later := time.Now().Add(3 * time.Second)
	if m.closeExpired(later) {
		t.Fatal("closed during operation")
	}
	m.r.Busy = false
	m.windowOpened()
	if m.closeExpired(later) {
		t.Fatal("closed after reopening")
	}
	m.markWindowClosed()
	if m.closeExpired(time.Now()) {
		t.Fatal("no grace period")
	}
	if !m.closeExpired(later) {
		t.Fatal("idle window did not close")
	}
	select {
	case <-m.quit:
	default:
		t.Fatal("quit not signaled")
	}
}
func TestActivationDoesNotLaunchOnFailure(t *testing.T) {
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if r.Method != "POST" || r.URL.Path != "/activate" || r.Header.Get("Origin") == "" {
			t.Error("invalid activation")
		}
		http.Error(w, "Busy", 409)
	}))
	defer srv.Close()
	if err := requestActivation(sessionInfo{URL: srv.URL + "/"}); err == nil || !strings.Contains(err.Error(), "sesión") {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal(count)
	}
}
