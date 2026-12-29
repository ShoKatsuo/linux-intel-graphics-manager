package app

import (
	"errors"
	"graphicsmanager.local/community/internal/adapters/outbound/desktop"
	hw "graphicsmanager.local/community/internal/adapters/outbound/hardware"
	integration "graphicsmanager.local/community/internal/adapters/outbound/integration"
	maintenance "graphicsmanager.local/community/internal/adapters/outbound/maintenance"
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
	VRAMFree, VRAMUsed, VRAMPhysical                     string
	XeCores                                              int
	VulkanAPI, OpenGLAPI, OpenCLAPI                      string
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
		if has("lspci") {
			if out, e := capture("", nil, "lspci", "-s", g.PCI, "-vmm"); e == nil {
				for _, line := range strings.Split(out, "\n") {
					if name, ok := strings.CutPrefix(line, "Device:"); ok && strings.TrimSpace(name) != "" {
						g.Name = strings.TrimSpace(name)
						break
					}
				}
			}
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
		return errors.New("La instalación automática aún no está validada para esta combinación de distribución, hardware y controlador del kernel. Puedes utilizar los diagnósticos.")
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
	if r, e := integration.ReadReport(); e == nil && !testMode {
		for _, change := range r.Changes {
			if change.State == "missing" || change.State == "older" {
				w = append(w, "Controlador modificado fuera del asistente: "+change.Package+" · "+change.Approved+" → "+change.Installed)
			}
		}
		if r.Error != "" {
			w = append(w, "La integración de aplicaciones requiere revisión en Asistencia.")
		}
	}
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
	updates := checkDriverVersions(db, false)
	candidate := "No disponible"
	for _, row := range updates.Components {
		if row.ID == "mesa" && row.Candidate != "" {
			candidate = row.Candidate
		}
	}
	p := map[string]string{"Sistema": read("/etc/os-release"), "Mesa": db["libgl1-mesa-dri:amd64"], "Mesa candidato APT": candidate, "Vulkan Loader": db["libvulkan1:amd64"], "LibVA sistema": db["libva2:amd64"], "Media sistema": db["intel-media-va-driver-non-free:amd64"], "Compute local": "No detectado", "Compute sistema": db["libze-intel-gpu1:amd64"], "Level Zero Loader": db["libze1:amd64"], "OpenCL Intel sistema": db["intel-opencl-icd:amd64"], "Media local": "No detectado", "Aplicaciones y bibliotecas detectadas (sin implicar conflicto)": strings.Join(detected, ", ")}
	for _, key := range []string{"intel-microcode", "firmware-intel-graphics", "linux-firmware"} {
		for _, arch := range []string{"amd64", "all"} {
			if v := db[key+":"+arch]; v != "" {
				p[key] = v
				break
			}
		}
	}
	for _, row := range updates.Components {
		if row.ID == "media" {
			p["Media sistema"] = row.Installed
		}
	}
	if exists(compute + "/usr") {
		p["Compute local"] = catalog.ComputeVersion + " · copia aislada (no indica disponibilidad nativa)"
	}
	if exists(media + "/.validated") {
		p["Media local"] = catalog.MediaVersion + " · validación anterior"
	} else if exists(media + "/lib/dri/iHD_drv_video.so") {
		p["Media local"] = catalog.MediaVersion + " · pendiente de validar"
	}
	if _, v := currentSourceMedia(); v != "" {
		p["Media local"] = v + " · compilado (perfil Vídeo local)"
	}
	if _, mesaVersion, vk := currentSourceGraphics(); mesaVersion != "" {
		p["Mesa local"] = mesaVersion + " / Vulkan " + vk + " · perfil local"
	}
	p["Integración gráfica global"] = globalGraphicsStatus()
	p["Integración multimedia nativa"] = globalMediaStatus()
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
	var displays []hw.Display
	if product == "manager" {
		displays = hw.Displays()
	}
	m.mu.Lock()
	m.r.System = system
	m.r.Displays = displays
	m.r.Updates = updates.WithPreviousUpstream(m.r.Updates)
	m.r.PackageVersion = db["intel-graphics-installer:amd64"]
	if m.r.PackageVersion == "" {
		m.r.PackageVersion = db["intel-graphics-assistant:amd64"]
	}
	m.r.ManagerVersion = db["intel-graphics-assistant:amd64"]
	m.r.ScannedAt = time.Now().Format(time.RFC3339)
	m.r.ProtectionStatus = protection
	m.r.Maintenance = maintenance.StatusNow(db)
	m.r.Distro, m.r.Family = platform.ParseOS(read("/etc/os-release"))
	m.r.GPUs = gs
	m.r.Packages = p
	m.r.Warnings = w
	m.r.Supported = supported()
	m.r.Installed = exists(desktop.ManagerBinary)
	m.mu.Unlock()
	m.log("Análisis local completado. Las aplicaciones y archivos personales no se modifican.")
}
