package app

import (
	"testing"
	"time"
)

func TestSessionMetricsSeparateDevices(t *testing.T) {
	k, a := parseSessionClient("drm-driver: xe\ndrm-pdev: 0000:03:00.0\ndrm-client-id: 2\ndrm-cycles-rcs: 100\ndrm-total-cycles-rcs: 1000\n")
	_, b := parseSessionClient("drm-driver: xe\ndrm-pdev: 0000:03:00.0\ndrm-client-id: 2\ndrm-cycles-rcs: 300\ndrm-total-cycles-rcs: 2000\n")
	a.owner = "10:100"
	b.owner = a.owner
	now := time.Now()
	old := sessionSnapshot{now, map[string]sessionClient{k: a}}
	cur := sessionSnapshot{now.Add(time.Second), map[string]sessionClient{k: b}}
	m := sessionMetricDelta(old, cur)[a.pci]
	if m.busiest == nil || *m.busiest != 20 || m.render == nil || *m.render != 20 {
		t.Fatal(m)
	}
	b.owner = "11:100"
	cur.clients[k] = b
	if len(sessionMetricDelta(old, cur)) != 0 {
		t.Fatal("reused client accepted")
	}
	b.owner = a.owner
	b.engines["rcs"] = sessionEngine{busy: 2000, total: 2000, capacity: 1, cycles: true}
	cur.clients[k] = b
	if r := sessionMetricDelta(old, cur)[a.pci]; r.busiest != nil {
		t.Fatal("invalid percentage")
	}
}
