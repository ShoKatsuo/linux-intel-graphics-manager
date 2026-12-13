package compute

import (
	"graphicsmanager.local/community/internal/domain/aptplan"
	"testing"
)

func TestStackScope(t *testing.T) {
	ge := func(a, b string) bool { return a >= b }
	for _, x := range []struct {
		scope string
		c     aptplan.Change
		ok    bool
	}{{"graphics", aptplan.Change{Package: "libgl1-mesa-dri", Arch: "amd64", Old: "1", New: "2"}, true}, {"graphics", aptplan.Change{Package: "libc6", Arch: "amd64", Old: "1", New: "2"}, false}, {"graphics", aptplan.Change{Package: "libgl1-mesa-dri", Arch: "amd64", Old: "2", New: "1"}, false}, {"platform", aptplan.Change{Package: "intel-microcode", Arch: "amd64", New: "2"}, true}, {"media", aptplan.Change{Package: "intel-media-va-driver", Arch: "amd64", New: "2"}, true}} {
		if (ValidateStack(x.scope, []aptplan.Change{x.c}, ge) == nil) != x.ok {
			t.Fatal(x)
		}
	}
}
