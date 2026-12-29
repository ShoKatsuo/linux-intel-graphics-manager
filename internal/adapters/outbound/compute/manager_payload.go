package compute

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"graphicsmanager.local/community/internal/release"
)

const managerPackage = "intel-graphics-assistant"
const managerPayloadDir = "/usr/lib/intel-graphics-assistant/payload"
const maxManagerBytes = 100 << 20

// Only the installer-owned payload is accepted; never accept a path or hash from a client.
func openManagerPayload(path string, limit int64) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil {
		st, ok := info.Sys().(*syscall.Stat_t)
		if ok && st.Uid == 0 && info.Mode().IsRegular() && info.Mode().Perm()&022 == 0 && info.Size() > 0 && info.Size() <= limit {
			return f, nil
		}
	}
	f.Close()
	return nil, errors.New("untrusted or invalid manager payload file")
}
func managerDigest(s string) (string, error) {
	s = strings.TrimSpace(s)
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != sha256.Size || s != strings.ToLower(s) {
		return "", errors.New("invalid manager payload checksum")
	}
	return s, nil
}
func copyManagerPayload(w io.Writer, r io.Reader, expected string) error {
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(r, maxManagerBytes+1))
	if err != nil {
		return err
	}
	if n == 0 || n > maxManagerBytes || hex.EncodeToString(h.Sum(nil)) != expected {
		return errors.New("manager payload integrity verification failed")
	}
	return nil
}
func installBundledManager() error {
	debVersion := strings.Replace(release.Version, "-", "~", 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	unlock, err := recoveryLock()
	if err != nil {
		return err
	}
	defer unlock()
	if out, e := run(ctx, "/usr/bin/dpkg", "--audit"); e != nil || strings.TrimSpace(out) != "" {
		return errors.New("DPKG requires repair before installing Graphics Software")
	}
	installed := db(ctx)
	if installed["intel-graphics-installer:amd64"] != debVersion {
		return errors.New("install the matching Graphics Driver Installer first")
	}
	current := installed[managerPackage+":amd64"]
	if current != "" && current != debVersion && AtLeast(current, debVersion) {
		return errors.New("manager downgrade is not permitted")
	}
	fmt.Println("Graphics Software: verifying the bundled package (no network download).")
	manifest, err := openManagerPayload(filepath.Join(managerPayloadDir, "manager.sha256"), 128)
	if err != nil {
		return fmt.Errorf("manager checksum: %w", err)
	}
	data, err := io.ReadAll(manifest)
	manifest.Close()
	if err != nil {
		return err
	}
	expected, err := managerDigest(string(data))
	if err != nil {
		return err
	}
	source, err := openManagerPayload(filepath.Join(managerPayloadDir, "manager.deb"), maxManagerBytes)
	if err != nil {
		return fmt.Errorf("manager payload: %w", err)
	}
	defer source.Close()
	work, err := os.MkdirTemp("/var/tmp", "graphics-manager-install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	path := filepath.Join(work, "manager.deb")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = copyManagerPayload(f, source, expected)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	for field, want := range map[string]string{"Package": managerPackage, "Version": debVersion, "Architecture": "amd64"} {
		out, e := run(ctx, "/usr/bin/dpkg-deb", "-f", path, field)
		if e != nil || strings.TrimSpace(out) != want {
			return fmt.Errorf("unexpected manager package %s", field)
		}
	}
	// Compare the installed executable with the verified archive, without running it as root.
	extracted := filepath.Join(work, "verified")
	if out, e := run(ctx, "/usr/bin/dpkg-deb", "-x", path, extracted); e != nil {
		return fmt.Errorf("manager extraction: %w: %s", e, out)
	}
	want, err := digestFile(filepath.Join(extracted, "usr/bin/intel-graphics-manager"))
	if err != nil {
		return err
	}
	fmt.Printf("Graphics Software: verified; installing %s (previous: %s).\n", debVersion, current)
	if err := applyVerifiedManager(path, run); err != nil {
		return err
	}
	if db(context.Background())[managerPackage+":amd64"] != debVersion {
		return errors.New("manager package was not configured")
	}
	got, err := digestFile("/usr/bin/intel-graphics-manager")
	if err != nil || got != want {
		return errors.New("installed manager executable verification failed")
	}
	fmt.Printf("Graphics Software: installed executable and package verified: %s.\n", release.Version)
	return nil
}

// Use the distribution's package entrypoint, including on immutable systems.
// A read-only mount is not evidence that the package manager cannot install.
// Do not request filesystem maintenance or interrupt a package transaction.
func applyVerifiedManager(path string, execute func(context.Context, string, ...string) (string, error)) error {
	out, err := execute(context.Background(), "/usr/bin/dpkg", "-i", path)
	fmt.Print(out)
	if err != nil {
		return fmt.Errorf("manager package installation: %w: %s", err, strings.TrimSpace(out))
	}
	return nil
}
