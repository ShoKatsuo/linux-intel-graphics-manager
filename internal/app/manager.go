package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func installManager() error {
	if product == "manager" {
		return nil
	}
	if len(managerPayload) == 0 {
		return errors.New("No se encontró el administrador empaquetado")
	}
	var e error
	src := "embedded"
	dst := filepath.Join(home, ".local/bin/intel-graphics-manager")
	if e = mkdir(filepath.Dir(dst)); e != nil {
		return e
	}
	if src != dst {
		f, e := os.CreateTemp(filepath.Dir(dst), ".igm-")
		if e != nil {
			return e
		}
		t := f.Name()
		f.Close()
		defer os.Remove(t)
		if e = os.WriteFile(t, managerPayload, 0755); e != nil {
			return e
		}
		if e = os.Chmod(t, 0755); e != nil {
			return e
		}
		if e = os.Rename(t, dst); e != nil {
			return e
		}
	}
	d := filepath.Join(home, ".local/share/applications")
	if e = mkdir(d); e != nil {
		return e
	}
	esc := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "`", "\\`", "$", "\\$", "%", "%%").Replace(dst)
	content := "[Desktop Entry]\nType=Application\nName=Graphics Software\nComment=Administración gráfica independiente\nExec=\"" + esc + "\"\nIcon=intel-graphics-assistant-community\nStartupWMClass=intel-graphics-manager\nStartupNotify=true\nTerminal=false\nCategories=Settings;System;\n"
	return os.WriteFile(d+"/intel-graphics-manager-community.desktop", []byte(content), 0644)
}
func (m *Application) launch(r Request) error {
	if !in([]string{"system", "graphics", "compute", "media"}, r.Profile) {
		return errors.New("Perfil desconocido")
	}
	if !filepath.IsAbs(r.App) {
		return errors.New("Indica una ruta absoluta a un ejecutable")
	}
	i, e := os.Stat(r.App)
	if e != nil || !i.Mode().IsRegular() || i.Mode()&0111 == 0 {
		return errors.New("Ejecutable inválido")
	}
	env, e := localEnv(r.Profile)
	if e != nil {
		return e
	}
	if r.GPU != "auto" && r.GPU != "" {
		if r.Profile == "media" || r.Profile == "compute" {
			return errors.New("La aplicación selecciona su dispositivo de cómputo/vídeo; usa Automática")
		}
		found := false
		for _, g := range gpus() {
			if g.PCI == r.GPU {
				env = append(env, "DRI_PRIME=pci-"+strings.NewReplacer(":", "_", ".", "_").Replace(g.PCI))
				found = true
			}
		}
		if !found {
			return errors.New("GPU no disponible")
		}
	}
	if !m.ask("Abrir " + r.App + " con perfil " + r.Profile + ". ¿Continuar?") {
		return errors.New("Cancelado")
	}
	c := exec.Command(r.App)
	c.Env = env
	if e = c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
