package app

import (
	"strings"
	"testing"
)

func TestIntelEGLRequiresHardwareEvidence(t *testing.T) {
	good := "EGL API version: 1.5\nOpenGL core profile renderer: Mesa Intel(R) Arc B580\n"
	for _, tc := range []struct {
		out  string
		want bool
	}{{good, true}, {"EGL API version: 1.5\nOpenGL core profile renderer: llvmpipe", false}, {"EGL API version: 1.5", false}, {good + "eglInitialize failed", false}, {"OpenGL core profile renderer: Intel", false}} {
		if intelEGL(tc.out) != tc.want {
			t.Fatalf("%q", tc.out)
		}
	}
}
func TestHealthRecordsIndependentResults(t *testing.T) {
	m := &Application{}
	m.healthStep("one", func() HealthCheck { return healthResult(healthPass, "detected", "1 GPU") })
	m.healthStep("two", func() HealthCheck { return healthToolMissing("test-tool") })
	m.healthStep("three", func() HealthCheck { return healthResult(healthFail, "failure", "") })
	if len(m.r.Health.Checks) != 3 || m.r.Health.Checks[0].State != healthPass || m.r.Health.Checks[1].State != healthSkip || m.r.Health.Checks[2].State != healthFail {
		t.Fatal(m.r.Health)
	}
	if !strings.Contains(m.r.Log, "three: fail") {
		t.Fatal(m.r.Log)
	}
}

func TestVideoProgressRequiresFullCompletion(t *testing.T) {
	var p videoProgress
	p.observe("frame=180\n")
	p.observe("progress=continue\n")
	if p.valid() {
		t.Fatal("incomplete accepted")
	}
	p.observe("progress=end\n")
	if !p.valid() {
		t.Fatal("complete rejected")
	}
	p.observe("frame=179\n")
	if p.valid() {
		t.Fatal("short video accepted")
	}
}

func TestCodecCapabilityUsesAdvertisedDirection(t *testing.T) {
	p := " VAProfileH264Main : VAEntrypointEncSliceLP\n VAProfileH264Main : VAEntrypointVLD\n VAProfileAV1Profile0 : VAEntrypointVLD\n"
	if !codecCapability(p, "h264", true) || !codecCapability(p, "h264", false) || !codecCapability(p, "av1", false) {
		t.Fatal("advertised capability lost")
	}
	if codecCapability(p, "av1", true) || codecCapability(p, "hevc", false) || codecCapability(p, "unknown", false) {
		t.Fatal("unsupported capability accepted")
	}
}

func TestOpenCLKernelEvidence(t *testing.T) {
	for _, c := range []struct{ out, want string }{{"OPENCL_KERNEL PASS Intel A\nOPENCL_KERNEL PASS Intel B\n", healthPass}, {"OPENCL_KERNEL PASS Intel A\nOPENCL_KERNEL FAIL Intel B\n", healthFail}, {"OPENCL_KERNEL PASS Intel A\nOPENCL_KERNEL SKIP Intel B\n", healthInfo}, {"OPENCL_GPU 8086 Intel A\n", healthSkip}} {
		if got := openCLKernelResult(c.out, nil); got.State != c.want {
			t.Fatal(got)
		}
	}
}
