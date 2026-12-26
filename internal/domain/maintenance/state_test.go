package maintenance

import "testing"

func TestPhase(t *testing.T) {
	for _, c := range []struct {
		ro                    bool
		state, old, now, want string
	}{
		{true, "", "a", "a", "protected"}, {false, "", "a", "a", "writable"},
		{true, "open", "a", "a", "restart-open"}, {false, "open", "a", "b", "ready"},
		{true, "open", "a", "b", "open-unverified"}, {false, "close", "b", "b", "restart-close"},
		{true, "close", "b", "c", "restored"}, {false, "close", "b", "c", "close-unverified"},
	} {
		if got := Phase(c.ro, c.state, c.old, c.now); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}

func TestProtectedMountDoesNotBlockAPT(t *testing.T) {
	for _, phase := range []string{"protected", "restored", "unsupported", "open-unverified", "writable", "ready", "close-unverified", ""} {
		if BlocksInstall(phase) {
			t.Fatal(phase)
		}
	}
	for _, phase := range []string{"restart-open", "restart-close", "unknown"} {
		if !BlocksInstall(phase) {
			t.Fatal(phase)
		}
	}
}
