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

func (m *Application) authorize() {
	status := "Autorización administrativa no disponible. Puedes continuar con operaciones locales."
	if exists("/usr/bin/pkcheck") {
		subject, err := polkitSubject(read("/proc/self/stat"), os.Getpid(), os.Getuid())
		if err == nil {
			_, err = capture("", nil, "/usr/bin/pkcheck", "--action-id", adminAction, "--process", subject, "--allow-user-interaction")
			if err == nil {
				status = "Autenticación administrativa completada. Las operaciones privilegiadas requieren su propia autorización."
			} else {
				status = "Autenticación cancelada o no disponible. Puedes continuar con operaciones locales."
			}
		}
	}
	m.mu.Lock()
	m.r.AdminStatus = status
	m.mu.Unlock()
	m.log(status)
}
