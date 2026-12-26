package app

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A scoped compatibility bridge. Never inject a host libc, libstdc++, Mesa,
// or a replacement dynamic linker into an application runtime.
const linglongBlender = "org.blender"
const linglongMount = "/opt/extensions/org.graphicsmanager.compute"
const linglongDropIn = "90-graphicsmanager-compute.json"
const linglongMarker = "graphicsmanager-compute-v1"

var linglongPackages = []struct {
	name     string
	required bool
}{
	{"libze1", true}, {"libze-intel-gpu1", true}, {"intel-igc-core-2", true},
	{"intel-igc-opencl-2", true}, {"libigdgmm12", true}, {"intel-opencl-icd", true},
	{"ocl-icd-libopencl1", false}, {"libze-intel-gpu-raytracing", false},
	{"intel-level-zero-gpu-raytracing", false},
}
var computeSONAME = regexp.MustCompile(`^lib(ze_[A-Za-z0-9_-]+|igc[A-Za-z0-9_-]*|igdfcl|iga64|igdgmm|igdrcl|opencl-clang[A-Za-z0-9_-]*|OpenCL)\.so(\.[A-Za-z0-9+._-]+)?$`)
var appID = regexp.MustCompile(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)+$`)
var llVersion = regexp.MustCompile(`\b([0-9]+)\.([0-9]+)\.[0-9]+\b`)

func linglongDropInsSupported(output string) bool {
	match := llVersion.FindStringSubmatch(output)
	if len(match) != 3 {
		return false
	}
	major, e1 := strconv.Atoi(match[1])
	minor, e2 := strconv.Atoi(match[2])
	// The documented drop-in contract is Linyaps 1.14.x; do not guess future major versions.
	return e1 == nil && e2 == nil && major == 1 && minor >= 14
}
func linglongHasApp(output, id string) bool {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == id {
			return true
		}
	}
	return false
}
func linglongConfigDir(id string) (string, error) {
	if !appID.MatchString(id) {
		return "", errors.New("Identificador Linglong no válido")
	}
	root, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(root, "linglong", "apps", id, "config.d"), nil
}

type linglongBind struct {
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Type        string   `json:"type"`
	Options     []string `json:"options"`
}
type linglongConfig struct {
	Env    map[string]string `json:"env"`
	Mounts []linglongBind    `json:"mounts"`
}

func bridgeConfig(bundle, oldPath string, opencl bool) linglongConfig {
	path := linglongMount + "/lib"
	if oldPath != "" {
		path += ":" + oldPath
	}
	env := map[string]string{"LD_LIBRARY_PATH": path, "GRAPHICSMANAGER_COMPUTE_BRIDGE": linglongMarker}
	if opencl {
		env["OCL_ICD_VENDORS"] = linglongMount + "/icd"
	}
	return linglongConfig{Env: env, Mounts: []linglongBind{{bundle, linglongMount, "bind", []string{"rbind", "ro", "nosuid", "nodev"}}}}
}
func bridgeOwned(b []byte, root string) (string, bool) {
	var c linglongConfig
	if json.Unmarshal(b, &c) != nil || c.Env["GRAPHICSMANAGER_COMPUTE_BRIDGE"] != linglongMarker || len(c.Mounts) != 1 {
		return "", false
	}
	mount := c.Mounts[0]
	p := mount.Source
	if filepath.Dir(p) != root || !strings.HasPrefix(filepath.Base(p), "bundle-") || mount.Destination != linglongMount {
		return "", false
	}
	return p, true
}
func writeDropIn(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".graphicsmanager-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(0600); e == nil {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func packageLibraries(output string) []string {
	var paths []string
	for _, p := range strings.Split(output, "\n") {
		p = strings.TrimSpace(p)
		if filepath.Clean(p) != p || !(strings.HasPrefix(p, "/usr/lib/") || strings.HasPrefix(p, "/usr/local/lib/") || strings.HasPrefix(p, "/lib/")) || !computeSONAME.MatchString(filepath.Base(p)) {
			continue
		}
		paths = append(paths, p)
	}
	return paths
}
func stageComputeLibraries(bundle string, log func(string)) (bool, error) {
	lib := filepath.Join(bundle, "lib")
	if e := os.Mkdir(lib, 0700); e != nil {
		return false, e
	}
	seen := map[string]string{}
	opencl := false
	for _, p := range linglongPackages {
		status, e := capture("", nil, "/usr/bin/dpkg-query", "-W", "-f=${db:Status-Abbrev}", p.name+":amd64")
		if e != nil || !strings.HasPrefix(status, "ii") {
			if p.required {
				return false, fmt.Errorf("Falta el paquete de cómputo %s", p.name)
			}
			continue
		}
		list, e := capture("", nil, "/usr/bin/dpkg-query", "-L", p.name+":amd64")
		if e != nil {
			return false, e
		}
		for _, src := range packageLibraries(list) {
			real, e := filepath.EvalSymlinks(src)
			if e != nil {
				return false, e
			}
			if len(packageLibraries(real)) != 1 {
				return false, fmt.Errorf("Destino de biblioteca fuera del ámbito: %s", src)
			}
			name := filepath.Base(src)
			dst := filepath.Join(lib, name)
			if old, ok := seen[name]; ok {
				if old != real {
					return false, fmt.Errorf("Colisión de biblioteca: %s", name)
				}
				continue
			}
			f, e := os.Open(real)
			if e != nil {
				return false, e
			}
			info, e := f.Stat()
			if e != nil || !info.Mode().IsRegular() || info.Size() > 512<<20 {
				f.Close()
				return false, fmt.Errorf("Biblioteca inválida: %s", src)
			}
			obj, e := elf.NewFile(f)
			if e != nil {
				f.Close()
				return false, fmt.Errorf("ELF inválido: %s", src)
			}
			good := obj.Class == elf.ELFCLASS64 && obj.Machine == elf.EM_X86_64 && obj.Type == elf.ET_DYN
			sonames, _ := obj.DynString(elf.DT_SONAME)
			obj.Close()
			if !good {
				f.Close()
				return false, fmt.Errorf("ABI ELF inesperada: %s", src)
			}
			realName := filepath.Base(real)
			if old, ok := seen[realName]; ok && old != real {
				f.Close()
				return false, fmt.Errorf("Colisión de biblioteca: %s", realName)
			}
			if _, ok := seen[realName]; !ok {
				target, e := os.OpenFile(filepath.Join(lib, realName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
				if e != nil {
					f.Close()
					return false, e
				}
				_, e = io.Copy(target, f)
				ce := target.Close()
				if e == nil {
					e = ce
				}
				if e != nil {
					f.Close()
					return false, e
				}
				seen[realName] = real
			}
			f.Close()
			if name != realName {
				if e = os.Symlink(realName, dst); e != nil {
					return false, e
				}
			}
			seen[name] = real
			for _, soname := range sonames {
				if !computeSONAME.MatchString(soname) {
					continue
				}
				if old, ok := seen[soname]; ok {
					if old != real {
						return false, fmt.Errorf("Colisión SONAME: %s", soname)
					}
					continue
				}
				if e = os.Symlink(realName, filepath.Join(lib, soname)); e != nil {
					return false, e
				}
				seen[soname] = real
			}
		}
		log("Linglong: bibliotecas de " + p.name)
	}
	for _, name := range []string{"libze_loader.so.1", "libze_intel_gpu.so.1", "libigc.so.2", "libigdfcl.so.2", "libigdgmm.so.12"} {
		if !exists(filepath.Join(lib, name)) {
			return false, fmt.Errorf("Falta SONAME requerido: %s", name)
		}
	}
	if exists(filepath.Join(lib, "libigdrcl.so")) {
		if e := os.Mkdir(filepath.Join(bundle, "icd"), 0700); e != nil {
			return false, e
		}
		if e := os.WriteFile(filepath.Join(bundle, "icd", "intel.icd"), []byte(linglongMount+"/lib/libigdrcl.so\n"), 0600); e != nil {
			return false, e
		}
		opencl = true
	}
	if !exists(filepath.Join(lib, "libze_intel_gpu_raytracing.so")) {
		log("Ray tracing: RTAS no encontrado en paquetes instalados; se resolverá desde fuentes.")
	}
	return opencl, nil
}

// Render the factory scene using only the Arc GPU, with Embree explicitly on.
// Do not persist preferences or modify user projects.
const blenderOneAPITest = `import bpy, _cycles, tempfile, os
print("IGM_DEVICES", _cycles.available_devices("ONEAPI"), flush=True)
p = bpy.context.preferences.addons["cycles"].preferences
p.compute_device_type = "ONEAPI"
p.refresh_devices()
selected = [d for d in p.devices if d.type == "ONEAPI" and "Arc" in d.name]
assert selected, "Arc oneAPI ausente"
for d in p.devices:
    d.use = (d.id == selected[0].id and d.type == "ONEAPI")
