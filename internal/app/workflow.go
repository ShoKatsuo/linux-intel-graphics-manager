package app

import (
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/aptplan"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var errSystemChangesDisabled = errors.New("Esta versión permite comprobar cambios en el sistema, pero aún no aplicarlos. Puedes conservar los controladores actuales e instalar Graphics Manager.")

type Request struct {
	Action, Choice, Mode, Profile, App, GPU string
	Mesa, Compute, Media, InstallManager    bool
}
type Report struct {
	Busy                              bool
	Status, Log, Prompt, Mode         string
	GPUs                              []GPU
	Packages                          map[string]string
	Warnings                          []string
	Supported, Installed              bool
	SystemChangesRequired             bool
	Plan                              string
	GraphicsTarget                    string
	AlternativeHWE                    bool
	RemovalPreview                    []aptplan.Removal
	RemovalNote                       string
	Distro, Family, LastAction, Error string
	Results                           map[string]string
}
type Application struct {
	mu             sync.Mutex
	r              Report
	answer         chan bool
	token          string
	quit           chan struct{}
	once           sync.Once
	logpath        string
	closing        bool
	windowClosedAt time.Time
	window         *windowController
}

func (m *Application) log(s string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.r.Log += strings.TrimRight(s, "\n") + "\n"
	if len(m.r.Log) > 160000 {
		m.r.Log = m.r.Log[len(m.r.Log)-130000:]
	}
	if m.logpath != "" {
		if f, e := os.OpenFile(m.logpath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600); e == nil {
			fmt.Fprintln(f, s)
			f.Close()
		}
	}
}
func (m *Application) run(dir string, env []string, cmd string, args ...string) error {
	m.log("› " + cmd + " " + strings.Join(args, " "))
	c := exec.Command(cmd, args...)
	c.Dir = dir
	if env == nil {
		env = baseEnv()
	}
	c.Env = env
	p, e := c.StdoutPipe()
	if e != nil {
		return e
	}
	c.Stderr = c.Stdout
	if e = c.Start(); e != nil {
		return e
	}
	buf := make([]byte, 8192)
	for {
		n, e := p.Read(buf)
		if n > 0 {
			m.log(string(buf[:n]))
		}
		if e != nil {
			break
		}
	}
	return c.Wait()
}
func (m *Application) ask(s string) bool {
	m.mu.Lock()
	m.r.Prompt = s
	m.mu.Unlock()
	yes := false
	select {
	case yes = <-m.answer:
	case <-time.After(3 * time.Minute):
		m.log("Confirmación caducada; operación cancelada.")
	}
	m.mu.Lock()
	m.r.Prompt = ""
	m.mu.Unlock()
	return yes
}
func (m *Application) status(s string) { m.mu.Lock(); m.r.Status = s; m.mu.Unlock(); m.log(s) }
func (m *Application) preflight(r Request) error {
	m.mu.Lock()
	m.r.SystemChangesRequired = false
	m.mu.Unlock()
	if !r.Mesa && !r.Compute && !r.Media && !r.InstallManager {
		return errors.New("Selecciona al menos un componente")
	}
	if r.Mesa || r.Compute || r.Media {
		if e := allowed(); e != nil {
			return e
		}
	}
	if has("apt-get") {
		if _, e := m.sim("", nil, []string{"check"}); e != nil {
			return e
		}
	}
	if has("dpkg") {
		o, e := capture("", nil, "dpkg", "--audit")
		if e != nil || strings.TrimSpace(o) != "" {
			return errors.New("DPKG requiere revisión antes de instalar: " + o)
		}
	}
	if r.Mesa {
		if e := m.mesa(r); e != nil {
			return e
		}
	}
	m.mu.Lock()
	plan := m.r.Plan
	m.mu.Unlock()
	if !r.Mesa {
		plan = "Mesa: se conserva sin cambios."
	}
	checkDeps := func(pkgs []string) error {
		ch, e := m.sim("", nil, append([]string{"--no-remove", "--no-install-recommends", "install"}, pkgs...))
		if e != nil {
			return e
		}
		for _, c := range ch {
			if c.Old != "" {
				return errf("La preparación requiere modificar %s; bloqueada", c.Package)
			}
		}
		plan += "\nDependencias nuevas (sin reemplazos): " + fmt.Sprint(len(ch))
		if len(ch) > 0 {
			plan += " · instalación privilegiada bloqueada en esta versión"
			m.mu.Lock()
			m.r.SystemChangesRequired = true
			m.mu.Unlock()
		}
		return nil
	}
	if r.Compute {
		if exists(compute+"/usr") && r.Mode != "clean" {
			plan += "\nCómputo: instalación local presente, se comprobará."
		} else {
			plan += "\nCómputo: catálogo local verificado por hash; se conservarán bibliotecas del sistema."
			if o, _ := capture("", nil, "ldconfig", "-p"); !strings.Contains(o, "libze_loader.so.1") {
				if e := checkDeps([]string{"libze1"}); e != nil {
					return e
				}
			}
		}
	}
	if r.Media {
		if exists(media+"/lib/dri/iHD_drv_video.so") && r.Mode != "clean" {
			plan += "\nVídeo: instalación local presente, se comprobará."
		} else if r.Mode != "clean" && m.nativeMediaOK() {
			plan += "\nVídeo: iHD del sistema cubre la B580; se conserva."
		} else {
			plan += "\nVídeo: se comprobará primero el iHD del sistema. Si no cubre B580, alternativa local validada."
			if e := checkDeps(mediaDeps); e != nil {
				return e
			}
		}
	}
	if r.InstallManager {
		plan += "\nGraphics Manager: instalar ejecutable independiente y acceso de menú (sin sudo)."
	}
	m.mu.Lock()
	m.r.Plan = plan
	m.mu.Unlock()
	m.log(plan)
	return nil
}
func (m *Application) do(r Request) error {
	if product == "manager" && in([]string{"plan", "install", "manager"}, r.Action) {
		return errors.New("Abre el asistente de actualizaciones independiente.")
	}
	if product == "installer" && !in([]string{"scan", "plan", "install", "reboot"}, r.Action) {
		return errors.New("Acción reservada al administrador instalado")
	}
	if testMode && r.Action != "scan" {
		return errors.New("Modo de prueba: solo diagnóstico")
	}
	switch r.Action {
	case "scan":
		m.scan()
		return nil
	case "plan":
		if product == "installer" {
			return m.preflight(r)
		}
		return m.mesa(r)
	case "install":
		if product == "installer" {
			if e := m.preflight(r); e != nil {
				return e
			}
			m.mu.Lock()
			needsRoot := m.r.SystemChangesRequired
			m.mu.Unlock()
			if needsRoot {
				return errSystemChangesDisabled
			}
		}
		if !r.Mesa && !r.Compute && !r.Media && !r.InstallManager {
			return errors.New("Selecciona componentes")
		}
		if r.Mesa || r.Compute || r.Media {
			if e := allowed(); e != nil {
				return e
			}
		}
		tasks := []struct {
			name    string
			enabled bool
			fn      func() error
		}{
			{"Gráficos Mesa / Vulkan", r.Mesa, func() error { return nil }},
			{"Cómputo Intel", r.Compute, func() error { return m.local("compute", r.Mode) }},
			{"Vídeo Intel", r.Media, func() error { return m.local("media", r.Mode) }},
			{"Graphics Manager", r.InstallManager && product == "installer", installManager},
		}
		for _, t := range tasks {
			if !t.enabled {
				continue
			}
			m.mu.Lock()
			m.r.Results[t.name] = "Pendiente"
			m.mu.Unlock()
		}
		for _, t := range tasks {
			if !t.enabled {
				continue
			}
			m.status("Preparando: " + t.name)
			e := t.fn()
			m.mu.Lock()
			if e != nil {
				m.r.Results[t.name] = "Detenido: " + e.Error()
			} else {
				m.r.Results[t.name] = "Completado (consulta los detalles)"
				if t.name == "Gráficos Mesa / Vulkan" {
					m.r.Results[t.name] = "Sin cambios: controlador conservado"
				}
			}
			m.mu.Unlock()
			if e != nil {
				return e
			}
		}
		m.log("Operación finalizada. Reinicio opcional; consulta los resultados por componente.")
		return nil
	case "manager":
		return installManager()
	case "open-installer":
		return startInstalledWizard()
	case "graphics":
		return m.graphics()
	case "compute":
		return m.computeTest()
	case "media":
		return m.mediaTest()
	case "video":
		return m.video()
	case "restore-mesa":
		return m.restore("mesa")
	case "restore-compute":
		return m.restore("compute")
	case "restore-media":
		return m.restore("media")
	case "launch":
		return m.launch(r)
	case "reboot":
		if !m.ask("Guarda tu trabajo. ¿Reiniciar ahora?") {
			return errors.New("Cancelado")
		}
		return m.run("", nil, "systemctl", "reboot")
	default:
		return errors.New("Acción no admitida")
	}
}
func (m *Application) start(r Request) bool {
	m.mu.Lock()
	if m.r.Busy || m.closing {
		m.mu.Unlock()
		return false
	}
	m.r.Busy = true
	m.r.LastAction = r.Action
	m.r.Error = ""
	if r.Action == "install" {
		m.r.Results = map[string]string{}
	}
	m.r.Status = "Trabajando…"
	m.r.Log = ""
	m.r.Plan = ""
	m.r.GraphicsTarget = ""
	m.r.SystemChangesRequired = false
	m.r.AlternativeHWE = false
	m.r.RemovalPreview = nil
	m.r.RemovalNote = ""
	m.logpath = filepath.Join(state, "logs", stamp()+".log")
	m.mu.Unlock()
	go func() {
		e := m.runAction(r)
		if e != nil {
			m.log("DETENIDO: " + e.Error())
		}
		m.scan()
		m.mu.Lock()
		if e != nil {
			m.r.Error = e.Error()
			m.r.Status = "Operación detenida · " + e.Error()
		} else {
			m.r.Status = "Operación finalizada"
		}
		m.r.Busy = false
		m.mu.Unlock()
	}()
	return true
}
