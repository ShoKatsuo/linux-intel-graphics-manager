package app

import (
	"context"
	"errors"
	hw "graphicsmanager.local/community/internal/adapters/outbound/hardware"
	"graphicsmanager.local/community/internal/application/diagnostics"
	"io"
	"os"
	"path/filepath"
	"time"
)

func (m *Application) oneAPITest(path string) error {
	if !filepath.IsAbs(path) || filepath.Base(path) != "blender" {
		return errors.New("Selecciona la ruta absoluta al ejecutable nativo de Blender")
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	var magic [4]byte
	_, e = io.ReadFull(f, magic[:])
	f.Close()
	if e != nil || string(magic[:]) != "\x7fELF" {
		return errors.New("El archivo no es Blender nativo ELF. Usa la distribución nativa, no un lanzador Linyaps.")
	}
	if !m.ask("Comprobar dispositivos de Cycles con el Blender seleccionado y el runtime local, sin guardar preferencias. ¿Continuar?") {
		return errors.New("Cancelado")
	}
	env, e := localEnv("compute")
	if e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	out, e := diagnostics.CheckOneAPI(ctx, hw.Process{Env: env}, path)
	m.log(out)
	return e
}
