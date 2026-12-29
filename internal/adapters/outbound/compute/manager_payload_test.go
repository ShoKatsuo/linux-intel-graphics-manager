package compute

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/domain/maintenance"
	"os"
	"path/filepath"
	"reflect"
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

func TestVerifiedManagerUsesNativePackageEntryPoint(t *testing.T) {
	for _, tc := range []struct {
		output  string
		failure error
	}{{"configured", nil}, {"Read-only file system", errors.New("exit status 1")}, {"package lock held", errors.New("exit status 2")}} {
		calls := 0
		err := applyVerifiedManager("/tmp/verified/manager.deb", func(ctx context.Context, cmd string, args ...string) (string, error) {
			calls++
			if cmd != "/usr/bin/dpkg" || !reflect.DeepEqual(args, []string{"-i", "/tmp/verified/manager.deb"}) {
				t.Fatalf("unexpected transaction %s %v", cmd, args)
			}
			if _, ok := ctx.Deadline(); ok {
				t.Fatal("package transaction may not be interrupted by timeout")
			}
			return tc.output, tc.failure
		})
		if calls != 1 || (err != nil) != (tc.failure != nil) || errors.Is(err, maintenance.ErrRequired) {
			t.Fatal(calls, err)
		}
		if err != nil && !strings.Contains(err.Error(), tc.output) {
			t.Fatal("missing package failure details", err)
		}
	}
}
