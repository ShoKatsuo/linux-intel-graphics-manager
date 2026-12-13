// Package integration describes the approved native driver baseline and runtime scope.
package integration

import (
	"regexp"
	"sort"
	"strings"
)

var roots = map[string]bool{
	"libegl-mesa0": true, "libgbm1": true, "libgl1-mesa-dri": true, "libglx-mesa0": true,
	"mesa-libgallium": true, "mesa-vulkan-drivers": true, "mesa-va-drivers": true, "mesa-vdpau-drivers": true,
	"libvulkan1": true, "libze1": true, "libze-intel-gpu1": true, "intel-opencl-icd": true,
	"intel-igc-core-2": true, "intel-igc-opencl-2": true, "libigdgmm12": true, "ocl-icd-libopencl1": true,
	"intel-media-va-driver": true, "intel-media-va-driver-non-free": true, "libva2": true,
	"intel-microcode": true, "linux-firmware": true, "firmware-intel-graphics": true,
}

func Managed(key string) bool {
	name, arch, ok := strings.Cut(key, ":")
	return ok && roots[name] && (arch == "amd64" || arch == "i386" || arch == "all")
}
func Select(installed map[string]string) map[string]string {
	out := map[string]string{}
	for key, version := range installed {
		if Managed(key) && version != "" {
			out[key] = version
		}
	}
	return out
}

type Change struct{ Package, Approved, Installed, State string }

func Compare(approved, installed map[string]string, compare func(string, string) (int, error)) ([]Change, error) {
	out := []Change{}
	for key, old := range approved {
		if !Managed(key) || old == "" {
			continue
		}
		current := installed[key]
		state := "missing"
		if current == old {
			continue
		}
		if current != "" {
			n, e := compare(current, old)
			if e != nil {
				return nil, e
			}
			if n == 0 {
				continue
			}
			state = "newer"
			if n < 0 {
				state = "older"
			}
		}
		out = append(out, Change{key, old, current, state})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Package < out[j].Package })
	return out, nil
}

var flatpakRef = regexp.MustCompile(`^runtime/org\.freedesktop\.Platform\.(GL\.default|GL32\.default|VAAPI\.Intel|VAAPI\.Intel\.i386)/(x86_64|i386)/[0-9][0-9A-Za-z._-]*$`)

// Only existing graphics extension refs, never applications, remotes or arbitrary refs.
func GraphicsRefs(output string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, line := range strings.Split(output, "\n") {
		ref := strings.TrimSpace(line)
		if !strings.HasPrefix(ref, "runtime/") {
			ref = "runtime/" + ref
		}
		if flatpakRef.MatchString(ref) && !seen[ref] {
			seen[ref] = true
			out = append(out, ref)
		}
	}
	sort.Strings(out)
	return out
}

func HasLinyapsMedia(output string) bool {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && (fields[0] == "org.deepin.driver.media.intel" || strings.HasPrefix(fields[0], "org.deepin.driver.media.intel/")) {
			return true
		}
	}
	return false
}
