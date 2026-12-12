package platform

import (
	"strings"
)

func ParseOS(raw string) (string, string) {
	vals := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			vals[k] = strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	name := vals["PRETTY_NAME"]
	if name == "" {
		name = vals["ID"] + " " + vals["VERSION_ID"]
	}
	id := vals["ID"]
	like := strings.Fields(vals["ID_LIKE"])
	family := "No identificada"
	if contains([]string{"deepin", "debian", "ubuntu", "linuxmint", "neon", "pop", "zorin", "elementary", "mx", "kali"}, id) || contains(like, "debian") || contains(like, "ubuntu") {
		family = "Debian / Ubuntu · APT"
	} else if contains([]string{"fedora", "rhel", "centos"}, id) || contains(like, "fedora") || contains(like, "rhel") {
		family = "Fedora / RPM"
	} else if contains([]string{"arch", "manjaro", "endeavouros"}, id) || contains(like, "arch") {
		family = "Arch / Pacman"
	}
	return strings.TrimSpace(name), family
}
func contains(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}
