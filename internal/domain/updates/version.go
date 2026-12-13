package updates

import (
	"regexp"
	"strconv"
	"strings"
)

// Numeric upstream releases are intentionally distinct from Debian package versions.
var numeric = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+){1,3}$`)

func Compare(a, b string) (int, bool) {
	if !numeric.MatchString(a) || !numeric.MatchString(b) {
		return 0, false
	}
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 4; i++ {
		var l, r uint64
		var err error
		if i < len(x) {
			l, err = strconv.ParseUint(x[i], 10, 32)
			if err != nil {
				return 0, false
			}
		}
		if i < len(y) {
			r, err = strconv.ParseUint(y[i], 10, 32)
			if err != nil {
				return 0, false
			}
		}
		if l < r {
			return -1, true
		}
		if l > r {
			return 1, true
		}
	}
	return 0, true
}

// Component carries observations, not permission to install an upstream release.
type Component struct {
	ID, Name, Package, Installed, Local, Reference, Candidate, Upstream, Source string
	RepositoryStatus, UpstreamStatus, UpstreamBaseline                          string
}

type Report struct {
	Components                   []Component
	CheckedAt, UpstreamCheckedAt string
	Online                       bool
}

// Baseline strips an epoch and Debian revision only for a plain numeric upstream release.
// A prerelease or a distribution-specific upstream version remains incomparable.
func Baseline(version string) string {
	if _, rest, ok := strings.Cut(version, ":"); ok {
		version = rest
	}
	if before, revision, ok := strings.Cut(version, "-"); ok {
		if revision == "" || revision[0] < '0' || revision[0] > '9' {
			return ""
		}
		version = before
	}
	if _, ok := Compare(version, version); ok {
		return version
	}
	return ""
}

// ApplyUpstream compares an observation with the installed package first, then the
// isolated runtime or validated reference. No comparison is a compatibility decision.
func (row *Component) ApplyUpstream(version, source, status string) {
	row.Upstream, row.Source, row.UpstreamStatus = version, source, status
	row.UpstreamBaseline = ""
	if version == "" {
		return
	}
	baseline := row.Installed
	if baseline == "" {
		baseline = row.Local
	}
	if baseline == "" {
		baseline = row.Reference
	}
	row.UpstreamBaseline = Baseline(baseline)
	row.UpstreamStatus = "observed"
	if cmp, ok := Compare(version, row.UpstreamBaseline); ok {
		switch {
		case cmp > 0:
			row.UpstreamStatus = "newer"
		case cmp == 0:
			row.UpstreamStatus = "equal"
		default:
			row.UpstreamStatus = "older"
		}
	}
}

// Preserve upstream observations during local inventory refreshes; never advance
// the upstream timestamp unless a network check actually happened.
func (r Report) WithPreviousUpstream(previous Report) Report {
	if r.Online || !previous.Online {
		return r
	}
	r.Online, r.UpstreamCheckedAt = true, previous.UpstreamCheckedAt
	byID := make(map[string]Component, len(previous.Components))
	for _, row := range previous.Components {
		byID[row.ID] = row
	}
	for i := range r.Components {
		if prev, ok := byID[r.Components[i].ID]; ok {
			r.Components[i].ApplyUpstream(prev.Upstream, prev.Source, prev.UpstreamStatus)
		}
	}
	return r
}
