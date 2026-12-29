package app

import (
	"errors"
	"graphicsmanager.local/community/internal/adapters/outbound/desktop"
	"graphicsmanager.local/community/internal/domain/maintenance"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func installManager() error {
	return desktop.MigrateManager(home, desktop.ManagerBinary)
}
func (m *Application) installManagerPackage(clean bool) error {
	db := installed()
	target := strings.Replace(version, "-", "~", 1)
	current := db["intel-graphics-assistant:amd64"]
	if !clean && current == target && managerExecutableMatches() {
		return errComponentCurrent
	}
	m.status("Preparando: Graphics Software · verificando el paquete incluido.")
	if err := m.adminRun("install-manager"); err != nil {
		if errors.Is(err, maintenance.ErrRequired) {
			return errors.New("No se pudo instalar Graphics Software con el servicio administrativo actual. Cierra el instalador y comprueba que su paquete esté actualizado; no se solicitará mantenimiento para este componente.")
		}
		return err
	}
	if err := installManager(); err != nil {
		m.log("Graphics Software instalado; se conservó un acceso local que requiere revisión: " + err.Error())
	}
	if installed()["intel-graphics-assistant:amd64"] != target || !managerExecutableMatches() {
		return errors.New("No se confirmó la versión instalada de Graphics Software; no reinicies para intentar completar la actualización.")
	}
	m.log("Graphics Software: versión " + version + " instalada y comprobada. Cierra y vuelve a abrir Graphics Software; no necesita reinicio.")
	return nil
}
func managerExecutableMatches() bool {
	out, err := capture("", nil, desktop.ManagerBinary, "--version")
	return err == nil && strings.Contains(out, "Intel Graphics manager "+version+" ")
}
func (m *Application) launch(r Request) error {
	if !in([]string{"system", "graphics", "compute", "media"}, r.Profile) {
		return errors.New("Perfil desconocido")
	}
	if !filepath.IsAbs(r.App) {
		return errors.New("Indica una ruta absoluta a un ejecutable")
	}
	i, e := os.Stat(r.App)
	if e != nil || !i.Mode().IsRegular() || i.Mode()&0111 == 0 {
		return errors.New("Ejecutable inválido")
	}
	profile := r.Profile
	if profile == "compute" {
		profile = "system"
	} // Preserve legacy saved profiles without injecting runtime paths.
	env := baseEnv()
	if profile == "graphics" {
		if dir, _, _ := currentSourceGraphics(); dir != "" {
			env = graphicsSourceEnv(dir)
		}
	}
	if profile == "media" {
		if dir, _ := currentSourceMedia(); dir != "" {
			env = mediaSourceEnv(dir)
		}
	}
	if r.GPU != "auto" && r.GPU != "" {
		if profile == "media" {
			return errors.New("La aplicación selecciona su dispositivo de cómputo/vídeo; usa Automática")
		}
		found := false
		for _, g := range gpus() {
			if g.PCI == r.GPU {
				env = append(env, "DRI_PRIME=pci-"+strings.NewReplacer(":", "_", ".", "_").Replace(g.PCI))
				found = true
			}
		}
		if !found {
			return errors.New("GPU no disponible")
		}
	}
	if !m.ask("Abrir " + r.App + " con perfil " + r.Profile + ". ¿Continuar?") {
		return errors.New("Cancelado")
	}
	c := exec.Command(r.App)
	c.Env = env
	if e = c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
