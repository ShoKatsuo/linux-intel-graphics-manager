package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Session lock files remain on disk. The kernel releases the lock on exit.
// Never unlink a lock while it may be held by another process.
func takeLock(path string) (*os.File, error) {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}

type sessionInfo struct {
	URL, Profile string
	PID          int
}

var sessionURLPattern = regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]{1,5}/[a-f0-9]{64}/$`)

func getSession(path string) (sessionInfo, error) {
	var s sessionInfo
	b, e := os.ReadFile(path)
	if e != nil {
		return s, e
	}
	if e = json.Unmarshal(b, &s); e != nil {
		return s, e
	}
	if !sessionURLPattern.MatchString(s.URL) || s.PID <= 0 {
		return s, errors.New("sesión no válida")
	}
	if s.Profile != "" && (filepath.Dir(s.Profile) != state || !strings.HasPrefix(filepath.Base(s.Profile), "browser-"+product+"-")) {
		return s, errors.New("perfil no válido")
	}
	u, e := url.Parse(s.URL)
	if e != nil || u.Hostname() != "127.0.0.1" {
		return s, errors.New("URL no válida")
	}
	c := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := c.Get(s.URL + "status")
	if e != nil {
		return s, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return s, errors.New("sesión no disponible")
	}
	var report Report
	if e = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&report); e != nil || report.Mode != product {
		return s, errors.New("sesión distinta")
	}
	if report.ApplicationVersion != version {
		return s, errors.New("Hay una versión anterior en ejecución; ciérrala antes de abrir la nueva.")
	}
	return s, nil
}
func saveSession(path string, s sessionInfo) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".session-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func reactivate(path string) error {
	for i := 0; i < 8; i++ {
		if s, err := getSession(path); err == nil {
			if err = requestActivation(s); err == nil {
				return nil
			}
		} else if strings.Contains(err.Error(), "versión anterior") {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("Hay una sesión activa que aún no responde. No se abrirá otra ventana.")
}
func (m *Application) requestCloseIfIdle() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.r.Busy {
		return false
	}
	m.closing = true
	m.once.Do(func() { close(m.quit) })
	return true
}
func (m *Application) windowOpened() {
	m.mu.Lock()
	m.windowClosedAt = time.Time{}
	m.mu.Unlock()
}
func (m *Application) markWindowClosed() { m.mu.Lock(); m.windowClosedAt = time.Now(); m.mu.Unlock() }
func (m *Application) closeExpired(now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.r.Busy || m.closing {
		return false
	}
	if !m.windowClosedAt.IsZero() && now.Sub(m.windowClosedAt) >= 2*time.Second {
		m.closing = true
		m.once.Do(func() { close(m.quit) })
		return true
	}
	return false
}
func (m *Application) watchSession() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-m.quit:
			return
		case now := <-t.C:
			if m.closeExpired(now) {
				return
			}
		}
	}
}
func (m *Application) acquireOperation(action string) (*os.File, error) {
	if action == "scan" || action == "check-updates" || action == "open-installer" {
		return nil, nil
	}
	// Also coordinates with 0.2/0.3, which used session.lock for their entire lifetime.
	f, e := takeLock(filepath.Join(state, "session.lock"))
	if e != nil {
		return nil, fmt.Errorf("Otra operación o una versión anterior sigue abierta. Ciérrala desde su ventana antes de continuar (%w)", e)
	}
	return f, nil
}
func (m *Application) runAction(r Request) error {
	f, e := m.acquireOperation(r.Action)
	if e != nil {
		return e
	}
	if f != nil {
		defer f.Close()
	}
	return m.do(r)
}
func startInstalledWizard() error {
	path := "/usr/bin/intel-graphics-installer"
	if !exists(path) {
		return errors.New("No se encontró Graphics Driver Installer. Repara la instalación de la aplicación.")
	}
	c := exec.Command(path)
	if e := c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
func (m *Application) closeServer(srv *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
