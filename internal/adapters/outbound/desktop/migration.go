package desktop

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ManagerBinary = "/usr/bin/intel-graphics-manager"

// MigrateManager removes only artifacts created by the old installer. A foreign
// file or a customized launcher is preserved rather than silently overwritten.
func MigrateManager(home, target string) error {
	return migrate(home, target, func(path string) bool {
		build, err := buildinfo.ReadFile(path)
		return err == nil && build.Path == "graphicsmanager.local/community/cmd/manager"
	})
}
func migrate(home, target string, known func(string) bool) error {
	info, err := os.Stat(target)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return errors.New("packaged Graphics Software is not available")
	}
	local := filepath.Join(home, ".local/bin/intel-graphics-manager")
	launcher := filepath.Join(home, ".local/share/applications/intel-graphics-manager-community.desktop")
	if i, e := os.Lstat(local); e == nil {
		if i.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(local)
			if err != nil || link != target {
				return fmt.Errorf("custom executable preserved: %s", local)
			}
		} else {
			if !i.Mode().IsRegular() {
				return fmt.Errorf("unknown executable preserved: %s", local)
			}
			if !known(local) {
				return fmt.Errorf("unknown executable preserved: %s", local)
			}
			// Atomic replacement; no accumulation of redundant binary backups.
			tmp, err := os.MkdirTemp(filepath.Dir(local), ".graphics-migrate-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(tmp)
			link := filepath.Join(tmp, "manager")
			if err = os.Symlink(target, link); err != nil {
				return err
			}
			if err = os.Rename(link, local); err != nil {
				return err
			}
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	if i, e := os.Lstat(launcher); e == nil {
		if !i.Mode().IsRegular() {
			return fmt.Errorf("custom launcher preserved: %s", launcher)
		}
		content, err := os.ReadFile(launcher)
		if err != nil {
			return err
		}
		expected := legacyLauncher(local)
		if string(content) != expected {
			return fmt.Errorf("custom launcher preserved: %s", launcher)
		}
		return os.Remove(launcher)
	} else if !os.IsNotExist(e) {
		return e
	}
	return nil
}

func legacyLauncher(local string) string {
	escaped := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "`", "\\`", "$", "\\$", "%", "%%").Replace(local)
	return "[Desktop Entry]\nType=Application\nName=Graphics Software\nComment=Administración gráfica independiente\nExec=\"" + escaped + "\"\nIcon=intel-graphics-software-community\nStartupWMClass=intel-graphics-manager\nStartupNotify=true\nTerminal=false\nCategories=Settings;System;\n"
}
