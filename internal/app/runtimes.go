package app

import (
	"errors"
	"graphicsmanager.local/community/internal/catalog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func localEnv(kind string) ([]string, error) {
	e := baseEnv()
	if kind == "media" {
		if !exists(media + "/lib/dri/iHD_drv_video.so") {
			return nil, errors.New("Media local no instalado")
		}
		return append(e, "LD_LIBRARY_PATH="+media+"/lib", "LIBVA_DRIVERS_PATH="+media+"/lib/dri", "LIBVA_DRIVER_NAME=iHD"), nil
	}

	return e, nil
}
func findFile(root, name string) string {
	out := ""
	filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return nil
		}
		if d.Name() == name && !d.IsDir() {
			out = p
			return filepath.SkipAll
		}
		return nil
	})
	return out
}
func (m *Application) mediaTest() error {
	env, e := localEnv("media")
	if e != nil {
		return e
	}
	for _, p := range []string{media + "/lib/dri/iHD_drv_video.so", media + "/bin/vainfo"} {
		o, e := capture("", env, "ldd", p)
		m.log(o)
		if e != nil || strings.Contains(o, "not found") {
			return errors.New("Dependencias multimedia incompletas")
		}
		if strings.HasSuffix(p, ".so") && !strings.Contains(o, media+"/lib/libigdgmm.so") {
			return errors.New("GmmLib no es local")
		}
		if strings.HasSuffix(p, "vainfo") && !strings.Contains(o, media+"/lib/libva.so") {
			return errors.New("LibVA no es local")
		}
	}
	gs := gpus()
	if len(gs) == 0 {
		return errors.New("No se detectó GPU Intel")
	}
	for _, g := range gs {
		o, e := capture("", env, "timeout", "60", media+"/bin/vainfo", "--display", "drm", "--device", g.Node)
		m.log(o)
		if e != nil || !strings.Contains(o, catalog.MediaVersion) || !strings.Contains(o, "VAEntrypointVLD") {
			return errf("No se pudo validar %s", g.Name)
		}
		if g.ID == "0xe20b" && !arcMediaProfilesOK(o) {
			return errors.New("El controlador multimedia no anuncia todos los perfiles H.264, HEVC y AV1 esperados en la GPU seleccionada; no se acepta una regresión de capacidades.")
		}
	}
	return os.WriteFile(media+"/.validated", []byte("validated\n"), 0600)
}
func (m *Application) nativeMediaOK() bool {
	tool, err := exec.LookPath("vainfo")
	if err != nil {
		return false
	}
	gs := gpus()
	if len(gs) == 0 {
		return false
	}
	for _, g := range gs {
		out, e := capture("", baseEnv(), tool, "--display", "drm", "--device", g.Node)
		m.log(out)
		if e != nil || !strings.Contains(out, "VAEntrypointVLD") {
			return false
		}
	}
	return true
}
func arcMediaProfilesOK(output string) bool {
	profiles := map[string]map[string]bool{}
	for _, line := range strings.Split(output, "\n") {
		profile, entry, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		profile, entry = strings.TrimSpace(profile), strings.TrimSpace(entry)
		if profiles[profile] == nil {
			profiles[profile] = map[string]bool{}
		}
		profiles[profile][entry] = true
	}
	for _, profile := range []string{"VAProfileH264Main", "VAProfileHEVCMain", "VAProfileAV1Profile0"} {
		entries := profiles[profile]
		if !entries["VAEntrypointVLD"] || !(entries["VAEntrypointEncSlice"] || entries["VAEntrypointEncSliceLP"]) {
			return false
		}
	}
	return true
}
