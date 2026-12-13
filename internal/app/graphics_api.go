package app

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func probeOutput(env []string, tool string, args ...string) string {
	if !has(tool) {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, tool, args...)
	c.Env = env
	out, e := c.Output()
	if e != nil {
		return ""
	}
	return string(out)
}
func parseVulkanAPI(output, id string) string {
	vendor, device, api := "", "", ""
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "GPU") && strings.HasSuffix(line, ":") {
			if strings.EqualFold(vendor, "0x8086") && strings.EqualFold(device, id) {
				return api
			}
			vendor, device, api = "", "", ""
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "vendorID":
			vendor = strings.TrimSpace(value)
		case "deviceID":
			device = strings.TrimSpace(value)
		case "apiVersion":
			api = strings.TrimSpace(value)
		}
	}
	if strings.EqualFold(vendor, "0x8086") && strings.EqualFold(device, id) {
		return api
	}
	return ""
}
func parseOpenGLAPI(output, id string) string {
	matched := false
	version := ""
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Device:") && strings.Contains(strings.ToLower(line), "("+strings.ToLower(id)+")") {
			matched = true
		}
		if strings.HasPrefix(line, "OpenGL core profile version string:") {
			fields := strings.Fields(strings.TrimPrefix(line, "OpenGL core profile version string:"))
			if len(fields) > 0 {
				version = fields[0]
			}
		}
	}
	if matched {
		return version
	}
	return ""
}
func inspectGraphicsAPIs(gs []GPU) {
	if len(gs) == 0 {
		return
	}
	vulkan := probeOutput(baseEnv(), "vulkaninfo", "--summary")
	cl := probeOutput(baseEnv(), "clinfo", "--raw")
	if env, e := localEnv("compute"); e == nil {
		if out := probeOutput(env, "clinfo", "--raw"); out != "" {
			cl = out
		}
	}
	for i := range gs {
		g := &gs[i]
		g.VulkanAPI = parseVulkanAPI(vulkan, g.ID)
		g.OpenCLAPI = parseOpenCLAPI(cl, g.ID)
		if g.PCI != "" {
			env := append(baseEnv(), "DRI_PRIME=pci-"+strings.NewReplacer(":", "_", ".", "_").Replace(g.PCI))
			g.OpenGLAPI = parseOpenGLAPI(probeOutput(env, "glxinfo", "-B"), g.ID)
		}
	}
}

// Only associate OpenCL data with a GPU if the device identifier is present.
func parseOpenCLAPI(output, id string) string {
	names := map[string]bool{}
	versions := map[string]string{}
	for _, l := range strings.Split(output, "\n") {
		for _, property := range []string{"CL_DEVICE_NAME", "CL_DEVICE_VERSION"} {
			key, value, ok := strings.Cut(l, property)
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			if key == "" {
				continue
			}
			if property == "CL_DEVICE_NAME" && strings.Contains(strings.ToLower(value), strings.ToLower(id)) {
				names[key] = true
			}
			f := strings.Fields(value)
			if property == "CL_DEVICE_VERSION" && len(f) >= 2 && f[0] == "OpenCL" {
				versions[key] = f[1]
			}
		}
	}
	for key := range names {
		if versions[key] != "" {
			return versions[key]
		}
	}
	return ""
}
