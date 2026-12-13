package apt

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var versionLine = regexp.MustCompile(`^\s*(?:\*\*\*\s+)?([0-9][0-9A-Za-z.+:~\-]*)\s+(-?[0-9]+)\s*$`)

// Positive versions only: respect explicitly forbidden and deferred versions.
// APT still performs all dependency resolution and archive authentication.
func positiveVersions(out string) []string {
	var versions []string
	seen := map[string]bool{}
	inTable := false
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "Version table:" {
			inTable = true
			continue
		}
		if !inTable {
			continue
		}
		match := versionLine.FindStringSubmatch(line)
		if len(match) != 3 {
			continue
		}
		priority, err := strconv.Atoi(match[2])
		if err == nil && priority > 0 && !seen[match[1]] {
			versions = append(versions, match[1])
			seen[match[1]] = true
		}
	}
	return versions
}

func (Repository) Versions(ctx context.Context, pkg string) ([]string, error) {
	out, err := command(ctx, "/usr/bin/apt-cache", "policy", pkg).Output()
	if err != nil {
		return nil, err
	}
	return positiveVersions(string(out)), nil
}

func (r Repository) Newest(ctx context.Context, pkg string) (string, error) {
	versions, err := r.Versions(ctx, pkg)
	if err != nil {
		return "", err
	}
	return newestVersion(versions, func(a, b string) (int, error) { return r.Compare(ctx, a, b) })
}

func newestVersion(versions []string, compare func(string, string) (int, error)) (string, error) {
	best := ""
	for _, v := range versions {
		if best == "" {
			best = v
			continue
		}
		n, err := compare(v, best)
		if err != nil {
			return "", err
		}
		if n > 0 {
			best = v
		}
	}
	if best == "" {
		return "", errors.New("no positive-priority APT version")
	}
	return best, nil
}

// GraphicsRepository reflects the explicit newest-version policy of native
// graphics and media transactions; compute retains its bundle resolver.
type GraphicsRepository struct{ Repository }

func (r GraphicsRepository) Candidate(ctx context.Context, pkg string) (string, error) {
	switch strings.SplitN(pkg, ":", 2)[0] {
	case "libgl1-mesa-dri", "libvulkan1", "intel-media-va-driver", "intel-media-va-driver-non-free", "libva2":
		return r.Newest(ctx, pkg)
	default:
		return r.Repository.Candidate(ctx, pkg)
	}
}
