package app

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const globalConfig = "/etc/ld.so.conf.d/00-intel-graphics-assistant-global.conf"

type assistanceCapabilities struct {
	Native, Linglong, Runtimes, Metrics, Global, GlobalActive, GlobalTrial, GlobalTrialReady, Monitoring, MediaGlobalActive bool
}

func assistanceFor(supported, linglong, flatpak, snap, metrics, x11, helper, active, trial, ready, monitoring bool) assistanceCapabilities {
	return assistanceCapabilities{Native: supported, Linglong: linglong, Runtimes: flatpak || snap, Metrics: supported && metrics, Global: supported && x11 && helper, GlobalActive: active, GlobalTrial: active && trial, GlobalTrialReady: active && trial && ready, Monitoring: supported && monitoring}
}

func currentAssistance(supported bool) assistanceCapabilities {
	if testMode {
		return assistanceCapabilities{}
	}
	active := exists(globalConfig) || exists(globalState+"/active")
	trial := exists(globalState + "/trial")
	boot := read("/proc/sys/kernel/random/boot_id")
	ready := boot != "" && read(globalState+"/testboot") == boot
	c := assistanceFor(supported, exists("/usr/bin/ll-cli"), has("flatpak"), has("snap"), supported, strings.EqualFold(os.Getenv("XDG_SESSION_TYPE"), "x11"), exists(globalHelper), active, trial, ready, exists("/etc/systemd/system/timers.target.wants/intel-graphics-integration.timer"))
	c.MediaGlobalActive = supported && exists(globalMediaConfig)
	return c
}

// Only attempt activation after the existing local graphics install has succeeded.
// Never replace a functioning global release in this pilot; it has no previous-global rollback yet.
func (m *Application) installGraphicsIntegrated(clean bool) error {
	err := m.installLatestGraphics(clean)
	if err != nil && !errors.Is(err, errComponentCurrent) {
		return err
	}
	dir, mesa, vk := currentSourceGraphics()
	if dir == "" {
		return err
	} // native package path already applies globally
	db := installed()
	if mediaAtLeast(db["libgl1-mesa-dri:amd64"], mesa) && mediaAtLeast(db["libvulkan1:amd64"], vk) && !exists(globalConfig) {
		return err
	}
	if exists(globalConfig) || exists(globalState+"/active") {
		versions := read(globalState + "/versions")
		if exists(globalConfig) && exists(globalState+"/active") && strings.HasPrefix(versions, "Mesa "+mesa+" · Vulkan Loader "+vk+" ·") {
			m.log("Integración global existente conservada; no se recompila.")
			return err
		}
		return fmt.Errorf("%w: integración global existente conservada; cambio de versión global pendiente de soporte transaccional", errComponentUnavailable)
	}
	if !currentAssistance(supported()).Global {
		return fmt.Errorf("%w: perfil local válido; activación global aún no compatible con esta sesión", errComponentUnavailable)
	}
	m.status("Validando y activando gráficos del sistema…")
	if e := m.adminRun("global-activate", mesa, vk, os.Getenv("DISPLAY"), os.Getenv("XAUTHORITY")); e != nil {
		return fmt.Errorf("Mesa local conservado; activación global: %w", e)
	}
	m.log("Integración global activada. Reinicia y confirma el arranque de prueba en Asistencia.")
	return nil
}
