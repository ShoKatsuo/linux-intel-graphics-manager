package app

import (
	"errors"
	"fmt"
	hw "graphicsmanager.local/community/internal/adapters/outbound/hardware"
	"graphicsmanager.local/community/internal/domain/aptplan"
	domain "graphicsmanager.local/community/internal/domain/updates"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var errSystemChangesDisabled = errors.New("Esta versión permite comprobar cambios en el sistema, pero aún no aplicarlos. Puedes conservar los controladores actuales e instalar Graphics Software.")

type Request struct {
	Action, Choice, Mode, Profile, App, GPU           string
	Mesa, Compute, Media, InstallManager, AcceptTerms bool
}
type Report struct {
	Busy                                      bool
	Status, Log, Prompt, Mode                 string
	AdminStatus, ProtectionStatus             string
	AdminAuthorized                           bool
	GPUs                                      []GPU
	System                                    SystemInfo
	Displays                                  []hw.Display
	ScannedAt                                 string
	Packages                                  map[string]string
	Warnings                                  []string
	Supported, Installed                      bool
	SystemChangesRequired                     bool
	MesaBlocked, ComputeBlocked, MediaBlocked bool
	Plan                                      string
	GraphicsTarget                            string
	AlternativeHWE                            bool
	RemovalPreview                            []aptplan.Removal
	RemovalNote                               string
	Distro, Family, LastAction, Error         string
	Results                                   map[string]string
	Updates                                   domain.Report
	ApplicationVersion, PackageVersion        string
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

// Clean mode applies to local runtimes only until system reinstalls are audited.
func graphicsRequest(r Request) Request {
	r.Mode = "update"
	return r
}

func (m *Application) preflight(r Request) error {
	m.mu.Lock()
	m.r.SystemChangesRequired = false
	m.r.MesaBlocked, m.r.ComputeBlocked, m.r.MediaBlocked = false, false, false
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
		if e := m.mesa(graphicsRequest(r)); e != nil {
			m.mu.Lock()
			m.r.MesaBlocked = true
			m.mu.Unlock()
			return e
		}
		m.mu.Lock()
		m.r.MesaBlocked = m.r.SystemChangesRequired
		m.mu.Unlock()
	}
	m.mu.Lock()
	plan := m.r.Plan
	m.mu.Unlock()
	if r.Mesa && r.Mode == "clean" {
		plan += "\nMesa: solo se comprueba la actualización. La instalación limpia se aplica a controladores locales."
	}
	if !r.Mesa {
		plan = "Mesa: se conserva sin cambios."
	}
	checkDeps := func(pkgs []string, component string) error {
		ch, e := m.sim("", nil, append([]string{"--no-remove", "--no-install-recommends", "install"}, pkgs...))
		if e != nil {
			m.mu.Lock()
			if component == "compute" {
				m.r.ComputeBlocked = true
			} else {
				m.r.MediaBlocked = true
			}
			m.mu.Unlock()
			return e
		}
		for _, c := range ch {
			if c.Old != "" {
				m.mu.Lock()
				if component == "compute" {
					m.r.ComputeBlocked = true
				} else {
					m.r.MediaBlocked = true
				}
				m.mu.Unlock()
				return errf("La preparación requiere modificar %s; bloqueada", c.Package)
			}
		}
		plan += "\nDependencias nuevas (sin reemplazos): " + fmt.Sprint(len(ch))
		if len(ch) > 0 {
			plan += " · instalación privilegiada bloqueada en esta versión"
			m.mu.Lock()
			m.r.SystemChangesRequired = true
			if component == "compute" {
				m.r.ComputeBlocked = true
			} else {
				m.r.MediaBlocked = true
			}
			m.mu.Unlock()
		}
		return nil
	}
	if r.Compute {
		if r.Mode == "clean" && exists(compute) {
			if !safeRoot(compute) || (!recognizedLocal(compute, "compute") && !legacyLayout(compute, "compute")) {
				m.mu.Lock()
				m.r.ComputeBlocked = true
				m.mu.Unlock()
				return errors.New("El directorio de cómputo anterior es desconocido. Se conserva; puedes omitir este componente.")
			}
			if !managedLocal(compute, "compute") {
				plan += "\nCómputo: instalación externa reconocida por estructura; se pedirá autorización para conservarla en una copia antes de reinstalar."
			}
		}
		if exists(compute+"/usr") && r.Mode != "clean" {
			plan += "\nCómputo: instalación local presente, se comprobará."
		} else {
			plan += "\nCómputo: catálogo local verificado por hash; se conservarán bibliotecas del sistema."
			if o, _ := capture("", nil, "ldconfig", "-p"); !strings.Contains(o, "libze_loader.so.1") {
				if e := checkDeps([]string{"libze1"}, "compute"); e != nil {
					return e
				}
			}
		}
	}
	if r.Media {
		if r.Mode == "clean" && exists(media) {
			if !safeRoot(media) || (!recognizedLocal(media, "media") && !legacyLayout(media, "media")) {
				m.mu.Lock()
				m.r.MediaBlocked = true
				m.mu.Unlock()
				return errors.New("El directorio multimedia anterior es desconocido. Se conserva; puedes omitir este componente.")
			}
			if !managedLocal(media, "media") {
				plan += "\nVídeo: la instalación anterior es externa y no se eliminará automáticamente."
			}
		}
		if exists(media+"/lib/dri/iHD_drv_video.so") && r.Mode != "clean" {
			plan += "\nVídeo: instalación local presente, se comprobará."
		} else if r.Mode != "clean" && m.nativeMediaOK() {
			plan += "\nVídeo: iHD del sistema cubre la B580; se conserva."
		} else {
			plan += "\nVídeo: se comprobará primero el iHD del sistema. Si no cubre B580, alternativa local experimental con kernels libres."
			if e := checkDeps(mediaDeps, "media"); e != nil {
				return e
			}
		}
	}
	if r.InstallManager {
		plan += "\nGraphics Software: verificar acceso al ejecutable instalado por el DEB."
	}
	m.mu.Lock()
	m.r.Plan = plan
	m.mu.Unlock()
	m.log(plan)
	return nil
}
func (m *Application) do(r Request) error {
	if product == "manager" && !in([]string{"scan", "check-updates", "open-installer", "graphics", "compute", "media", "video", "restore-compute", "restore-media", "launch", "open-font", "open-power", "open-display", "oneapi"}, r.Action) {
		return errors.New("Abre el asistente de actualizaciones independiente.")
	}
	if product == "installer" && !in([]string{"scan", "check-updates", "plan", "install", "reboot", "authorize"}, r.Action) {
		return errors.New("Acción reservada al administrador instalado")
	}
	if testMode && r.Action != "scan" {
		return errors.New("Modo de prueba: solo diagnóstico")
	}
	switch r.Action {
	case "scan":
		if product == "installer" && !testMode {
			_ = m.authorize()
		}
		m.scan()
		return nil
	case "check-updates":
		m.checkUpdates()
		return nil
	case "authorize":
		return m.authorize()
	case "plan":
		if product == "installer" {
			if e := m.requireAuthorization(checkAdmin); e != nil {
				return e
			}
			return m.preflight(r)
		}
		return m.mesa(r)
	case "install":
		if product == "installer" {
			if !r.AcceptTerms {
				return errors.New("Debes aceptar los términos antes de instalar.")
			}
			if e := m.requireAuthorization(checkAdmin); e != nil {
				return e
			}
			if e := m.preflight(r); e != nil {
				return e
			}
			m.mu.Lock()
			needsRoot := m.r.SystemChangesRequired
			m.mu.Unlock()
			if needsRoot {
				return errSystemChangesDisabled
			}
			if e := m.requireAuthorization(checkAdmin); e != nil {
				return e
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
		tasks := []installTask{
			{"Graphics Driver (Mesa / Vulkan)", r.Mesa, func() error { return nil }},
			{"Intel Compute Runtime", r.Compute, func() error { return m.local("compute", r.Mode) }},
			{"Intel Media Driver", r.Media, func() error { return m.local("media", r.Mode) }},
			{"Graphics Software", r.InstallManager && product == "installer", installManager},
		}
		return m.runInstallTasks(tasks)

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
	case "oneapi":
		return m.oneAPITest(r.App)
	case "open-display":
		return openDesktopSettings("display")
	case "open-font":
		return openDesktopSettings("font")
	case "open-power":
		return openDesktopSettings("power")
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
	if r.Action != "reboot" {
		m.r.Log = ""
	}
	m.r.Plan = ""
	m.r.GraphicsTarget = ""
	m.r.SystemChangesRequired = false
	m.r.MesaBlocked, m.r.ComputeBlocked, m.r.MediaBlocked = false, false, false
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
		if r.Action != "scan" && r.Action != "check-updates" {
			m.scan()
		}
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
