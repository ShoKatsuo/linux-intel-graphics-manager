package app

import "testing"

func TestLevelZeroKernelResult(t *testing.T) {
	a := "LEVEL_ZERO_GPU 8086:1234 API 1.0 Intel A\n"
	b := "LEVEL_ZERO_GPU 8086:1235 API 1.0 Intel B\n"
	pass := "LEVEL_ZERO_KERNEL PASS 512 0.25 Intel A\n"
	end := "Level Zero Intel GPUs: 1; kernel test completed\n"
	for _, c := range []struct{ out, state string }{
		{a + pass + end, healthPass}, {a + b + pass + "Level Zero Intel GPUs: 2; kernel test completed\n", healthInfo}, {a + b + pass + end, healthSkip}, {a + pass, healthSkip},
		{a + pass + pass + end, healthSkip}, {a + "LEVEL_ZERO_KERNEL PASS 511 0.25 Intel A\n" + end, healthSkip},
		{a + "LEVEL_ZERO_KERNEL FAIL kernel result mismatch (0x0) | Intel A\n" + end, healthFail},
		{a + "LEVEL_ZERO_KERNEL SKIP missing API (0x0) | Intel A\n" + end, healthSkip},
		{a + "LEVEL_ZERO_KERNEL PASS 512 NaN Intel A\n" + end, healthSkip},
	} {
		if got := levelZeroKernelResult(c.out, nil); got.State != c.state {
			t.Errorf("%q: %s, want %s", c.out, got.State, c.state)
		}
	}
}
