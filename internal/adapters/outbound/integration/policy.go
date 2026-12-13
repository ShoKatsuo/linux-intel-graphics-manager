// Package integration implements Debian package accounting and bounded ecosystem integration.
package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	usecase "graphicsmanager.local/community/internal/application/integration"
	domain "graphicsmanager.local/community/internal/domain/integration"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const Root = "/var/lib/intel-graphics-integration"
const timer = "intel-graphics-integration.timer"
const service = "intel-graphics-integration.service"
const linyaps = "/usr/bin/ll-cli"
const mediaID = "org.deepin.driver.media.intel"
const maxState = 1 << 20

type Config struct {
	Baseline    map[string]string
	AutoLinyaps bool
}
type Report struct {
	LastLinyapsAttempt            time.Time
	CheckedAt                     time.Time
	Changes                       []domain.Change
	Linyaps, Flatpak, Snap, Error string
}
type Debian struct{}

func command(ctx context.Context, path string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, path, args...)
	c.Dir = "/"
	c.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C.UTF-8", "LANG=C.UTF-8", "HOME=/root", "DEBIAN_FRONTEND=noninteractive"}
	b, e := c.CombinedOutput()
	return string(b), e
}
func (Debian) Installed(ctx context.Context) (map[string]string, error) {
	o, e := command(ctx, "/usr/bin/dpkg-query", "-W", "-f=${db:Status-Abbrev}\\t${Package}\\t${Architecture}\\t${Version}\\n")
	if e != nil {
		return nil, e
	}
	out := map[string]string{}
	for _, l := range strings.Split(o, "\n") {
		f := strings.Split(l, "\t")
		if len(f) == 4 && strings.HasPrefix(f[0], "ii") {
			out[f[1]+":"+f[2]] = f[3]
		}
	}
	return out, nil
}
func (Debian) CompareVersions(ctx context.Context, a, b string) (int, error) {
	for _, op := range []struct {
		flag string
		n    int
	}{{"eq", 0}, {"lt", -1}, {"gt", 1}} {
		_, e := command(ctx, "/usr/bin/dpkg", "--compare-versions", a, op.flag, b)
		if e == nil {
			return op.n, nil
		}
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 1 {
			return 0, e
		}
	}
	return 0, errors.New("version comparison failed")
}
func safeDirectory(path string) error {
	if e := os.Mkdir(path, 0755); e != nil && !os.IsExist(e) {
		return e
	}
	i, e := os.Lstat(path)
	if e != nil {
		return e
	}
	s, ok := i.Sys().(*syscall.Stat_t)
	if !ok || s.Uid != 0 || !i.IsDir() || i.Mode().Perm()&0022 != 0 {
		return errors.New("unsafe integration directory: " + path)
	}
	return nil
}
func ensureRoot() error {
	if e := safeDirectory(filepath.Dir(Root)); e != nil {
		return e
	}
	return safeDirectory(Root)
}
func readState(name string, value any) error {
	f, e := os.OpenFile(filepath.Join(Root, name), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return e
	}
	defer f.Close()
	i, e := f.Stat()
	if e != nil {
		return e
	}
	s, ok := i.Sys().(*syscall.Stat_t)
	if !ok || s.Uid != 0 || !i.Mode().IsRegular() || i.Mode().Perm()&0022 != 0 || i.Size() > maxState {
		return errors.New("unsafe integration state")
	}
	return json.NewDecoder(f).Decode(value)
}
func writeState(name string, value any, mode os.FileMode) error {
	if e := ensureRoot(); e != nil {
		return e
	}
	b, e := json.Marshal(value)
	if e != nil || len(b) > maxState {
		return errors.New("invalid integration state")
	}
	f, e := os.CreateTemp(Root, ".pending-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(mode); e == nil {
		_, e = f.Write(b)
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(Root, name))
}
func ReadReport() (Report, error) { var r Report; e := readState("report.json", &r); return r, e }
func readConfig() (Config, error) { var c Config; e := readState("config.json", &c); return c, e }
func exists(path string) bool     { _, e := os.Stat(path); return e == nil }
func Enable(ctx context.Context) error {
	// Enrollment is explicit; protect only actual graphics packages, not arbitrary dependencies.
	installed, e := (Debian{}).Installed(ctx)
	if e != nil {
		return e
	}
	baseline := domain.Select(installed)
	if len(baseline) == 0 {
		return errors.New("no native graphics components found")
	}
	keys := []string{}
	for key := range baseline {
		keys = append(keys, strings.TrimSuffix(key, ":all"))
	}
	sort.Strings(keys)
	if o, e := command(ctx, "/usr/bin/apt-mark", append([]string{"manual"}, keys...)...); e != nil {
		return fmt.Errorf("apt-mark: %w: %s", e, o)
	}
	if e = writeState("config.json", Config{baseline, true}, 0600); e != nil {
		return e
	}
	if o, e := command(ctx, "/usr/bin/systemctl", "daemon-reload"); e != nil {
		return fmt.Errorf("systemd: %w: %s", e, o)
	}
	if o, e := command(ctx, "/usr/bin/systemctl", "enable", "--now", timer); e != nil {
		return fmt.Errorf("systemd: %w: %s", e, o)
	}
	return Audit(ctx)
}
func Disable(ctx context.Context) error {
	if o, e := command(ctx, "/usr/bin/systemctl", "disable", "--now", timer); e != nil {
		return fmt.Errorf("systemd: %w: %s", e, o)
	}
	if o, e := command(ctx, "/usr/bin/systemctl", "stop", service); e != nil {
		return fmt.Errorf("systemd: %w: %s", e, o)
	}
	// Keep explicit native package marks. No driver removal.
	for _, name := range []string{"config.json", "report.json"} {
		if e := os.Remove(filepath.Join(Root, name)); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	return nil
}

// Advance only packages from a verified transaction; do not adopt external changes silently.
func Advance(ctx context.Context, versions map[string]string) error {
	c, e := readConfig()
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	installed, e := (Debian{}).Installed(ctx)
	if e != nil {
		return e
	}
	if c.Baseline == nil {
		c.Baseline = map[string]string{}
	}
	var protect []string
	for key, v := range versions {
		if domain.Managed(key) && v != "" && installed[key] == v {
			c.Baseline[key] = v
			protect = append(protect, strings.TrimSuffix(key, ":all"))
		}
	}
	// Preserve new graphics roots after each approved transaction as well as at enrollment.
	if len(protect) > 0 {
		sort.Strings(protect)
		if out, err := command(ctx, "/usr/bin/apt-mark", append([]string{"manual"}, protect...)...); err != nil {
			return fmt.Errorf("could not preserve updated graphics packages: %w: %s", err, out)
		}
	}
	return writeState("config.json", c, 0600)
}
func linyapsCheck(ctx context.Context, repair bool, last time.Time) (string, error) {
	if !exists(linyaps) {
		return "not-installed", nil
	}
	o, e := command(ctx, linyaps, "list", "--type=all")
	if e != nil {
		return "inventory-failed", e
	}
	if domain.HasLinyapsMedia(o) {
		return "present", nil
	}
	if !repair {
		return "missing", nil
	}
	if !last.IsZero() && time.Since(last) < 24*time.Hour {
		return "retry-deferred", nil
	}
	// The official Intel media extension is the only automatic package action.
	// Never run with a user-supplied package name or repository.
	o, e = command(ctx, linyaps, "install", "-y", mediaID)
	if e != nil {
		return "install-failed", fmt.Errorf("Linyaps media installation: %w: %s", e, o)
	}
	o, e = command(ctx, linyaps, "list", "--type=all")
	if e != nil || !domain.HasLinyapsMedia(o) {
		return "not-verified", errors.New("Linyaps media extension not verified")
	}
	return "present", nil
}
func Audit(ctx context.Context) error {
	c, e := readConfig()
	if e != nil {
		return e
	}
	r := Report{CheckedAt: time.Now(), Flatpak: "not-installed", Snap: "not-installed"}
	r.Changes, e = usecase.Check(ctx, Debian{}, c.Baseline)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		r.Error = "Native package inventory failed."
		_ = writeState("report.json", r, 0644)
		return e
	}
	// Avoid modifying isolated runtimes if the approved host stack is missing/downgraded.
	repair := c.AutoLinyaps
	for _, change := range r.Changes {
		if change.State != "newer" {
			repair = false
		}
	}
	previous, _ := ReadReport()
	r.LastLinyapsAttempt = previous.LastLinyapsAttempt
	r.Linyaps, e = linyapsCheck(ctx, repair, previous.LastLinyapsAttempt)
	if r.Linyaps == "install-failed" || r.Linyaps == "not-verified" {
		r.LastLinyapsAttempt = time.Now()
	} else if r.Linyaps == "present" {
		r.LastLinyapsAttempt = time.Time{}
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		r.Error = e.Error()
	}
	if exists(flatpak) {
		r.Flatpak = "native-extension-manager"
	}
	if exists("/usr/bin/snap") {
		r.Snap = "native-provider-manager"
	}
	// Do not expose command logs, home paths, or user application inventories in a public file.
	if r.Linyaps == "retry-deferred" {
		r.Error = "Retry deferred"
	}
	if r.Error != "" {
		r.Error = "A compatibility check failed. See system journal or run diagnostics."
	}
	if w := writeState("report.json", r, 0644); w != nil {
		return w
	}
	return e
}

// Refresh only the installed official Mesa provider snaps; never alter app permissions.
func SyncSnap(ctx context.Context, log func(string)) error {
	const snap = "/usr/bin/snap"
	if !exists(snap) {
		return nil
	}
	o, e := command(ctx, snap, "list")
	if e != nil {
		return fmt.Errorf("Snap inventory: %w", e)
	}
	allowed := map[string]bool{"mesa-core22": true, "mesa-2404": true, "mesa-2604": true}
	names := []string{}
	for _, line := range strings.Split(o, "\n") {
		f := strings.Fields(line)
		if len(f) > 0 && allowed[f[0]] {
			names = append(names, f[0])
		}
	}
	if len(names) == 0 {
		if log != nil {
			log("Snap: no supported Mesa provider installed; snapd manages future declared providers.")
		}
		return nil
	}
	o, e = command(ctx, snap, append([]string{"refresh"}, names...)...)
	if log != nil {
		log(o)
	}
	return e
}
