package app

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebGPUResult(t *testing.T) {
	for _, c := range []struct{ msg, want string }{{"COMPUTE_OK|intel|1234", healthPass}, {"COMPUTE_OK|0x8086|1234", healthPass}, {"COMPUTE_OK||", healthInfo}, {"SOFTWARE", healthInfo}, {"BAD_RESULT", healthFail}, {"NO_ADAPTER", healthSkip}, {"PENDING", healthSkip}} {
		if got := webGPUResult(`<pre id="igm-webgpu">`+c.msg+`</pre>`, nil); got.State != c.want {
			t.Fatal(c, got)
		}
	}
	if webGPUResult(`<pre id="igm-webgpu">COMPUTE_OK|intel|1234</pre>`, errors.New("timeout")).State != healthSkip {
		t.Fatal("timeout accepted")
	}
}

func TestWebGPUCompletionEndpoint(t *testing.T) {
	results := make(chan string, 1)
	h := webGPUProbeHandler("/private/", results)
	for _, tc := range []struct {
		method, path, body string
		code               int
	}{
		{"GET", "/private/", "", 200},
		{"POST", "/wrong/result", "COMPUTE_OK|intel|1", 404},
		{"POST", "/private/result", "PENDING", 400},
		{"POST", "/private/result", "arbitrary", 400},
		{"POST", "/private/result", strings.Repeat("x", 513), 400},
		{"POST", "/private/result", "COMPUTE_OK|intel|1", 204},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
	select {
	case got := <-results:
		if got != "COMPUTE_OK|intel|1" {
			t.Fatal(got)
		}
	default:
		t.Fatal("final result not delivered")
	}
}
