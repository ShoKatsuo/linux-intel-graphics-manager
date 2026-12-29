package app

import (
	"errors"
	"testing"
)

func TestRenderProbeResult(t *testing.T) {
	if plan := healthPlan("render-test"); len(plan) != 1 || plan[0] != "render-test" {
		t.Fatalf("invalid render plan: %v", plan)
	}
	for _, c := range []struct {
		out, state string
		err        error
	}{
		{"GL_RENDERER Mesa Intel GPU\nGL_PROBE PASS 120 1.2 2.3\n", healthPass, nil},
		{"GL_RENDERER Mesa Intel GPU\nGL_PROBE PASS 119 1.2 2.3\n", healthSkip, nil},
		{"GL_RENDERER Mesa Intel GPU\nGL_PROBE PASS 120 NaN 2.3\n", healthSkip, nil},
		{"GL_RENDERER Intel llvmpipe\nGL_PROBE PASS 120 1 2\n", healthFail, nil},
		{"GL_PROBE SKIP EGL unavailable\n", healthSkip, nil},
		{"GL_PROBE FAIL draw/readback mismatch\n", healthFail, errors.New("exit 1")},
		{"GL_RENDERER Mesa Intel GPU\nGL_PROBE PASS 120 1 2\nGL_PROBE PASS 120 1 2", healthSkip, nil},
	} {
		if got := renderProbeResult(c.out, c.err); got.State != c.state {
			t.Errorf("%q: got %s want %s", c.out, got.State, c.state)
		}
	}
}
func TestLevelZeroMemoryResult(t *testing.T) {
	one := "LEVEL_ZERO_GPU 8086:1234 API 1.0 Intel A\n"
	two := one + "LEVEL_ZERO_GPU 8086:1235 API 1.0 Intel B\n"
	pass := "LEVEL_ZERO_MEMORY PASS 16777216 500.0 Intel A\n"
	end := "Level Zero Intel GPUs: 1; OpenCL Intel GPUs: 1\n"
	for _, c := range []struct{ out, state string }{
		{one + pass + end, healthPass}, {two + pass + end, healthInfo}, {one + pass, healthSkip},
		{one + "LEVEL_ZERO_MEMORY FAIL data mismatch (0x0) | Intel A\n" + end, healthFail},
		{one + "LEVEL_ZERO_MEMORY SKIP missing API (0x0) | Intel A\n" + end, healthSkip},
		{one + "LEVEL_ZERO_MEMORY PASS 32 500 Intel A\n" + end, healthSkip},
	} {
		if got := levelZeroMemoryResult(c.out, nil); got.State != c.state {
			t.Errorf("%q: got %s want %s", c.out, got.State, c.state)
		}
	}
}

func TestRenderShaderProbeResult(t *testing.T) {
	pass := "GL_RENDERER Mesa Intel GPU\nGL_PROBE PASS 120 1.2 2.3\n"
	marker := "GL_WORKLOAD SHADERS 257\n"
	if r := renderShaderProbeResult(pass+marker, nil); r.State != healthPass {
		t.Fatal(r)
	}
	if r := renderShaderProbeResult(pass, nil); r.State != healthSkip {
		t.Fatal(r)
	}
	if r := renderShaderProbeResult(pass+marker+marker, nil); r.State != healthSkip {
		t.Fatal(r)
	}
}
