package aptplan

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrMultiarch = errors.New("no existe una versión compatible para ambas arquitecturas")

type Removal struct{ Package, Version, Description string }

// Graphics32Targets deliberately excludes essential and non-graphics packages.
func Graphics32Targets(packages []string, installed map[string]string) []string {
	targets := []string{}
	for _, p := range packages {
		key := p + ":i386"
		if installed[key] != "" {
			targets = append(targets, key)
		}
	}
	sort.Strings(targets)
	return targets
}

// RemovalPreview is a read-only report, never an authorization to apply the plan.
func RemovalPreview(output string, installed map[string]string) ([]Removal, error) {
	if strings.Contains(strings.ToLower(output), "essential packages will be removed") {
		return nil, errors.New("APT advierte que se eliminarían paquetes esenciales")
	}
	result := []Removal{}
	seen := map[string]bool{}
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if f[0] == "Inst" {
			return nil, errors.New("La alternativa también instalaría paquetes; requiere revisión especializada")
		}
		if f[0] != "Remv" && f[0] != "Purg" {
			continue
		}
		if len(f) < 3 {
			return nil, fmt.Errorf("Eliminación no reconocida: %s", line)
		}
		key := f[1]
		if !strings.Contains(key, ":") {
			if installed[key+":amd64"] != "" {
				key += ":amd64"
			} else if installed[key+":all"] != "" {
				key += ":all"
			} else if installed[key+":i386"] != "" {
				key += ":i386"
			}
		}
		ver := strings.Trim(f[2], "[]")
		if installed[key] == "" || installed[key] != ver || seen[key] {
			return nil, fmt.Errorf("No se pudo verificar el paquete %s", key)
		}
		seen[key] = true
		result = append(result, Removal{Package: key, Version: ver})
	}
	if len(result) == 0 {
		return nil, errors.New("APT no devolvió una lista de eliminaciones verificable")
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Package < result[j].Package })
	return result, nil
}
