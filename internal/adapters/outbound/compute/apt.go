// Package compute adapts the native Debian package manager to the compute use case.
package compute

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	integration "graphicsmanager.local/community/internal/adapters/outbound/integration"
	maintenance "graphicsmanager.local/community/internal/adapters/outbound/maintenance"
	"graphicsmanager.local/community/internal/adapters/outbound/upstream"
	usecase "graphicsmanager.local/community/internal/application/compute"
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/domain/aptplan"
	domain "graphicsmanager.local/community/internal/domain/compute"
	maintdomain "graphicsmanager.local/community/internal/domain/maintenance"
)

const Helper = "/usr/lib/intel-graphics-assistant/compute-admin"
const Probe = "/usr/lib/intel-graphics-assistant/compute-probe"
const native = "repository"
const external = "upstream"
const latest = "upstream-latest"

func isExternal(source string) bool { return source == external || source == latest }

var required = map[string]string{"libze1": catalog.LevelZeroVersion, "libze-intel-gpu1": catalog.ComputeVersion, "intel-opencl-icd": catalog.ComputeVersion}

// Absolute command paths and a fixed environment are mandatory in the privileged adapter.
func systemEnv() []string {
	return []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C", "LANG=C", "DEBIAN_FRONTEND=noninteractive"}
}
func run(ctx context.Context, path string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, path, args...)
	c.Env = systemEnv()
	c.Dir = "/"
	b, e := c.CombinedOutput()
	return string(b), e
}
func AtLeast(a, b string) bool {
	_, e := run(context.Background(), "/usr/bin/dpkg", "--compare-versions", a, "ge", b)
	return e == nil
}
func db(ctx context.Context) map[string]string {
	out, _ := run(ctx, "/usr/bin/dpkg-query", "-W", "-f=${db:Status-Abbrev}\t${Package}\t${Architecture}\t${Version}\n")
	r := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Split(l, "\t")
		if len(f) == 4 && strings.HasPrefix(f[0], "ii") {
			r[f[1]+":"+f[2]] = f[3]
		}
	}
	return r
}
func candidate(ctx context.Context, p string) string {
	o, _ := run(ctx, "/usr/bin/apt-cache", "policy", p+":amd64")
	for _, l := range strings.Split(o, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "Candidate: "); ok && v != "(none)" {
			return v
		}
	}
	return ""
}
func repoTargets(ctx context.Context, installed map[string]string) ([]string, bool) {
	targets := []string{}
	for _, p := range []string{"libze1", "libze-intel-gpu1", "intel-opencl-icd"} {
		v := candidate(ctx, p)
		old := installed[p+":amd64"]
		if old != "" && (v == "" || AtLeast(old, v)) {
			v = old
		}
		if v == "" || !AtLeast(v, required[p]) {
			return nil, false
		}
		targets = append(targets, p+":amd64="+v)
	}
	for _, p := range []string{"intel-igc-core-2", "intel-igc-opencl-2", "intel-ocloc", "libigdgmm12"} {
		old := installed[p+":amd64"]
		v := candidate(ctx, p)
		if old != "" && v != "" && !AtLeast(old, v) {
			targets = append(targets, p+":amd64="+v)
		}
	}
	return targets, true
}
func artifacts() []catalog.Artifact {
	return append(append([]catalog.Artifact{}, catalog.Compute...), catalog.LevelZero)
}
func digestFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, 1<<30))
	if e != nil || n >= 1<<30 {
		return "", errors.New("invalid archive size")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func download(ctx context.Context, a catalog.Artifact, dest string) error {
	client := &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 8 {
			return errors.New("unsafe redirect")
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, "GET", a.URL, nil)
	if e != nil {
		return e
	}
	res, e := client.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("download: HTTP %d", res.StatusCode)
	}
	f, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, 1<<30))
	closeErr := f.Close()
	if e != nil || closeErr != nil || n >= 1<<30 || hex.EncodeToString(h.Sum(nil)) != a.SHA256 {
		return errors.New("archive checksum mismatch: " + a.Name)
	}
	return nil
}
func metadata(ctx context.Context, path string) (aptplan.Change, error) {
	var c aptplan.Change
	for _, f := range []struct {
		key  string
		dest *string
	}{{"Package", &c.Package}, {"Architecture", &c.Arch}, {"Version", &c.New}} {
		cmd := exec.CommandContext(ctx, "/usr/bin/dpkg-deb", "-f", path, f.key)
		cmd.Env = systemEnv()
		cmd.Dir = "/"
		o, e := cmd.Output()
		if e != nil {
			return c, fmt.Errorf("read %s: %w", f.key, e)
		}
		*f.dest = strings.TrimSpace(string(o))
	}
	return c, nil
}
func plan(ctx context.Context, source, dir string, assets ...catalog.Artifact) (domain.Plan, error) {
	if source == external {
		assets = artifacts()
	}
	if source == latest && len(assets) == 0 {
		return domain.Plan{}, errors.New("missing official release assets")
	}
	p := domain.Plan{Source: source}
	installed := db(ctx)
	var args []string
	if source == native {
		var ok bool
		args, ok = repoTargets(ctx, installed)
		if !ok {
			return p, errors.New("repository candidates no longer satisfy the compute reference")
		}
		p.Targets = append([]string{}, args...)
	} else if isExternal(source) {
		p.Hashes = map[string]string{}
		for _, a := range assets {
			path := filepath.Join(dir, a.Name)
			h, e := digestFile(path)
			if e != nil || h != a.SHA256 {
				return p, errors.New("unverified archive: " + a.Name)
			}
			c, e := metadata(ctx, path)
			if e != nil {
				return p, fmt.Errorf("invalid archive metadata: %s: %w", a.Name, e)
			}
			if !archiveMatches(a.Name, c) {
				return p, fmt.Errorf("invalid archive metadata: %s (Package=%q, Version=%q, Architecture=%q)", a.Name, c.Package, c.New, c.Arch)
			}
			c.Old = installed[c.Package+":"+c.Arch]
			if e = domain.Validate([]aptplan.Change{c}, AtLeast); e != nil {
				return p, e
			}
			p.Targets = append(p.Targets, c.Spec(c.New))
			p.Hashes[c.Spec(c.New)] = a.SHA256
			args = append(args, path)
		}
	} else {
		return p, errors.New("invalid compute source")
	}
	simulate := func(reinstall bool) ([]aptplan.Change, error) {
		opts := []string{"-s", "--no-remove", "--no-install-recommends", "-o", "APT::Get::AllowUnauthenticated=false"}
		if reinstall {
			opts = append(opts, "--reinstall")
		}
		opts = append(opts, "install")
		out, e := run(ctx, "/usr/bin/apt-get", append(opts, args...)...)
		if e != nil {
			return nil, fmt.Errorf("APT simulation failed: %s", out)
		}
		return aptplan.Parse(out, installed)
	}
	var e error
	p.Changes, e = simulate(false)
	if e != nil {
		return p, e
	}
	if len(p.Changes) == 0 {
		p.Reinstall = true
		p.Changes, e = simulate(true)
		if e != nil {
			return p, e
		}
	}
	if e = domain.Validate(p.Changes, AtLeast); e != nil {
		return p, e
	}
	return p, nil
}

