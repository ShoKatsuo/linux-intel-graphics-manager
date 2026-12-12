package app

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const backupMarker = ".graphics-managed-backup"

var backupSuffix = regexp.MustCompile(`^\d{8}-\d{6}\.\d{6}$`)

func managedBackup(root, path string) bool {
	suffix, ok := strings.CutPrefix(path, root+".backup-")
	if !ok || !backupSuffix.MatchString(suffix) || !safeRoot(path) || !exists(path) {
		return false
	}
	marker := filepath.Join(path, backupMarker)
	info, err := os.Lstat(marker)
	return err == nil && info.Mode().IsRegular() && read(marker) == filepath.Base(path)
}

func markBackup(path string) error {
	f, err := os.CreateTemp(path, ".retention-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(filepath.Base(path) + "\n")
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(path, backupMarker))
}

func pruneBackups(root, keep string) error {
	copies := glob(root + ".backup-*")
	sort.Strings(copies)
	for _, path := range copies {
		if path == keep || !managedBackup(root, path) {
			continue
		}
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

func (m *Application) retainBackup(root, backup string) {
	if backup == "" {
		return
	}
	if err := markBackup(backup); err != nil {
		m.log("Respaldo conservado; no se pudo registrar la retención: " + err.Error())
		return
	}
	if err := pruneBackups(root, backup); err != nil {
		m.log("No se pudo retirar una copia anterior: " + err.Error())
		return
	}
	m.log("Se conserva una copia de recuperación gestionada. Las copias externas no se modifican.")
}
