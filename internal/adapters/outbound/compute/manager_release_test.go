package compute

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func managerFixture() (managerRelease, managerAsset) {
	v := "2.3.4"
	name, _ := managerArchiveName(v)
	a := managerAsset{Name: name, State: "uploaded", URL: "https://github.com/" + managerRepository + "/releases/download/v" + v + "/" + name, Size: 3, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("deb")))}
	return managerRelease{Tag: "v" + v, Assets: []managerAsset{a}}, a
}
func TestManagerReleaseAsset(t *testing.T) {
	r, a := managerFixture()
	if got, e := selectManagerAsset("2.3.4", r); e != nil || got != a {
		t.Fatal(got, e)
	}
	for name, mutate := range map[string]func(*managerRelease){
		"draft":      func(r *managerRelease) { r.Draft = true },
		"tag":        func(r *managerRelease) { r.Tag = "v2.3.3" },
		"prerelease": func(r *managerRelease) { r.Prerelease = true },
		"url":        func(r *managerRelease) { r.Assets[0].URL = "https://example.invalid/manager.deb" },
		"digest":     func(r *managerRelease) { r.Assets[0].Digest = "" },
		"size":       func(r *managerRelease) { r.Assets[0].Size = maxManagerBytes + 1 },
		"state":      func(r *managerRelease) { r.Assets[0].State = "new" },
		"duplicate":  func(r *managerRelease) { r.Assets = append(r.Assets, r.Assets[0]) },
		"missing":    func(r *managerRelease) { r.Assets = nil },
	} {
		t.Run(name, func(t *testing.T) {
			r, _ := managerFixture()
			mutate(&r)
			if _, e := selectManagerAsset("2.3.4", r); e == nil {
				t.Fatal("accepted invalid release")
			}
		})
	}
	if _, e := managerArchiveName("../../evil"); e == nil {
		t.Fatal("unsafe version")
	}
}
func TestManagerDownloadIntegrity(t *testing.T) {
	_, a := managerFixture()
	var out bytes.Buffer
	if e := verifyManagerDownload(&out, strings.NewReader("deb"), a); e != nil || out.String() != "deb" {
		t.Fatal(e)
	}
	for _, bad := range []string{"bad", "de", "debb"} {
		if e := verifyManagerDownload(&out, strings.NewReader(bad), a); e == nil {
			t.Fatal("accepted", bad)
		}
	}
}
func TestManagerDownloadRedirect(t *testing.T) {
	for _, s := range []string{"https://release-assets.githubusercontent.com/file", "https://github.com/path"} {
		u, _ := url.Parse(s)
		if !managerRedirectAllowed(u) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"http://github.com/path", "https://github.com.evil.invalid/file", "https://a@github.com/file", "https://github.com:444/file", "https://127.0.0.1/file"} {
		u, _ := url.Parse(s)
		if managerRedirectAllowed(u) {
			t.Fatal(s)
		}
	}
	if !sessionAction([]string{"install-manager"}) || sessionAction([]string{"install-manager", "/tmp/untrusted.deb"}) {
		t.Fatal("manager action must not accept inputs")
	}
}
