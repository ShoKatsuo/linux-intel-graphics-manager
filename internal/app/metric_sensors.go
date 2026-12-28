package app

import (
	"math"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type energyReading struct {
	microjoules float64
	at          time.Time
}

var metricEnergy = struct {
	sync.Mutex
	last map[string]energyReading
}{last: map[string]energyReading{}}

func wattsFromEnergy(old, now energyReading) *float64 {
	sec := now.at.Sub(old.at).Seconds()
	if sec < 0.2 || sec > 15 || now.microjoules < old.microjoules {
		return nil
	}
	v := (now.microjoules - old.microjoules) / 1e6 / sec
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}
func energyPower(h string, now time.Time) *float64 {
	// energy1_input is a device energy counter, not a power sensor.
	p := h + "/energy1_input"
	v := numberAt(p)
	if v == nil {
		return nil
	}
	key, e := filepath.EvalSymlinks(p)
	if e != nil {
		return nil
	}
	metricEnergy.Lock()
	defer metricEnergy.Unlock()
	for k, s := range metricEnergy.last {
		if now.Sub(s.at) > 15*time.Second {
			delete(metricEnergy.last, k)
		}
	}
	old := metricEnergy.last[key]
	if !old.at.IsZero() && now.Sub(old.at) < 200*time.Millisecond {
		return nil
	}
	cur := energyReading{*v, now}
	metricEnergy.last[key] = cur
	return wattsFromEnergy(old, cur)
}
func gpuTemperature(h string) *float64 {
	// Prefer an explicitly labelled GPU/core sensor. Never use VRAM or hotspot
	// readings as a core temperature just because they are the first channel.
	for _, p := range glob(h + "/temp*_input") {
		label := strings.ToLower(read(strings.TrimSuffix(p, "_input") + "_label"))
		if label == "gpu" || label == "gpu core" || label == "edge" || label == "gt" || label == "core" {
			if n := scaled(numberAt(p), 1000); n != nil && *n <= 200 {
				return n
			}
		}
	}
	if read(h+"/temp1_label") == "" {
		if n := scaled(numberAt(h+"/temp1_input"), 1000); n != nil && *n <= 200 {
			return n
		}
	}
	return nil
}
func gpuVoltage(h string) *float64 {
	for _, p := range glob(h + "/in*_input") {
		label := strings.ToLower(read(strings.TrimSuffix(p, "_input") + "_label"))
		if label == "gpu" || label == "vccgt" || label == "gt" || label == "vddgfx" {
			if n := scaled(numberAt(p), 1000); n != nil && *n <= 10 {
				return n
			}
		}
	}
	return nil
}
