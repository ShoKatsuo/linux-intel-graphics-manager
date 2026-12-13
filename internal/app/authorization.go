package app

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const adminAction = "org.linuxgraphicsassistant.prepare"
const preparationSession = 60 * time.Minute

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
		status = "Sesión de preparación autorizada. Los cambios del sistema requieren autorización propia."
	}
	m.mu.Lock()
	m.r.AdminAuthorized = granted
	if granted {
		m.preparedUntil = time.Now().Add(preparationSession)
	} else {
		m.preparedUntil = time.Time{}
	}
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

// The preparation session is UI consent only. Every privileged transaction still
// invokes the independently authorized, restricted Polkit helper.
func (m *Application) requireAuthorization(check func(bool) error) error {
	m.mu.Lock()
	granted, until := m.r.AdminAuthorized, m.preparedUntil
	m.mu.Unlock()
	if !granted {
		return errAdminRequired
	}
	if time.Now().Before(until) {
		return nil
	}
	// Renew interactively instead of silently ending a configured installation.
	err := check(false)
	if err != nil {
		err = check(true)
	}
	m.setAuthorization(err == nil)
	if err != nil {
		return errAdminRequired
	}
	return nil
}
