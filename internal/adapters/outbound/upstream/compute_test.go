package upstream

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type releaseTransport map[string]binaryRelease

func (m releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rel, ok := m[r.URL.Path]
	if !ok {
		return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(""))}, nil
	}
	b, _ := json.Marshal(rel)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
}
func testRelease(repo, tag, body string, names ...string) binaryRelease {
	r := binaryRelease{Tag: tag, Body: body}
	for _, n := range names {
		r.Assets = append(r.Assets, releaseAsset{Name: n, Digest: "sha256:" + strings.Repeat("a", 64), URL: "https://github.com/" + repo + "/releases/download/" + tag + "/" + n})
	}
	return r
}
func TestComputeBundleUsesMatchingCompiler(t *testing.T) {
	runtime := testRelease("intel/compute-runtime", "26.44.40734.8", "intel/intel-graphics-compiler@v2.43.9", "intel-ocloc_26.44.40734.8-0_amd64.deb", "intel-opencl-icd_26.44.40734.8-0_amd64.deb", "libze-intel-gpu1_26.44.40734.8-0_amd64.deb", "libigdgmm12_22.10.2_amd64.deb")
	compiler := testRelease("intel/intel-graphics-compiler", "v2.43.9", "", "intel-igc-core-2_2.43.9+23453_amd64.deb", "intel-igc-opencl-2_2.43.9+23453_amd64.deb")
	loader := testRelease("oneapi-src/level-zero", "v1.36.0", "", "libze1_1.36.0+u22.04_amd64.deb")
	m := releaseTransport{"/repos/intel/compute-runtime/releases/latest": runtime, "/repos/intel/intel-graphics-compiler/releases/tags/v2.43.9": compiler, "/repos/oneapi-src/level-zero/releases/latest": loader}
	r := Releases{Client: &http.Client{Transport: m}}
	a, v, e := r.ComputeBundle(context.Background())
	if e != nil || v != runtime.Tag || len(a) != 7 {
		t.Fatal(a, v, e)
	}
	compiler.Assets[0].Digest = ""
	m["/repos/intel/intel-graphics-compiler/releases/tags/v2.43.9"] = compiler
	if _, _, e = r.ComputeBundle(context.Background()); e == nil {
		t.Fatal("missing digest accepted")
	}
	compiler.Assets[0].Digest = "sha256:" + strings.Repeat("a", 64)
	compiler.Assets[0].URL = "https://example.invalid/package.deb"
	m["/repos/intel/intel-graphics-compiler/releases/tags/v2.43.9"] = compiler
	if _, _, e = r.ComputeBundle(context.Background()); e == nil {
		t.Fatal("foreign URL accepted")
	}
}

func TestRayTracingTag(t *testing.T) {
	for _, tag := range []string{"v1.3.0", "1.2.4", "v1.2.2", "v1.3.0-rc1", "../../invalid"} {
		rel := binaryRelease{Tag: tag}
		r := Releases{Client: &http.Client{Transport: releaseTransport{"/repos/intel/level-zero-raytracing-support/releases/latest": rel}}}
		got, err := r.RayTracingTag(context.Background())
		valid := tag == "v1.3.0" || tag == "1.2.4"
		if valid && (got != tag || err != nil) || !valid && err == nil {
			t.Fatal(tag, got, err)
		}
	}
}
