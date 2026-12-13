package aptplan

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestParseDeepinTransaction(t *testing.T) {
	raw, err := os.ReadFile("testdata/deepin-graphics.txt")
	if err != nil {
		t.Fatal(err)
	}
	db := map[string]string{}
	for _, p := range strings.Fields("mesa-va-drivers mesa-vdpau-drivers libgl1-mesa-dri libglx-mesa0 libegl-mesa0 libgbm1 mesa-libgallium mesa-vulkan-drivers") {
		db[p+":amd64"] = "24.3.0-1deepin9"
	}
	db["libvulkan1:amd64"] = "1.3.296.0-1"
	got, err := Parse(string(raw), db)
	if err != nil || len(got) != 10 {
		t.Fatalf("changes=%v err=%v", got, err)
	}
	if got[0].Spec(got[0].New) != "mesa-va-drivers:amd64=26.1.6-1deepin2" {
		t.Fatal(got[0])
	}
	if !Equal(got, append([]Change{got[len(got)-1]}, got[:len(got)-1]...)) {
		t.Fatal("order changed comparison")
	}
	if Equal(got, got[:9]) || Equal(got, append([]Change{got[0]}, got[:9]...)) {
		t.Fatal("incorrect equality")
	}
}
func TestParseRejectsUnsafeTransactions(t *testing.T) {
	for _, raw := range []string{"Remv steam [1]", "Purg libc6 [1]", "Inst malformed", "Inst libx [1] (2 Deepin [amd64])", "Inst libx (2 Deepin [amd64])\nInst libx (2 Deepin [amd64])"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := Parse(raw, nil); err == nil {
				t.Fatal("unsafe plan accepted")
			}
		})
	}
}
func TestSpecAll(t *testing.T) {
	if got := (Change{Package: "cmake-data", Arch: "all"}).Spec("1"); got != "cmake-data=1" {
		t.Fatal(got)
	}
}
func TestSelect(t *testing.T) {
	versions := map[string][]string{"mesa:amd64": {"26", "25", "24"}, "mesa:i386": {"25", "24"}, "egl:amd64": {"26", "25", "24"}, "egl:i386": {"25", "24"}}
	cases := []struct {
		name       string
		db         map[string]string
		min, exact string
		want       []string
		fail       bool
	}{
		{"latest", nil, "24", "", []string{"mesa:amd64=26", "egl:amd64=26"}, false},
		{"preserve Steam", map[string]string{"mesa:i386": "24", "egl:i386": "24"}, "24", "", []string{"mesa:amd64=25", "mesa:i386=25", "egl:amd64=25", "egl:i386=25"}, false},
		{"multiarch blocked", map[string]string{"mesa:i386": "24"}, "26", "", nil, true},
		{"no downgrade", map[string]string{"mesa:amd64": "27"}, "24", "", nil, true},
		{"frozen", nil, "24", "24", []string{"mesa:amd64=24", "egl:amd64=24"}, false},
		{"unavailable frozen", nil, "24", "23", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Select([]string{"mesa", "egl"}, tc.db, func(p string) []string { return versions[p] }, func(a, b string) bool { return a > b }, tc.min, tc.exact)
			if (err != nil) != tc.fail || !tc.fail && !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v err %v want %v", got, err, tc.want)
			}
		})
	}
	if _, err := Select(nil, nil, nil, nil, "", ""); err == nil {
		t.Fatal("empty accepted")
	}
}

func TestValidateTargets(t *testing.T) {
	db := map[string]string{"mesa:amd64": "26.1", "mesa:i386": "26.1", "firmware:all": "1"}
	target := []string{"mesa:amd64=26.2", "mesa:i386=26.2", "firmware=1"}
	changes := []Change{{Package: "mesa", Arch: "amd64", Old: "26.1", New: "26.2"}, {Package: "mesa", Arch: "i386", Old: "26.1", New: "26.2"}}
	if err := ValidateTargets(target, db, changes); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTargets(target, db, changes[:1]); err == nil {
		t.Fatal("incomplete multiarch accepted")
	}
	if err := ValidateTargets([]string{"firmware=2"}, db, nil); err == nil {
		t.Fatal("missing firmware change accepted")
	}
	if err := ValidateTargets([]string{"invalid"}, db, nil); err == nil {
		t.Fatal("invalid target accepted")
	}
}
