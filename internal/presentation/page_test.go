package presentation

import (
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	for _, role := range []string{"installer", "manager"} {
		t.Run(role, func(t *testing.T) {
			p := Page(role, "0.5.0-alpha.1")
			for _, s := range []string{"<style>", "<script>", "0.5.0-alpha.1"} {
				if !strings.Contains(p, s) {
					t.Fatal(s)
				}
			}
			if strings.Contains(p, "__STYLE__") || strings.Contains(p, "__SCRIPT__") {
				t.Fatal("unresolved template")
			}
		})
	}
	if Page("unknown", "1") == "" {
		return
	}
	t.Fatal("unknown role accepted")
}
