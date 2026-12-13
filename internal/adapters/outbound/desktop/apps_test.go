package desktop

import (
	"bufio"
	"strings"
	"testing"
)

func TestParseApp(t *testing.T) {
	for _, tc := range []struct {
		exec string
		ok   bool
	}{{"/usr/bin/blender %f", true}, {"env A=B blender", false}, {"/usr/bin/blender --flag", false}, {"sh -c foo", false}} {
		_, ok := parseApp(bufio.NewScanner(strings.NewReader("[Desktop Entry]\nType=Application\nName=Blender\nExec=" + tc.exec + "\n")))
		if ok != tc.ok {
			t.Fatal(tc)
		}
	}
}
