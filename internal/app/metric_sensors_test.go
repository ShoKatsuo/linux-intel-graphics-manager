package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEnergyAndTemperature(t *testing.T) {
	n := time.Now()
	if w := wattsFromEnergy(energyReading{1000000, n}, energyReading{51000000, n.Add(time.Second)}); w == nil || *w != 50 {
		t.Fatal(w)
	}
	if wattsFromEnergy(energyReading{10, n}, energyReading{1, n.Add(time.Second)}) != nil {
		t.Fatal("counter reset")
	}
	dir := t.TempDir()
	for k, v := range map[string]string{"temp1_label": "VRAM", "temp1_input": "80000", "temp2_label": "GPU", "temp2_input": "45000"} {
		if e := os.WriteFile(filepath.Join(dir, k), []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if got := gpuTemperature(dir); got == nil || *got != 45 {
		t.Fatal(got)
	}
}
