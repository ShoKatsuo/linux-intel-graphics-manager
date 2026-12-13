package apt

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

type Repository struct{}

func command(ctx context.Context, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	return c
}
func (Repository) Candidate(ctx context.Context, pkg string) (string, error) {
	out, err := command(ctx, "/usr/bin/apt-cache", "policy", pkg).Output()
	if err != nil {
		return "", err
	}
	return parseCandidate(string(out))
}
func parseCandidate(out string) (string, error) {
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "Candidate:"); ok {
			v = strings.TrimSpace(v)
			if v != "" && v != "(none)" {
				return v, nil
			}
		}
	}
	return "", errors.New("no APT candidate")
}
func (Repository) Compare(ctx context.Context, a, b string) (int, error) {
	for _, op := range []struct {
		name  string
		value int
	}{{"gt", 1}, {"eq", 0}, {"lt", -1}} {
		err := command(ctx, "/usr/bin/dpkg", "--compare-versions", a, op.name, b).Run()
		if err == nil {
			return op.value, nil
		}
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			return 0, err
		}
	}
	return 0, errors.New("invalid Debian version")
}
