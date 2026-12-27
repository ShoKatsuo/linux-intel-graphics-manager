package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	aptadapter "graphicsmanager.local/community/internal/adapters/outbound/apt"
	"graphicsmanager.local/community/internal/adapters/outbound/upstream"
	maintdomain "graphicsmanager.local/community/internal/domain/maintenance"
	updatesdomain "graphicsmanager.local/community/internal/domain/updates"
)

var mediaBundleName = regexp.MustCompile(`^source-[0-9]+(?:\.[0-9]+){1,3}-[0-9]+$`)

func mediaRoot() string { return filepath.Join(home, ".local", "opt", "intel-media-driver") }

func currentSourceMedia() (string, string) {
	root := mediaRoot()
	name := read(filepath.Join(root, "source-current"))
	if !mediaBundleName.MatchString(name) {
		return "", ""
	}
	dir := filepath.Join(root, name)
	v := read(filepath.Join(dir, ".validated"))
	if _, ok := updatesdomain.Compare(v, v); !ok || !safeRoot(dir) || !exists(dir+"/lib/dri/iHD_drv_video.so") || !exists(dir+"/bin/vainfo") {
		return "", ""
	}
	return dir, v
}

func mediaAtLeast(version, required string) bool {
	cmp, ok := updatesdomain.Compare(updatesdomain.Baseline(version), required)
	return ok && cmp >= 0
}

func mediaSourceEnv(dir string) []string {
	return append(baseEnv(), "LD_LIBRARY_PATH="+dir+"/lib", "LIBVA_DRIVERS_PATH="+dir+"/lib/dri", "LIBVA_DRIVER_NAME=iHD")
}

func (m *Application) verifySourceMedia(dir, version string) error {
	g, ok := arc()
	if !ok {
		return errors.New("No se detectó una GPU compatible con la instalación validada")
	}
	env := mediaSourceEnv(dir)
	for _, file := range []string{dir + "/bin/vainfo", dir + "/lib/dri/iHD_drv_video.so"} {
		out, err := capture("", env, "ldd", file)
		m.log(out)
		expected := "/lib/libva.so"
		if strings.HasSuffix(file, ".so") {
			expected = "/lib/libigdgmm.so"
		}
		if err != nil || strings.Contains(out, "not found") || !strings.Contains(out, dir+expected) {
			return errors.New("Dependencias multimedia compiladas incompletas")
		}
	}
	out, err := capture("", env, "timeout", "60", dir+"/bin/vainfo", "--display", "drm", "--device", g.Node)
	m.log(out)
	if err != nil || !strings.Contains(out, version) || !arcMediaProfilesOK(out) {
		return errors.New("La compilación no superó la validación VA-API de la GPU seleccionada")
	}
	return nil
}

func (m *Application) installLatestMedia(clean bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	latest, _, err := upstream.New().Latest(ctx, "media")
	if err != nil {
		return fmt.Errorf("No se pudo resolver la publicación estable de Intel Media Driver: %w", err)
	}
	m.log("Intel Media Driver estable: " + latest)
	if clean {
		return m.buildSourceMedia(latest)
	}
	db := installed()
	for _, pkg := range []string{"intel-media-va-driver-non-free:amd64", "intel-media-va-driver:amd64"} {
		if mediaAtLeast(db[pkg], latest) && m.nativeMediaOK() {
			return errComponentCurrent
		}
	}
	if dir, version := currentSourceMedia(); dir != "" && mediaAtLeast(version, latest) && m.verifySourceMedia(dir, version) == nil {
		return errComponentCurrent
	}
	for _, pkg := range []string{"intel-media-va-driver-non-free:amd64", "intel-media-va-driver:amd64"} {
		candidate, e := (aptadapter.Repository{}).Candidate(ctx, pkg)
		if e == nil && mediaAtLeast(candidate, latest) {
			e = m.stack("media")
			if errors.Is(e, maintdomain.ErrRequired) || errors.Is(e, errComponentSkipped) {
				return e
			}
			if e != nil {
				m.log(e.Error())
			}
			if o, auditErr := capture("", nil, "dpkg", "--audit"); auditErr != nil || strings.TrimSpace(o) != "" {
				return errors.New("DPKG requiere revisión antes de compilar el controlador")
			}
			db = installed()
			if (mediaAtLeast(db["intel-media-va-driver-non-free:amd64"], latest) || mediaAtLeast(db["intel-media-va-driver:amd64"], latest)) && m.nativeMediaOK() {
				return nil
			}
			break
		}
	}
	return m.buildSourceMedia(latest)
}

