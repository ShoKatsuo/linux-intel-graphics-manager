package app

import (
	"path/filepath"
	"strconv"
	"strings"
)

type SystemInfo struct {
	CPU, Cache, Memory, BaseClock string
	Threads, Cores                int
	Batteries                     []BatteryInfo
}

type BatteryInfo struct {
	Name, Status string
	Percent      int
}

func parseSystemInfo(cpuinfo, meminfo string) SystemInfo {
	var result SystemInfo
	cores := map[string]bool{}
	completeTopology := true
	for _, block := range strings.Split(cpuinfo, "\n\n") {
		fields := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			key, value, ok := strings.Cut(line, ":")
			if ok {
				fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
			}
		}
		if _, ok := fields["processor"]; !ok {
			continue
		}
		result.Threads++
		if result.CPU == "" {
			result.CPU = fields["model name"]
			result.Cache = fields["cache size"]
		}
		if fields["physical id"] != "" && fields["core id"] != "" {
			cores[fields["physical id"]+":"+fields["core id"]] = true
		} else {
			completeTopology = false
		}
	}
	if completeTopology {
		result.Cores = len(cores)
	}
	for _, line := range strings.Split(meminfo, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == "MemTotal:" && fields[2] == "kB" {
			if n, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
				result.Memory = strconv.FormatFloat(float64(n)/1048576, 'f', 1, 64) + " GiB"
			}
		}
	}
	return result
}

func systemInfo() SystemInfo {
	result := parseSystemInfo(read("/proc/cpuinfo"), read("/proc/meminfo"))
	if clock := numberAt("/sys/devices/system/cpu/cpu0/cpufreq/base_frequency"); clock != nil {
		result.BaseClock = strconv.FormatFloat(*clock/1e6, 'f', 2, 64) + " GHz"
	}
	for _, path := range glob("/sys/class/power_supply/*") {
		if read(path+"/type") != "Battery" || read(path+"/scope") == "Device" || read(path+"/present") == "0" {
			continue
		}
		percent, err := strconv.Atoi(read(path + "/capacity"))
		if err != nil || percent < 0 || percent > 100 {
			continue
		}
		result.Batteries = append(result.Batteries, BatteryInfo{filepath.Base(path), read(path + "/status"), percent})
	}
	return result
}
