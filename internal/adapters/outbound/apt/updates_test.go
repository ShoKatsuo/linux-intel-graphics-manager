package apt

import "testing"

func TestCandidate(t *testing.T) {
	for _, tc := range []struct{ out, want string }{{"libgl1-mesa-dri:\n  Installed: 24.3.0\n  Candidate: 26.1.6-1deepin2\n", "26.1.6-1deepin2"}, {"Candidate: (none)\n", ""}, {"", ""}} {
		got, err := parseCandidate(tc.out)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Fatal(tc, got, err)
		}
	}
}
