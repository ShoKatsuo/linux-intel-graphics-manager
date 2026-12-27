package app

import (
	"errors"
	"os"
	"strings"
)

const globalHelper = "/usr/lib/intel-graphics-assistant/global-graphics"
const globalState = "/var/lib/intel-graphics-global"

func globalGraphicsStatus() string {
	if !exists("/etc/ld.so.conf.d/00-intel-graphics-assistant-global.conf") {
		return "Sin activación global; se conserva el controlador de la distribución."
	}
	v := read(globalState + "/versions")
	if product == "manager" && v != "" {
		for _, line := range strings.Split(probeOutput(baseEnv(), "glxinfo", "-B"), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "OpenGL core profile version string:") {
				v += " · OpenGL actual: " + strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "OpenGL core profile version string:"))
				break
			}
		}
	}
	if v == "" {
		return "Activación global en preparación o pendiente de verificar."
	}
	if exists(globalState + "/trial") {
		return v + " · arranque de prueba pendiente de confirmar"
	}
	if exists(globalState + "/confirmed") {
		return v + " · confirmado"
	}
	return v + " · estado no confirmado"
}

func (m *Application) globalGraphics(action string) error {
	if !exists(globalHelper) {
		return errors.New("Actualiza Graphics Software antes de continuar.")
	}
	args := []string{globalHelper}
	switch action {
	case "global-graphics":
		if !currentAssistance(supported()).Global {
			return errors.New("Integración global no compatible con este equipo o sesión.")
		}
		_, mesa, vk := currentSourceGraphics()
		if mesa == "" || vk == "" {
			return errors.New("Primero instala el perfil local Mesa/Vulkan validado desde el instalador.")
		}
		if !strings.EqualFold(os.Getenv("XDG_SESSION_TYPE"), "x11") {
			return errors.New("Este piloto global requiere una sesión X11 activa.")
		}
		if !m.ask("Activar Mesa " + mesa + " y Vulkan Loader " + vk + " para el sistema nativo de 64 bits desde fuentes oficiales. Se recompilará en una ruta del sistema, sin ejecutar las fuentes como root. No se modificará el monitor ni Solid. Si no confirmas el arranque de prueba, el segundo reinicio recuperará los controladores originales. ¿Continuar?") {
			return errComponentSkipped
		}
		args = append(args, "activate", mesa, vk, os.Getenv("DISPLAY"), os.Getenv("XAUTHORITY"))
	case "global-confirm":
		if !m.ask("¿El escritorio funciona correctamente después del reinicio de prueba? Confirma solo después de probar las aplicaciones gráficas.") {
			return errComponentSkipped
		}
		args = append(args, "confirm")
	case "global-restore":
		if !m.ask("Volver a las bibliotecas de la distribución retirando la selección global del asistente. No se restauran archivos desde una copia ni se cambian los controladores de cómputo. Después reinicia o cierra sesión. ¿Continuar?") {
			return errComponentSkipped
		}
		args = append(args, "restore")
	default:
		return errors.New("Acción gráfica no reconocida")
	}
	err := m.run("", nil, "/usr/bin/pkexec", args...)
	m.scan()
	return err
}
