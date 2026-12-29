package compute

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"graphicsmanager.local/community/internal/domain/maintenance"
	"graphicsmanager.local/community/internal/release"
)

const managerRepository = "ShoKatsuo/linux-intel-graphics-manager"
const managerPackage = "intel-graphics-assistant"
const maxManagerBytes = 100 << 20

var managerReleaseVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$`)

type managerAsset struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
	Size   int64  `json:"size"`
}
type managerRelease struct {
	Tag        string         `json:"tag_name"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []managerAsset `json:"assets"`
}

func managerArchiveName(v string) (string, error) {
	if len(v) > 64 || !managerReleaseVersion.MatchString(v) {
		return "", errors.New("invalid release version")
	}
	return managerPackage + "_" + strings.Replace(v, "-", "~", 1) + "_amd64.deb", nil
}
func selectManagerAsset(v string, r managerRelease) (managerAsset, error) {
	name, err := managerArchiveName(v)
	if err != nil {
		return managerAsset{}, err
	}
	if r.Tag != "v"+v || r.Draft || r.Prerelease != strings.Contains(v, "-") {
		return managerAsset{}, errors.New("no matching published release")
	}
	expected := "https://github.com/" + managerRepository + "/releases/download/v" + v + "/" + name
	var selected managerAsset
	for _, a := range r.Assets {
		if a.Name != name {
			continue
		}
		if selected.Name != "" {
			return managerAsset{}, errors.New("ambiguous manager asset")
		}
		d, e := hex.DecodeString(strings.TrimPrefix(a.Digest, "sha256:"))
		if a.State != "uploaded" || a.URL != expected || a.Size <= 0 || a.Size > maxManagerBytes || !strings.HasPrefix(a.Digest, "sha256:") || e != nil || len(d) != sha256.Size {
			return managerAsset{}, errors.New("invalid manager release asset")
		}
		selected = a
	}
	if selected.Name == "" {
		return managerAsset{}, errors.New("manager package not published")
	}
	return selected, nil
}
func managerRedirectAllowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}
func managerHTTP() *http.Client {
	return &http.Client{Timeout: 3 * time.Minute, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !managerRedirectAllowed(req.URL) {
			return errors.New("unexpected release redirect")
		}
		return nil
	}}
}
func managerGet(ctx context.Context, c *http.Client, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Linux-Intel-Graphics-Manager")
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("release server: HTTP %d", res.StatusCode)
	}
	return res, nil
}
func verifyManagerDownload(w io.Writer, r io.Reader, a managerAsset) error {
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(r, a.Size+1))
	if err != nil {
		return err
	}
	if n != a.Size || "sha256:"+hex.EncodeToString(h.Sum(nil)) != a.Digest {
		return errors.New("manager package integrity verification failed")
	}
	return nil
}
func installPublishedManager() error {
	v := release.Version
	name, err := managerArchiveName(v)
	if err != nil {
		return err
	}
	debVersion := strings.Replace(v, "-", "~", 1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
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
	var fs syscall.Statfs_t
	if syscall.Statfs("/usr", &fs) == nil && fs.Flags&1 != 0 {
		return maintenance.ErrRequired
	}
	client := managerHTTP()
	defer client.CloseIdleConnections()
	meta, err := managerGet(ctx, client, "https://api.github.com/repos/"+managerRepository+"/releases/tags/v"+v)
	if err != nil {
		return err
	}
	var r managerRelease
	data, err := io.ReadAll(io.LimitReader(meta.Body, 2<<20+1))
	meta.Body.Close()
	if err != nil || len(data) > 2<<20 || json.Unmarshal(data, &r) != nil {
		return errors.New("invalid release metadata")
	}
	a, err := selectManagerAsset(v, r)
	if err != nil {
		return err
	}
	// Never accept a file, URL or checksum supplied by the graphical client.
	work, err := os.MkdirTemp("/var/tmp", "graphics-manager-download-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	path := filepath.Join(work, name)
	res, err := managerGet(ctx, client, a.URL)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		res.Body.Close()
		return err
	}
	err = verifyManagerDownload(f, res.Body, a)
	res.Body.Close()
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
	if out, e := run(ctx, "/usr/bin/dpkg", "--no-act", "--install", path); e != nil {
		return fmt.Errorf("manager installation preflight: %w: %s", e, out)
	}
	fmt.Println("Graphics Software: published package and SHA-256 verified; installing only the manager.")
	// Do not cancel a dpkg transaction halfway through when the download deadline expires.
	out, err := run(context.Background(), "/usr/bin/dpkg", "--install", path)
	fmt.Print(out)
	if err != nil {
		return fmt.Errorf("manager package installation: %w", err)
	}
	if db(context.Background())[managerPackage+":amd64"] != debVersion {
		return errors.New("manager package was not configured")
	}
	return nil
}
