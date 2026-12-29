package app

import (
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/domain/maintenance"
)

var errComponentCurrent = errors.New("No hay cambios de versión en los repositorios configurados")

var errComponentUnavailable = errors.New("Hay una publicación nueva, pero aún no existe un paquete compatible disponible")

var errComponentSkipped = errors.New("Componente omitido por el usuario")

type installTask struct {
	name    string
	enabled bool
	fn      func() error
}

func (m *Application) runInstallTasks(tasks []installTask) error {
	m.mu.Lock()
	if m.r.Results == nil {
		m.r.Results = map[string]string{}
	}
	for _, task := range tasks {
		if task.enabled {
			m.r.Results[task.name] = "Pendiente"
		}
	}
	m.mu.Unlock()
	var failures []error
	skipped := false
	for _, task := range tasks {
		if !task.enabled {
			continue
		}
		m.status("Preparando: " + task.name)
		err := task.fn()
		result := "Completado (consulta los detalles)"
		switch {
		case errors.Is(err, errComponentCurrent):
			result = "Sin cambios: no hay candidato superior compatible"
		case errors.Is(err, errComponentUnavailable):
			result = "Conservado: actualización pendiente de compatibilidad"
			m.log(task.name + ": " + err.Error())
		case errors.Is(err, maintenance.ErrRequired):
			result = "Conservado: reinicio necesario para continuar"
		case errors.Is(err, errComponentSkipped):
			result = "Omitido: instalación anterior conservada"
			skipped = true
		case err != nil:
			result = "Detenido: " + err.Error()
			m.log(task.name + ": " + err.Error())
			failures = append(failures, fmt.Errorf("%s: %w", task.name, err))
		}
		m.mu.Lock()
		m.r.Results[task.name] = result
		m.mu.Unlock()
		if errors.Is(err, maintenance.ErrRequired) {
			return errors.Join(append(failures, err)...)
		}
	}
	m.log("Operación finalizada. Consulta los resultados por componente; actualizar únicamente Graphics Software no requiere reinicio.")
	if skipped {
		m.log("Una o más operaciones fueron omitidas por el usuario.")
	}
	return errors.Join(failures...)
}
