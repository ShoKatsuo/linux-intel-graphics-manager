package app

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const renderProbe = "/usr/lib/intel-graphics-assistant/render-probe"

func positiveMeasurement(s string) (float64, bool) {
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && n > 0 && !math.IsInf(n, 0) && !math.IsNaN(n)
}

func renderProbeResult(out string, err error) HealthCheck {
	if err != nil {
		return healthResult(healthFail, "La prueba de dibujo no terminó correctamente. Consulta los detalles técnicos.", "OpenGL")
	}
	renderer, record := "", ""
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "GL_RENDERER ") {
			renderer = strings.TrimSpace(strings.TrimPrefix(line, "GL_RENDERER "))
		}
		if strings.HasPrefix(line, "GL_PROBE ") {
			if record != "" {
				return healthResult(healthSkip, "El resultado no es inequívoco.", "OpenGL")
			}
			record = strings.TrimPrefix(line, "GL_PROBE ")
		}
	}
	fields := strings.Fields(record)
	if len(fields) > 0 && fields[0] == "FAIL" {
		return healthResult(healthFail, "La prueba de dibujo no terminó correctamente. Consulta los detalles técnicos.", strings.Join(fields[1:], " "))
	}
	if len(fields) > 0 && fields[0] == "SKIP" {
		return healthResult(healthSkip, "No se pudo crear un contexto de prueba compatible en esta GPU.", strings.Join(fields[1:], " "))
	}
	if len(fields) != 4 || fields[0] != "PASS" || fields[1] != "120" || !strings.Contains(strings.ToLower(renderer), "intel") {
		return healthResult(healthSkip, "No se recibió una medición verificable de la GPU.", "OpenGL")
	}
	for _, soft := range []string{"llvmpipe", "softpipe", "software", "swiftshader"} {
		if strings.Contains(strings.ToLower(renderer), soft) {
			return healthResult(healthFail, "La prueba utilizó renderizado por software.", renderer)
		}
	}
	mean, ok := positiveMeasurement(fields[2])
	p95, ok95 := positiveMeasurement(fields[3])
	if !ok || !ok95 {
		return healthResult(healthSkip, "No se obtuvo una medición temporal válida.", renderer)
	}
	return healthResult(healthPass, "La GPU dibujó y verificó 120 fotogramas fuera de pantalla. No es una medición de FPS de videojuegos ni de fotogramas presentados.", fmt.Sprintf("%s · 512 × 512 · media %.3f ms · P95 %.3f ms · %.1f dibujos/s (sin presentación ni lectura de píxeles)", renderer, mean, p95, 1000/mean))
}

func renderShaderProbeResult(out string, err error) HealthCheck {
	r := renderProbeResult(out, err)
	if r.State != healthPass {
		return r
	}
	if strings.Count(out, "GL_WORKLOAD SHADERS 257\n") != 1 {
		return healthResult(healthSkip, "No se verificó la carga GLSL.", "OpenGL")
	}
	r.Detail = "La GPU ejecutó shaders de vértices y fragmentos y verificó los píxeles de 120 fotogramas. Es una carga sintética, no FPS de juegos."
	r.Evidence += " · 257 triángulos por dibujo · GLSL"
	return r
}

func (m *Application) healthRender(target string) {
	for _, g := range gpus() {
		if g.PCI != target {
			continue
		}
		m.healthStep("OpenGL · "+g.Name, func() HealthCheck {
			if !g.Access {
				return healthResult(healthSkip, "No hay acceso al dispositivo gráfico seleccionado.", g.PCI)
			}
			if !exists(renderProbe) {
				return healthToolMissing("render-probe")
			}
			out, e := isolatedProbe(renderProbe, g.Node)
			m.log(out)
			return renderProbeResult(out, e)
		})
		m.healthStep("OpenGL · Shaders · "+g.Name, func() HealthCheck {
			if !g.Access {
				return healthResult(healthSkip, "No hay acceso al dispositivo gráfico seleccionado.", g.PCI)
			}
			if !exists(renderProbe) {
				return healthToolMissing("render-probe")
			}
			out, e := isolatedProbe(renderProbe, g.Node, "--shaders")
			m.log(out)
			return renderShaderProbeResult(out, e)
		})
		return
	}
	m.healthStep("OpenGL", func() HealthCheck { return healthResult(healthSkip, "No se encontró la GPU Intel seleccionada.", "") })
}

func levelZeroMemoryResult(out string, err error) HealthCheck {
	if err != nil || !strings.Contains(out, "Level Zero Intel GPUs:") {
		return healthResult(healthSkip, "La prueba de memoria no terminó; no se puede validar el resultado.", "Level Zero")
	}
	pass, fail, skip, devices := 0, 0, 0, 0
	var children []HealthCheck
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "LEVEL_ZERO_GPU ") {
			devices++
		}
		if !strings.HasPrefix(line, "LEVEL_ZERO_MEMORY ") {
			continue
		}
		fields := strings.SplitN(strings.TrimPrefix(line, "LEVEL_ZERO_MEMORY "), " ", 4)
		if len(fields) < 2 {
			continue
		}
		var c HealthCheck
		switch fields[0] {
		case "PASS":
			if len(fields) != 4 || fields[1] != "16777216" {
				continue
			}
			speed, ok := positiveMeasurement(fields[2])
			if !ok {
				continue
			}
			pass++
			c = healthResult(healthPass, "Se comprobaron dos patrones completos de 16 MiB tras copiar a memoria del dispositivo y devolverlos al host.", fmt.Sprintf("%.1f MiB/s · transferencia combinada de ida y vuelta", speed))
			c.Name = fields[3]
		case "FAIL", "SKIP":
			detail, name, ok := strings.Cut(strings.TrimPrefix(line, "LEVEL_ZERO_MEMORY "+fields[0]+" "), " | ")
			if !ok {
				continue
			}
			c = healthResult(healthSkip, "No se pudo preparar la prueba de memoria.", detail)
			c.Name = name
			if fields[0] == "FAIL" {
				fail++
				c.State = healthFail
				c.Detail = "La transferencia no terminó o los datos recuperados no coincidieron."
			} else {
				skip++
			}
		default:
			continue
		}
		children = append(children, c)
	}
	r := healthResult(healthSkip, "No se obtuvo una prueba verificable de memoria.", "Level Zero")
	if fail > 0 {
		r = healthResult(healthFail, "Una o más pruebas de transferencia de memoria fallaron.", fmt.Sprintf("%d correctas / %d con errores", pass, fail))
	} else if pass > 0 && skip == 0 && pass == devices {
		r = healthResult(healthPass, "Las GPU enumeradas devolvieron correctamente los patrones de memoria de prueba. No es una comprobación de toda la VRAM ni de kernels Level Zero.", fmt.Sprintf("%d GPU(s) · 16 MiB por patrón", pass))
	} else if pass > 0 {
		r = healthResult(healthInfo, "Algunas GPU superaron la prueba de memoria; otras no pudieron verificarse.", fmt.Sprintf("%d de %d GPU(s)", pass, devices))
	}
	r.Subchecks = children
	return r
}
