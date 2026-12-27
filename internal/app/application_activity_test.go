package app

import (
	"testing"
)

func TestDRMActivityEvidence(t *testing.T) {
	key, first := parseDRMEngines("drm-driver: xe\ndrm-pdev: 0000:03:00.0\ndrm-client-id: 7\ndrm-engine-render: 20 ns\ndrm-cycles-rcs: 10\ndrm-total-cycles-rcs: 100\n")
	if key == "" || len(first) != 2 {
		t.Fatal(key, first)
	}
	_, second := parseDRMEngines("drm-driver: xe\ndrm-pdev: 0000:03:00.0\ndrm-client-id: 7\ndrm-engine-render: 30 ns\ndrm-cycles-rcs: 50\n")
	a := map[string]drmEngineSample{key: {"/app\x0010\x001", first}}
	b := map[string]drmEngineSample{key: {"/app\x0010\x001", second}}
	got := measuredNativeActivity(a, b)["/app"]
	if got.nanos != 10 || got.cycles != 40 {
		t.Fatal(got)
	}
	b[key] = drmEngineSample{"/app\x0010\x002", second}
	if measuredNativeActivity(a, b)["/app"].active() {
		t.Fatal("PID reuse counted")
	}
	if k, _ := parseDRMEngines("drm-driver: amdgpu\ndrm-client-id: 7\ndrm-pdev: 0000:03:00.0\ndrm-engine-render: 30 ns"); k != "" {
		t.Fatal("non Intel attributed")
	}
}
