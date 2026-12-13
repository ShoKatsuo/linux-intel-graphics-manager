package upstream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	domain "graphicsmanager.local/community/internal/domain/updates"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const mesaArchive = "https://archive.mesa3d.org/"

var projects = map[string]struct{ repo, prefix string }{
	"vulkan": {"KhronosGroup/Vulkan-Loader", "v"}, "compute": {"intel/compute-runtime", ""}, "media": {"intel/media-driver", "intel-media-"}, "igc": {"intel/intel-graphics-compiler", "v"}, "levelzero": {"oneapi-src/level-zero", "v"}, "gmm": {"intel/gmmlib", "intel-gmmlib-"}, "libva": {"intel/libva", ""},
}

type Releases struct{ Client *http.Client }

func New() Releases {
	return Releases{Client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (r Releases) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Linux-Graphics-Assistant")
	req.Header.Set("Accept", "application/vnd.github+json, text/html")
	if r.Client == nil {
		return nil, errors.New("missing HTTP client")
	}
	res, err := r.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("response exceeds limit")
	}
	return data, nil
}
func (r Releases) Latest(ctx context.Context, id string) (string, string, error) {
	if id == "mesa" {
		data, err := r.get(ctx, mesaArchive)
		if err != nil {
			return "", mesaArchive, err
		}
		v, err := parseMesa(string(data))
		return v, mesaArchive, err
	}
	p, ok := projects[id]
	if !ok {
		return "", "", errors.New("unknown source")
	}
	source := "https://github.com/" + p.repo + "/releases"
	data, err := r.get(ctx, "https://api.github.com/repos/"+p.repo+"/releases/latest")
	if err != nil {
		return "", source, err
	}
	v, err := parseRelease(data, p.prefix)
	return v, source, err
}
func parseRelease(data []byte, prefix string) (string, error) {
	var rel struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if json.Unmarshal(data, &rel) != nil || rel.Draft || rel.Prerelease {
		return "", errors.New("invalid stable release")
	}
	v := strings.TrimPrefix(rel.Tag, prefix)
	if _, ok := domain.Compare(v, v); !ok {
		return "", errors.New("unrecognized version")
	}
	return v, nil
}

var archiveVersion = regexp.MustCompile(`href="mesa-([0-9]+\.[0-9]+\.[0-9]+)\.tar\.xz"`)

func parseMesa(data string) (string, error) {
	best := ""
	for _, m := range archiveVersion.FindAllStringSubmatch(data, -1) {
		if cmp, ok := domain.Compare(m[1], best); best == "" || (ok && cmp > 0) {
			best = m[1]
		}
	}
	if best == "" {
		return "", errors.New("no stable Mesa archive")
	}
	return best, nil
}
