package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var operationLogName = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}\.[0-9]{6}\.log$`)
var commitID = regexp.MustCompile(`^[a-f0-9]{40,64}$`)

// Keep at most five recent completed operation logs, even on the same day.
// Active operations and the latest two are protected; older logs expire after seven days.
const maxOperationLogs = 5

func pruneOperationLogs(root string, now time.Time) int {
	removed := 0
	if !safeRoot(root) {
		return removed
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return removed
	}
	var files []os.DirEntry
	for _, e := range entries {
		if operationLogName.MatchString(e.Name()) && e.Type().IsRegular() {
			files = append(files, e)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() > files[j].Name() })
	for i, e := range files {
		if i < 2 {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		age := now.Sub(info.ModTime())
		if i < maxOperationLogs && age < 7*24*time.Hour {
			continue
		}
		path := filepath.Join(root, e.Name())
		f, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOFOLLOW, 0)
		if err != nil {
			continue
		}
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			if actual, err := f.Stat(); err == nil && actual.Mode().IsRegular() && os.SameFile(info, actual) {
				if current, err := os.Lstat(path); err == nil && os.SameFile(actual, current) {
					if os.Remove(path) == nil {
						removed++
					}
				}
			}
		}
		_ = f.Close()
	}
	return removed
}

func regularText(p string) string {
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return ""
	}
	return read(p)
}

// Only adopt a historical prefix if its name, validation record and official
// source manifest match the format our installer has produced since alpha.19.
func managedSource(root, name, kind string) bool {
	if !mediaBundleName.MatchString(name) {
		return false
	}
	p := filepath.Join(root, name)
	if !safeRoot(p) || !exists(p) {
		return false
	}
	v := strings.Fields(regularText(filepath.Join(p, ".validated")))
	expected := strings.Split(strings.TrimPrefix(name, "source-"), "-")[0]
	if len(v) == 0 || v[0] != expected {
		return false
	}
	required := []string{"intel/libva", "intel/gmmlib", "intel/media-driver", "intel/libva-utils"}
	if kind == "graphics" {
		required = []string{"https://github.com/KhronosGroup/Vulkan-Headers.git", "https://github.com/KhronosGroup/Vulkan-Loader.git", "https://gitlab.freedesktop.org/mesa/mesa.git"}
		if len(v) != 2 {
			return false
		}
	} else if len(v) != 1 {
		return false
	}
	found := map[string]bool{}
	for _, line := range strings.Split(regularText(filepath.Join(p, ".sources")), "\n") {
		f := strings.Fields(line)
		if len(f) == 3 && commitID.MatchString(f[2]) {
			found[f[0]] = true
		}
	}
	for _, repo := range required {
		if !found[repo] {
			return false
		}
	}
	if kind == "graphics" {
		return exists(p+"/lib/libGLX_mesa.so.0") && exists(p+"/lib/libvulkan.so.1")
	}
	return exists(p+"/lib/dri/iHD_drv_video.so") && exists(p+"/bin/vainfo")
}
func sourceTimestamp(name string) int64 {
	i := strings.LastIndexByte(name, '-')
	if i < 0 {
		return 0
	}
	n, _ := strconv.ParseInt(name[i+1:], 10, 64)
	return n
}

// Running apps may still have the old prefix in their environment or mappings.
// In doubt defer cleanup. No foreign user profiles or symlinks are removed.
func sourceInUse(path string) bool {
	needle := []byte(path + "/")
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil || bytes.Contains(mounts, []byte(path)) {
		return true
	}
	procs, err := os.ReadDir("/proc")
	if err != nil {
		return true
	}
	for _, p := range procs {
		if _, err := strconv.Atoi(p.Name()); err != nil {
			continue
		}
		dir := filepath.Join("/proc", p.Name())
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Uid != uint32(os.Getuid()) {
			continue
		}
		for _, name := range []string{"maps", "environ", "mountinfo"} {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				if os.IsNotExist(err) || !exists(dir) {
					continue
				}
				return true
			}
			if bytes.Contains(b, needle) || bytes.Contains(b, []byte(path+"\x00")) || (name == "mountinfo" && bytes.Contains(b, []byte(path))) {
				return true
			}
		}
		for _, name := range []string{"cwd", "exe"} {
			if target, err := os.Readlink(filepath.Join(dir, name)); err == nil && (target == path || strings.HasPrefix(target, path+"/")) {
				return true
			}
		}
	}
	return false
}
func retainSources(root, kind, previous string, inUse func(string) bool) (int, error) {
	if !safeRoot(root) || !exists(root) {
		return 0, nil
	}
	current := regularText(filepath.Join(root, "source-current"))
	if info, err := os.Lstat(filepath.Join(root, "source-previous")); err == nil && !info.Mode().IsRegular() {
		return 0, fmt.Errorf("puntero anterior no gestionado")
	}
	if !managedSource(root, current, kind) {
		return 0, nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0, err
	}
	var candidates []string
	for _, e := range entries {
		if e.Name() != current && managedSource(root, e.Name(), kind) {
			candidates = append(candidates, e.Name())
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return sourceTimestamp(candidates[i]) > sourceTimestamp(candidates[j]) })
	if !managedSource(root, previous, kind) || previous == current {
		previous = regularText(filepath.Join(root, "source-previous"))
	}
	if !managedSource(root, previous, kind) || previous == current {
		previous = ""
		if len(candidates) > 0 {
			previous = candidates[0]
		}
	}
	if previous == "" {
		return 0, nil
	}
	if err := writeDropIn(filepath.Join(root, "source-previous"), []byte(previous+"\n")); err != nil {
		return 0, err
	}
	removed := 0
	for _, name := range candidates {
		if name == previous {
			continue
		}
		path := filepath.Join(root, name)
		if inUse(path) {
			continue
		}
		if err := os.RemoveAll(path); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
func (m *Application) retainSourceProfiles(root, kind, previous string) {
	n, err := retainSources(root, kind, previous, sourceInUse)
	if err != nil {
		m.log("Retención de " + kind + ": " + err.Error())
	} else if n > 0 {
		m.log(fmt.Sprintf("Retención de %s: %d perfiles obsoletos retirados; actual y anterior conservados.", kind, n))
	}
}

// The old drop-in identifies a bridge previously managed by this application.
// Keep its files for recovery, and retire the earlier backup only after a new
// render succeeds. A running process or mount always prevents removal.
func retainBridge(root, current, previous string) error {
	if !safeRoot(root) {
		return nil
	}
	valid := func(p string) bool {
		return filepath.Dir(p) == root && regexp.MustCompile(`^bundle-[0-9]+$`).MatchString(filepath.Base(p)) && safeRoot(p) && exists(p) && exists(filepath.Join(p, "lib", "libze_loader.so.1"))
	}
	if !valid(current) {
		return nil
	}
	pointer := filepath.Join(root, "bridge-previous")
	if info, err := os.Lstat(pointer); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("puntero anterior no gestionado")
	}
	older := regularText(pointer)
	if !valid(previous) || previous == current {
		return nil
	}
	// Mark only bundles referenced by a validated active or previous configuration.
	for _, p := range []string{current, previous} {
		if err := writeDropIn(filepath.Join(p, ".graphics-managed-bridge"), []byte(filepath.Base(p)+"\n")); err != nil {
			return err
		}
	}
	if err := writeDropIn(pointer, []byte(previous+"\n")); err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		p := filepath.Join(root, entry.Name())
		if p == current || p == previous || !valid(p) {
			continue
		}
		if p != older && regularText(filepath.Join(p, ".graphics-managed-bridge")) != entry.Name() {
			continue
		}
		if sourceInUse(p) {
			continue
		}
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	return nil
}