type Adapter struct {
	Log             func(string)
	ExpectedDevice  string
	ForceReinstall  bool
	AuthorizedApply func(...string) error
}

func (a Adapter) log(s string) {
	if a.Log != nil {
		a.Log(s)
	}
}

// The loader is independent of the compiler/runtime release; keep a newer native loader.
func selectAssets(installed map[string]string, assets []catalog.Artifact) []catalog.Artifact {
	var result []catalog.Artifact
	for _, a := range assets {
		fields := strings.Split(strings.TrimSuffix(a.Name, ".deb"), "_")
		if len(fields) == 3 && fields[0] == "libze1" && installed["libze1:amd64"] != "" && AtLeast(installed["libze1:amd64"], fields[1]) {
			continue
		}
		result = append(result, a)
	}
	return result
}
func bundleNeeded(installed map[string]string, assets []catalog.Artifact) bool {
	for _, asset := range assets {
		fields := strings.Split(strings.TrimSuffix(asset.Name, ".deb"), "_")
		if len(fields) != 3 {
			return true
		}
		old := installed[fields[0]+":"+fields[2]]
		if old == "" || (!AtLeast(old, fields[1]) && !archiveMatches(asset.Name, aptplan.Change{Package: fields[0], Arch: fields[2], New: old})) {
			return true
		}
	}
	return false
}
func (a Adapter) Ready(ctx context.Context) bool {
	if a.ForceReinstall {
		return false
	}
	assets, _, err := upstream.New().ComputeBundle(ctx)
	if err != nil || bundleNeeded(db(ctx), assets) {
		return false
	}
	if targets, ok := repoTargets(ctx, db(ctx)); ok {
		for _, target := range targets {
			key, v, _ := strings.Cut(target, "=")
			if db(ctx)[key] != v {
				return false
			}
		}
	}
	return a.Verify(ctx) == nil
}
func (a Adapter) Verify(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	out, e := run(ctx, Probe)
	a.log(out)
	if e != nil {
		return fmt.Errorf("native Level Zero/OpenCL verification failed: %w", e)
	}
	if a.ExpectedDevice != "" && !hasDevice(out, a.ExpectedDevice) {
		return errors.New("Level Zero did not enumerate the expected Intel GPU")
	}
	return nil
}
func hasDevice(output, id string) bool {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "LEVEL_ZERO_GPU" && fields[1] == "8086:"+strings.TrimPrefix(id, "0x") {
			return true
		}
	}
	return false
}
func (a Adapter) Prepare(ctx context.Context) (usecase.Prepared, error) {
	assets, version, e := upstream.New().ComputeBundle(ctx)
	if e != nil {
		return usecase.Prepared{}, fmt.Errorf("No se pudo preparar la publicación oficial de cómputo: %w", e)
	}
	installed := db(ctx)
	// If all official versions are already installed, allow repair using native packages.
	if !bundleNeeded(installed, assets) {
		if _, ok := repoTargets(ctx, installed); ok {
			p, e := plan(ctx, native, "")
			if e == nil && len(p.Changes) > 0 {
				return usecase.Prepared{Plan: p}, nil
			}
			if e != nil {
				a.log("Native compute plan: " + e.Error())
			} else {
				a.log("Native compute plan is empty; trying verified official release archives.")
			}
		}
	}
	assets = selectAssets(installed, assets)
	// Do not downgrade a newer loader/GmmLib or mix compiler builds silently.
	// The exact selected bundle is passed to the root helper, which resolves it independently.
	a.log("Publicación oficial de cómputo: " + version + " (compatibilidad pendiente de prueba)")
	dir, e := os.MkdirTemp("/tmp", "iga-compute-")
	if e != nil {
		return usecase.Prepared{}, e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	for _, asset := range assets {
		a.log("Verificando " + asset.Name)
		if e = download(ctx, asset, filepath.Join(dir, asset.Name)); e != nil {
			return usecase.Prepared{}, e
		}
	}
	p, e := plan(ctx, latest, dir, assets...)
	if e != nil {
		return usecase.Prepared{}, e
	}
	ok = true
	return usecase.Prepared{Plan: p, Directory: dir}, nil
}
func (a Adapter) Cleanup(p usecase.Prepared) {
	if p.Directory != "" {
		_ = os.RemoveAll(p.Directory)
	}
}
func (a Adapter) Apply(_ context.Context, p usecase.Prepared) error {
	// Do not kill dpkg midway through an installation. The root helper has its own bounded planning context.
	if a.AuthorizedApply != nil {
		a.log("Ejecutando la transacción APT autorizada…")
		return a.AuthorizedApply("apply", p.Plan.Source, p.Plan.Digest(), p.Directory)
	}
	c := exec.Command("/usr/bin/pkexec", Helper, "apply", p.Plan.Source, p.Plan.Digest(), p.Directory)
	c.Env = systemEnv()
	for _, k := range []string{"DISPLAY", "XAUTHORITY", "DBUS_SESSION_BUS_ADDRESS"} {
		if v := os.Getenv(k); v != "" {
			c.Env = append(c.Env, k+"="+v)
		}
	}
	a.log("Ejecutando la transacción APT autorizada…")
	w := &logWriter{log: a.log}
	c.Stdout = w
	c.Stderr = w
	if e := c.Run(); e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && exit.ExitCode() == 126 {
			return usecase.ErrCancelled
		}
		return fmt.Errorf("compute package transaction failed: %w", e)
	}
	return nil
}

