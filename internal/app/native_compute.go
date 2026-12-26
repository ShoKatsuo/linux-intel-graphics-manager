package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	adapter "graphicsmanager.local/community/internal/adapters/outbound/compute"
	usecase "graphicsmanager.local/community/internal/application/compute"
	domain "graphicsmanager.local/community/internal/domain/compute"
)

func (m *Application) nativeComputeAdapter() adapter.Adapter {
	a := adapter.Adapter{Log: m.log}
	if product == "installer" {
		a.AuthorizedApply = m.adminRun
	}
	if g, ok := arc(); ok {
		a.ExpectedDevice = g.ID
	}
	return a
}
func (m *Application) computeTest() error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return m.nativeComputeAdapter().Verify(ctx)
}

func (m *Application) installNativeCompute(clean bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	a := m.nativeComputeAdapter()
	a.ForceReinstall = clean
	e := usecase.Install(ctx, a, func(p domain.Plan) bool {
		rows := []string{"Se instalarán los componentes de cómputo en el sistema (APT).", "Origen: " + p.Source, "La publicación oficial puede no estar validada para esta distribución. Se comprobarán las dependencias, los archivos y las versiones anteriores antes de aplicar.", "No se eliminarán paquetes ni se reducirán versiones.", "Cierra las aplicaciones que usen la GPU y conserva un punto de recuperación del sistema. APT no ofrece una reversión atómica.", "Cambios:"}
		for _, c := range p.Changes {
			old := c.Old
			if old == "" {
				old = "No instalado"
			}
			rows = append(rows, fmt.Sprintf("%s:%s: %s → %s", c.Package, c.Arch, old, c.New))
		}
		rows = append(rows, "¿Autorizas esta transacción?")
		return m.ask(strings.Join(rows, "\n"))
	})
	if errors.Is(e, usecase.ErrCurrent) {
		return errComponentCurrent
	}
	if errors.Is(e, usecase.ErrNoReinstall) {
		m.log("Level Zero/OpenCL verificado, pero la reinstalación solicitada no se pudo ejecutar.")
		return fmt.Errorf("El runtime de cómputo funciona, pero no se encontró una transacción de reinstalación: %w", e)
	}
	if errors.Is(e, usecase.ErrCancelled) {
		return errComponentSkipped
	}
	return e
}
