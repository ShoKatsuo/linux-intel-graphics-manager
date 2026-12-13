// Package compute defines the permitted compute stack transaction.
package compute

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	"graphicsmanager.local/community/internal/domain/aptplan"
)

type Plan struct {
	Source    string
	Targets   []string
	Changes   []aptplan.Change
	Reinstall bool
	Hashes    map[string]string
}

var allowed = map[string]bool{
	"libze1": true, "libze-intel-gpu1": true, "intel-opencl-icd": true,
	"intel-igc-core-2": true, "intel-igc-opencl-2": true, "intel-ocloc": true,
	"libigdgmm12": true, "ocl-icd-libopencl1": true,
}

func Validate(changes []aptplan.Change, atLeast func(string, string) bool) error {
	for _, c := range changes {
		if c.Arch != "amd64" || !allowed[c.Package] || c.New == "" {
			return fmt.Errorf("outside compute transaction: %s:%s", c.Package, c.Arch)
		}
		if c.Old != "" && !atLeast(c.New, c.Old) {
			return fmt.Errorf("downgrade refused: %s", c.Package)
		}
		if c.Package == "ocl-icd-libopencl1" && c.Old != "" && c.Old != c.New {
			return fmt.Errorf("unrelated OpenCL loader upgrade refused")
		}
	}
	return nil
}

func (p Plan) Digest() string {
	t := append([]string(nil), p.Targets...)
	sort.Strings(t)
	c := append([]aptplan.Change(nil), p.Changes...)
	sort.Slice(c, func(i, j int) bool { return c[i].Package+":"+c[i].Arch < c[j].Package+":"+c[j].Arch })
	data, _ := json.Marshal(Plan{Source: p.Source, Targets: t, Changes: c, Reinstall: p.Reinstall, Hashes: p.Hashes})
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
