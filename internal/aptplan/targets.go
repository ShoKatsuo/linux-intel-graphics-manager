package aptplan

import (
	"fmt"
	"slices"
	"sort"
)

// Versions returns versions from permitted repositories; Compare uses Debian ordering.
type Versions func(string) []string
type Newer func(string, string) bool

// Select chooses a coherent version across all installed architectures, without downgrades.
func Select(packages []string, installed map[string]string, versions Versions, newer Newer, minimum, exact string) ([]string, error) {
	if len(packages) == 0 {
		return nil, fmt.Errorf("no hay paquetes para planificar")
	}
	cache := map[string][]string{}
	lookup := func(key string) []string {
		if v, ok := cache[key]; ok {
			return v
		}
		v := versions(key)
		cache[key] = v
		return v
	}
	candidates := slices.Clone(lookup(packages[0] + ":amd64"))
	sort.SliceStable(candidates, func(i, j int) bool { return newer(candidates[i], candidates[j]) })
	multiarch := false
	for _, p := range packages {
		if installed[p+":i386"] != "" {
			multiarch = true
		}
	}
	for _, candidate := range candidates {
		if exact != "" && candidate != exact || minimum != "" && newer(minimum, candidate) {
			continue
		}
		targets := []string{}
		valid := true
		for _, p := range packages {
			for _, arch := range []string{"amd64", "i386"} {
				key := p + ":" + arch
				old := installed[key]
				if arch == "i386" && old == "" {
					continue
				}
				if !slices.Contains(lookup(key), candidate) || old != "" && newer(old, candidate) {
					valid = false
					break
				}
				targets = append(targets, key+"="+candidate)
			}
			if !valid {
				break
			}
		}
		if valid {
			return targets, nil
		}
	}
	if multiarch {
		return nil, fmt.Errorf("conflicto multiarch: no hay versión común compatible; se conservan Steam, Wine e i386")
	}
	return nil, fmt.Errorf("no hay versión completa compatible sin reducir versiones instaladas")
}
