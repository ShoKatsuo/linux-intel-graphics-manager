package compute

import (
	"fmt"
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/domain/aptplan"
	"regexp"
	"strings"
)

// Fixed native stack scopes; never accept arbitrary package names from the UI.
func StackPackages(scope string) []string {
	switch scope {
	case "graphics":
		return append(append([]string{}, catalog.MesaPackages...), "libvulkan1")
	case "media":
		return []string{"intel-media-va-driver-non-free", "intel-media-va-driver", "libva2", "libva-drm2", "libva-x11-2", "libva-wayland2", "libigdgmm12", "vainfo"}
	case "platform":
		return []string{"intel-microcode", "linux-firmware", "firmware-intel-graphics"}
	}
	return nil
}

var llvm = regexp.MustCompile(`^libllvm[0-9]+$`)

func StackAllowed(scope string, c aptplan.Change) bool {
	if c.Arch != "amd64" && c.Arch != "i386" && c.Arch != "all" {
		return false
	}
	for _, p := range StackPackages(scope) {
		if c.Package == p {
			return true
		}
	}
	return scope == "graphics" && llvm.MatchString(c.Package) && c.Old == ""
}
func ValidateStack(scope string, changes []aptplan.Change, atLeast func(string, string) bool) error {
	for _, c := range changes {
		if !StackAllowed(scope, c) || c.New == "" || (c.Old != "" && !atLeast(c.New, c.Old)) {
			return fmt.Errorf("unsafe %s transaction: %s", scope, c.Package)
		}
	}
	return nil
}
func IsStack(scope string) bool { return len(StackPackages(scope)) != 0 }

// Prefer the installed media variant and never install both conflicting variants.
func IncludeStackPackage(scope, p string, db map[string]string) bool {
	if scope == "media" && strings.HasPrefix(p, "intel-media-va-driver") {
		if db["intel-media-va-driver:amd64"] != "" {
			return p == "intel-media-va-driver"
		}
		return p == "intel-media-va-driver-non-free"
	}
	return true
}
