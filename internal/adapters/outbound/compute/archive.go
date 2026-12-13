package compute

import (
	"graphicsmanager.local/community/internal/domain/aptplan"
	"regexp"
	"strings"
)

var debEpoch = regexp.MustCompile(`^[0-9]+:`)
var igcBuild = regexp.MustCompile(`^([0-9]+\.[0-9]+\.[0-9]+)\+[0-9]+$`)
var loaderBuild = regexp.MustCompile(`^([0-9]+\.[0-9]+\.[0-9]+)\+u[0-9]+\.[0-9]+$`)

// Called only after the official asset SHA-256 has matched. The filename is
// not Debian's authoritative Version field: Intel may append a build label.
// Preserve the exact control version for dependency resolution and plan hashes.
func archiveMatches(name string, c aptplan.Change) bool {
	if c.Arch != "amd64" || c.Package == "" || c.New == "" {
		return false
	}
	fields := strings.Split(strings.TrimSuffix(name, ".deb"), "_")
	if !strings.HasSuffix(name, ".deb") || len(fields) != 3 || fields[0] != c.Package || fields[2] != c.Arch {
		return false
	}
	v := debEpoch.ReplaceAllString(c.New, "")
	if fields[1] == v {
		return true
	}
	var match []string
	switch c.Package {
	case "intel-igc-core-2", "intel-igc-opencl-2":
		match = igcBuild.FindStringSubmatch(fields[1])
	case "libze1":
		match = loaderBuild.FindStringSubmatch(fields[1])
	}
	return len(match) == 2 && match[1] == v
}
