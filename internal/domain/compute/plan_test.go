package compute

import (
	"graphicsmanager.local/community/internal/domain/aptplan"
	"testing"
)

func TestTransactionScope(t *testing.T) {
	ge := func(a, b string) bool { return a >= b }
	good := aptplan.Change{Package: "libze1", Arch: "amd64", Old: "1", New: "2"}
	if err := Validate([]aptplan.Change{good}, ge); err != nil {
		t.Fatal(err)
	}
	for _, c := range []aptplan.Change{
		{Package: "libc6", Arch: "amd64", Old: "1", New: "2"},
		{Package: "libze1", Arch: "i386", Old: "1", New: "2"},
		{Package: "libze1", Arch: "amd64", Old: "2", New: "1"},
		{Package: "ocl-icd-libopencl1", Arch: "amd64", Old: "1", New: "2"},
	} {
		if Validate([]aptplan.Change{c}, ge) == nil {
			t.Fatalf("unsafe change accepted: %+v", c)
		}
	}
}
func TestDigest(t *testing.T) {
	c := aptplan.Change{Package: "libze1", Arch: "amd64", Old: "1", New: "2"}
	d := aptplan.Change{Package: "intel-opencl-icd", Arch: "amd64", New: "3"}
	a := Plan{Source: "upstream", Targets: []string{"a", "b"}, Changes: []aptplan.Change{c, d}}
	b := Plan{Source: "upstream", Targets: []string{"b", "a"}, Changes: []aptplan.Change{d, c}}
	if a.Digest() != b.Digest() {
		t.Fatal("order affected digest")
	}
	b.Reinstall = true
	if a.Digest() == b.Digest() {
		t.Fatal("repair mode omitted from digest")
	}
	b.Reinstall = false
	b.Changes[0].New = "4"
	if a.Digest() == b.Digest() {
		t.Fatal("version change omitted from digest")
	}
}

func TestPlanDigestBindsArtifactHashes(t *testing.T) {
	a := Plan{Source: "upstream-latest", Targets: []string{"libze1=1"}, Hashes: map[string]string{"libze1=1": "a"}}
	b := a
	b.Hashes = map[string]string{"libze1=1": "b"}
	if a.Digest() == b.Digest() {
		t.Fatal("archive changes not bound to approval")
	}
}
