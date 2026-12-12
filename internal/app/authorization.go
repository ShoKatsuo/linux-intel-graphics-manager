package app

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const adminAction = "org.linuxgraphicsassistant.prepare"

// Include the process start time and UID to avoid PID-reuse ambiguity.
func polkitSubject(stat string, pid, uid int) (string, error) {
	end := strings.LastIndex(stat, ")")
	if end < 0 {
		return "", errors.New("invalid process stat")
	}
	fields := strings.Fields(stat[end+1:])
	if len(fields) < 20 {
		return "", errors.New("missing process start time")
	}
	start, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil || start == 0 {
		return "", errors.New("invalid process start time")
	}
	return fmt.Sprintf("%d,%d,%d", pid, start, uid), nil
}

var errAdminRequired = errors.New("Se requiere autorización administrativa para instalar. Solicita autorización nuevamente.")

func checkAdmin(interactive bool) error {
	subject, err := polkitSubject(read("/proc/self/stat"), os.Getpid(), os.Getuid())
	if err != nil {
		return err
	}
	args := []string{"--action-id", adminAction, "--process", subject}
	if interactive {
		args = append(args, "--allow-user-interaction")
	}
	_, err = capture("", nil, "/usr/bin/pkcheck", args...)
	return err
}

func (m *Application) setAuthorization(granted bool) {
	status := "Se requiere autorización administrativa para instalar. Solicita autorización nuevamente."
	if granted {
		status = "Autorización administrativa concedida."
	}
	m.mu.Lock()
	m.r.AdminAuthorized = granted
	m.r.AdminStatus = status
	m.mu.Unlock()
	m.log(status)
}

func (m *Application) authorize() error {
	m.setAuthorization(false)
	err := checkAdmin(true)
	m.setAuthorization(err == nil)
	if err != nil {
		return errAdminRequired
	}
	return nil
}

// An initial authorization is necessary but never substitutes for a fresh check.
func (m *Application) requireAuthorization(check func(bool) error) error {
	m.mu.Lock()
	granted := m.r.AdminAuthorized
	m.mu.Unlock()
	if !granted {
		return errAdminRequired
	}
	if err := check(false); err != nil {
		m.setAuthorization(false)
		return errAdminRequired
	}
	return nil
}
