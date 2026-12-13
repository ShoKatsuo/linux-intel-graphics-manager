package integration

import (
	"reflect"
	"strings"
	"testing"
)

func TestSelectAndCompare(t *testing.T) {
	base := Select(map[string]string{"libze1:amd64": "2", "mesa-vulkan-drivers:i386": "3", "unrelated:amd64": "9", "linux-firmware:all": "1"})
	if len(base) != 3 {
		t.Fatal(base)
	}
	changes, e := Compare(base, map[string]string{"libze1:amd64": "3", "mesa-vulkan-drivers:i386": "2"}, func(a, b string) (int, error) { return strings.Compare(a, b), nil })
	if e != nil || len(changes) != 3 || changes[0].State != "newer" || changes[1].State != "missing" || changes[2].State != "older" {
		t.Fatalf("%+v %v", changes, e)
	}
}
func TestRuntimeScope(t *testing.T) {
	input := "runtime/org.freedesktop.Platform.GL.default/x86_64/24.08\norg.freedesktop.Platform.VAAPI.Intel/x86_64/24.08\napp/org.freedesktop.Platform.GL.default/x86_64/24.08\nruntime/org.example.App/x86_64/stable\n--all\nruntime/org.freedesktop.Platform.GL.default/x86_64/24.08"
	want := []string{"runtime/org.freedesktop.Platform.GL.default/x86_64/24.08", "runtime/org.freedesktop.Platform.VAAPI.Intel/x86_64/24.08"}
	if got := GraphicsRefs(input); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	if !HasLinyapsMedia("org.deepin.driver.media.intel Intel 1.0") || HasLinyapsMedia("org.deepin.driver.media.intel.fake Intel 1.0") {
		t.Fatal("incorrect driver detection")
	}
}
