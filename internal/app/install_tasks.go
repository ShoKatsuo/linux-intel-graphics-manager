package app

import (
	"errors"
	"fmt"
)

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
		case errors.Is(err, errComponentSkipped):
			result = "Omitido: instalación anterior conservada"
			skipped = true
		case err != nil:
			result = "Detenido: " + err.Error()
			failures = append(failures, fmt.Errorf("%s: %w", task.name, err))
		case task.name == "Graphics Driver (Mesa / Vulkan)":
			result = "Sin cambios: controlador conservado"
		}
		m.mu.Lock()
		m.r.Results[task.name] = result
		m.mu.Unlock()
	}
	m.log("Operación finalizada. Reinicio opcional; consulta los resultados por componente.")
	if skipped {
		failures = append(failures, errComponentSkipped)
	}
	return errors.Join(failures...)
}
