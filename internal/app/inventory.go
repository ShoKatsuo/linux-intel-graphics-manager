package app

import (
	"errors"
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/platform"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

func newer(a, b string) bool {
	_, e := capture("", nil, "dpkg", "--compare-versions", a, "gt", b)
	return e == nil
}
func installed() map[string]string {
	o, _ := capture("", nil, "dpkg-query", "-W", "-f=${db:Status-Abbrev}\t${Package}\t${Architecture}\t${Version}\n")
	m := map[string]string{}
	for _, l := range strings.Split(o, "\n") {
		f := strings.Split(l, "\t")
		if len(f) == 4 && strings.HasPrefix(f[0], "ii") {
			m[f[1]+":"+f[2]] = f[3]
		}
	}
	return m
}

type GPU struct {
	VulkanAPI, OpenGLAPI                                 string
	Name, ID, PCI, Node, Driver, VRAM, Temperature, Link string
	Vendor, Revision, Subsystem, SubsystemVendor, Kind   string
	Clock                                                *float64
	Access                                               bool
}

func gpus() []GPU {
	a := []GPU{}
	for _, p := range glob("/sys/class/drm/renderD*") {
		d := filepath.Join(p, "device")
		if read(d+"/vendor") != "0x8086" {
			continue
		}
		real, _ := filepath.EvalSymlinks(d)
		dr, _ := filepath.EvalSymlinks(d + "/driver")
		id := read(d + "/device")
		g := GPU{ID: id, PCI: filepath.Base(real), Node: "/dev/dri/" + filepath.Base(p), Driver: filepath.Base(dr), Name: "Intel GPU " + id}
		if id == "0xe20b" {
			g.Name = "Intel Arc B580"
		}
		if id == "0xa780" {
			g.Name = "Intel UHD 770"
		}
		f, e := os.OpenFile(g.Node, os.O_RDWR, 0)
		if e == nil {
			g.Access = true
			f.Close()
		}
		for _, x := range glob(d + "/hwmon/hwmon*/temp*_input") {
			g.Temperature += filepath.Base(x) + "=" + read(x) + " m°C  "
		}
		g.Link = read(d+"/current_link_speed") + " ×" + read(d+"/current_link_width")
		gpuDetails(&g, d)
		a = append(a, g)
	}
	return a
}
func arc() (GPU, bool) {
	for _, g := range gpus() {
		if g.ID == "0xe20b" {
			return g, true
		}
	}
	return GPU{}, false
}
func supported() bool {
	if testMode {
		return false
	}
	o := read("/etc/os-release")
	g, ok := arc()
	return runtime.GOARCH == "amd64" && regexp.MustCompile(`(?m)^ID="?deepin"?$`).MatchString(o) && regexp.MustCompile(`(?m)^VERSION_ID="?25(?:\.[0-9]+)*"?$`).MatchString(o) && ok && g.Driver == "xe" && g.Access
}
func allowed() error {
	if !supported() {
		return errors.New("Instalación automática disponible únicamente para Deepin 25 x86-64 con Arc B580, xe y acceso DRM. Diagnóstico disponible en otros equipos.")
	}
	return nil
}

func (m *Application) scan() {
	db := installed()
	gs := gpus()
	if product == "manager" {
		inspectGraphicsAPIs(gs)
	}
	w := []string{}
	detected := []string{}
	for p := range db {
		n := strings.Split(p, ":")[0]
		if strings.Contains(n, "steam") || strings.HasPrefix(n, "wine") || strings.Contains(n, "lutris") || strings.Contains(n, "bottles") {
			detected = append(detected, p)
		}
		if strings.HasSuffix(p, ":i386") && (in(catalog.MesaPackages, n) || n == "libvulkan1") {
			detected = append(detected, p)
		}
	}
	sort.Strings(detected)
	for _, g := range gs {
		if !g.Access {
			w = append(w, "No se puede acceder a "+g.Name+"; comprueba los permisos del dispositivo gráfico.")
		}
	}
	if len(gs) == 0 {
		w = append(w, "No se detectaron dispositivos gráficos Intel accesibles.")
	}
	candidate := "No disponible"
	if has("apt-cache") {
		if o, e := capture("", nil, "apt-cache", "policy", "libgl1-mesa-dri:amd64"); e == nil {
			for _, line := range strings.Split(o, "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "Candidate:") {
					candidate = strings.TrimSpace(strings.TrimPrefix(line, "Candidate:"))
				}
			}
		}
	}
	p := map[string]string{"Sistema": read("/etc/os-release"), "Mesa": db["libgl1-mesa-dri:amd64"], "Mesa candidato APT": candidate, "Vulkan Loader": db["libvulkan1:amd64"], "LibVA sistema": db["libva2:amd64"], "Media sistema": db["intel-media-va-driver-non-free:amd64"], "Compute local": "No detectado", "Media local": "No detectado", "Aplicaciones y bibliotecas detectadas (sin implicar conflicto)": strings.Join(detected, ", ")}
	if has("apt-cache") {
		for _, pkg := range []string{"intel-media-va-driver-non-free", "intel-media-va-driver", "intel-opencl-icd", "libze-intel-gpu1"} {
			o, e := capture("", nil, "apt-cache", "policy", pkg)
			if e == nil {
				for _, l := range strings.Split(o, "\n") {
					l = strings.TrimSpace(l)
					if strings.HasPrefix(l, "Candidate:") {
						p["APT "+pkg] = strings.TrimSpace(strings.TrimPrefix(l, "Candidate:"))
					}
				}
			}
		}
	}
	if exists(compute + "/usr") {
		p["Compute local"] = catalog.ComputeVersion + " · presente"
	}
	if exists(media + "/.validated") {
		p["Media local"] = catalog.MediaVersion + " · validación anterior"
	} else if exists(media + "/lib/dri/iHD_drv_video.so") {
		p["Media local"] = catalog.MediaVersion + " · pendiente de validar"
	}
	protection := ""
	if regexp.MustCompile(`(?m)^ID="?deepin"?$`).MatchString(read("/etc/os-release")) {
		protection = "Deepin Solid: se conserva la protección del sistema."
		if opts, err := capture("", nil, "findmnt", "--noheadings", "--output", "OPTIONS", "--target", "/usr"); err == nil {
			for _, opt := range strings.Split(strings.TrimSpace(opts), ",") {
				if opt == "ro" {
					protection += " /usr: solo lectura."
					break
				}
				if opt == "rw" {
					protection += " /usr: lectura/escritura."
					break
				}
			}
		}
	}
	system := systemInfo()
	mesaUpdate := db["libgl1-mesa-dri:amd64"] != "" && candidate != "No disponible" && candidate != "(none)" && newer(candidate, db["libgl1-mesa-dri:amd64"])
	m.mu.Lock()
	m.r.System = system
	m.r.MesaUpdateAvailable = mesaUpdate
	m.r.ScannedAt = time.Now().Format(time.RFC3339)
	m.r.ProtectionStatus = protection
	m.r.Distro, m.r.Family = platform.ParseOS(read("/etc/os-release"))
	m.r.GPUs = gs
	m.r.Packages = p
	m.r.Warnings = w
	m.r.Supported = supported()
	m.r.Installed = exists(filepath.Join(home, ".local/bin/intel-graphics-manager"))
	m.mu.Unlock()
	m.log("Análisis local completado. Las aplicaciones y archivos personales no se modifican.")
}
