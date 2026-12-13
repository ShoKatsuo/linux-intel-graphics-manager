package app

import (
	"errors"
	adapter "graphicsmanager.local/community/internal/adapters/outbound/maintenance"
)

// Restore only a maintenance session previously requested by our installer.
// Pending opening/closing reboots are preserved, not reversed on exit.
func (m *Application) restoreProtection() error {
	phase := adapter.StatusNow(nil).Phase
	if phase != "ready" && phase != "open-unverified" && phase != "close-unverified" {
		return nil
	}
	m.status("Restaurando la protección de Deepin…")
	if err := m.adminRun("maintenance", "close"); err != nil {
		m.log(err.Error())
		return errors.New("No se pudo restaurar la protección de Deepin. Vuelve a abrir el instalador para reintentar.")
	}
	return nil
}
