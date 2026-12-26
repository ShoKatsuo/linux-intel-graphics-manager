package compute

import (
	"context"
	"errors"
	"graphicsmanager.local/community/internal/domain/aptplan"
	"graphicsmanager.local/community/internal/domain/compute"
	"reflect"
	"testing"
)

type fakePort struct {
	calls       []string
	ready, fail bool
}

func (f *fakePort) Ready(context.Context) bool { f.calls = append(f.calls, "ready"); return f.ready }
func (f *fakePort) Prepare(context.Context) (Prepared, error) {
	f.calls = append(f.calls, "plan")
	return Prepared{Plan: compute.Plan{Changes: []aptplan.Change{{Package: "libze1", Arch: "amd64", New: "2"}}}}, nil
}
func (f *fakePort) Apply(context.Context, Prepared) error {
	f.calls = append(f.calls, "apply")
	if f.fail {
		return errors.New("failed")
	}
	return nil
}
func (f *fakePort) Verify(context.Context) error { f.calls = append(f.calls, "verify"); return nil }
func (f *fakePort) Cleanup(Prepared)             { f.calls = append(f.calls, "cleanup") }
func TestInstall(t *testing.T) {
	for _, tc := range []struct {
		ready, approve, fail bool
		want                 []string
		error                bool
	}{
		{true, false, false, []string{"ready"}, true},
		{false, false, false, []string{"ready", "plan", "cleanup"}, true},
		{false, true, true, []string{"ready", "plan", "apply", "cleanup"}, true},
		{false, true, false, []string{"ready", "plan", "apply", "verify", "cleanup"}, false},
	} {
		f := &fakePort{ready: tc.ready, fail: tc.fail}
		e := Install(context.Background(), f, func(compute.Plan) bool { return tc.approve })
		if (e != nil) != tc.error || !reflect.DeepEqual(f.calls, tc.want) {
			t.Fatalf("%+v %v %v", tc, f.calls, e)
		}
	}
}

type emptyPlanPort struct{ fakePort }

func (f *emptyPlanPort) Prepare(context.Context) (Prepared, error) {
	f.calls = append(f.calls, "plan")
	return Prepared{}, nil
}
func TestEmptyReinstallPlanChecksRuntimeWithoutReportingSuccess(t *testing.T) {
	f := &emptyPlanPort{}
	err := Install(context.Background(), f, func(compute.Plan) bool { t.Fatal("empty plan approved"); return true })
	if !errors.Is(err, ErrNoReinstall) || !reflect.DeepEqual(f.calls, []string{"ready", "plan", "verify", "cleanup"}) {
		t.Fatal(err, f.calls)
	}
}