func (m *Application) buildSourceMedia(version string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	releases := upstream.New()
	versions := map[string]string{"media": version}
	for _, id := range []string{"gmm", "libva", "libva-utils"} {
		v, _, err := releases.Latest(ctx, id)
		if err != nil {
			return fmt.Errorf("No se pudo resolver %s: %w", id, err)
		}
		versions[id] = v
	}
	m.status("Instalando dependencias de compilación multimedia…")
	if err := m.adminRun("media-build-dependencies"); err != nil {
		return fmt.Errorf("Media Driver: dependencias de compilación: %w", err)
	}
	root := mediaRoot()
	if !safeRoot(root) {
		return errors.New("Ruta de controlador local no reconocida")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	work, err := os.MkdirTemp(root, ".build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	name := "source-" + version + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	prefix := filepath.Join(root, name)
	if err = os.Mkdir(prefix, 0700); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(prefix)
		}
	}()
	env := append(baseEnv(), "PKG_CONFIG_PATH="+prefix+"/lib/pkgconfig:"+prefix+"/share/pkgconfig", "CMAKE_PREFIX_PATH="+prefix, "CPATH="+prefix+"/include", "CMAKE_INCLUDE_PATH="+prefix+"/include", "LD_LIBRARY_PATH="+prefix+"/lib", "LIBRARY_PATH="+prefix+"/lib", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0")
	jobs := strconv.Itoa(max(1, min(4, runtime.NumCPU())))
	var manifest []string
	for _, p := range []struct{ id, repo, tag string }{
		{"libva", "intel/libva", versions["libva"]},
		{"gmm", "intel/gmmlib", "intel-gmmlib-" + versions["gmm"]},
		{"media", "intel/media-driver", "intel-media-" + version},
		{"libva-utils", "intel/libva-utils", versions["libva-utils"]},
	} {
		if _, ok := updatesdomain.Compare(versions[p.id], versions[p.id]); !ok {
			return errors.New("Versión de fuente no válida")
		}
		src := filepath.Join(work, p.id)
		build := src + "-build"
		m.status("Descargando y compilando " + p.id + " " + versions[p.id] + "…")
		if err = m.runBuild(p.id, work, env, "git", "clone", "--depth", "1", "--branch", p.tag, "--single-branch", "https://github.com/"+p.repo+".git", src); err != nil {
			return err
		}
		commit, e := capture(src, env, "git", "rev-parse", "HEAD")
		if e != nil {
			return e
		}
		manifest = append(manifest, p.repo+" "+p.tag+" "+strings.TrimSpace(commit))
		if p.id == "libva" || p.id == "libva-utils" {
			if err = m.runBuild(p.id, work, env, "meson", "setup", build, src, "--prefix="+prefix, "--libdir=lib", "--includedir=include", "--buildtype=release"); err != nil {
				return err
			}
			if err = m.runBuild(p.id, work, env, "meson", "compile", "-C", build, "-j", jobs); err != nil {
				return err
			}
			if err = m.runBuild(p.id, work, env, "meson", "install", "-C", build, "--no-rebuild"); err != nil {
				return err
			}
		} else {
			args := []string{"-S", src, "-B", build, "-DCMAKE_BUILD_TYPE=Release", "-DCMAKE_INSTALL_PREFIX=" + prefix, "-DCMAKE_INSTALL_LIBDIR=lib", "-DCMAKE_PREFIX_PATH=" + prefix}
			if p.id == "media" {
				if err = m.checkMediaLink(prefix, work, env); err != nil {
					return err
				}
				args = append(args, mediaCMakeArgs(prefix)...)
			}
			if err = m.runBuild(p.id, work, env, "cmake", args...); err != nil {
				return err
			}
			if err = m.runBuild(p.id, work, env, "cmake", "--build", build, "--parallel", jobs); err != nil {
				return err
			}
			if err = m.runBuild(p.id, work, env, "cmake", "--install", build); err != nil {
				return err
			}
		}
	}
	// Some upstream CMake releases choose a different driver installation directory.
	target := prefix + "/lib/dri/iHD_drv_video.so"
	if !exists(target) {
		found := findFile(prefix, "iHD_drv_video.so")
		if found == "" {
			return errors.New("No se encontró iHD_drv_video.so tras compilar")
		}
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err = copyFile(found, target, 0755); err != nil {
			return err
		}
	}
	if err = m.verifySourceMedia(prefix, version); err != nil {
		return err
	}
	if err = os.WriteFile(prefix+"/.sources", []byte(strings.Join(manifest, "\n")+"\n"), 0600); err != nil {
		return err
	}
	if err = os.WriteFile(prefix+"/.validated", []byte(version+"\n"), 0600); err != nil {
		return err
	}
	pointer, err := os.CreateTemp(root, ".source-current-")
	if err != nil {
		return err
	}
	defer os.Remove(pointer.Name())
	_, err = pointer.WriteString(name + "\n")
	closeErr := pointer.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	previous := regularText(filepath.Join(root, "source-current"))
	if err = os.Rename(pointer.Name(), filepath.Join(root, "source-current")); err != nil {
		return err
	}
	committed = true
	m.retainSourceProfiles(root, "media", previous)
	m.log("Media Driver " + version + " compilado y validado. Disponible con el perfil Vídeo local de Graphics Software; no sustituye el controlador del sistema.")
	return nil
}

// CMake projects need an explicit include path for a non-system LibVA prefix.
func mediaCMakeArgs(prefix string) []string {
	include := "-I" + strconv.Quote(filepath.Join(prefix, "include"))
	link := "-L" + strconv.Quote(filepath.Join(prefix, "lib"))
	return []string{"-DMEDIA_BUILD_FATAL_WARNINGS=OFF", "-DLIBVA_INSTALL_PATH=" + prefix + "/lib/dri", "-DCMAKE_INCLUDE_PATH=" + prefix + "/include", "-DCMAKE_LIBRARY_PATH=" + prefix + "/lib", "-DCMAKE_C_FLAGS=" + include, "-DCMAKE_CXX_FLAGS=" + include,
		"-DCMAKE_SHARED_LINKER_FLAGS=" + link, "-DCMAKE_MODULE_LINKER_FLAGS=" + link, "-DCMAKE_EXE_LINKER_FLAGS=" + link}
}

func (m *Application) checkMediaHeaders(prefix string, env []string) error {
	header := filepath.Join(prefix, "include", "va", "va.h")
	if !exists(header) {
		return fmt.Errorf("LibVA: falta la cabecera compilada %s", header)
	}
	out, err := capture("", env, "pkg-config", "--variable=prefix", "libva")
	m.log("LibVA pkg-config prefix: " + strings.TrimSpace(out))
	if err != nil || strings.TrimSpace(out) != prefix {
		return errors.New("LibVA: pkg-config no selecciona la biblioteca recién compilada")
	}
	for _, compiler := range []struct{ cmd, lang string }{{"cc", "c"}, {"c++", "c++"}} {
		if err = m.runBuild("LibVA headers", "", env, compiler.cmd, "-I"+prefix+"/include", "-E", "-x", compiler.lang, "-include", "va/va.h", "-o", "/dev/null", "/dev/null"); err != nil {
			return err
		}
	}
	return nil
}

// Compile and link a small program before the expensive media build. The
// unversioned development symlink is required by upstream targets using -lva.
func (m *Application) checkMediaLink(prefix, work string, env []string) error {
	if err := m.checkMediaHeaders(prefix, env); err != nil {
		return err
	}
	lib := filepath.Join(prefix, "lib", "libva.so")
	if !exists(lib) {
		return fmt.Errorf("LibVA: falta la biblioteca de enlazado %s", lib)
	}
	src := filepath.Join(work, "libva-link-check.c")
	if err := os.WriteFile(src, []byte("#include <va/va.h>\nint main(void) { return vaErrorStr(VA_STATUS_SUCCESS) == 0; }\n"), 0600); err != nil {
		return err
	}
	for _, compiler := range []struct{ cmd, lang string }{{"cc", "c"}, {"c++", "c++"}} {
		bin := filepath.Join(work, "libva-link-check-"+compiler.lang)
		if err := m.runBuild("LibVA link", work, env, compiler.cmd, "-I"+prefix+"/include", "-x", compiler.lang, src, "-L"+prefix+"/lib", "-lva", "-o", bin); err != nil {
			return err
		}
		out, err := capture(work, env, "ldd", bin)
		m.log(out)
		if err != nil || strings.Contains(out, "not found") || !strings.Contains(out, "=> "+prefix+"/lib/libva.so.") {
			return errors.New("LibVA: la prueba de enlazado no selecciona la biblioteca compilada")
		}
		if err = m.runBuild("LibVA runtime", work, env, bin); err != nil {
			return err
		}
	}
	return nil
}
