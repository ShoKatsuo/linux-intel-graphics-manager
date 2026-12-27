package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	aptadapter "graphicsmanager.local/community/internal/adapters/outbound/apt"
	"graphicsmanager.local/community/internal/adapters/outbound/upstream"
	maintdomain "graphicsmanager.local/community/internal/domain/maintenance"
	updatesdomain "graphicsmanager.local/community/internal/domain/updates"
)

func graphicsRoot() string { return filepath.Join(home, ".local", "opt", "intel-graphics-source") }
func currentSourceGraphics() (string, string, string) {
	root := graphicsRoot()
	name := read(filepath.Join(root, "source-current"))
	if !mediaBundleName.MatchString(name) || !safeRoot(root) {
		return "", "", ""
	}
	dir := filepath.Join(root, name)
	v := strings.Fields(read(filepath.Join(dir, ".validated")))
	if len(v) != 2 || !safeRoot(dir) || !exists(dir+"/lib/libGLX_mesa.so.0") || !exists(dir+"/lib/libvulkan.so.1") || !exists(dir+"/share/vulkan/icd.d/intel_icd.x86_64.json") {
		return "", "", ""
	}
	for _, x := range v {
		if _, ok := updatesdomain.Compare(x, x); !ok {
			return "", "", ""
		}
	}
	return dir, v[0], v[1]
}
func graphicsSourceEnv(dir string) []string {
	return append(baseEnv(), "LD_LIBRARY_PATH="+dir+"/lib", "LIBGL_DRIVERS_PATH="+dir+"/lib/dri", "__GLX_VENDOR_LIBRARY_NAME=mesa", "__EGL_VENDOR_LIBRARY_FILENAMES="+dir+"/share/glvnd/egl_vendor.d/50_mesa.json", "VK_DRIVER_FILES="+dir+"/share/vulkan/icd.d/intel_icd.x86_64.json")
}
func (m *Application) verifySourceGraphics(dir, version, vk string) error {
	g, ok := arc()
	if !ok {
		return errors.New("No se detectó una GPU compatible con la instalación validada")
	}
	prime := "DRI_PRIME=pci-" + strings.NewReplacer(":", "_", ".", "_").Replace(g.PCI)
	env := append(graphicsSourceEnv(dir), prime)
	for _, name := range []string{"libGLX_mesa.so.0", "libvulkan.so.1", "libvulkan_intel.so"} {
		file := filepath.Join(dir, "lib", name)
		if !exists(file) {
			return fmt.Errorf("Falta biblioteca compilada: %s", name)
		}
		out, err := capture("", env, "ldd", file)
		m.log(out)
		if err != nil || strings.Contains(out, "not found") {
			return fmt.Errorf("Dependencias gráficas incompletas: %s", name)
		}
	}
	for _, path := range []string{"lib/dri/iris_dri.so", "share/glvnd/egl_vendor.d/50_mesa.json", "share/vulkan/icd.d/intel_icd.x86_64.json"} {
		if !exists(filepath.Join(dir, path)) {
			return fmt.Errorf("Falta archivo gráfico: %s", path)
		}
	}
	out, err := capture("", env, "timeout", "45", "glxinfo", "-B")
	m.log(out)
	if err != nil || !strings.Contains(out, "Mesa "+version) || !strings.Contains(strings.ToLower(out), "b580") || strings.Contains(strings.ToLower(out), "llvmpipe") {
		return errors.New("Mesa compilado no superó OpenGL en la GPU seleccionada")
	}
	// vulkaninfo can use dlopen, so ldd on its executable is not evidence
	// of the loader actually used. Trace glibc initialization in the real probe.
	out, err = capture("", append(graphicsSourceEnv(dir), prime+"!"), "timeout", "60", "env", "LD_DEBUG=libs", "vulkaninfo", "--summary")
	info, loaded := vulkanRuntimeTrace(out)
	m.log(info)
	for _, path := range loaded {
		m.log("Vulkan biblioteca cargada: " + path)
	}
	if err != nil || !strings.Contains(info, version) || !strings.Contains(strings.ToLower(info), "b580") {
		return errors.New("ANV compilado no superó Vulkan en la GPU seleccionada")
	}
	if !vulkanLibraryLoaded(loaded, filepath.Join(dir, "lib", "libvulkan.so.1")) {
		return errors.New("Vulkan: no se confirmó la carga efectiva del loader compilado")
	}
	if !vulkanLibraryLoaded(loaded, filepath.Join(dir, "lib", "libvulkan_intel.so")) {
		return errors.New("Vulkan: no se confirmó la carga efectiva del controlador ANV compilado")
	}
	return nil
}
func (m *Application) installLatestGraphics(clean bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	r := upstream.New()
	mesa, _, err := r.Latest(ctx, "mesa")
	if err != nil {
		return fmt.Errorf("Mesa estable: %w", err)
	}
	vk, _, err := r.Latest(ctx, "vulkan")
	if err != nil {
		return fmt.Errorf("Vulkan Loader estable: %w", err)
	}
	m.log("Mesa estable: " + mesa + " · Vulkan Loader estable: " + vk)
	if !clean {
		if dir, v, k := currentSourceGraphics(); dir != "" && mediaAtLeast(v, mesa) && mediaAtLeast(k, vk) && m.verifySourceGraphics(dir, v, k) == nil {
			return errComponentCurrent
		}
		db := installed()
		if mediaAtLeast(db["libgl1-mesa-dri:amd64"], mesa) && mediaAtLeast(db["libvulkan1:amd64"], vk) {
			return errComponentCurrent
		}
		mc, me := (aptadapter.Repository{}).Candidate(ctx, "libgl1-mesa-dri:amd64")
		vc, ve := (aptadapter.Repository{}).Candidate(ctx, "libvulkan1:amd64")
		if me == nil && ve == nil && mediaAtLeast(mc, mesa) && mediaAtLeast(vc, vk) {
			e := m.stack("graphics")
			if errors.Is(e, maintdomain.ErrRequired) || errors.Is(e, errComponentSkipped) {
				return e
			}
			db = installed()
			if (e == nil || errors.Is(e, errComponentCurrent)) && mediaAtLeast(db["libgl1-mesa-dri:amd64"], mesa) && mediaAtLeast(db["libvulkan1:amd64"], vk) {
				return nil
			}
			if e != nil {
				m.log(e.Error())
			}
		}
	}
	return m.buildSourceGraphics(mesa, vk)
}
func (m *Application) buildSourceGraphics(version, vk string) error {
	for _, v := range []string{version, vk} {
		if _, ok := updatesdomain.Compare(v, v); !ok {
			return errors.New("Versión gráfica inválida")
		}
	}
	m.status("Preparando dependencias de compilación gráfica…")
	if err := m.adminRun("graphics-build-dependencies"); err != nil {
		return fmt.Errorf("Mesa / Vulkan: dependencias de compilación: %w", err)
	}
	root := graphicsRoot()
	if !safeRoot(root) {
		return errors.New("Ruta gráfica local no reconocida")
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
	env := append(baseEnv(), "PKG_CONFIG_PATH="+prefix+"/lib/pkgconfig:"+prefix+"/share/pkgconfig", "CMAKE_PREFIX_PATH="+prefix, "LD_LIBRARY_PATH="+prefix+"/lib", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0")
	// Match the installed compiler and translator selected by the privileged dependency step.
	for major := 23; major >= 15; major-- {
		llvm := fmt.Sprintf("/usr/lib/llvm-%d/bin", major)
		if exists(llvm+"/llvm-config") && exists(llvm+"/clang") && (exists(fmt.Sprintf("/usr/lib/x86_64-linux-gnu/libLLVMSPIRVLib.so.%d", major)) || exists(fmt.Sprintf("/usr/lib/x86_64-linux-gnu/libLLVMSPIRVLib.so.%d.1", major)) || exists(llvm+"/lib/libLLVMSPIRVLib.so")) {
			env = append(env, "LLVM_CONFIG="+llvm+"/llvm-config")
			for i, x := range env {
				if strings.HasPrefix(x, "PATH=") {
					env[i] = "PATH=" + llvm + ":" + strings.TrimPrefix(x, "PATH=")
					break
				}
			}
			break
		}
	}
	jobs := strconv.Itoa(max(1, min(4, runtime.NumCPU())))
	var manifest []string
	clone := func(repo, tag, dest string) error {
		m.status("Descargando " + repo + " · " + tag)
		if e := m.runBuild("Mesa / Vulkan", work, env, "git", "clone", "--depth", "1", "--branch", tag, "--single-branch", repo, dest); e != nil {
			return e
		}
		out, e := capture(dest, env, "git", "rev-parse", "HEAD")
		if e != nil {
			return e
		}
		manifest = append(manifest, repo+" "+tag+" "+strings.TrimSpace(out))
		return nil
	}
	// Resolve this required dependency before downloading or compiling Vulkan.
	if err = m.ensureWaylandEGL(work, prefix, env, clone); err != nil {
		return err
	}
	for _, p := range []struct{ repo, tag, id string }{
		{"https://github.com/KhronosGroup/Vulkan-Headers.git", "v" + vk, "headers"},
		{"https://github.com/KhronosGroup/Vulkan-Loader.git", "v" + vk, "loader"},
	} {
		src := filepath.Join(work, p.id)
		build := src + "-build"
		if err = clone(p.repo, p.tag, src); err != nil {
			return err
		}
		args := []string{"-S", src, "-B", build, "-DCMAKE_BUILD_TYPE=Release", "-DCMAKE_INSTALL_PREFIX=" + prefix, "-DCMAKE_INSTALL_LIBDIR=lib", "-DCMAKE_PREFIX_PATH=" + prefix, "-DBUILD_TESTS=OFF"}
		if p.id == "loader" {
			args = append(args, "-DUPDATE_DEPS=OFF", "-DVULKAN_HEADERS_INSTALL_DIR="+prefix)
		}
		if err = m.runBuild("Vulkan "+p.id, work, env, "cmake", args...); err != nil {
			return err
		}
		if err = m.runBuild("Vulkan "+p.id, work, env, "cmake", "--build", build, "--parallel", jobs); err != nil {
			return err
		}
		if err = m.runBuild("Vulkan "+p.id, work, env, "cmake", "--install", build); err != nil {
			return err
		}
	}
	src := filepath.Join(work, "mesa")
	build := src + "-build"
	if err = clone("https://gitlab.freedesktop.org/mesa/mesa.git", "mesa-"+version, src); err != nil {
		return err
	}
	m.status("Compilando Mesa Iris y ANV…")
	for _, tool := range []string{"meson", "ninja", "cmake", "pkg-config"} {
		if out, e := capture(work, env, tool, "--version"); e == nil {
			m.log(tool + ": " + strings.TrimSpace(out))
		}
	}
	if err = m.runBuild("Mesa / Vulkan", work, env, "meson", "setup", build, src, "--prefix="+prefix, "--libdir=lib", "--buildtype=release", "-Dplatforms=x11,wayland", "-Dgallium-drivers=iris", "-Dvulkan-drivers=intel", "-Dglx=dri", "-Degl=enabled", "-Dglvnd=enabled", "-Dllvm=enabled", "-Dgallium-va=disabled", "-Dgallium-rusticl=false", "-Dallow-fallback-for=libdrm"); err != nil {
		return err
	}
	if err = m.runBuild("Mesa / Vulkan", work, env, "meson", "compile", "-C", build, "-j", jobs); err != nil {
		return err
	}
	if err = m.runBuild("Mesa / Vulkan", work, env, "meson", "install", "-C", build, "--no-rebuild"); err != nil {
		return err
	}
	if err = m.verifySourceGraphics(prefix, version, vk); err != nil {
		return err
	}
	if err = os.WriteFile(prefix+"/.sources", []byte(strings.Join(manifest, "\n")+"\n"), 0600); err != nil {
		return err
	}
	if err = os.WriteFile(prefix+"/.validated", []byte(version+" "+vk+"\n"), 0600); err != nil {
		return err
	}
	ptr, err := os.CreateTemp(root, ".source-current-")
	if err != nil {
		return err
	}
	defer os.Remove(ptr.Name())
	_, err = ptr.WriteString(name + "\n")
	closeErr := ptr.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	previous := regularText(filepath.Join(root, "source-current"))
	if err = os.Rename(ptr.Name(), filepath.Join(root, "source-current")); err != nil {
		return err
	}
	committed = true
	m.retainSourceProfiles(root, "graphics", previous)
	m.log("Mesa " + version + " y Vulkan " + vk + " compilados y validados. Activos en el perfil Gráficos Mesa; no reemplazan el escritorio del sistema.")
	return nil
}

// Separate dynamic linker diagnostics from the actual device/version output.
func vulkanRuntimeTrace(output string) (string, []string) {
	var info, loaded []string
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		pid, body, ok := strings.Cut(trimmed, ":")
		if _, err := strconv.Atoi(pid); ok && err == nil {
			body = strings.TrimSpace(body)
			if path, ok := strings.CutPrefix(body, "calling init:"); ok {
				path = strings.TrimSpace(path)
				name := filepath.Base(path)
				if filepath.IsAbs(path) && (strings.HasPrefix(name, "libvulkan.so") || strings.HasPrefix(name, "libvulkan_intel.so")) {
					loaded = append(loaded, path)
				}
			}
			continue
		}
		info = append(info, line)
	}
	return strings.Join(info, "\n"), loaded
}

// Require the requested library and reject a different library with the same
// family name. Resolve symlinks so a versioned soname is accepted as well.
func vulkanLibraryLoaded(paths []string, expected string) bool {
	want, err := filepath.EvalSymlinks(expected)
	if err != nil {
		return false
	}
	family := strings.SplitN(filepath.Base(expected), ".so", 2)[0] + ".so"
	found := false
	for _, path := range paths {
		name := filepath.Base(path)
		if name != family && !strings.HasPrefix(name, family+".") {
			continue
		}
		actual, err := filepath.EvalSymlinks(path)
		if err != nil || actual != want {
			return false
		}
		found = true
	}
	return found
}
