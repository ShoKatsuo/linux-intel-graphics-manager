package app

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The frontend can select an inventoried instance, never an arbitrary command.
func applicationID(a appInstance) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(applicationKey(a))))
}

func comparableDRMClients(first, second map[string]drmEngineSample) bool {
	for key, a := range first {
		b, ok := second[key]
		if !ok || a.exe == "" || a.exe != b.exe {
			continue
		}
		for engine, before := range a.engines {
			if after, ok := b.engines[engine]; ok && after >= before {
				return true
			}
		}
	}
	return false
}

func observationResult(v appLiveGraphics) HealthCheck {
	r := healthResult(healthSkip, "No se identificó un proceso de esta aplicación durante la observación. Ábrela y realiza una operación gráfica.", "")
	r.Observation = "not-observed"
	r.Assessment = "No observada"
	if !v.running {
		return r
	}
	r.State = healthInfo
	r.Observation = "running"
	r.Assessment = "GPU no confirmada"
	r.Detail = "La aplicación estaba en ejecución, pero no se pudo confirmar acceso directo a la GPU. No demuestra un fallo ni renderizado por software."
	r.Subchecks = []HealthCheck{liveApplicationCheck(v)}
	if v.access {
		r.Observation = "access"
		r.Assessment = "Acceso GPU, sin medición"
		r.Detail = "Se confirmó acceso a la GPU, pero no se obtuvieron dos lecturas comparables de sus contadores."
	}
	if v.comparable {
		r.Observation = "idle"
		r.Assessment = "Sin actividad medida"
		r.Detail = "Los contadores comparables no aumentaron durante la observación. Puede estar inactiva o utilizar otra ruta gráfica."
	}
	if v.activity.active() {
		r.Observation = "active"
		r.Assessment = "Uso de GPU confirmado"
		r.Detail = "Se midió actividad de motores GPU atribuida a esta aplicación. No certifica la corrección visual ni todas sus funciones."
		r.Evidence = activityCheck(v.activity, v.interval).Evidence
		var engines []string
		for engine := range v.activeEngines {
			engines = append(engines, engine)
		}
		sort.Strings(engines)
		if len(engines) > 0 {
			r.Evidence += " · " + strings.Join(engines, ", ")
		}
	}
	return r
}

func previousApplicationResult(c HealthCheck, checkedAt string) HealthCheck {
	// Historical evidence is displayed separately and must not affect this observation.
	r := healthResult(c.State, c.Detail, strings.TrimSpace(checkedAt+" · "+c.Evidence))
	r.Name = "Última prueba automática de esta sesión"
	if c.Assessment != "" {
		r.Detail = c.Assessment + ": " + c.Detail
	}
	r.Subchecks = c.Subchecks
	return r
}

func applicationWorkload(name, category string) string {
	switch name {
	case "Android Studio":
		return "Abre el IDE y utiliza el editor o una vista previa. Para virtualización, observa Android Emulator por separado."
	case "Android Emulator":
		return "Inicia un dispositivo virtual desde el IDE y utiliza una aplicación con animaciones o gráficos 3D."
	case "AnyDesk":
		return "Utiliza una sesión remota autorizada y desplaza su contenido o reproduce una animación."
	case "ONLYOFFICE":
		return "Abre una presentación de prueba y reproduce las diapositivas con transiciones."
	case "Inkscape":
		return "Abre un dibujo de prueba, desplaza el lienzo y cambia el zoom. El trazado vectorial puede utilizar la CPU."
	case "Visual Studio Code":
		return "Desplaza un documento o utiliza una vista previa gráfica."
	}
	switch category {
	case "Navegación":
		return "Utiliza una página con contenido gráfico o vídeo."
	case "Multimedia":
		return "Reproduce un vídeo de prueba si la aplicación admite vídeo."
	case "Juegos":
		return "Entra en una escena jugable y mueve la cámara o los elementos del juego."
	case "Gráficos":
		return "Abre un dibujo de prueba y utiliza el lienzo o el renderizado."
	default:
		return "Abre la aplicación y utiliza la función gráfica que deseas comprobar."
	}
}

func androidEmulatorBinaries(launcher string) []string {
	if !filepath.IsAbs(launcher) || filepath.Base(launcher) != "emulator" {
		return nil
	}
	root := filepath.Dir(launcher)
	paths := []string{launcher}
	for _, arch := range []string{"linux-x86_64", "linux-aarch64"} {
		for _, binary := range []string{"qemu-system-x86_64", "qemu-system-x86_64-headless", "qemu-system-aarch64", "qemu-system-aarch64-headless", "qemu-system-i386", "qemu-system-i386-headless"} {
			p := filepath.Join(root, "qemu", arch, binary)
			if real, e := filepath.EvalSymlinks(p); e == nil && underIconRoot(real, root) {
				paths = append(paths, real)
			}
		}
	}
	return paths
}

// SDKs are discovered from standard environment variables and the default user SDK.
// This inventory never starts an emulator or modifies an AVD.
func discoverAndroidEmulators(userHome string, sdkRoots ...string) []appInstance {
	var result []appInstance
	seen := map[string]bool{}
	if filepath.IsAbs(userHome) {
		sdkRoots = append(sdkRoots, filepath.Join(userHome, "Android", "Sdk"), filepath.Join(userHome, "Android", "sdk"))
	}
	for _, sdk := range sdkRoots {
		if !filepath.IsAbs(sdk) {
			continue
		}
		root, e := filepath.EvalSymlinks(filepath.Join(sdk, "emulator"))
		if e != nil {
			continue
		}
		launcher := filepath.Join(root, "emulator")
		real, e := filepath.EvalSymlinks(launcher)
		if e != nil || !underIconRoot(real, root) || seen[real] {
			continue
		}
		st, e := os.Stat(real)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 {
			continue
		}
		seen[real] = true
		result = append(result, appInstance{graphicsApp{name: "Android Emulator"}, "Sistema", launcher, false})
	}
	return result
}

// A DRM client can be shared across process boundaries. Avoid assigning it to
// more than one inventoried application in a snapshot.
func removeSharedApplicationClients(samples map[string]appLiveGraphics) {
	owners := map[string]string{}
	ambiguous := map[string]bool{}
	for key, sample := range samples {
		for id := range sample.clients {
			if owner, ok := owners[id]; ok && owner != key {
				ambiguous[id] = true
			} else {
				owners[id] = key
			}
		}
	}
	for _, sample := range samples {
		for id := range ambiguous {
			delete(sample.clients, id)
		}
	}
}

func activeDRMEngines(first, second map[string]drmEngineSample) []string {
	seen := map[string]bool{}
	for id, a := range first {
		b, ok := second[id]
		if !ok || a.exe == "" || a.exe != b.exe {
			continue
		}
		fields := strings.Split(id, "/")
		if len(fields) != 3 {
			continue
		}
		for engine, n := range a.engines {
			if end, ok := b.engines[engine]; ok && end > n {
				name := strings.TrimPrefix(strings.TrimPrefix(engine, "drm-engine-"), "drm-cycles-")
				seen[fields[1]+" / "+name] = true
			}
		}
	}
	var out []string
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
