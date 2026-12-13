package app

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

const desktopHelper = "/usr/lib/intel-graphics-assistant/graphics-window"

type windowController struct {
	mu            sync.Mutex
	info          sessionInfo
	app           *Application
	process       *exec.Cmd
	command       func(string, ...string) *exec.Cmd
	done          chan struct{}
	ready, closed bool
}

func (w *windowController) activate() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return errors.New("La sesión está finalizando")
	}
	w.app.mu.Lock()
	closing := w.app.closing
	w.app.mu.Unlock()
	if closing {
		return errors.New("La sesión está finalizando")
	}
	if w.process != nil {
		if !w.ready {
			return nil
		}
		return w.process.Process.Signal(syscall.SIGUSR1)
	}
	command := w.command
	if command == nil {
		command = exec.Command
	}
	c := command(desktopHelper, product, w.info.URL)
	c.Stderr = os.Stderr
	if product == "manager" {
		value := "0"
		if loadPreferences(state).Tray {
			value = "1"
		}
		c.Env = append(os.Environ(), "GRAPHICS_TRAY="+value)
	}
	pipe, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	if err = c.Start(); err != nil {
		return fmt.Errorf("No se pudo abrir la ventana del asistente: %w", err)
	}
	w.process, w.done, w.ready = c, make(chan struct{}), false
	done := w.done
	w.app.windowOpened()
	go func() {
		scanner := bufio.NewScanner(pipe)
		for scanner.Scan() {
			if scanner.Text() == "READY" {
				w.mu.Lock()
				if w.process == c {
					w.ready = true
				}
				w.mu.Unlock()
			}
		}
		if err := c.Wait(); err != nil {
			fmt.Fprintln(os.Stderr, "Graphics window:", err)
		}
		w.mu.Lock()
		if w.process == c {
			w.process, w.ready = nil, false
			w.app.markWindowClosed()
		}
		close(done)
		w.mu.Unlock()
	}()
	return nil
}

func (w *windowController) shutdown() bool {
	w.mu.Lock()
	w.closed = true
	c, done := w.process, w.done
	w.mu.Unlock()
	if c == nil {
		return true
	}
	_ = c.Process.Signal(syscall.SIGTERM)
	select {
	case <-done:
		return true
	case <-time.After(4 * time.Second):
		return false
	}
}
func requestActivation(s sessionInfo) error {
	req, err := http.NewRequest("POST", s.URL+"activate", bytes.NewBufferString("{}"))
	if err != nil {
		return err
	}
	u, err := url.Parse(s.URL)
	if err != nil {
		return err
	}
	req.Header.Set("Origin", u.Scheme+"://"+u.Host)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("La sesión está abierta. Vuelve a su ventana o espera a que termine la operación.")
	}
	return nil
}

func (w *windowController) toggleTray() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.process != nil && w.ready {
		_ = w.process.Process.Signal(syscall.SIGUSR2)
	}
}
