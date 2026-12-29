package app

import (
	"bufio"
	"errors"
	"fmt"
	computeadapter "graphicsmanager.local/community/internal/adapters/outbound/compute"
	hw "graphicsmanager.local/community/internal/adapters/outbound/hardware"
	maintenance "graphicsmanager.local/community/internal/adapters/outbound/maintenance"
	"graphicsmanager.local/community/internal/domain/aptplan"
	maintdomain "graphicsmanager.local/community/internal/domain/maintenance"
	domain "graphicsmanager.local/community/internal/domain/updates"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

var errSystemChangesDisabled = errors.New("Esta versión permite comprobar cambios en el sistema, pero aún no aplicarlos. Puedes conservar los controladores actuales e instalar Graphics Software.")

type Request struct {
	Action, Choice, Mode, Profile, App, GPU           string
	ObservationTarget                                 string
	Mesa, Compute, Media, InstallManager, AcceptTerms bool
}
type Report struct {
	Busy                                               bool
	Status, Log, Prompt, Mode                          string
	IntegrationStatus                                  string
	Assistance                                         assistanceCapabilities
	Health                                             HealthReport
	AdminStatus, ProtectionStatus                      string
	AdminAuthorized                                    bool
	Maintenance                                        maintenance.Status
	GPUs                                               []GPU
	System                                             SystemInfo
	Displays                                           []hw.Display
	ScannedAt                                          string
	Packages                                           map[string]string
	Warnings                                           []string
	Supported, Installed                               bool
	SystemChangesRequired                              bool
	MesaBlocked, ComputeBlocked, MediaBlocked          bool
	Plan                                               string
	GraphicsTarget                                     string
	AlternativeHWE                                     bool
	RemovalPreview                                     []aptplan.Removal
	RemovalNote                                        string
	Distro, Family, LastAction, Error                  string
	Results                                            map[string]string
	Updates                                            domain.Report
	ApplicationVersion, PackageVersion, ManagerVersion string
}
type Application struct {
	mu                       sync.Mutex
	r                        Report
	answer                   chan bool
	token                    string
	quit                     chan struct{}
	once                     sync.Once
	logpath                  string
	closing                  bool
	windowClosedAt           time.Time
	admin                    administrativeSession
	window                   *windowController
	lastApplicationChecks    map[string]HealthCheck
	lastApplicationCheckedAt string
}

func (m *Application) log(s string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.r.Log += strings.TrimRight(s, "\n") + "\n"
	if len(m.r.Log) > 160000 {
		m.r.Log = m.r.Log[len(m.r.Log)-130000:]
	}
	if m.logpath != "" {
		if f, e := os.OpenFile(m.logpath, os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0600); e == nil {
			fmt.Fprintln(f, s)
			f.Close()
		}
	}
}
func (m *Application) run(dir string, env []string, cmd string, args ...string) error {
	return m.runObserved(dir, env, nil, cmd, args...)
}
func (m *Application) runObserved(dir string, env []string, observe func(string), cmd string, args ...string) error {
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
	r := bufio.NewReader(p)
	for {
		line, err := r.ReadString('\n')
		if len(line) > 0 {
			if observe != nil {
				observe(line)
			}
			m.log(line)
		}
		if err != nil {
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
	case <-time.After(10 * time.Minute):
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
	plan := ""
	if r.Mesa {
		plan += "Gráficos: Mesa (Iris y ANV) y Vulkan Loader desde publicaciones oficiales cuando APT no ofrezca las versiones estables; compilación validada y activación nativa automática cuando sea compatible. Se conserva el controlador original; un arranque de prueba requiere confirmación.\n"
		if r.Mode == "clean" {
			plan += "Reinstalación limpia: reconstrucción de Mesa, Vulkan y vídeo en directorios nuevos; no se purgan paquetes del escritorio.\n"
		}
		if preview, e := m.stackPreview("platform"); e == nil {
			plan += "Firmware y microcódigo:\n" + preview + "\n"
		} else {
			plan += "Firmware: revisión APT pendiente.\n"
		}

	}
	if r.Compute {
		if !has("pkexec") || !exists(computeadapter.Helper) || !exists(computeadapter.Probe) {
			m.mu.Lock()
			m.r.ComputeBlocked = true
			m.mu.Unlock()
			return errors.New("Falta el servicio de instalación nativa o la autorización Polkit.")
		}
		plan += "\nCómputo: Level Zero, OpenCL y dependencias mediante APT. Se consulta la publicación estable oficial y su compilador asociado; se mostrará el plan exacto antes de pedir autorización. No se eliminarán paquetes ni se reducirán versiones."
		if has("ll-cli") || has("flatpak") || has("snap") {
			plan += "\nLos entornos aislados pueden requerir integración adicional; el instalador no ejecuta aplicaciones de terceros."
		}
		if r.Mode == "clean" {
			plan += "\nLa opción limpia fuerza la transacción de reparación/reinstalación de cómputo sin desinstalar previamente los paquetes."
		}
	}
	if r.Media {
		plan += "\nVídeo: se resolverá la última publicación estable de Intel. Cuando sea necesario se compilarán Media Driver, LibVA, GmmLib y vainfo para una activación nativa validada, conservando las bibliotecas de la distribución.\n"
	}
	if r.InstallManager {
		plan += "\nGraphics Software: verificar e instalar el paquete incluido; no necesita conexión ni reinicio. No se modifican los controladores si no se seleccionan."
	}
	m.mu.Lock()
	m.r.Plan = plan
	m.mu.Unlock()
	m.log(plan)
	return nil
}

// Installation must not launch or configure any third-party application.
func (m *Application) driverInstallTasks(r Request) []installTask {
	return []installTask{
		{"Firmware y microcódigo Intel", r.Mesa, func() error { return m.stack("platform") }},
		{"Graphics Driver (Mesa / Vulkan)", r.Mesa, func() error { return m.installGraphicsIntegrated(r.Mode == "clean") }},
		{"Intel Compute Runtime", r.Compute, func() error { return m.installNativeCompute(r.Mode == "clean") }},
		{"Intel Media Driver", r.Media, func() error { return m.installMediaIntegrated(r.Mode == "clean") }},
		{"Graphics Software", r.InstallManager && product == "installer", func() error { return m.installManagerPackage(r.Mode == "clean") }},
	}
}
func (m *Application) do(r Request) error {
	if product == "manager" && !in([]string{"scan", "check-updates", "open-installer", "graphics", "compute", "media", "video", "health-all", "check-native-backup", "restore-media", "restore-global-media", "restore-native", "clean-native-backups", "telemetry-enable", "telemetry-disable", "compatibility", "compatibility-live", "render-test", "integration-enable", "integration-disable", "linglong-compute", "linglong-compute-remove", "sync-runtimes", "global-graphics", "global-confirm", "global-restore", "launch", "open-font", "open-power", "open-display"}, r.Action) {
		return errors.New("Abre el asistente de actualizaciones independiente.")
	}
	if product == "installer" && !in([]string{"scan", "check-updates", "plan", "install", "reboot", "authorize", "refresh-indices"}, r.Action) {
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
	case "refresh-indices":
		if e := m.requireAuthorization(); e != nil {
			return e
		}
		if e := m.refreshRepositories(); e != nil {
			return e
		}
		m.checkUpdates()
		return nil
	case "check-updates":
		m.checkUpdates()
		return nil
	case "authorize":
		return m.authorize()
	case "plan":
		if product == "installer" {
			if e := m.requireAuthorization(); e != nil {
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
			if e := m.requireAuthorization(); e != nil {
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
			if e := m.requireAuthorization(); e != nil {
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
		if product == "installer" && (r.Mesa || r.Compute || r.Media) {
			ms := maintenance.StatusNow(nil)
			if maintdomain.BlocksInstall(ms.Phase) {
				return errors.New("Deepin: hay una operación de mantenimiento pendiente. Reinicia o vuelve a abrir el instalador.")
			}
		}
		tasks := m.driverInstallTasks(r)
		installErr := m.runInstallTasks(tasks)
		if product == "installer" && (r.Mesa || r.Compute || r.Media) && errors.Is(installErr, maintdomain.ErrRequired) {
			if e := m.adminRun("maintenance", "open"); e != nil {
				return errors.Join(installErr, e)
			}
			m.log("Mantenimiento preparado. Reinicia y vuelve a abrir el instalador para continuar.")
			return installErr
		}
		if installErr != nil {
			return installErr
		}
		// Optional monitoring changes APT manual marks; do not make it a condition of installation.
		return nil

	case "telemetry-enable":
		return m.telemetry(true)
	case "telemetry-disable":
		return m.telemetry(false)
	case "render-test":
		return m.runHealth(r.Action, r.GPU)
	case "compatibility", "compatibility-live", "health-all", "graphics", "compute", "media", "video":
		return m.runHealth(r.Action, r.ObservationTarget)
	case "global-graphics", "global-confirm", "global-restore":
		return m.globalGraphics(r.Action)
	case "linglong-compute":
		return m.linglongComputeRepair()
	case "linglong-compute-remove":
		return m.linglongComputeRemove()
	case "integration-enable":
		return m.offerIntegration()
	case "integration-disable":
		return m.disableIntegration()
	case "sync-runtimes":
		return m.syncRuntimes()
	case "restore-native", "clean-native-backups", "check-native-backup":
		return m.nativeRecovery(r.Action)
	case "open-installer":
		return startInstalledWizard()
	case "restore-mesa":
		return m.restore("mesa")
	case "restore-media":
		return m.restore("media")
	case "restore-global-media":
		if !m.ask("Volver a las bibliotecas multimedia de la distribución. No se modifican las copias locales ni los paquetes. ¿Continuar?") {
			return errComponentSkipped
		}
		return m.adminRun("global-media-restore")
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
		return m.adminRun("reboot")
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
	if in([]string{"health-all", "graphics", "compute", "media", "video", "compatibility", "compatibility-live", "render-test"}, r.Action) {
		m.r.Health = HealthReport{Action: r.Action}
	}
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
	logLock, logErr := takeLock(m.logpath)
	if logErr != nil {
		m.logpath = ""
	}
	m.mu.Unlock()
	go func() {
		e := m.runAction(r)
		if r.Action == "scan" && !testMode {
			// Serialize with updates and managed application launches.
			if maintenanceLock, err := takeLock(filepath.Join(state, "session.lock")); err == nil {
				m.retainSourceProfiles(graphicsRoot(), "graphics", "")
				m.retainSourceProfiles(mediaRoot(), "media", "")
				maintenanceLock.Close()
			}
		}
		if e != nil {
			m.log("DETENIDO: " + e.Error())
			m.log("Registro completo: " + m.logpath)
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
		m.logpath = ""
		if logLock != nil {
			logLock.Close()
		}
		pruneOperationLogs(filepath.Join(state, "logs"), time.Now())
		m.r.Busy = false
		m.mu.Unlock()
	}()
	return true
}
