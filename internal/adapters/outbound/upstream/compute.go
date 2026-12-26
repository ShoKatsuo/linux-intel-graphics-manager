package upstream

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"graphicsmanager.local/community/internal/catalog"
	domain "graphicsmanager.local/community/internal/domain/updates"
)

// Resolve only official binary assets belonging to the runtime and its declared compiler.
// GitHub's publisher asset digest is required. Never accept a URL from the UI.
type releaseAsset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
}
type binaryRelease struct {
	Tag        string         `json:"tag_name"`
	Body       string         `json:"body"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []releaseAsset `json:"assets"`
}

var igcRevision = regexp.MustCompile(`intel/intel-graphics-compiler(?:@|/releases/tag/)v([0-9]+\.[0-9]+\.[0-9]+)`)
var gmmName = regexp.MustCompile(`^libigdgmm12_[0-9]+\.[0-9]+\.[0-9]+_amd64\.deb$`)
var digest = regexp.MustCompile(`^sha256:([a-f0-9]{64})$`)

func (r Releases) binary(ctx context.Context, repo, endpoint string) (binaryRelease, error) {
	var result binaryRelease
	data, err := r.get(ctx, "https://api.github.com/repos/"+repo+"/releases/"+endpoint)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	if result.Draft || result.Prerelease {
		return result, fmt.Errorf("%s: nonstable release", repo)
	}
	return result, nil
}
func asset(rel binaryRelease, repo string, match func(string) bool) (catalog.Artifact, error) {
	var result catalog.Artifact
	for _, a := range rel.Assets {
		if !match(a.Name) {
			continue
		}
		expected := "https://github.com/" + repo + "/releases/download/" + rel.Tag + "/" + a.Name
		h := digest.FindStringSubmatch(a.Digest)
		if result.Name != "" || len(h) != 2 || (a.URL != expected && strings.ReplaceAll(a.URL, "%2B", "+") != expected) {
			return catalog.Artifact{}, fmt.Errorf("%s: ambiguous or unverifiable asset %s", repo, a.Name)
		}
		result = catalog.Artifact{Name: a.Name, URL: expected, SHA256: h[1]}
	}
	if result.Name == "" {
		return result, fmt.Errorf("%s: required binary unavailable", repo)
	}
	return result, nil
}
func (r Releases) ComputeBundle(ctx context.Context) ([]catalog.Artifact, string, error) {
	const runtimeRepo = "intel/compute-runtime"
	const compilerRepo = "intel/intel-graphics-compiler"
	rel, err := r.binary(ctx, runtimeRepo, "latest")
	if err != nil {
		return nil, "", err
	}
	if _, ok := domain.Compare(rel.Tag, rel.Tag); !ok {
		return nil, "", fmt.Errorf("invalid compute release")
	}
	if cmp, ok := domain.Compare(rel.Tag, catalog.ComputeVersion); !ok || cmp < 0 {
		return nil, "", fmt.Errorf("compute release below reference")
	}
	match := igcRevision.FindStringSubmatch(rel.Body)
	if len(match) != 2 {
		return nil, "", fmt.Errorf("compute release does not identify its compiler")
	}
	compiler, err := r.binary(ctx, compilerRepo, "tags/v"+match[1])
	if err != nil {
		return nil, "", err
	}
	if compiler.Tag != "v"+match[1] {
		return nil, "", fmt.Errorf("compiler tag mismatch")
	}
	var result []catalog.Artifact
	for _, name := range []string{"intel-ocloc", "intel-opencl-icd", "libze-intel-gpu1"} {
		want := name + "_" + rel.Tag + "-0_amd64.deb"
		a, e := asset(rel, runtimeRepo, func(n string) bool { return n == want })
		if e != nil {
			return nil, "", e
		}
		result = append(result, a)
	}
	a, e := asset(rel, runtimeRepo, gmmName.MatchString)
	if e != nil {
		return nil, "", e
	}
	result = append(result, a)
	for _, name := range []string{"intel-igc-core-2", "intel-igc-opencl-2"} {
		pattern := regexp.MustCompile(`^` + name + `_` + regexp.QuoteMeta(match[1]) + `\+[0-9]+_amd64\.deb$`)
		a, e := asset(compiler, compilerRepo, pattern.MatchString)
		if e != nil {
			return nil, "", e
		}
		result = append(result, a)
	}
	// Use the latest stable loader's older Ubuntu build, if published, rather than
	// blindly using a binary built for the latest Ubuntu release.
	loader, err := r.binary(ctx, "oneapi-src/level-zero", "latest")
	if err != nil {
		return nil, "", err
	}
	loaderVersion := strings.TrimPrefix(loader.Tag, "v")
	if cmp, ok := domain.Compare(loaderVersion, catalog.LevelZeroVersion); !ok || cmp < 0 {
		return nil, "", fmt.Errorf("invalid Level Zero loader release")
	}
	name := "libze1_" + loaderVersion + "+u22.04_amd64.deb"
	a, err = asset(loader, "oneapi-src/level-zero", func(n string) bool { return n == name })
	if err != nil {
		return nil, "", err
	}
	result = append(result, a)
	return result, rel.Tag, nil
}

// Preserve the exact publisher tag (some releases omit the v prefix).
func (r Releases) RayTracingTag(ctx context.Context) (string, error) {
	rel, err := r.binary(ctx, "intel/level-zero-raytracing-support", "latest")
	if err != nil {
		return "", err
	}
	if !regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(rel.Tag) {
		return "", fmt.Errorf("invalid RTAS release tag")
	}
	if cmp, ok := domain.Compare(strings.TrimPrefix(rel.Tag, "v"), "1.2.3"); !ok || cmp < 0 {
		return "", fmt.Errorf("RTAS release below static TBB reference")
	}
	return rel.Tag, nil
}
