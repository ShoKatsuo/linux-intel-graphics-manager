package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type sessionEngine struct {
	busy, total, capacity uint64
	cycles                bool
}
type sessionClient struct {
	pci     string
	owner   string
	engines map[string]sessionEngine
}
type sessionSnapshot struct {
	at      time.Time
	clients map[string]sessionClient
}
type sessionMetric struct{ busiest, render *float64 }

var sessionMetrics = struct {
	sync.Mutex
	last sessionSnapshot
}{}

func parseSessionClient(text string) (string, sessionClient) {
	fields := map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(l, ":")
		if ok {
			fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	driver, pci, id := fields["drm-driver"], fields["drm-pdev"], fields["drm-client-id"]
	if (driver != "xe" && driver != "i915") || pci == "" || id == "" {
		return "", sessionClient{}
	}
	c := sessionClient{pci: pci, engines: map[string]sessionEngine{}}
	for k, v := range fields {
		cycle := strings.HasPrefix(k, "drm-cycles-")
		if !cycle && !strings.HasPrefix(k, "drm-engine-") {
			continue
		}
		name := strings.TrimPrefix(strings.TrimPrefix(k, "drm-cycles-"), "drm-engine-")
		if strings.HasPrefix(name, "capacity-") {
			continue
		}
		p := strings.Fields(v)
		if len(p) == 0 || (!cycle && (len(p) != 2 || p[1] != "ns")) {
			continue
		}
		n, e := strconv.ParseUint(p[0], 10, 64)
		if e != nil {
			continue
		}
		capacity, _ := strconv.ParseUint(fields["drm-engine-capacity-"+name], 10, 64)
		if capacity == 0 {
			capacity = 1
		}
		t, _ := strconv.ParseUint(fields["drm-total-cycles-"+name], 10, 64)
		if cycle && t == 0 {
			continue
		}
		if old, ok := c.engines[name]; ok && old.cycles && !cycle {
			continue
		}
		c.engines[name] = sessionEngine{n, t, capacity, cycle}
	}
	return driver + "/" + pci + "/" + id, c
}
func readSessionSnapshot() sessionSnapshot {
	s := sessionSnapshot{at: time.Now(), clients: map[string]sessionClient{}}
	for _, dir := range glob("/proc/[0-9]*") {
		st, e := os.Stat(dir)
		if e != nil {
			continue
		}
		owner, ok := st.Sys().(*syscall.Stat_t)
		if !ok || owner.Uid != uint32(os.Geteuid()) {
			continue
		}
		for _, fd := range glob(filepath.Join(dir, "fd/*")) {
			target, e := os.Readlink(fd)
			if e != nil || (!strings.HasPrefix(target, "/dev/dri/renderD") && !strings.HasPrefix(target, "/dev/dri/card")) {
				continue
			}
			key, c := parseSessionClient(read(filepath.Join(dir, "fdinfo", filepath.Base(fd))))
			if start := processStart(read(filepath.Join(dir, "stat"))); start != "" {
				c.owner = filepath.Base(dir) + ":" + start
			} else {
				continue
			}
			if key != "" && len(c.engines) > 0 {
				if _, ok := s.clients[key]; !ok {
					s.clients[key] = c
				}
			}
		}
	}
	return s
}
func sessionMetricDelta(old, now sessionSnapshot) map[string]sessionMetric {
	result := map[string]sessionMetric{}
	ns := float64(now.at.Sub(old.at).Nanoseconds())
	if ns < 2e8 || ns > 15e9 {
		return result
	}
	totals := map[string]map[string]float64{}
	invalid := map[string]bool{}
	for k, b := range now.clients {
		a, ok := old.clients[k]
		if !ok || a.pci != b.pci || a.owner != b.owner {
			continue
		}
		for name, n := range b.engines {
			p, ok := a.engines[name]
			if !ok || p.cycles != n.cycles || p.capacity != n.capacity || n.busy < p.busy {
				continue
			}
			den := ns * float64(n.capacity)
			if n.cycles {
				if n.total <= p.total {
					continue
				}
				den = float64(n.total-p.total) * float64(n.capacity)
			}
			if den <= 0 {
				continue
			}
			v := 100 * float64(n.busy-p.busy) / den
			if totals[b.pci] == nil {
				totals[b.pci] = map[string]float64{}
			}
			totals[b.pci][name] += v
			if totals[b.pci][name] > 100 {
				invalid[b.pci+"/"+name] = true
			}
		}
	}
	for pci, engines := range totals {
		m := sessionMetric{}
		for name, v := range engines {
			if invalid[pci+"/"+name] {
				continue
			}
			value := v
			if m.busiest == nil || value > *m.busiest {
				m.busiest = &value
			}
			l := strings.ToLower(name)
			if strings.Contains(l, "render") || strings.Contains(l, "compute") || strings.HasPrefix(l, "rcs") || strings.HasPrefix(l, "ccs") {
				if m.render == nil || value > *m.render {
					m.render = &value
				}
			}
		}
		result[pci] = m
	}
	return result
}
func currentSessionMetrics() map[string]sessionMetric {
	sessionMetrics.Lock()
	defer sessionMetrics.Unlock()
	now := readSessionSnapshot()
	if now.at.Sub(sessionMetrics.last.at) < 200*time.Millisecond {
		return nil
	}
	out := sessionMetricDelta(sessionMetrics.last, now)
	sessionMetrics.last = now
	return out
}

func processStart(stat string) string {
	end := strings.LastIndex(stat, ")")
	if end < 0 {
		return ""
	}
	p := strings.Fields(stat[end+1:])
	if len(p) < 20 {
		return ""
	}
	return p[19]
}
