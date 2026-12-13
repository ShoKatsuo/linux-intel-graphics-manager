package aptplan

import (
	"fmt"
	"regexp"
	"strings"
)

type Change struct{ Package, Arch, Old, New string }

func (c Change) Spec(v string) string {
	if c.Arch == "all" {
		return c.Package + "=" + v
	}
	return c.Package + ":" + c.Arch + "=" + v
}

var instRE = regexp.MustCompile(`^Inst (\S+)(?: \[([^\]]+)\])? \((\S+).*?\[([^\]]+)\]\)`)

func Parse(o string, db map[string]string) ([]Change, error) {
	a := []Change{}
	seen := map[string]bool{}
	for _, l := range strings.Split(o, "\n") {
		if strings.HasPrefix(l, "Remv ") || strings.HasPrefix(l, "Purg ") {
			return nil, fmt.Errorf("APT eliminaría paquetes: %s", l)
		}
		if !strings.HasPrefix(l, "Inst ") {
			continue
		}
		m := instRE.FindStringSubmatch(l)
		if m == nil {
			return nil, fmt.Errorf("Plan APT no reconocido: %s", l)
		}
		p := strings.Split(m[1], ":")[0]
		key := p + ":" + m[4]
		if seen[key] {
			return nil, fmt.Errorf("duplicate APT change: %s", key)
		}
		seen[key] = true
		if m[2] != "" && db[key] != m[2] {
			return nil, fmt.Errorf("installed version changed: %s", key)
		}
		a = append(a, Change{p, m[4], db[key], m[3]})
	}
	return a, nil
}
func Equal(a, b []Change) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[Change]int{}
	for _, c := range a {
		m[c]++
	}
	for _, c := range b {
		m[c]--
	}
	for _, n := range m {
		if n != 0 {
			return false
		}
	}
	return true
}
