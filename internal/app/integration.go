package app

import (
	"context"
	"errors"
	"fmt"
	computeAdapter "graphicsmanager.local/community/internal/adapters/outbound/compute"
	integration "graphicsmanager.local/community/internal/adapters/outbound/integration"
	"time"
)

func (m *Application) offerIntegration() error {
	if !m.ask("¿Activar conservación de controladores e integración automática? Los componentes gráficos instalados se marcarán como necesarios para evitar su retirada automática. Se comprobarán cambios cada 30 minutos y se instalará, si falta, la extensión multimedia Intel de Linyaps. No se bloquearán actualizaciones de seguridad ni se modificarán aplicaciones. Puedes desactivar la vigilancia en Asistencia.") {
		m.log("Integración periódica no autorizada.")
		return nil
	}
	if e := m.run("", nil, "/usr/bin/pkexec", computeAdapter.Helper, "integration", "enable"); e != nil {
		return e
	}
	m.logIntegration()
	return nil
}
func (m *Application) disableIntegration() error {
	if !m.ask("¿Desactivar la vigilancia y la integración automática de Linyaps? Los controladores instalados y su marca de instalación necesaria se conservarán.") {
		return errComponentSkipped
	}
	return m.run("", nil, "/usr/bin/pkexec", computeAdapter.Helper, "integration", "disable")
}
func (m *Application) syncRuntimes() error {
	if !m.ask("¿Actualizar las extensiones gráficas Flatpak instaladas (usuario y sistema) y los proveedores Mesa de Snap ya instalados? Se utilizarán sus orígenes configurados, sin actualizar aplicaciones, añadir repositorios ni ampliar permisos.") {
		return errComponentSkipped
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	a := integration.SyncFlatpak(ctx, false, m.log)
	b := m.run("", nil, "/usr/bin/pkexec", computeAdapter.Helper, "integration", "sync")
	return errors.Join(a, b)
}
func (m *Application) logIntegration() {
	r, e := integration.ReadReport()
	if e != nil {
		m.log("Vigilancia de controladores no activa o sin informe disponible.")
		return
	}
	m.log(fmt.Sprintf("Última revisión: %s · Linyaps: %s · Flatpak: %s · Snap: %s", r.CheckedAt.Format(time.RFC3339), r.Linyaps, r.Flatpak, r.Snap))
	for _, c := range r.Changes {
		m.log(fmt.Sprintf("%s: %s → %s (%s)", c.Package, c.Approved, c.Installed, c.State))
	}
	if r.Error != "" {
		m.log(r.Error)
	}
}

func (m *Application) integrationConfigured() bool {
	_, e := capture("", nil, "/usr/bin/systemctl", "is-enabled", "--quiet", "intel-graphics-integration.timer")
	return e == nil
}
func integrationStatus() string {
	r, e := integration.ReadReport()
	if e != nil {
		return "Sin informe de vigilancia. Puedes activarla aquí."
	}
	stamp := r.CheckedAt.Local().Format("2006-01-02 15:04")
	if time.Since(r.CheckedAt) > 2*time.Hour {
		return "Última revisión: " + stamp + " · Informe antiguo; comprueba si la vigilancia está activa."
	}
	n := 0
	for _, c := range r.Changes {
		if c.State == "missing" || c.State == "older" {
			n++
		}
	}
	if n > 0 {
		return fmt.Sprintf("Última revisión: %s · %d componentes retirados o reducidos de versión. Revisa los detalles.", stamp, n)
	}
	if r.Error != "" {
		return "Última revisión: " + stamp + " · Integración pendiente de revisión."
	}
	return "Última revisión: " + stamp + " · No se detectaron retiradas ni reducciones respecto a las versiones registradas."
}
