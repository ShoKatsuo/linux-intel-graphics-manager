package compute

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManagerPayloadIntegrity(t *testing.T) {
	want := fmt.Sprintf("%x", sha256.Sum256([]byte("deb")))
	if got, e := managerDigest(want + "\n"); e != nil || got != want {
		t.Fatal(got, e)
	}
	for _, bad := range []string{"", "xyz", strings.ToUpper(want), want + " other"} {
		if _, e := managerDigest(bad); e == nil {
			t.Fatal("accepted", bad)
		}
	}
	var out bytes.Buffer
	if e := copyManagerPayload(&out, strings.NewReader("deb"), want); e != nil || out.String() != "deb" {
		t.Fatal(e)
	}
	for _, bad := range []string{"bad", "de", "debb", ""} {
		if e := copyManagerPayload(&out, strings.NewReader(bad), want); e == nil {
			t.Fatal("accepted", bad)
		}
	}
	if !sessionAction([]string{"install-manager"}) || sessionAction([]string{"install-manager", "/tmp/untrusted.deb"}) {
		t.Fatal("manager action must not accept inputs")
	}
}
func TestManagerPayloadRejectsSymlinksAndWritableFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	link := filepath.Join(dir, "link")
	if e := os.WriteFile(file, []byte("deb"), 0666); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(file, 0666); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(file, link); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{file, link} {
		if f, e := openManagerPayload(p, 128); e == nil {
			f.Close()
			t.Fatal("accepted", p)
		}
	}
}
