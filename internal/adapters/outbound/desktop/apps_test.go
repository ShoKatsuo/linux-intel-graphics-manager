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
	}{{"/usr/bin/example-app %f", true}, {"env A=B example-app", false}, {"/usr/bin/example-app --flag", false}, {"sh -c foo", false}} {
		_, ok := parseApp(bufio.NewScanner(strings.NewReader("[Desktop Entry]\nType=Application\nName=Example\nExec=" + tc.exec + "\n")))
		if ok != tc.ok {
			t.Fatal(tc)
		}
	}
}
