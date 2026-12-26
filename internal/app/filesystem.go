package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func exists(p string) bool          { _, e := os.Stat(p); return e == nil }
func read(p string) string          { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }
func glob(p string) []string        { x, _ := filepath.Glob(p); return x }
func stamp() string                 { return time.Now().Format("20060102-150405.000000") }
func errf(s string, a ...any) error { return fmt.Errorf(s, a...) }
func baseEnv() []string {
	a := []string{}
	for _, v := range os.Environ() {
		k := strings.SplitN(v, "=", 2)[0]
		switch k {
		case "LC_ALL", "LANG", "LANGUAGE", "LD_LIBRARY_PATH", "LD_PRELOAD", "LD_DEBUG", "LD_DEBUG_OUTPUT", "LD_AUDIT", "LIBRARY_PATH", "LIBVA_DRIVERS_PATH", "LIBVA_DRIVER_NAME", "ZE_ENABLE_ALT_DRIVERS", "ZEL_ALT_DRIVERS", "ZE_AFFINITY_MASK", "ONEAPI_DEVICE_SELECTOR", "SYCL_DEVICE_FILTER", "UR_ADAPTERS_FORCE_LOAD", "OCL_ICD_VENDORS", "VK_DRIVER_FILES", "VK_ICD_FILENAMES", "LIBGL_DRIVERS_PATH", "__GLX_VENDOR_LIBRARY_NAME", "__EGL_VENDOR_LIBRARY_FILENAMES", "LIBGL_ALWAYS_SOFTWARE", "MESA_LOADER_DRIVER_OVERRIDE", "VK_ADD_DRIVER_FILES", "DRI_PRIME", "APT_CONFIG", "PKG_CONFIG_PATH", "PKG_CONFIG_LIBDIR", "CMAKE_PREFIX_PATH", "CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "CMAKE_INCLUDE_PATH", "CFLAGS", "CXXFLAGS", "CPPFLAGS", "LDFLAGS", "DESTDIR":
			continue
		}
		a = append(a, v)
	}
	return append(a, "LC_ALL=C.UTF-8", "LANG=C.UTF-8")
}
func capture(dir string, env []string, cmd string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, cmd, args...)
	c.Dir = dir
	if env == nil {
		env = baseEnv()
	}
	c.Env = env
	b, e := c.CombinedOutput()
	return string(b), e
}
func has(c string) bool { _, e := exec.LookPath(c); return e == nil }
func copyFile(src, dst string, mode os.FileMode) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	o, e := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if e != nil {
		return e
	}
	_, e = io.Copy(o, f)
	c := o.Close()
	if e != nil {
		return e
	}
	return c
}
func hashFile(p string) (string, error) {
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), e
}
func mkdir(p string) error { return os.MkdirAll(p, 0700) }
func safeRoot(p string) bool {
	i, e := os.Lstat(p)
	return os.IsNotExist(e) || (e == nil && i.IsDir() && i.Mode()&os.ModeSymlink == 0)
}
