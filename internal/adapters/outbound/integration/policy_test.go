package integration

import (
	"context"
	"testing"
)

func TestDebianComparison(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{{"1:1.0", "2.0", 1}, {"1.0~rc1", "1.0", -1}, {"2.0-1", "2.0-1", 0}} {
		got, e := (Debian{}).CompareVersions(context.Background(), tc.a, tc.b)
		if e != nil || got != tc.want {
			t.Fatalf("%+v: %d %v", tc, got, e)
		}
	}
}
