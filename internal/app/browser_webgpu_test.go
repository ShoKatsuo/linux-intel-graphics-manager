package app

import (
	"errors"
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
