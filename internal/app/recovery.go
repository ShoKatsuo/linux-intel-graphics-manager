package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func recognizedLocal(path, kind string) bool {
	if !safeRoot(path) || !exists(path) {
		return false
	}
	if kind == "media" {
		return exists(path+"/.compiled-v2") || exists(path+"/.validated")
	}
	return exists(path+"/.igm-compiled") || exists(path+"/.intel-gpu-tools-v1/gpu-test")
}

func (m *Application) restore(kind string) error {
	if e := allowed(); e != nil {
		return e
	}
	if kind == "mesa" {
		return errSystemChangesDisabled
	}
	if kind != "media" {
		return errors.New("La recuperación de cómputo nativo corresponde al gestor de paquetes del sistema.")
	}
	p, probe := media, m.mediaTest
	if !safeRoot(p) || (exists(p) && !recognizedLocal(p, kind) && !legacyLayout(p, kind)) {
		return errors.New("Instalación actual no reconocida; se conserva")
	}
	a := glob(p + ".backup-*")
	old := ""
	for i := len(a) - 1; i >= 0; i-- {
		if recognizedLocal(a[i], kind) || legacyLayout(a[i], kind) {
			old = a[i]
			break
		}
	}
	if old == "" {
		return errors.New("No hay copia local reconocida")
	}
	if !m.ask("Restaurar " + old + ". Cierra las aplicaciones que usan este controlador. ¿Continuar?") {
		return errors.New("Cancelado")
	}
	saved := ""
	previousOK := false
	previousManaged := managedLocal(p, kind)
	if exists(p) {
		previousOK = probe() == nil
		saved = p + ".backup-" + stamp()
		if e := os.Rename(p, saved); e != nil {
			return e
		}
	}
	if e := os.Rename(old, p); e != nil {
		if saved != "" {
			if rollback := os.Rename(saved, p); rollback != nil {
				return fmt.Errorf("%v; copia conservada en %s: %w", e, saved, rollback)
			}
		}
		return e
	}
	if e := probe(); e != nil {
		if rollback := os.Rename(p, old); rollback != nil {
			return fmt.Errorf("%v; no se pudo restaurar la ruta de la copia %s: %w", e, old, rollback)
		}
		if saved != "" {
			if rollback := os.Rename(saved, p); rollback != nil {
				return fmt.Errorf("%v; copia conservada en %s: %w", e, saved, rollback)
			}
		}
		return e
	}
	if previousOK && previousManaged {
		m.retainBackup(p, saved)
	} else if saved != "" {
		m.log("La copia anterior es externa o no superó su comprobación; se conserva sin retirar otras copias.")
	}
	return nil
}

// A layout match identifies an older install, not proof of provenance.
func legacyLayout(path, kind string) bool {
	if !safeRoot(path) || !exists(path) {
		return false
	}
	if kind == "media" {
		return exists(filepath.Join(path, "lib/dri/iHD_drv_video.so")) && exists(filepath.Join(path, "bin/vainfo"))
	}
	if kind != "compute" {
		return false
	}
	root := filepath.Join(path, "usr")
	return safeRoot(root) && findFile(root, "libze_intel_gpu.so.1") != "" && findFile(root, "libigdrcl.so") != ""
}

// Validation markers from earlier standalone scripts do not prove ownership.
func managedLocal(path, kind string) bool {
	if !safeRoot(path) || !exists(path) {
		return false
	}
	marker := filepath.Join(path, ".graphics-managed-install")
	info, err := os.Lstat(marker)
	return err == nil && info.Mode().IsRegular() && read(marker) == kind
}

func markManagedLocal(path, kind string) error {
	marker, err := os.CreateTemp(path, ".managed-")
	if err != nil {
		return err
	}
	defer os.Remove(marker.Name())
	_, err = marker.WriteString(kind + "\n")
	closeErr := marker.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(marker.Name(), filepath.Join(path, ".graphics-managed-install"))
}
