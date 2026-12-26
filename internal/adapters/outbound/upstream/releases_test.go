package upstream

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRelease(t *testing.T) {
	for _, tc := range []struct{ body, prefix, want string }{{`{"tag_name":"intel-media-26.3.5"}`, "intel-media-", "26.3.5"}, {`{"tag_name":"v1.4.309","prerelease":true}`, "v", ""}, {`{"tag_name":"26.44.40734.8"}`, "", "26.44.40734.8"}, {`{"tag_name":"v1.2.3","draft":true}`, "v", ""}, {`{"tag_name":"v1.2.3-rc1"}`, "v", ""}} {
		got, err := parseRelease([]byte(tc.body), tc.prefix)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Fatal(tc, got, err)
		}
	}
}
func TestMesaArchive(t *testing.T) {
	v, err := parseMesa(`<a href="mesa-26.3.9.tar.xz">x</a><a href="mesa-26.3.10.tar.xz">x</a><a href="mesa-27.0.0-rc1.tar.xz">x</a>`)
	if err != nil || v != "26.3.10" {
		t.Fatal(v, err)
	}
	if _, err := parseMesa("<html>maintenance</html>"); err == nil {
		t.Fatal("invalid archive accepted")
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestLatestWithoutNetwork(t *testing.T) {
	r := Releases{Client: &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://api.github.com/repos/intel/compute-runtime/releases/latest" {
			t.Fatal(req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tag_name":"26.44.40734.8"}`)), Header: make(http.Header)}, nil
	})}}
	v, _, err := r.Latest(context.Background(), "compute")
	if err != nil || v != "26.44.40734.8" {
		t.Fatal(v, err)
	}
	if _, _, err = r.Latest(context.Background(), "unknown"); err == nil {
		t.Fatal("unknown source accepted")
	}
}

func TestTagFallbackOn404(t *testing.T) {
	r := Releases{Client: &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		status, body := 200, ""
		switch req.URL.Path {
		case "/repos/intel/gmmlib/releases/latest":
			status, body = 404, `{"message":"Not Found"}`
		case "/repos/intel/gmmlib/tags":
			body = `[{"name":"intel-gmmlib-22.10.2"},{"name":"intel-gmmlib-22.9.9"},{"name":"intel-gmmlib-99.0.0-rc1"},{"name":"unrelated-100.0.0"},{"name":"intel-gmmlib-22.10.10"}]`
		default:
			t.Fatal(req.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}}
	v, source, err := r.Latest(context.Background(), "gmm")
	if err != nil || v != "22.10.10" || !strings.HasSuffix(source, "/tags") {
		t.Fatal(v, source, err)
	}
}
