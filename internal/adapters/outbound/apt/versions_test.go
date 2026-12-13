package apt

import (
	"context"
	"reflect"
	"testing"
)

func TestPositiveVersions(t *testing.T) {
	out := `libgl1-mesa-dri:
  Installed: 26.1.6-1deepin2
  Candidate: 26.1.6-1deepin2
  Version table:
     26.4.0-1 -1
        -1 https://example.invalid unstable/main amd64 Packages
     26.3.3-1 0
     26.3.2-1 500 (phased 20%)
     26.3.1-1 100
        100 https://example.invalid stable/main amd64 Packages
 *** 26.1.6-1deepin2 990
        100 /var/lib/dpkg/status
     26.0.0-1 500
`
	got := positiveVersions(out)
	want := []string{"26.3.1-1", "26.1.6-1deepin2", "26.0.0-1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestNewestUsesDebianOrdering(t *testing.T) {
	got, err := newestVersion([]string{"2.9-1", "2.10-1~rc1", "2.10-1", "1:1.0-1"}, func(a, b string) (int, error) {
		return (Repository{}).Compare(context.Background(), a, b)
	})
	if err != nil || got != "1:1.0-1" {
		t.Fatal(got, err)
	}
	if _, err = newestVersion(nil, nil); err == nil {
		t.Fatal("empty versions accepted")
	}
}
