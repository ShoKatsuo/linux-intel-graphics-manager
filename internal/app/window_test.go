package app

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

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

func TestSingleWindowProcess(t *testing.T) {
	m := &Application{quit: make(chan struct{})}
	starts := 0
	w := &windowController{app: m, info: sessionInfo{URL: "http://127.0.0.1:1/"}, command: func(_ string, _ ...string) *exec.Cmd {
		starts++
		return exec.Command("sh", "-c", "trap ':' USR1; trap 'exit 0' TERM; echo READY; while :; do sleep 0.05; done")
	}}
	if err := w.activate(); err != nil {
		t.Fatal(err)
	}
	defer w.shutdown()
	deadline := time.Now().Add(time.Second * 3)
	for {
		w.mu.Lock()
		ready := w.ready
		w.mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("window not ready")
		}
		time.Sleep(time.Millisecond * 10)
	}
	if err := w.activate(); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatalf("started %d windows", starts)
	}
	if !w.shutdown() {
		t.Fatal("window did not terminate")
	}
	m.mu.Lock()
	closed := !m.windowClosedAt.IsZero()
	m.mu.Unlock()
	if !closed {
		t.Fatal("session not notified")
	}
}
