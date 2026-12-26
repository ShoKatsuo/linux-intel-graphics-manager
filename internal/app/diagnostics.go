package app

import (
	"errors"
	"os"
	"regexp"
	"strings"
)

func (m *Application) graphics() error {
	g, ok := arc()
	if !ok {
		return errors.New("No se encontró Arc B580")
	}
	if dir, version, vk := currentSourceGraphics(); dir != "" {
		return m.verifySourceGraphics(dir, version, vk)
	}
	if has("glxinfo") {
		if e := m.run("", baseEnv(), "timeout", "30", "glxinfo", "-B"); e != nil {
			return e
		}
	} else {
		m.log("OpenGL omitido: glxinfo no disponible")
	}
	t, e := os.MkdirTemp(state, "vulkan-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(t)
	if e = m.run(t, nil, "apt-get", "download", "vulkan-tools:amd64"); e != nil {
		return e
	}
	f := glob(t + "/*.deb")
	if len(f) != 1 {
		return errors.New("Paquete Vulkan no identificado")
	}
	if e = m.run("", nil, "dpkg-deb", "-x", f[0], t+"/root"); e != nil {
		return e
	}
	tool := t + "/root/usr/bin/vulkaninfo"
	env := append(baseEnv(), "DRI_PRIME=pci-"+strings.NewReplacer(":", "_", ".", "_").Replace(g.PCI)+"!")
	if e = m.run("", env, "timeout", "60", tool, "--summary"); e != nil {
		return e
	}
	o, e := capture("", env, "timeout", "60", tool)
	if e != nil {
		return e
	}
	for _, l := range strings.Split(o, "\n") {
		if regexp.MustCompile(`VK_KHR_(ray_query|ray_tracing_pipeline|acceleration_structure)|\b(rayQuery|rayTracingPipeline|accelerationStructure)\s*=`).MatchString(l) {
			m.log(l)
		}
	}
	m.log("Capacidades Vulkan enumeradas, no benchmark de ray tracing.")
	return nil
}
func (m *Application) video() error {
	g, ok := arc()
	if !ok {
		return errors.New("Arc B580 no detectada")
	}
	if !has("ffmpeg") {
		return errors.New("FFmpeg no está instalado")
	}
	env := append(baseEnv(), "LIBVA_DRIVER_NAME=iHD")
	if dir, _ := currentSourceMedia(); dir != "" {
		env = mediaSourceEnv(dir)
	}
	t, e := os.MkdirTemp(state, "video-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(t)
	bad := []string{}
	for _, c := range []string{"h264", "hevc", "av1"} {
		f := t + "/" + c + ".mkv"
		if e = m.run("", env, "timeout", "120", "ffmpeg", "-nostdin", "-hide_banner", "-y", "-vaapi_device", g.Node, "-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=60", "-frames:v", "180", "-vf", "format=nv12,hwupload", "-c:v", c+"_vaapi", f); e != nil {
			bad = append(bad, c+" codificación")
			continue
		}
		if e = m.run("", env, "timeout", "120", "ffmpeg", "-nostdin", "-hide_banner", "-hwaccel", "vaapi", "-hwaccel_device", g.Node, "-hwaccel_output_format", "vaapi", "-i", f, "-vf", "hwdownload,format=nv12", "-f", "null", "-"); e != nil {
			bad = append(bad, c+" decodificación")
		}
	}
	if len(bad) > 0 {
		return errf("Pruebas no completadas: %s", strings.Join(bad, ", "))
	}
	return nil
}