p.use_oneapirt = True
assert p.use_oneapirt and sum(bool(d.use) for d in p.devices) == 1
s = bpy.context.scene
s.render.engine = "CYCLES"
s.cycles.device = "GPU"
s.cycles.samples = 1
s.cycles.use_denoising = False
s.render.resolution_x = 64
s.render.resolution_y = 64
s.render.resolution_percentage = 100
s.render.image_settings.file_format = "PNG"
with tempfile.TemporaryDirectory(prefix="igm-rtas-") as tmp:
    s.render.filepath = os.path.join(tmp, "probe.png")
    assert "FINISHED" in bpy.ops.render.render(write_still=True), "Render no finalizado"
    with open(s.render.filepath,"rb") as f:
        assert f.read(8) == b"\x89PNG\r\n\x1a\n", "PNG inválido"
print("IGM_ONEAPI_RTAS_OK", flush=True)`

func rtasProbePassed(out []byte, err error) bool {
	return err == nil && bytes.Contains(out, []byte("\nIGM_ONEAPI_RTAS_OK\n")) && !bytes.Contains(out, []byte("Hardware Raytracing is not available"))
}

func (m *Application) linglongProbe() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	c := exec.CommandContext(ctx, "/usr/bin/ll-cli", "run", linglongBlender, "--", "/usr/bin/env", "UR_LOG_LOADER=level:debug", "UR_LOG_LEVEL_ZERO=level:debug", "/opt/apps/org.blender/files/bin/blender/blender", "-b", "--factory-startup", "--python-exit-code", "9", "--python-expr", blenderOneAPITest)
	c.Env = baseEnv()
	out, e := c.CombinedOutput()
	m.log(string(out))
	if !rtasProbePassed(out, e) {
		return errors.New("Blender de Linglong no superó el render oneAPI con Embree/RTAS; consulta el registro")
	}
	return nil
}
func (m *Application) linglongComputeRepair() (err error) {
	if !exists("/usr/bin/ll-cli") {
		m.log("Linglong no instalado.")
		return errComponentSkipped
	}
	list, e := capture("", nil, "/usr/bin/ll-cli", "list")
	if e != nil {
		return e
	}
	if !linglongHasApp(list, linglongBlender) {
		m.log("Blender de Linglong no instalado; integración de cómputo aún no validada.")
		return errComponentSkipped
	}
	if e = m.computeTest(); e != nil {
		return e
	}
	running, e := capture("", nil, "/usr/bin/ll-cli", "ps")
	if e != nil {
		return fmt.Errorf("No se pudo comprobar instancias Linglong: %w", e)
	}
	if strings.Contains(running, linglongBlender) {
		return errors.New("Cierra Blender antes de comprobar la integración Linglong")
	}
	if m.linglongProbe() == nil {
		m.log("Linglong: render Arc oneAPI con Embree verificado; no se modificó la configuración.")
		return nil
	}
	v, e := capture("", nil, "/usr/bin/ll-cli", "--version")
	m.log("Linglong: " + strings.TrimSpace(v))
	if e != nil || !linglongDropInsSupported(v) {
		return errors.New("Linglong: versión sin soporte confirmado de config.d (se requiere 1.14.x o posterior de la serie 1.x)")
	}
	cfg, e := linglongConfigDir(linglongBlender)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(cfg, 0700); e != nil {
		return e
	}
	root := filepath.Join(state, "linglong-compute")
	if e = os.MkdirAll(root, 0700); e != nil {
		return e
	}
	path := filepath.Join(cfg, linglongDropIn)
	var old []byte
	var oldBundle string
	if info, e := os.Lstat(path); e == nil {
		if !info.Mode().IsRegular() || info.Size() > 65536 {
			return errors.New("Configuración Linglong existente no gestionada")
		}
		old, e = os.ReadFile(path)
		if e != nil {
			return e
		}
		var ok bool
		oldBundle, ok = bridgeOwned(old, root)
		if !ok {
			return errors.New("Configuración Linglong existente no gestionada")
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	// Do not overwrite existing application library paths. Preserve the actual value from inside its runtime.
	env, e := capture("", nil, "/usr/bin/ll-cli", "run", linglongBlender, "--", "/bin/bash", "-c", `printf 'IGM_PATH=%s\n' "${LD_LIBRARY_PATH-}"`)
	if e != nil {
		return fmt.Errorf("No se pudo consultar el entorno de Blender: %w", e)
	}
	oldPath := ""
	found := false
	for _, line := range strings.Split(env, "\n") {
		if strings.HasPrefix(line, "IGM_PATH=") {
			oldPath = strings.TrimPrefix(line, "IGM_PATH=")
			found = true
		}
	}
	if !found {
		return errors.New("No se recibió LD_LIBRARY_PATH de Blender")
	}
	paths := []string{}
	for _, p := range strings.Split(oldPath, ":") {
		if p != "" && p != linglongMount+"/lib" {
			paths = append(paths, p)
		}
	}
	oldPath = strings.Join(paths, ":")
	// Stage and validate each candidate separately. Never edit a mounted bundle.
	attempt := func(forceSource bool) (candidate string, sourceBuilt bool, err error) {
		bundle, err := os.MkdirTemp(root, "bundle-")
		if err != nil {
			return "", true, err
		}
		keep := false
		defer func() {
			if !keep {
				_ = os.RemoveAll(bundle)
			}
		}()
		if _, err = stageComputeLibraries(bundle, m.log); err != nil {
			return "", true, err
		}
		if forceSource || !exists(filepath.Join(bundle, "lib", rayTracingLibrary)) {
			sourceBuilt = true
			if err = m.buildBridgeRTAS(bundle); err != nil {
				return "", sourceBuilt, err
			}
		}
		running, err := capture("", nil, "/usr/bin/ll-cli", "ps")
		if err != nil || strings.Contains(running, linglongBlender) {
			return "", true, errors.New("Cierra Blender antes de activar el puente")
		}
		b, err := json.MarshalIndent(bridgeConfig(bundle, oldPath, false), "", "  ")
		if err != nil {
			return "", true, err
		}
		if err = writeDropIn(path, b); err != nil {
			return "", true, err
		}
		if err = m.linglongProbe(); err != nil {
			var rollback error
			if old != nil {
				rollback = writeDropIn(path, old)
			} else {
				rollback = os.Remove(path)
			}
			if rollback != nil {
				keep = true
				return "", true, errors.Join(err, fmt.Errorf("No se pudo revertir el puente Linglong: %w", rollback))
			}
			m.log("Linglong: configuración anterior restaurada; controladores nativos intactos.")
			// A timed-out container may still use its mounted bundle. Keep it if
			// we cannot establish that the application has stopped.
			running, checkErr := capture("", nil, "/usr/bin/ll-cli", "ps")
			if checkErr != nil || strings.Contains(running, linglongBlender) {
				keep = true
				return "", true, err
			}
			return "", sourceBuilt, err
		}
		keep = true
		return bundle, sourceBuilt, nil
	}
	bundle, sourceBuilt, e := attempt(false)
	if e != nil && !sourceBuilt {
		m.log("RTAS empaquetado no superó la prueba; intentando la compilación oficial con TBB estático.")
		bundle, _, e = attempt(true)
	}
	if e != nil {
		return e
	}
	// Preserve one known-good previous bridge. Unidentified directories are not
	// adopted or deleted. The active drop-in is always the authoritative pointer.
	if e := retainBridge(root, bundle, oldBundle); e != nil {
		m.log("Linglong: limpieza diferida: " + e.Error())
	}

	m.log("Linglong: render Arc oneAPI con Embree/RTAS superado desde Blender de la tienda. Configuración persistente por usuario.")
	return nil
}
func (m *Application) linglongComputeRemove() error {
	cfg, e := linglongConfigDir(linglongBlender)
	if e != nil {
		return e
	}
	path := filepath.Join(cfg, linglongDropIn)
	i, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if !i.Mode().IsRegular() || i.Size() > 65536 {
		return errors.New("Configuración no gestionada")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	bundle, ok := bridgeOwned(b, filepath.Join(state, "linglong-compute"))
	if !ok {
		return errors.New("Configuración no gestionada")
	}
	if e = os.Remove(path); e != nil {
		return e
	}
	return os.RemoveAll(bundle)
}
