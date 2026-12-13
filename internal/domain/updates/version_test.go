package updates

import "testing"

func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		a, b  string
		want  int
		valid bool
	}{{"26.44.40734.8", "26.14.37833.4", 1, true}, {"26.3.9", "26.3.10", -1, true}, {"1.4.0", "1.4", 0, true}, {"26.3.0-rc1", "26.3.0", 0, false}, {"1.2.3.4.5", "1.2", 0, false}, {"4294967296.0", "1.0", 0, false}} {
		got, ok := Compare(tc.a, tc.b)
		if got != tc.want || ok != tc.valid {
			t.Fatalf("%+v got %d %v", tc, got, ok)
		}
	}
}
func TestBaseline(t *testing.T) {
	for input, want := range map[string]string{"26.1.6-1deepin2": "26.1.6", "1:1.4.309.0-1": "1.4.309.0", "26.3.0~rc1": "", "26.3.0-rc1": "", "22.8.1+ds1-1": ""} {
		if got := Baseline(input); got != want {
			t.Errorf("%s: %s", input, got)
		}
	}
}

func TestPreserveOnlineCheckAcrossLocalRefresh(t *testing.T) {
	previous := Report{Online: true, UpstreamCheckedAt: "2026-12-12T00:00:00Z", Components: []Component{{ID: "mesa", Upstream: "26.3.2", UpstreamStatus: "newer", Source: "https://archive.mesa3d.org/"}}}
	current := Report{CheckedAt: "2026-12-12T00:01:00Z", Components: []Component{{ID: "mesa", Installed: "26.3.2-1"}}}
	got := current.WithPreviousUpstream(previous)
	if !got.Online || got.UpstreamCheckedAt != previous.UpstreamCheckedAt || got.Components[0].UpstreamStatus != "equal" || got.CheckedAt != current.CheckedAt {
		t.Fatal(got)
	}
}
