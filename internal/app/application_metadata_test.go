package app

import (
	"testing"
)

func TestRestrictedSVG(t *testing.T) {
	if !safeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><path fill="url(#g)" d="M0 0"/></svg>`)) {
		t.Fatal("simple SVG rejected")
	}
	for _, s := range []string{`<!DOCTYPE svg><svg/>`, `<svg><script>alert(1)</script></svg>`, `<svg><image href="file:///tmp/a"/></svg>`, `<svg><use href="https://x/a.svg#b"/></svg>`, `<svg onload="x()"/>`, `<svg><path fill="url(https://example.com/x)"/></svg>`} {
		if safeSVG([]byte(s)) {
			t.Fatal("unsafe SVG", s)
		}
	}
}
