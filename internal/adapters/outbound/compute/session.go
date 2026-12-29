package compute

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"graphicsmanager.local/community/internal/domain/maintenance"
)

// A session is authorized by Polkit once. Requests travel only over anonymous
// pipes inherited by the child, and are limited to the existing reviewed actions.
// No credentials, socket, shell or reusable authorization token are stored.
type Session struct {
	mu     sync.Mutex
	input  io.WriteCloser
	output *bufio.Scanner
	reader io.Closer
	done   chan struct{}
	closed bool
}

type sessionReply struct {
	Ready       bool
	Error       string
	Maintenance bool
}

func sessionAction(args []string) bool {
	switch len(args) {
	case 1:
		return args[0] == "install-manager" || args[0] == "refresh-indices" || args[0] == "reboot" || args[0] == "media-build-dependencies" || args[0] == "graphics-build-dependencies"
	case 2:
		return (args[0] == "maintenance" && (args[1] == "open" || args[1] == "close")) || (args[0] == "integration" && args[1] == "enable")
	case 4:
		return args[0] == "apply"
	case 5:
		return globalActivationRequest(args) || mediaActivationRequest(args)
	default:
		return false
	}
}

func serveRequests(in io.Reader, out io.Writer, execute func([]string) error) error {
	enc := json.NewEncoder(out)
	if err := enc.Encode(sessionReply{Ready: true}); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 16384)
	for scanner.Scan() {
		var args []string
		var reply sessionReply
		if err := json.Unmarshal(scanner.Bytes(), &args); err != nil || !sessionAction(args) {
			reply.Error = "invalid session request"
		} else if err := execute(args); err != nil {
			reply.Error = err.Error()
			reply.Maintenance = errors.Is(err, maintenance.ErrRequired)
		}
		if err := enc.Encode(reply); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// ServeSession is called only by the installed, Polkit-authorized helper.
func ServeSession() error {
	uid, err := strconv.ParseUint(os.Getenv("PKEXEC_UID"), 10, 32)
	if os.Geteuid() != 0 || err != nil || uid == 0 {
		return errors.New("administrator authorization required")
	}
	// Reserve stdout for protocol responses. Administrative diagnostics use stderr.
	out := os.Stdout
	os.Stdout = os.Stderr
	defer func() { os.Stdout = out }()
	return serveRequests(os.Stdin, out, Admin)
}

func OpenSession(log func(string)) (*Session, error) {
	c := exec.Command("/usr/bin/pkexec", Helper, "session")
	c.Env = systemEnv()
	for _, k := range []string{"DISPLAY", "XAUTHORITY", "DBUS_SESSION_BUS_ADDRESS"} {
		if v := os.Getenv(k); v != "" {
			c.Env = append(c.Env, k+"="+v)
		}
	}
	input, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, writer, err := os.Pipe()
	if err != nil {
		input.Close()
		return nil, err
	}
	c.Stdout = writer
	c.Stderr = &logWriter{log: log}
	if err = c.Start(); err != nil {
		input.Close()
		output.Close()
		writer.Close()
		return nil, err
	}
	_ = writer.Close()
	s := &Session{input: input, output: bufio.NewScanner(output), reader: output, done: make(chan struct{})}
	s.output.Buffer(make([]byte, 4096), 65536)
	// The protocol uses an owned pipe, independent of exec.Cmd.Wait.
	go func() { _ = c.Wait(); close(s.done) }()
	var reply sessionReply
	if !s.output.Scan() || json.Unmarshal(s.output.Bytes(), &reply) != nil || !reply.Ready {
		s.Close()
		return nil, errors.New("no se pudo iniciar la sesión administrativa")
	}
	return s, nil
}

func (s *Session) Alive() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.alive()
}
func (s *Session) alive() bool {
	if s.closed {
		return false
	}
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}
func (s *Session) Run(args ...string) error {
	if !sessionAction(args) {
		return errors.New("invalid session request")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.alive() {
		return errors.New("sesión administrativa cerrada")
	}
	if err := json.NewEncoder(s.input).Encode(args); err != nil {
		s.close()
		return err
	}
	var reply sessionReply
	if !s.output.Scan() || json.Unmarshal(s.output.Bytes(), &reply) != nil {
		s.close()
		return errors.New("se perdió la sesión administrativa; comprueba el estado del sistema")
	}
	if reply.Maintenance {
		return maintenance.ErrRequired
	}
	if reply.Error != "" {
		return errors.New(reply.Error)
	}
	return nil
}
func (s *Session) close() {
	if !s.closed {
		s.closed = true
		_ = s.input.Close()
		_ = s.reader.Close()
	}
}
func (s *Session) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.close()
	s.mu.Unlock()
	// EOF normally ends the idle privileged child immediately. Never kill an
	// active package transaction if the caller disappears.
	select {
	case <-s.done:
	case <-time.After(2 * time.Second):
	}
}
