package app

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func windowClass(role string) string { return "intel-graphics-" + role }
func desktopID(role string) string {
	if role == "installer" {
		return "intel-graphics-assistant-community.desktop"
	}
	return "intel-graphics-manager-community.desktop"
}

type desktopWindow struct {
	ID, Class string
	PID       int
}

// wmctrl -lpx lists managed X11 windows, including minimized windows.
func findWindow(output, class string, pid int) (desktopWindow, bool) {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		n, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}
		if (pid > 0 && n == pid) || fields[3] == class || strings.HasSuffix(fields[3], "."+class) {
			if strings.HasPrefix(fields[0], "0x") {
				return desktopWindow{fields[0], fields[3], n}, true
			}
		}
	}
	return desktopWindow{}, false
}

func managedWindow(pid int) (desktopWindow, bool) {
	if os.Getenv("DISPLAY") == "" || !has("wmctrl") {
		return desktopWindow{}, false
	}
	output, err := capture("", nil, "wmctrl", "-lpx")
	if err != nil {
		return desktopWindow{}, false
	}
	return findWindow(output, windowClass(product), pid)
}

func identifyWindow(w desktopWindow) {
	class := windowClass(product)
	if has("xdotool") && w.Class != class+"."+class {
		_, _ = capture("", nil, "xdotool", "set_window", "--class", class, "--classname", class, w.ID)
	}
}

func openWindow(s sessionInfo) (*exec.Cmd, error) {
	if s.Profile == "" {
		return nil, errors.New("No hay un perfil de ventana independiente")
	}
	for _, name := range []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
		if !has(name) {
			continue
		}
		args := []string{"--app=" + s.URL, "--user-data-dir=" + s.Profile, "--class=" + windowClass(product), "--no-first-run", "--no-proxy-server", "--no-default-browser-check", "--disable-background-mode", "--window-size=1000,720"}
		if os.Getenv("XDG_SESSION_TYPE") == "x11" {
			args = append(args, "--ozone-platform=x11")
		}
		c := exec.Command(name, args...)
		for _, v := range os.Environ() {
			if !strings.HasPrefix(v, "CHROME_DESKTOP=") {
				c.Env = append(c.Env, v)
			}
		}
		c.Env = append(c.Env, "CHROME_DESKTOP="+desktopID(product))
		if err := c.Start(); err == nil {
			return c, nil
		}
	}
	return nil, errors.New("No se encontró un navegador compatible. Abre el asistente desde un escritorio con Chrome, Chromium o Edge.")
}

type windowController struct {
	mu      sync.Mutex
	info    sessionInfo
	app     *Application
	process *exec.Cmd
	done    chan struct{}
	closed  bool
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
		if x, ok := managedWindow(w.process.Process.Pid); ok {
			identifyWindow(x)
			if _, err := capture("", nil, "wmctrl", "-ia", x.ID); err == nil {
				return nil
			}
		}
		return errors.New("El asistente ya está abierto. Selecciona su ventana en el muelle o con Alt+Tab.")
	}
	c, err := openWindow(w.info)
	if err != nil {
		return err
	}
	w.process = c
	w.done = make(chan struct{})
	done := w.done
	w.app.windowOpened()
	go func() {
		_ = c.Wait()
		w.mu.Lock()
		if w.process == c {
			w.process = nil
			w.app.markWindowClosed()
		}
		close(done)
		w.mu.Unlock()
	}()
	go func() {
		for i := 0; i < 40; i++ {
			select {
			case <-done:
				return
			case <-time.After(250 * time.Millisecond):
			}
			if x, ok := managedWindow(c.Process.Pid); ok {
				identifyWindow(x)
				return
			}
		}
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
	// Only terminate the process created with our dedicated browser profile.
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
