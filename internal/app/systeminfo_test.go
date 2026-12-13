package app

import "testing"

func TestParseSystemInfo(t *testing.T) {
	cpu := "processor : 0\nmodel name : Example CPU\ncache size : 1024 KB\nphysical id : 0\ncore id : 0\n\nprocessor : 1\nphysical id : 0\ncore id : 0\n\nprocessor : 2\nphysical id : 0\ncore id : 1\n"
	got := parseSystemInfo(cpu, "MemTotal: 16777216 kB\n")
	if got.CPU != "Example CPU" || got.Cache != "1024 KB" || got.Threads != 3 || got.Cores != 2 || got.Memory != "16.0 GiB" {
		t.Fatal(got)
	}
	if unknown := parseSystemInfo("", "MemTotal: invalid kB"); unknown.Memory != "" || unknown.Threads != 0 || unknown.Cores != 0 || len(unknown.Batteries) != 0 {
		t.Fatal(unknown)
	}
}
