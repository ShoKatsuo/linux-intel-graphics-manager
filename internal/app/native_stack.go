package app

import (
	"context"
	"errors"
	"fmt"
	adapter "graphicsmanager.local/community/internal/adapters/outbound/compute"
	usecase "graphicsmanager.local/community/internal/application/compute"
	"graphicsmanager.local/community/internal/catalog"
	domain "graphicsmanager.local/community/internal/domain/compute"
	updatesdomain "graphicsmanager.local/community/internal/domain/updates"
	"strings"
	"time"
)

func (m *Application) stackPreview(scope string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	p, e := m.nativeComputeAdapter().PrepareStack(ctx, scope)
	if e != nil {
		return "", e
	}
	return planText(p.Plan.Changes), nil
}
func configuredHWE() bool {
	for _, p := range append(append([]string{"/etc/apt/sources.list"}, glob("/etc/apt/sources.list.d/*.list")...), glob("/etc/apt/sources.list.d/*.sources")...) {
		for _, line := range strings.Split(read(p), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.Contains(line, catalog.HWE) {
				return true
			}
		}
	}
	return false
}
func (m *Application) stack(scope string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	e := usecase.UpdateStack(ctx, m.nativeComputeAdapter(), scope, func(p domain.Plan) bool {
		summary := planText(p.Changes)
		m.log(summary)
		return m.ask("Cambios de controladores y dependencias del sistema:\n" + summary + "\nLa actualización se detendrá si no se pueden conservar las versiones anteriores. ¿Continuar?")
	})
	if errors.Is(e, usecase.ErrCurrent) {
		m.mu.Lock()
		rows := append([]updatesdomain.Component(nil), m.r.Updates.Components...)
		m.mu.Unlock()
		for _, row := range rows {
			relevant := (scope == "graphics" && (row.ID == "mesa" || row.ID == "vulkan")) || (scope == "media" && (row.ID == "media" || row.ID == "libva"))
			if relevant && row.UpstreamStatus == "newer" {
				return fmt.Errorf("%w: %s %s. No hay candidato superior compatible en los repositorios configurados.", errComponentUnavailable, row.Name, row.Upstream)
			}
		}
		m.log("Sin cambios en " + scope + ": no hay candidato superior compatible")
		return errComponentCurrent
	}
	if errors.Is(e, usecase.ErrCancelled) {
		return errComponentSkipped
	}
	return e
}
func (m *Application) telemetry(enable bool) error {
	verb := "disable"
	message := "Desactivar las mediciones ampliadas de GPU. ¿Continuar?"
	if enable {
		verb = "enable"
		message = "Habilitar un servicio local de solo lectura con permiso CAP_PERFMON para consultar la VRAM global. No transmite datos. ¿Continuar?"
	}
	if !m.ask(message) {
		return errComponentSkipped
	}
	return m.run("", nil, "/usr/bin/pkexec", adapter.Helper, "telemetry", verb)
}
func (m *Application) refreshRepositories() error {
	if !m.ask("Actualizar los índices de los repositorios configurados. No instala controladores. ¿Continuar?") {
		return errComponentSkipped
	}
	return m.adminRun("refresh-indices")
}
func (m *Application) platformCompatibility() {
	for _, p := range []struct{ tool, label string }{{"ll-cli", "Linyaps: runtime aislado; comprobar extensiones de gráficos y vídeo compatibles."}, {"flatpak", "Flatpak: controladores del runtime; actualizar mediante su gestor de aplicaciones."}, {"snap", "Snap: proveedor gráfico e interfaces del runtime; actualizar mediante Snap."}} {
		if has(p.tool) {
			m.log(p.label)
			switch p.tool {
			case "flatpak":
				for _, args := range [][]string{{"--gl-drivers"}, {"list", "--runtime", "--columns=application,branch,installation"}} {
					out, e := capture("", nil, p.tool, args...)
					if e == nil {
						m.log(out)
					}
				}
			case "snap":
				out, e := capture("", nil, p.tool, "connections")
				if e == nil {
					for _, line := range strings.Split(out, "\n") {
						if strings.Contains(line, "opengl") || strings.Contains(line, "graphics-") {
							m.log(line)
						}
					}
				}
			case "ll-cli":
				out, e := capture("", nil, p.tool, "list")
				if e == nil {
					for _, line := range strings.Split(out, "\n") {
						if strings.Contains(line, "driver") || strings.Contains(line, "runtime") {
							m.log(line)
						}
					}
				}
			}
		}
	}
	m.log(strings.TrimSpace("Las aplicaciones nativas utilizan el controlador del sistema. Los entornos aislados pueden requerir extensiones independientes."))
}

func (m *Application) nativeRecovery(action string) error {
	verb := "restore"
	message := "Restaurar los paquetes anteriores conservados en el último punto APT. Se comprobarán sus archivos y dependencias; no es una restauración completa del sistema. ¿Continuar?"
	if action == "check-native-backup" {
		return m.run("", nil, "/usr/bin/pkexec", adapter.Helper, "recovery", "inspect")
	}
	if action == "clean-native-backups" {
		verb = "clean"
		message = "Eliminar copias anteriores gestionadas por el asistente, conservando la más reciente. ¿Continuar?"
	}
	if !m.ask(message) {
		return errComponentSkipped
	}
	return m.run("", nil, "/usr/bin/pkexec", adapter.Helper, "recovery", verb)
}
