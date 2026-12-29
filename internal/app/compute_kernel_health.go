package app

import (
	"fmt"
	"strconv"
	"strings"
)

// Each enumerated device must produce exactly one matching result. A missing
// device or an ambiguous duplicate must never produce an all-devices pass.
func levelZeroKernelResult(out string, err error) HealthCheck {
	pending := map[string]int{}
	var children []HealthCheck
	devices, pass, fail := 0, 0, 0
	reported, footerCount := -1, 0
	for _, line := range strings.Split(out, "\n") {
		if raw, ok := strings.CutPrefix(line, "Level Zero Intel GPUs: "); ok {
			if number, ok := strings.CutSuffix(raw, "; kernel test completed"); ok {
				footerCount++
				n, e := strconv.Atoi(number)
				if e == nil {
					reported = n
				}
			}
		}
	}
	if err != nil || footerCount != 1 || reported < 1 {
		return healthResult(healthSkip, "No terminó la prueba del kernel Level Zero.", "Level Zero")
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "LEVEL_ZERO_GPU ") {
			parts := strings.SplitN(line, " ", 5)
			if len(parts) == 5 && parts[4] != "" {
				pending[parts[4]]++
				devices++
			}
		}
	}
	if reported != devices {
		return healthResult(healthSkip, "El inventario y el resultado final no coinciden.", "Level Zero")
	}
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "LEVEL_ZERO_KERNEL ") {
			continue
		}
		raw := strings.TrimPrefix(line, "LEVEL_ZERO_KERNEL ")
		fields := strings.SplitN(raw, " ", 4)
		if len(fields) < 2 {
			continue
		}
		var c HealthCheck
		name := ""
		switch fields[0] {
		case "PASS":
			if len(fields) != 4 || fields[1] != "512" {
				continue
			}
			ms, ok := positiveMeasurement(fields[2])
			if !ok {
				continue
			}
			name = fields[3]
			c = healthResult(healthPass, "La GPU ejecutó dos kernels y devolvió los 512 valores esperados.", fmt.Sprintf("Media %.3f ms por ejecución sincronizada (sin compilación ni lectura)", ms))
		case "FAIL", "SKIP":
			detail, n, ok := strings.Cut(strings.TrimPrefix(raw, fields[0]+" "), " | ")
			if !ok {
				continue
			}
			name = n
			c = healthResult(healthSkip, "No se pudo preparar el kernel Level Zero.", detail)
			if fields[0] == "FAIL" {
				c = healthResult(healthFail, "El kernel no terminó o devolvió datos incorrectos.", detail)
			}
		default:
			continue
		}
		if pending[name] == 0 {
			return healthResult(healthSkip, "El resultado no corresponde inequívocamente a los dispositivos enumerados.", "Level Zero")
		}
		pending[name]--
		c.Name = name
		children = append(children, c)
		if c.State == healthPass {
			pass++
		}
		if c.State == healthFail {
			fail++
		}
	}
	result := healthResult(healthSkip, "No se verificó la ejecución de un kernel Level Zero.", "Level Zero")
	if fail > 0 {
		result = healthResult(healthFail, "Una o más GPU no completaron el kernel correctamente.", fmt.Sprintf("%d correctas / %d con errores", pass, fail))
	} else if devices > 0 && pass == devices {
		result = healthResult(healthPass, "Todas las GPU ejecutaron el kernel y devolvieron los valores esperados.", fmt.Sprintf("%d GPU(s) · 512 valores por GPU", pass))
	} else if pass > 0 {
		result = healthResult(healthInfo, "Solo se verificó el kernel en algunas GPU.", fmt.Sprintf("%d de %d GPU(s)", pass, devices))
	}
	result.Subchecks = children
	return result
}
