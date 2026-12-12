package aptplan

import (
	"errors"
	"reflect"
	"testing"
)

func TestGraphics32TargetsExcludeUnrelated(t *testing.T) {
	db := map[string]string{"libgl1-mesa-dri:i386": "24", "libegl-mesa0:amd64": "24", "libllvm17:i386": "17", "libc6:i386": "2", "libvulkan1:i386": "1"}
	want := []string{"libgl1-mesa-dri:i386", "libvulkan1:i386"}
	if got := Graphics32Targets([]string{"libegl-mesa0", "libgl1-mesa-dri", "libvulkan1"}, db); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
func TestRemovalPreview(t *testing.T) {
	db := map[string]string{"com.steampowered.steam-launcher:amd64": "1.0.0.85-2", "libgl1-mesa-dri:i386": "24.3.0-1deepin9"}
	valid := "Remv com.steampowered.steam-launcher [1.0.0.85-2]\nRemv libgl1-mesa-dri:i386 [24.3.0-1deepin9]"
	got, err := RemovalPreview(valid, db)
	if err != nil || len(got) != 2 || got[0].Package != "com.steampowered.steam-launcher:amd64" {
		t.Fatal(got, err)
	}
	for _, raw := range []string{"WARNING: The following essential packages will be removed.\n" + valid, valid + "\nInst unknown (1)", "Remv unknown [1]", "Remv com.steampowered.steam-launcher [wrong]", "", valid + "\n" + valid} {
		if _, err := RemovalPreview(raw, db); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}
func TestMultiarchConflictType(t *testing.T) {
	_, err := Select([]string{"mesa"}, map[string]string{"mesa:i386": "24"}, func(p string) []string {
		if p == "mesa:amd64" {
			return []string{"26"}
		}
		return []string{"24"}
	}, func(a, b string) bool { return a > b }, "26", "")
	if !errors.Is(err, ErrMultiarch) {
		t.Fatal(err)
	}
}

func TestUnavailableNativeVersionIsNotMultiarchConflict(t *testing.T) {
	_, err := Select([]string{"mesa"}, map[string]string{"mesa:amd64": "27", "mesa:i386": "24"}, func(p string) []string { return []string{"26"} }, func(a, b string) bool { return a > b }, "26", "")
	if err == nil || errors.Is(err, ErrMultiarch) {
		t.Fatal(err)
	}
}
