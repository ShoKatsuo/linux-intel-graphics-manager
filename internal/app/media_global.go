package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"graphicsmanager.local/community/internal/adapters/outbound/upstream"
)

const globalMediaConfig = "/etc/ld.so.conf.d/01-intel-graphics-assistant-media.conf"
const globalMediaState = "/var/lib/intel-graphics-media-global"

// Keep the previously validated local profile as fallback. Native integration
// compiles a separate root-owned release from official sources, never promotes
// files from the user's home directory into the privileged loader.
func (m *Application) installMediaIntegrated(clean bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	releases := upstream.New()
	versions := map[string]string{}
	for _, id := range []string{"media", "libva", "gmm", "libva-utils"} {
		v, _, e := releases.Latest(ctx, id)
		if e != nil {
			return fmt.Errorf("Multimedia %s: %w", id, e)
		}
		versions[id] = v
	}
	if exists(globalMediaConfig) || exists(globalMediaState+"/active") || exists(globalMediaState+"/pending") {
		want := "Media " + versions["media"] + " · LibVA " + versions["libva"] + " · GmmLib " + versions["gmm"]
		if exists(globalMediaConfig) && !exists(globalMediaState+"/pending") && read(globalMediaState+"/versions") == want && m.nativeMediaOK() {
			m.log("Integración multimedia nativa existente verificada; no se reemplaza un conjunto activo.")
			return errComponentCurrent
		}
		return errors.New("Se conserva la integración multimedia existente; su actualización transaccional requiere restauración previa.")
	}
	if !clean && m.nativeMediaOK() {
		db := installed()
		for _, pkg := range []string{"intel-media-va-driver-non-free:amd64", "intel-media-va-driver:amd64"} {
			if mediaAtLeast(db[pkg], versions["media"]) && mediaAtLeast(db["libva2:amd64"], versions["libva"]) && mediaAtLeast(db["libigdgmm12:amd64"], versions["gmm"]) {
				return errComponentCurrent
			}
		}
	}
	if !exists("/usr/lib/intel-graphics-assistant/global-media") {
		return errors.New("Actualiza el instalador antes de integrar el controlador multimedia.")
	}
	if e := m.adminRun("media-build-dependencies"); e != nil {
		return e
	}
	if !has("ffmpeg") || !has("vainfo") {
		return errors.New("Faltan las herramientas nativas de validación de vídeo (FFmpeg y vainfo). Se conserva la configuración anterior.")
	}
	m.status("Compilando y validando el controlador multimedia del sistema…")
	if e := m.adminRun("global-media-activate", versions["media"], versions["libva"], versions["gmm"], versions["libva-utils"]); e != nil {
		return fmt.Errorf("No se completó la integración multimedia nativa; los perfiles locales existentes no se modificaron: %w", e)
	}
	m.log("Integración multimedia nativa validada para procesos nuevos.")
	return nil
}
func globalMediaStatus() string {
	if !exists(globalMediaConfig) {
		return "Bibliotecas multimedia de la distribución"
	}
	if exists(globalMediaState + "/pending") {
		return "Activación multimedia pendiente de validar"
	}
	if v := strings.TrimSpace(read(globalMediaState + "/versions")); v != "" {
		return v + " · integración nativa verificada"
	}
	return "Selección multimedia nativa no confirmada"
}
