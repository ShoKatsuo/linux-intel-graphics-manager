package compute

import (
	"context"
	"errors"
	"graphicsmanager.local/community/internal/domain/aptplan"
	"graphicsmanager.local/community/internal/domain/compute"
	"reflect"
	"testing"
)

type stackFake struct {
	calls       []string
	empty, fail bool
}

func (f *stackFake) PrepareStack(context.Context, string) (Prepared, error) {
	f.calls = append(f.calls, "prepare")
	p := Prepared{}
	if !f.empty {
		p.Plan.Changes = []aptplan.Change{{Package: "libvulkan1", Arch: "amd64", Old: "1", New: "2"}}
	}
	return p, nil
}
func (f *stackFake) ApplyStack(context.Context, Prepared) error {
	f.calls = append(f.calls, "apply")
	if f.fail {
		return errors.New("apply failed")
	}
	return nil
}
func (f *stackFake) VerifyStack(context.Context, Prepared) error {
	f.calls = append(f.calls, "verify")
	return nil
}
func TestUpdateStack(t *testing.T) {
	for _, c := range []struct {
		empty, fail, approve bool
		calls                []string
		bad                  bool
	}{{true, false, true, []string{"prepare"}, true}, {false, false, false, []string{"prepare"}, true}, {false, true, true, []string{"prepare", "apply"}, true}, {false, false, true, []string{"prepare", "apply", "verify"}, false}} {
		f := &stackFake{empty: c.empty, fail: c.fail}
		e := UpdateStack(context.Background(), f, "graphics", func(compute.Plan) bool { return c.approve })
		if (e != nil) != c.bad || !reflect.DeepEqual(f.calls, c.calls) {
			t.Fatal(c, f.calls, e)
		}
	}
}
