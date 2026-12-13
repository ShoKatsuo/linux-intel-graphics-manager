package diagnostics

import (
	"context"
	"testing"
)

type runner string

func (r runner) Run(context.Context, string, []string) (string, error) { return string(r), nil }
func TestCheck(t *testing.T) {
	for _, s := range []string{"ONEAPI_PROBE_OK", "no device", "error: ONEAPI_PROBE_OK"} {
		_, e := CheckOneAPI(context.Background(), runner(s), "blender")
		if (e == nil) != (s == "ONEAPI_PROBE_OK") {
			t.Fatal(s, e)
		}
	}
}
