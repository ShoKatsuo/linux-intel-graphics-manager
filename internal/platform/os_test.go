package platform

import "testing"

func TestParseOS(t *testing.T) {
	for _, tc := range []struct{ raw, name, family string }{
		{`ID=deepin
VERSION_ID="25.3.0"
PRETTY_NAME="Deepin 25"`, "Deepin 25", "Debian / Ubuntu · APT"},
		{"ID=ubuntu\nVERSION_ID=26.04", "ubuntu 26.04", "Debian / Ubuntu · APT"},
		{"ID=linuxmint\nID_LIKE=\"ubuntu debian\"", "linuxmint", "Debian / Ubuntu · APT"},
		{"ID=neon", "neon", "Debian / Ubuntu · APT"},
		{"ID=custom\nID_LIKE=debian", "custom", "Debian / Ubuntu · APT"},
		{"ID=fedora", "fedora", "Fedora / RPM"},
		{"ID=rocky\nID_LIKE=\"rhel fedora\"", "rocky", "Fedora / RPM"},
		{"ID=manjaro", "manjaro", "Arch / Pacman"},
		{"ID=unknown", "unknown", "No identificada"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n, f := ParseOS(tc.raw)
			if n != tc.name || f != tc.family {
				t.Fatalf("got %q %q", n, f)
			}
		})
	}
}
