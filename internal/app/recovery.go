package app

import (
	"errors"
	"os"
)

func (m *Application) restore(kind string) error {
	if e := allowed(); e != nil {
		return e
	}
	if kind == "mesa" {
		return errSystemChangesDisabled
	}

	p := compute
	if kind == "media" {
		p = media
	}
	a := glob(p + ".backup-*")
	if len(a) == 0 {
		return errors.New("No hay copia local")
	}
	old := a[len(a)-1]
	if !safeRoot(p) || !safeRoot(old) {
		return errors.New("Ruta insegura")
	}
	if !m.ask("Restaurar " + old + ". Cierra las aplicaciones que usan este controlador. ¿Continuar?") {
		return errors.New("Cancelado")
	}
	saved := p + ".backup-" + stamp()
	if exists(p) {
		if e := os.Rename(p, saved); e != nil {
			return e
		}
	}
	if e := os.Rename(old, p); e != nil {
		if exists(saved) {
			os.Rename(saved, p)
		}
		return e
	}
	return nil
}
