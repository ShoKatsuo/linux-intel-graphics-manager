package app

import (
	"errors"
	"graphicsmanager.local/community/internal/catalog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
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
	if kind == "compute" {
		d := findFile(compute+"/usr", "libze_intel_gpu.so.1")
		icd := findFile(compute+"/usr", "libigdrcl.so")
		if d == "" || icd == "" {
			return nil, errors.New("Compute local incompleto")
		}
		dirs := map[string]bool{}
		filepath.WalkDir(compute+"/usr", func(p string, x os.DirEntry, e error) error {
			if e == nil && !x.IsDir() && strings.Contains(x.Name(), ".so") {
				dirs[filepath.Dir(p)] = true
			}
			return nil
		})
		ls := []string{}
		for x := range dirs {
			ls = append(ls, x)
		}
		sort.Strings(ls)
		v := filepath.Join(state, "opencl-vendors")
		if er := mkdir(v); er != nil {
			return nil, er
		}
		if er := os.WriteFile(v+"/intel.icd", []byte(icd+"\n"), 0600); er != nil {
			return nil, er
		}
		// The standalone Blender repair only publishes a loader after Cycles enumerates a device.
		loaderRoot := filepath.Join(home, ".local/opt/intel-level-zero/1.36.0")
		if read(filepath.Join(loaderRoot, ".validated")) == "bf1b5e53442cbc062ef1805da0bb5b67e730e779cec8e3a9092e12c734fc726c" {
			if loader := findFile(loaderRoot, "libze_loader.so.1"); loader != "" {
				ls = append([]string{filepath.Dir(loader)}, ls...)
			}
		}
		return append(e, "LD_LIBRARY_PATH="+strings.Join(ls, ":"), "ZE_ENABLE_ALT_DRIVERS="+d, "ZEL_ALT_DRIVERS="+d, "OCL_ICD_VENDORS="+v), nil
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
			return errors.New("El controlador multimedia no anuncia todos los perfiles H.264, HEVC y AV1 esperados en la B580; no se acepta una regresión de capacidades.")
		}
	}
	return os.WriteFile(media+"/.validated", []byte("validated\n"), 0600)
}
func (m *Application) computeTest() error {
	env, e := localEnv("compute")
	if e != nil {
		return e
	}
	for _, n := range []string{"libze_intel_gpu.so.1", "libigdrcl.so"} {
		p := findFile(compute+"/usr", n)
		o, e := capture("", env, "ldd", p)
		m.log(o)
		if e != nil || strings.Contains(o, "not found") {
			return errors.New("Dependencias Compute incompletas")
		}
	}
	if probe := compute + "/.intel-gpu-tools-v1/gpu-test"; exists(probe) {
		m.log("Ejecutando prueba de memoria Level Zero existente.")
		return m.run("", env, "timeout", "60", probe, "8086:e20b")
	}
	m.log("Bibliotecas enlazables. No se ha ejecutado un kernel; la prueba completa requiere un comprobador de API en la próxima revisión.")
	return nil
}
func (m *Application) buildCompute() error {
	if o, _ := capture("", nil, "ldconfig", "-p"); !strings.Contains(o, "libze_loader.so.1") {
		if e := m.deps([]string{"libze1"}); e != nil {
			return e
		}
	}
	t, e := os.MkdirTemp(state, "compute-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(t)
	if e = mkdir(compute); e != nil {
		return e
	}
	packages := make([]string, 0, len(catalog.Compute))
	for _, artifact := range catalog.Compute {
		f := artifact.Name
		m.status("Descargando y verificando " + f)
		if e = fetch(artifact.URL, artifact.SHA256, t+"/"+f); e != nil {
			return e
		}
		pkg, err := capture("", nil, "dpkg-deb", "-f", t+"/"+f, "Package")
		if err != nil || !regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]+$`).MatchString(strings.TrimSpace(pkg)) {
			return errors.New("Invalid upstream package name")
		}
		packages = append(packages, strings.TrimSpace(pkg))
		if e = m.run("", nil, "dpkg-deb", "-x", t+"/"+f, compute); e != nil {
			return e
		}
	}
	for _, pkg := range packages {
		if e = preserveDebCopyright(compute, pkg, filepath.Join(compute, "licenses", pkg)); e != nil {
			return e
		}
	}
	if e = os.WriteFile(compute+"/.igm-compiled", []byte(version), 0600); e != nil {
		return e
	}
	return m.computeTest()
}
func (m *Application) buildMedia() error {
	if e := m.deps(mediaDeps); e != nil {
		return e
	}
	t, e := os.MkdirTemp(state, "media-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(t)
	if e = mkdir(media); e != nil {
		return e
	}
	for _, s := range catalog.Media {
		m.status("Descargando " + s.Name)
		p := t + "/" + s.Name + s.Extension
		if e = fetch(s.URL, s.SHA256, p); e != nil {
			return e
		}
		if e = mkdir(t + "/" + s.Name + "-src"); e != nil {
			return e
		}
		if e = untar(p, t+"/"+s.Name+"-src"); e != nil {
			return e
		}
		if e = preserveNotices(t+"/"+s.Name+"-src", filepath.Join(media, "licenses", s.Name)); e != nil {
			return e
		}
	}
	if e = m.run(t, nil, "apt-get", "download", "vainfo:amd64"); e != nil {
		return e
	}
	f := glob(t + "/vainfo*.deb")
	if len(f) != 1 {
		return errors.New("No se encontró vainfo")
	}
	if e = m.run("", nil, "dpkg-deb", "-x", f[0], t+"/tools"); e != nil {
		return e
	}
	if e = preserveDebCopyright(t+"/tools", "vainfo", filepath.Join(media, "licenses", "vainfo")); e != nil {
		return e
	}
	if e = mkdir(media + "/bin"); e != nil {
		return e
	}
	if e = copyFile(t+"/tools/usr/bin/vainfo", media+"/bin/vainfo", 0755); e != nil {
		return e
	}
	env := append(baseEnv(), "PKG_CONFIG_PATH="+media+"/lib/pkgconfig:"+media+"/share/pkgconfig", "CMAKE_PREFIX_PATH="+media)
	steps := [][]string{{"cmake", "-S", t + "/gmm-src", "-B", t + "/gmm-build", "-G", "Ninja", "-DCMAKE_BUILD_TYPE=Release", "-DCMAKE_INSTALL_PREFIX=" + media, "-DCMAKE_INSTALL_LIBDIR=lib", "-DRUN_TEST_SUITE=OFF"}, {"cmake", "--build", t + "/gmm-build", "--parallel", "4"}, {"cmake", "--install", t + "/gmm-build"}, {"meson", "setup", t + "/va-build", t + "/va-src", "--prefix=" + media, "--libdir=lib", "--buildtype=release", "--wrap-mode=nodownload", "-Dwith_x11=yes", "-Dwith_wayland=yes", "-Dwith_glx=yes", "-Ddriverdir=" + media + "/lib/dri"}, {"meson", "compile", "-C", t + "/va-build", "-j", "4"}, {"meson", "install", "-C", t + "/va-build", "--no-rebuild"}, {"cmake", "-S", t + "/media-src", "-B", t + "/media-build", "-G", "Ninja", "-DCMAKE_BUILD_TYPE=Release", "-DBUILD_TYPE=release", "-DCMAKE_INSTALL_PREFIX=" + media, "-DCMAKE_INSTALL_LIBDIR=lib", "-DCMAKE_INSTALL_RPATH=" + media + "/lib", "-DLIBVA_DRIVERS_PATH=" + media + "/lib/dri", "-DMEDIA_RUN_TEST_SUITE=OFF", "-DENABLE_PRODUCTION_KMD=ON", "-DENABLE_KERNELS=ON", "-DENABLE_NONFREE_KERNELS=OFF", "-DBUILD_KERNELS=OFF", "-DINSTALL_DRIVER_SYSCONF=OFF"}, {"cmake", "--build", t + "/media-build", "--parallel", "4"}, {"cmake", "--install", t + "/media-build"}}
	for _, s := range steps {
		if e = m.run("", env, s[0], s[1:]...); e != nil {
			return e
		}
	}
	if !exists(media + "/lib/dri/iHD_drv_video.so") {
		return errors.New("Falta iHD")
	}
	if e = os.WriteFile(media+"/.compiled-v2", []byte(version), 0600); e != nil {
		return e
	}
	return m.mediaTest()
}
func (m *Application) nativeMediaOK() bool {
	g, ok := arc()
	if !ok {
		return false
	}
	tool, e := exec.LookPath("vainfo")
	if e != nil {
		if exists(media + "/bin/vainfo") {
			tool = media + "/bin/vainfo"
		} else {
			return false
		}
	}
	o, e := capture("", append(baseEnv(), "LIBVA_DRIVER_NAME=iHD"), tool, "--display", "drm", "--device", g.Node)
	m.log(o)
	return e == nil && strings.Contains(o, "VAProfileAV1Profile0") && regexp.MustCompile(`(?m)VAProfileAV1Profile0\s*:\s*VAEntrypointEncSlice`).MatchString(o)
}
func (m *Application) local(kind, mode string) error {
	if e := allowed(); e != nil {
		return e
	}
	p := compute
	probe := m.computeTest
	build := m.buildCompute
	marker := "/.igm-compiled"
	if kind == "media" {
		p = media
		probe = m.mediaTest
		build = m.buildMedia
		marker = "/.compiled-v2"
	}
	if kind == "media" && mode != "clean" && !exists(p) && m.nativeMediaOK() {
		m.log("iHD del sistema operativo validado para B580; no se instala una copia local.")
		return nil
	}
	if !safeRoot(p) {
		return errors.New("Directorio no reconocido o enlace simbólico")
	}
	backup := ""
	previousOK := false
	previousManaged := false
	if exists(p) {
		if mode != "clean" {
			m.log("Instalación existente: se prueba sin recompilar.")
			return probe()
		}
		previousManaged = managedLocal(p, kind)
		if !previousManaged && !recognizedLocal(p, kind) && !legacyLayout(p, kind) {
			return errf("Directorio previo desconocido; no se modifica: %s", p)
		}
		prompt := "Reinstalación limpia de " + kind + ". Cierra los programas que usan el controlador. Se guardará la copia anterior. ¿Continuar?"
		if !previousManaged {
			prompt = "Se encontró una instalación local anterior de " + kind + " sin registro del asistente. Se conservará íntegra en una copia que no se eliminará automáticamente. Cierra los programas que la usan. ¿Reinstalar?"
		}
		if !m.ask(prompt) {
			return errComponentSkipped
		}
		previousOK = probe() == nil
		backup = p + ".backup-" + stamp()
		if e := os.Rename(p, backup); e != nil {
			return e
		}
	} else if !m.ask("Preparar " + kind + " local. No se sustituirán bibliotecas gráficas del sistema. ¿Continuar?") {
		return errComponentSkipped
	}
	e := build()
	if e != nil {
		if backup != "" {
			failed := ""
			if exists(p) {
				failed = p + ".failed-" + stamp()
				if x := os.Rename(p, failed); x != nil {
					return errf("Error %v; respaldo conservado en %s", e, backup)
				}
			}
			if x := os.Rename(backup, p); x != nil {
				return errf("Error %v; respaldo conservado en %s", e, backup)
			}
			m.log("Se restauró la instalación anterior.")
			if failed != "" && safeRoot(failed) {
				if x := os.RemoveAll(failed); x != nil {
					m.log("No se pudo retirar el resultado fallido: " + x.Error())
				}
			}
		} else if exists(p) && !exists(p+marker) {
			os.RemoveAll(p)
		}
		return e
	}
	if err := markManagedLocal(p, kind); err != nil {
		m.log("No se pudo registrar la nueva instalación gestionada: " + err.Error())
		return nil
	}
	if previousOK && previousManaged {
		m.retainBackup(p, backup)
	} else if backup != "" {
		m.log("La copia anterior es externa o no superó su comprobación; se conserva sin retirar otras copias.")
	}
	return nil
}

// Compare advertised encode/decode profiles, not performance or actual execution.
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