type logWriter struct{ log func(string) }

func (w *logWriter) Write(p []byte) (int, error) { w.log(string(p)); return len(p), nil }

var dirPattern = regexp.MustCompile(`^iga-compute-[0-9]+$`)
var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Copy only fixed, hash-pinned artifacts from the invoking user's private staging directory.
// Directory and file descriptors are opened without following symlinks; no root code runs from that directory.
func copyStaged(source, dest string, uid uint32, assets ...catalog.Artifact) error {
	if len(assets) == 0 {
		assets = artifacts()
	}
	if filepath.Dir(source) != "/tmp" || !dirPattern.MatchString(filepath.Base(source)) {
		return errors.New("invalid staging path")
	}
	fd, e := syscall.Open(source, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if e != nil {
		return e
	}
	defer syscall.Close(fd)
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != nil || st.Uid != uid || st.Mode&0077 != 0 {
		return errors.New("invalid staging owner or mode")
	}
	for _, a := range assets {
		f, e := syscall.Openat(fd, a.Name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if e != nil {
			return e
		}
		var info syscall.Stat_t
		e = syscall.Fstat(f, &info)
		if e != nil || info.Uid != uid || info.Mode&syscall.S_IFMT != syscall.S_IFREG || info.Size <= 0 || info.Size >= 1<<30 {
			syscall.Close(f)
			return errors.New("invalid staged file")
		}
		in := os.NewFile(uintptr(f), a.Name)
		out, e := os.OpenFile(filepath.Join(dest, a.Name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if e != nil {
			in.Close()
			return e
		}
		h := sha256.New()
		n, e := io.Copy(io.MultiWriter(out, h), io.LimitReader(in, 1<<30))
		in.Close()
		ce := out.Close()
		if e != nil || ce != nil || n >= 1<<30 || hex.EncodeToString(h.Sum(nil)) != a.SHA256 {
			return errors.New("staged archive verification failed")
		}
	}
	return nil
}

// The APT pre-install hook checks the actual package set before dpkg receives archives.
type transaction struct {
	Changes []aptplan.Change
	Hashes  map[string]string
}

func verifyArchives(ctx context.Context, manifest string, stdin io.Reader) error {
	if filepath.Dir(filepath.Dir(manifest)) != "/tmp" || !dirPattern.MatchString(filepath.Base(filepath.Dir(manifest))) || filepath.Base(manifest) != "transaction.json" {
		return errors.New("invalid transaction manifest")
	}
	i, e := os.Lstat(manifest)
	if e != nil || !i.Mode().IsRegular() || i.Mode().Perm() != 0600 || i.Sys().(*syscall.Stat_t).Uid != 0 {
		return errors.New("invalid transaction manifest ownership")
	}
	data, e := os.ReadFile(manifest)
	if e != nil {
		return e
	}
	var t transaction
	if e = json.Unmarshal(data, &t); e != nil {
		return e
	}
	expected := map[string]aptplan.Change{}
	for _, c := range t.Changes {
		expected[c.Spec(c.New)] = c
	}
	raw, e := io.ReadAll(io.LimitReader(stdin, 1<<20))
	if e != nil || len(raw) >= 1<<20 {
		return errors.New("invalid archive list")
	}
	for _, path := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if !filepath.IsAbs(path) {
			return errors.New("invalid archive path")
		}
		c, e := metadata(ctx, path)
		if e != nil {
			return e
		}
		key := c.Spec(c.New)
		if _, ok := expected[key]; !ok {
			return errors.New("unexpected archive: " + key)
		}
		if h := t.Hashes[key]; h != "" {
			actual, e := digestFile(path)
			if e != nil || actual != h {
				return errors.New("archive hash mismatch")
			}
		}
		delete(expected, key)
	}
	if len(expected) != 0 {
		return errors.New("APT archive list changed")
	}
	return nil
}

func rootSupported() bool {
	b, e := os.ReadFile("/etc/os-release")
	if e != nil || !regexp.MustCompile(`(?m)^ID="?deepin"?$`).Match(b) || !regexp.MustCompile(`(?m)^VERSION_ID="?25(\.[0-9]+)*"?$`).Match(b) {
		return false
	}
	devices, _ := filepath.Glob("/sys/bus/pci/devices/*")
	for _, d := range devices {
		v, _ := os.ReadFile(filepath.Join(d, "vendor"))
		id, _ := os.ReadFile(filepath.Join(d, "device"))
		driver, _ := os.Readlink(filepath.Join(d, "driver"))
		if strings.TrimSpace(string(v)) == "0x8086" && strings.TrimSpace(string(id)) == "0xe20b" && filepath.Base(driver) == "xe" {
			return true
		}
	}
	return false
}

// globalActivationRequest allows only version numbers, a local display and a
// bounded authority path. The installed helper validates the system again.
func globalActivationRequest(args []string) bool {
	if len(args) != 5 || args[0] != "global-activate" {
		return false
	}
	version := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?$`)
	display := regexp.MustCompile(`^:[0-9]+(\.[0-9]+)?$`)
	return version.MatchString(args[1]) && version.MatchString(args[2]) && display.MatchString(args[3]) && len(args[4]) <= 4096 && !strings.ContainsAny(args[4], "\x00\r\n") && (args[4] == "" || filepath.IsAbs(args[4]))
}

func mediaActivationRequest(args []string) bool {
	if len(args) != 5 || args[0] != "global-media-activate" {
		return false
	}
	version := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?$`)
	for _, v := range args[1:] {
		if len(v) > 32 || !version.MatchString(v) {
			return false
		}
	}
	return true
}

// Admin is the only privileged entrypoint; it never accepts arbitrary commands or repositories.
func Admin(args []string) error {
	if os.Geteuid() != 0 {
		return errors.New("administrator authorization required")
	}
	if len(args) == 1 && args[0] == "install-manager" {
		return installPublishedManager()
	}
	if mediaActivationRequest(args) || (len(args) == 1 && args[0] == "global-media-restore") {
		if mediaActivationRequest(args) && !rootSupported() {
			return errors.New("unsupported system")
		}
		uid, err := strconv.ParseUint(os.Getenv("PKEXEC_UID"), 10, 32)
		if err != nil || uid == 0 {
			return errors.New("administrator authorization required")
		}
		unlock, err := recoveryLock()
		if err != nil {
			return err
		}
		defer unlock()
		action := []string{"restore"}
		if mediaActivationRequest(args) {
			action = append([]string{"activate"}, args[1:]...)
		}
		c := exec.Command("/usr/lib/intel-graphics-assistant/global-media", action...)
		c.Env = append(systemEnv(), "PKEXEC_UID="+strconv.FormatUint(uid, 10))
		c.Dir = "/"
		c.Stdout, c.Stderr = os.Stderr, os.Stderr
		return c.Run()
	}
	if globalActivationRequest(args) {
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		uid, err := strconv.ParseUint(os.Getenv("PKEXEC_UID"), 10, 32)
		if err != nil || uid == 0 {
			return errors.New("administrator authorization required")
		}
		unlock, err := recoveryLock()
		if err != nil {
			return err
		}
		defer unlock()
		// Do not terminate a compiling/activating transaction on the generic APT timeout.
		c := exec.Command("/usr/lib/intel-graphics-assistant/global-graphics", append([]string{"activate"}, args[1:]...)...)
		c.Env = append(systemEnv(), "PKEXEC_UID="+strconv.FormatUint(uid, 10))
		c.Dir = "/"
		c.Stdout, c.Stderr = os.Stderr, os.Stderr
		return c.Run()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if len(args) == 2 && args[0] == "maintenance" && (args[1] == "open" || args[1] == "close") {
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		unlock, e := recoveryLock()
		if e != nil {
			return e
		}
		defer unlock()
		versions := map[string]string{}
		for k, v := range db(ctx) {
			p, arch, ok := strings.Cut(k, ":")
			if !ok {
				continue
			}
			c := aptplan.Change{Package: p, Arch: arch, New: v}
			if domain.Validate([]aptplan.Change{c}, AtLeast) == nil || domain.StackAllowed("graphics", c) || domain.StackAllowed("media", c) || domain.StackAllowed("platform", c) {
				versions[k] = v
			}
		}
		return maintenance.Apply(ctx, args[1], versions)
	}
	if len(args) == 2 && args[0] == "integration" {
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		unlock, e := recoveryLock()
		if e != nil {
			return e
		}
		defer unlock()
		switch args[1] {
		case "enable":
			return integration.Enable(ctx)
		case "disable":
			return integration.Disable(ctx)
		case "audit":
			return integration.Audit(ctx)
		case "sync":
			return errors.Join(integration.SyncFlatpak(ctx, true, func(s string) { fmt.Println(s) }), integration.SyncSnap(ctx, func(s string) { fmt.Println(s) }))
		default:
			return errors.New("invalid integration request")
		}
	}
	if len(args) == 2 && args[0] == "verify-archives" {
		return verifyArchives(ctx, args[1], os.Stdin)
	}
	if len(args) == 1 && args[0] == "reboot" {
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		unlock, e := recoveryLock()
		if e != nil {
			return e
		}
		defer unlock()
		if out, e := run(ctx, "/usr/bin/dpkg", "--audit"); e != nil || strings.TrimSpace(out) != "" {
			return errors.New("package manager requires repair before reboot")
		}
		out, e := run(ctx, "/usr/bin/systemctl", "reboot")
		fmt.Print(out)
		return e
	}
	if len(args) == 1 && (args[0] == "media-build-dependencies" || args[0] == "graphics-build-dependencies") {
		graphics := args[0] == "graphics-build-dependencies"
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		unlock, e := recoveryLock()
		if e != nil {
			return e
		}
		defer unlock()
		if out, e := run(ctx, "/usr/bin/dpkg", "--audit"); e != nil || strings.TrimSpace(out) != "" {
			return errors.New("DPKG requires repair")
		}
		args := []string{"--no-remove", "--no-install-recommends", "--assume-yes", "-o", "APT::Get::AllowUnauthenticated=false", "install", "build-essential", "git", "ca-certificates", "cmake", "meson", "ninja-build", "pkg-config", "libdrm-dev", "libx11-dev", "libxext-dev", "libxfixes-dev", "libwayland-dev", "libxcb1-dev", "libxcb-dri3-dev", "libxcb-dri2-0-dev", "libxcb-present-dev", "libxcb-xfixes0-dev", "libgl-dev", "libegl-dev"}
		if !graphics {
			args = append(args, "ffmpeg", "vainfo", "libx11-xcb-dev")
		}
		if graphics {
			args = append(args, "python3-mako", "python3-yaml", "python3-packaging", "python3-ply", "bison", "flex", "libexpat1-dev", "libzstd-dev", "zlib1g-dev", "libelf-dev", "libx11-xcb-dev", "libxshmfence-dev", "libxxf86vm-dev", "libxcb-glx0-dev", "libxcb-randr0-dev", "libxcb-shm0-dev", "libxcb-sync-dev", "libxcb-keysyms1-dev", "libxcb-xkb-dev", "libxrandr-dev", "libxrender-dev", "libxkbcommon-dev", "wayland-protocols", "libglvnd-dev", "spirv-tools", "spirv-headers", "mesa-utils", "vulkan-tools", "glslang-tools")
			// Wayland's EGL backend headers are packaged separately on Debian derivatives.
			if candidate(ctx, "libwayland-egl-backend-dev") != "" {
				args = append(args, "libwayland-egl-backend-dev")
			}
			// Debian-derived distributions often ship versioned LLVM/SPIR-V packages only.
			// Pick a coherent available toolchain; never mix LLVM major versions.
			found := false
			for major := 23; major >= 15; major-- {
				v := strconv.Itoa(major)
				tools := []string{"llvm-" + v + "-dev", "clang-" + v, "libclang-" + v + "-dev", "libclang-cpp" + v + "-dev", "libllvmspirvlib-" + v + "-dev"}
				// Some derivatives use libclang-cpp-<major>-dev instead.
				if candidate(ctx, tools[3]) == "" {
					tools[3] = "libclang-cpp-" + v + "-dev"
				}
				available := true
				for _, pkg := range tools {
					if candidate(ctx, pkg) == "" {
						available = false
						break
					}
				}
				if available {
					args = append(args, tools...)
					for _, clc := range []string{"libclc-" + v + "-dev", "libclc-dev"} {
						if candidate(ctx, clc) != "" {
							args = append(args, clc)
							break
						}
					}
					found = true
					break
				}
			}
			if !found {
				return errors.New("no matching LLVM/Clang/SPIR-V development toolchain in configured repositories")
			}

		}
		before := db(ctx)
		// The only privileged operation in the source workflow is installing these fixed, authenticated APT dependencies.
		c := exec.Command("/usr/bin/apt-get", args...)
		c.Env = systemEnv()
		c.Dir = "/"
		var evidence readOnlyEvidence
		c.Stdout = io.MultiWriter(os.Stdout, &evidence)
		c.Stderr = io.MultiWriter(os.Stderr, &evidence)
		if e := c.Run(); e != nil {
			var fs syscall.Statfs_t
			if evidence.found && syscall.Statfs("/usr", &fs) == nil && fs.Flags&1 != 0 && len(before) > 0 && maps.Equal(before, db(ctx)) {
				if out, auditErr := run(ctx, "/usr/bin/dpkg", "--audit"); auditErr == nil && strings.TrimSpace(out) == "" {
					return maintdomain.ErrRequired
				}
			}
			return fmt.Errorf("source build dependencies: %w", e)
		}
		return nil
	}
	if len(args) == 1 && args[0] == "refresh-indices" {
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		o, e := run(ctx, "/usr/bin/apt-get", "-o", "APT::Update::Error-Mode=any", "update")
		fmt.Print(o)
		return e
	}
	if len(args) == 2 && args[0] == "telemetry" && (args[1] == "enable" || args[1] == "disable") {
		verb := "enable"
		if args[1] == "disable" {
			verb = "disable"
		}
		if _, e := run(ctx, "/usr/bin/systemctl", "daemon-reload"); e != nil {
			return e
		}
		out, e := run(ctx, "/usr/bin/systemctl", verb, "--now", "intel-graphics-telemetry.service")
		fmt.Print(out)
		return e
	}
	if len(args) == 2 && args[0] == "recovery" && (args[1] == "restore" || args[1] == "clean" || args[1] == "inspect") {
		if !rootSupported() {
			return errors.New("unsupported system")
		}
		unlock, e := recoveryLock()
		if e != nil {
			return e
		}
		defer unlock()
		return recoverNative(ctx, args[1])
	}
	if len(args) != 4 || args[0] != "apply" || !hashPattern.MatchString(args[2]) || (args[1] != native && !isExternal(args[1]) && !domain.IsStack(args[1])) {
		return errors.New("invalid administrative request")
	}
	if !rootSupported() {
		return errors.New("automatic native installation not validated for this system")
	}
	// Deepin APT/dpkg support protected /usr. Do not preempt the native transaction.
	if out, e := run(ctx, "/usr/bin/dpkg", "--audit"); e != nil || strings.TrimSpace(out) != "" {
		return errors.New("DPKG requires repair before driver installation")
	}
	dir, e := os.MkdirTemp("/tmp", "iga-compute-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	if e = os.Chmod(dir, 0755); e != nil {
		return e
	}
	var assets []catalog.Artifact
	if args[1] == latest {
		assets, _, e = upstream.New().ComputeBundle(ctx)
		if e != nil {
			return e
		}
		assets = selectAssets(db(ctx), assets)
	} else if args[1] == external {
		assets = artifacts()
	}
	if isExternal(args[1]) {
		uid, e := strconv.ParseUint(os.Getenv("PKEXEC_UID"), 10, 32)
		if e != nil || uid == 0 {
			return errors.New("invalid polkit invoking user")
		}
		if e = copyStaged(args[3], dir, uint32(uid), assets...); e != nil {
			return e
		}
	} else if args[3] != "" {
		return errors.New("unexpected staging directory")
	}
	var p domain.Plan
	if domain.IsStack(args[1]) {
		p, e = stackPlan(ctx, args[1])
	} else {
		p, e = plan(ctx, args[1], dir, assets...)
	}
	if e != nil {
		return e
	}
	if p.Digest() != args[2] {
		return errors.New("APT plan changed after approval; analyze again")
	}
	if len(p.Changes) == 0 {
		return errors.New("empty approved transaction")
	}
	unlock, e := recoveryLock()
	if e != nil {
		return e
	}
	defer unlock()
	if e = backup(ctx, p.Changes); e != nil {
		return e
	}
	if domain.IsStack(args[1]) {
		p, e = stackPlan(ctx, args[1])
	} else {
		p, e = plan(ctx, args[1], dir, assets...)
	}
	if e != nil {
		return e
	}
	if p.Digest() != args[2] {
		return errors.New("APT plan changed during backup")
	}
	t := transaction{Changes: p.Changes, Hashes: map[string]string{}}
	installArgs := []string{}
	if isExternal(p.Source) {
		for _, a := range assets {
			path := filepath.Join(dir, a.Name)
			c, e := metadata(ctx, path)
			if e != nil {
				return e
			}
			t.Hashes[c.Spec(c.New)] = a.SHA256
			installArgs = append(installArgs, path)
		}
	} else {
		installArgs = append(installArgs, p.Targets...)
	}
	var cache string
	if isExternal(p.Source) {
		cache, e = cacheStage(ctx, dir, t.Hashes, installArgs)
		if e != nil {
			return e
		}
		defer os.RemoveAll(cache)
	}
	// Pin every dependency selected by the reviewed plan. Local archive arguments already pin their versions.
	for _, c := range p.Changes {
		if t.Hashes[c.Spec(c.New)] == "" && !contains(installArgs, c.Spec(c.New)) {
			installArgs = append(installArgs, c.Spec(c.New))
		}
	}
	manifest := filepath.Join(dir, "transaction.json")
	data, e := json.Marshal(t)
	if e != nil {
		return e
	}
	if e = os.WriteFile(manifest, data, 0600); e != nil {
		return e
	}
	options := []string{"--no-remove", "--no-install-recommends", "--assume-yes", "-o", "APT::Get::AllowUnauthenticated=false", "-o", "DPkg::Pre-Install-Pkgs::=" + Helper + " verify-archives " + manifest}
	if p.Reinstall {
		options = append(options, "--reinstall")
	}
	options = append(options, "install")
	c := exec.Command("/usr/bin/apt-get", append(options, installArgs...)...)
	c.Env = systemEnv()
	c.Dir = "/"
	before := db(ctx)
	var evidence readOnlyEvidence
	c.Stdout = io.MultiWriter(os.Stdout, &evidence)
	c.Stderr = io.MultiWriter(os.Stderr, &evidence)
	if e = c.Run(); e != nil {
		var fs syscall.Statfs_t
		if evidence.found && syscall.Statfs("/usr", &fs) == nil && fs.Flags&1 != 0 && len(before) > 0 && maps.Equal(before, db(ctx)) {
			if audit, auditErr := run(ctx, "/usr/bin/dpkg", "--audit"); auditErr == nil && strings.TrimSpace(audit) == "" {
				return maintdomain.ErrRequired
			}
		}
		return fmt.Errorf("APT transaction failed; review package state before retrying: %w", e)
	}
	after := db(ctx)
	versions := map[string]string{}
	for _, change := range p.Changes {
		key := change.Package + ":" + change.Arch
		if after[key] != change.New {
			return errors.New("installed version does not match reviewed plan: " + key)
		}
		versions[key] = change.New
	}
	if cache != "" {
		if e = publishVendorCache(cache); e != nil {
			return fmt.Errorf("packages installed but vendor recovery cache could not be published: %w", e)
		}
	}
	return integration.Advance(ctx, versions)
}
func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// Only classify a real, English-language EROFS diagnostic. Keep a bounded tail
// to handle text split across writes; the complete output still reaches the log.
type readOnlyEvidence struct {
	tail  string
	found bool
	mu    sync.Mutex
}

func (w *readOnlyEvidence) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	text := w.tail + strings.ToLower(string(p))
	w.found = w.found || strings.Contains(text, "read-only file system") || strings.Contains(text, "read-only filesystem")
	if len(text) > 128 {
		text = text[len(text)-128:]
	}
	w.tail = text
	return len(p), nil
}
