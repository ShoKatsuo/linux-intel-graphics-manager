package app

import "testing"

func TestAssistanceCapabilities(t *testing.T) {
	c := assistanceFor(false, false, true, false, false, true, true, false, false, false, false)
	if c.Native || c.Linglong || c.Global || c.Metrics || c.GlobalTrial || !c.Runtimes {
		t.Fatal(c)
	}
	c = assistanceFor(true, true, false, false, true, true, true, true, true, false, true)
	if !c.Native || !c.Linglong || !c.Global || !c.GlobalTrial || c.GlobalTrialReady || !c.Monitoring {
		t.Fatal(c)
	}
	c = assistanceFor(false, false, false, false, false, false, false, true, true, true, false)
	if c.Global || !c.GlobalActive || !c.GlobalTrialReady {
		t.Fatal(c)
	}
}
