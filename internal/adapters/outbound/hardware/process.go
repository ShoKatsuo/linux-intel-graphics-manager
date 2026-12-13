package hardware

import (
	"context"
	"os/exec"
)

type Process struct{ Env []string }

func (p Process) Run(ctx context.Context, path string, args []string) (string, error) {
	c := exec.CommandContext(ctx, path, args...)
	c.Env = p.Env
	b, e := c.CombinedOutput()
	return string(b), e
}
