package hardware

import (
	"encoding/json"
	d "graphicsmanager.local/community/internal/domain/hardware"
	"testing"
	"time"
)

func TestSampleFreshness(t *testing.T) {
	now := time.Now()
	s := MemorySample{now, map[string]d.Memory{"gpu": {Total: 12, Used: 2}, "bad": {Total: 1, Used: 2}}}
	b, _ := json.Marshal(s)
	got := DecodeSample(b, now)
	if got.Devices["gpu"].Used != 2 || len(got.Devices) != 1 {
		t.Fatal(got)
	}
	if len(DecodeSample(b, now.Add(time.Minute)).Devices) != 0 {
		t.Fatal("stale sample")
	}
}
