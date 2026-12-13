package hardware

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

type Display struct {
	Name, Resolution string
	Internal         bool
}

func ParseDisplays(output string) []Display {
	out := []Display{}
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[1] != "connected" {
			continue
		}
		d := Display{Name: f[0], Internal: strings.HasPrefix(f[0], "eDP") || strings.HasPrefix(f[0], "LVDS")}
		for _, s := range f[2:] {
			if strings.Contains(s, "x") && strings.Contains(s, "+") {
				d.Resolution = strings.Split(s, "+")[0]
				break
			}
		}
		out = append(out, d)
	}
	return out
}
func Displays() []Display {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "xrandr", "--query").Output()
	if e != nil {
		return nil
	}
	return ParseDisplays(string(b))
}
