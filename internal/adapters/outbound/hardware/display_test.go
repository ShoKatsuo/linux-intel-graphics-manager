package hardware

import "testing"

func TestDisplays(t *testing.T) {
	d := ParseDisplays("eDP-1 connected primary 1920x1080+0+0\nDP-1 disconnected\nHDMI-1 connected 2560x1440+1920+0\n")
	if len(d) != 2 || !d[0].Internal || d[1].Resolution != "2560x1440" {
		t.Fatal(d)
	}
}
