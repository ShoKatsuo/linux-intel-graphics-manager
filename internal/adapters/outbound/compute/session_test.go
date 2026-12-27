package compute

import (
	"bufio"
	"bytes"
	"encoding/json"
	"graphicsmanager.local/community/internal/domain/maintenance"
	"io"
	"strings"
	"testing"
	"time"
)

func TestSessionRequestAllowlist(t *testing.T) {
	input := strings.Join([]string{`["refresh-indices"]`, `["maintenance","open"]`, `["apply","repository","digest",""]`, `["/bin/sh","-c","id"]`, `["verify-archives","/tmp/a"]`, `["session"]`, `["integration","sync"]`, `["maintenance","bad"]`}, "\n")
	var out bytes.Buffer
	calls := 0
	err := serveRequests(strings.NewReader(input), &out, func(args []string) error {
		calls++
		if args[0] == "apply" {
			return maintenance.ErrRequired
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatal(err, calls)
	}
	dec := json.NewDecoder(&out)
	var r sessionReply
	if dec.Decode(&r) != nil || !r.Ready {
		t.Fatal(r)
	}
	for i := 0; i < 8; i++ {
		r = sessionReply{}
		if dec.Decode(&r) != nil {
			t.Fatal(i)
		}
		if i == 2 && !r.Maintenance {
			t.Fatal(r)
		}
		if i >= 3 && r.Error == "" {
			t.Fatal(i, r)
		}
	}
}
func TestReadOnlyEvidence(t *testing.T) {
	var w readOnlyEvidence
	_, _ = w.Write([]byte("other error\nRead-only file "))
	_, _ = w.Write([]byte("system"))
	if !w.found {
		t.Fatal("split message missed")
	}
	var clean readOnlyEvidence
	_, _ = clean.Write([]byte("dependency error"))
	if clean.found {
		t.Fatal("false positive")
	}
}

func TestSessionClosesOnEOF(t *testing.T) {
	in, writer := io.Pipe()
	reader, out := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer out.Close()
		defer in.Close()
		_ = serveRequests(in, out, func([]string) error { return nil })
	}()
	s := &Session{input: writer, output: bufio.NewScanner(reader), reader: reader, done: done}
	if !s.output.Scan() {
		t.Fatal("missing handshake")
	}
	if err := s.Run("refresh-indices"); err != nil {
		t.Fatal(err)
	}
	if err := s.Run("/bin/sh"); err == nil {
		t.Fatal("shell accepted")
	}
	s.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("session did not exit")
	}
	if s.Alive() {
		t.Fatal("closed session remains active")
	}
}

func TestSourceBuildDependencyAction(t *testing.T) {
	if !sessionAction([]string{"media-build-dependencies"}) {
		t.Fatal("missing fixed action")
	}
	if sessionAction([]string{"media-build-dependencies", "arbitrary-package"}) {
		t.Fatal("unexpected argument accepted")
	}
}

func TestGraphicsBuildAuthorization(t *testing.T) {
	if !sessionAction([]string{"graphics-build-dependencies"}) || sessionAction([]string{"graphics-build-dependencies", "arbitrary-package"}) {
		t.Fatal("graphics dependency allowlist")
	}
}

func TestGlobalActivationSessionAllowlist(t *testing.T) {
	for _, args := range [][]string{
		{"global-activate", "26.3.3", "1.4.372", ":0", "/home/user/.Xauthority"},
		{"global-activate", "26.3.3", "1.4.372", ":1.0", ""},
	} {
		if !sessionAction(args) {
			t.Fatal(args)
		}
	}
	for _, args := range [][]string{
		{"global-activate", "master", "1.4.372", ":0", ""},
		{"global-activate", "26.3.3", "1.4.372", "remote:0", ""},
		{"global-activate", "26.3.3", "1.4.372", ":0", "relative"},
		{"global-activate", "26.3.3", "1.4.372", ":0", "/path\narg"},
		{"global-activate", "26.3.3", "1.4.372", ":0", "", "extra"},
		{"global-restore"}, {"/bin/sh", "-c", "a", "b", "c"},
	} {
		if sessionAction(args) {
			t.Fatal(args)
		}
	}
}

func TestMediaActivationOnlyAcceptsNumericVersions(t *testing.T) {
	if !sessionAction([]string{"global-media-activate", "26.3.5", "2.24.0", "22.10.2", "2.24.0"}) {
		t.Fatal("valid media operation rejected")
	}
	for _, args := range [][]string{
		{"global-media-activate", "master", "2.24.0", "22.10.2", "2.24.0"},
		{"global-media-activate", "26.3.5", "/tmp/evil", "22.10.2", "2.24.0"},
		{"global-media-activate", "26.3.5", "2.24.0", "22.10.2"},
		{"global-media-activate", "26.3.5", "2.24.0", "22.10.2", "2.24.0", "extra"},
	} {
		if sessionAction(args) {
			t.Fatalf("accepted invalid args %v", args)
		}
	}
}
