// Package maintenance implements the documented Deepin Solid maintenance commands.
package maintenance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"

	"graphicsmanager.local/community/internal/domain/maintenance"
)

const directory = "/var/lib/intel-graphics-maintenance"
const stateFile = directory + "/session.json"

type record struct {
	Requested, Boot string
	Versions        map[string]string
}

type Status struct {
	Phase   string
	Changed bool
}

func readOnly() (bool, error) {
	var fs syscall.Statfs_t
	e := syscall.Statfs("/usr", &fs)
	return fs.Flags&1 != 0, e
}
func boot() string {
	b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return strings.TrimSpace(string(b))
}
func deepin() bool {
	b, _ := os.ReadFile("/etc/os-release")
	return regexp.MustCompile(`(?m)^ID="?deepin"?$`).Match(b) && regexp.MustCompile(`(?m)^VERSION_ID="?25(\.[0-9]+)*"?$`).Match(b)
}
func trusted(i os.FileInfo) bool {
	s, ok := i.Sys().(*syscall.Stat_t)
	return ok && s.Uid == 0 && i.Mode().Perm()&0022 == 0
}
func load() (record, error) {
	var r record
	i, e := os.Lstat(directory)
	if os.IsNotExist(e) {
		return r, nil
	}
	if e != nil || !i.IsDir() || !trusted(i) {
		return r, errors.New("unsafe maintenance directory")
	}
	i, e = os.Lstat(stateFile)
	if os.IsNotExist(e) {
		return r, nil
	}
	if e != nil || !i.Mode().IsRegular() || !trusted(i) || i.Size() > 1<<20 {
		return r, errors.New("unsafe maintenance record")
	}
	b, e := os.ReadFile(stateFile)
	if e != nil {
		return r, e
	}
	e = json.Unmarshal(b, &r)
	if e != nil {
		return r, e
	}
	if r.Boot == "" || !strings.Contains("|opening|open|closing|close|", "|"+r.Requested+"|") {
		return r, errors.New("invalid maintenance record")
	}
	return r, nil
}
func save(r record) error {
	if e := os.Mkdir(directory, 0755); e != nil && !os.IsExist(e) {
		return e
	}
	i, e := os.Lstat(directory)
	if e != nil || !i.IsDir() || !trusted(i) {
		return errors.New("unsafe maintenance directory")
	}
	b, e := json.Marshal(r)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(directory, ".session-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(0644); e == nil {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), stateFile)
}
func command(ctx context.Context, path string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, path, args...)
	c.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C", "LANG=C", "DEBIAN_FRONTEND=noninteractive"}
	c.Dir = "/"
	b, e := c.CombinedOutput()
	return string(b), e
}
func tool() string {
	for _, p := range []string{"/usr/bin/deepin-immutable-writable", "/usr/sbin/deepin-immutable-writable"} {
		if i, e := os.Stat(p); e == nil && i.Mode().IsRegular() && trusted(i) && i.Mode().Perm()&0111 != 0 {
			return p
		}
	}
	return ""
}
func StatusNow(installed map[string]string) Status {
	if !deepin() {
		return Status{}
	}
	ro, e := readOnly()
	if e != nil {
		return Status{Phase: "unknown"}
	}
	r, e := load()
	if e != nil {
		return Status{Phase: "unknown"}
	}
	phase := maintenance.Phase(ro, r.Requested, r.Boot, boot())
	if phase == "protected" && tool() == "" {
		phase = "unsupported"
	}
	changed := phase == "restored" && len(r.Versions) == 0
	if phase == "restored" {
		for key, version := range r.Versions {
			if installed[key] != version {
				changed = true
				break
			}
		}
	}
	return Status{Phase: phase, Changed: changed}
}

// Only manage protection that this installer explicitly requested to open.
// The calling administrator holds the existing recovery lock.
func Apply(ctx context.Context, action string, installed map[string]string) error {
	if os.Geteuid() != 0 || !deepin() {
		return errors.New("Deepin 25 maintenance requires administrator authorization")
	}
	path := tool()
	if path == "" {
		return errors.New("Deepin maintenance tool not available")
	}
	ro, e := readOnly()
	if e != nil {
		return e
	}
	r, e := load()
	if e != nil {
		return e
	}
	id := boot()
	if id == "" {
		return errors.New("boot identifier unavailable")
	}
	phase := maintenance.Phase(ro, r.Requested, r.Boot, id)
	switch action {
	case "open":
		if !ro || !(phase == "protected" || phase == "restored" || phase == "open-unverified") {
			return errors.New("maintenance already pending or system already writable")
		}
		r = record{Requested: "opening", Boot: id}
		if e = save(r); e != nil {
			return e
		}
		o, e := command(ctx, path, "enable", "-d", "/usr")
		fmt.Print(o)
		if e != nil {
			return fmt.Errorf("Deepin maintenance request: %w", e)
		}
		r.Requested = "open"
	case "close":
		if r.Requested == "" || phase == "restored" {
			return errors.New("no installer-owned maintenance session")
		}
		if o, e := command(ctx, "/usr/bin/dpkg", "--audit"); e != nil || strings.TrimSpace(o) != "" {
			return errors.New("package manager requires repair before restoring protection")
		}
		r = record{Requested: "closing", Boot: id, Versions: installed}
		if e = save(r); e != nil {
			return e
		}
		o, e := command(ctx, path, "disable")
		fmt.Print(o)
		if e != nil {
			return fmt.Errorf("Deepin protection restoration request: %w", e)
		}
		r.Requested = "close"
	default:
		return errors.New("invalid maintenance action")
	}
	return save(r)
}
