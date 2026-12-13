package aptplan

import (
	"fmt"
	"slices"
	"sort"
	"strings"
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
	blockedBy32 := false
	for _, candidate := range candidates {
		if exact != "" && candidate != exact || minimum != "" && newer(minimum, candidate) {
			continue
		}
		compatible := func(key string) bool {
			old := installed[key]
			return slices.Contains(lookup(key), candidate) && (old == "" || !newer(old, candidate))
		}
		nativeOK := true
		for _, p := range packages {
			if !compatible(p + ":amd64") {
				nativeOK = false
				break
			}
		}
		if !nativeOK {
			continue
		}
		targets := []string{}
		valid := true
		for _, p := range packages {
			targets = append(targets, p+":amd64="+candidate)
			key := p + ":i386"
			if installed[key] == "" {
				continue
			}
			if !compatible(key) {
				valid = false
				blockedBy32 = true
				break
			}
			targets = append(targets, key+"="+candidate)
		}
		if valid {
			return targets, nil
		}
	}
	if blockedBy32 {
		return nil, ErrMultiarch
	}
	return nil, fmt.Errorf("no hay versión completa compatible sin reducir versiones instaladas")
}

// ValidateTargets checks that simulation reaches each exact requested version,
// even if a package was already installed before the transaction.
func ValidateTargets(targets []string, installed map[string]string, changes []Change) error {
	final := make(map[string]string, len(installed)+len(changes))
	for key, version := range installed {
		final[key] = version
	}
	for _, change := range changes {
		final[change.Package+":"+change.Arch] = change.New
	}
	for _, target := range targets {
		key, version, ok := strings.Cut(target, "=")
		if !ok || key == "" || version == "" {
			return fmt.Errorf("invalid exact target: %s", target)
		}
		if !strings.Contains(key, ":") {
			key += ":all"
		}
		if final[key] != version {
			return fmt.Errorf("APT did not select exact target: %s", target)
		}
	}
	return nil
}
