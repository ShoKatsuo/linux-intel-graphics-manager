package app

import (
	"errors"
	"os/exec"
	"strings"
)

func openDesktopSettings(kind string) error {
	if has("dde-control-center") {
		output, _ := capture("", nil, "dde-control-center", "--list")
		target := selectDeepinModule(output, kind)
		args := []string{}
		if target != "" {
			args = append(args, "--show", target)
		}
		c := exec.Command("dde-control-center", args...)
		if e := c.Start(); e != nil {
			return e
		}
		go c.Wait()
		return nil
	}
	return errors.New("No se encontró el centro de control compatible. Abre la configuración del escritorio.")
}
func selectDeepinModule(output, kind string) string {
	fallback := ""
	for _, line := range strings.Split(output, "\n") {
		for _, field := range strings.Fields(line) {
			field = strings.Trim(field, "\"',:")
			if !strings.HasPrefix(field, "personalization") && !strings.HasPrefix(field, "power") && !strings.HasPrefix(field, "display") {
				continue
			}
			if strings.ContainsAny(field, ";|&<>`$\\") {
				continue
			}
			if kind == "font" && strings.HasPrefix(field, "personalization") {
				if strings.Contains(strings.ToLower(field), "font") {
					return field
				}
				if field == "personalization" {
					fallback = field
				}
			}
			if kind == "display" && field == "display" {
				return field
			}
			if kind == "power" && field == "power" {
				return field
			}
		}
	}
	return fallback
}
