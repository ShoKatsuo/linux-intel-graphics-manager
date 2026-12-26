package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Keep the configuration diagnostics before the temporary build tree is deleted.
func (m *Application) runBuild(stage, dir string, env []string, cmd string, args ...string) error {
	first := ""
	if err := m.runObserved(dir, env, func(line string) {
		if first == "" && buildFailureLine(line) {
			first = strings.TrimSpace(line)
			if len(first) > 1000 {
				first = first[:1000]
			}
		}
	}, cmd, args...); err != nil {
		if cmd == "meson" && len(args) >= 2 && args[0] == "setup" {
			m.logBuildFile(filepath.Join(args[1], "meson-logs", "meson-log.txt"))
		}
		if cmd == "cmake" {
			for i, arg := range args {
				if arg == "-B" && i+1 < len(args) {
					for _, file := range []string{"CMakeError.log", "CMakeConfigureLog.yaml"} {
						m.logBuildFile(filepath.Join(args[i+1], "CMakeFiles", file))
					}
				}
			}
		}
		action := ""
		if len(args) > 0 {
			action = args[0]
		}
		if first != "" {
			m.log("Primera causa detectada: " + first)
			return fmt.Errorf("%s: %s %s: %s: %w", stage, cmd, action, first, err)
		}
		return fmt.Errorf("%s: %s %s: %w", stage, cmd, action, err)
	}
	return nil
}

func (m *Application) logBuildFile(path string) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	// Bounded diagnostic; full command output is already in the persistent log.
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	const maxLog = 128 * 1024
	offset := max(int64(0), info.Size()-maxLog)
	data := make([]byte, min(info.Size(), int64(maxLog)))
	n, _ := file.ReadAt(data, offset)
	m.log("--- " + path + " ---\n" + strings.TrimSpace(string(data[:n])))
}

var buildFailurePattern = regexp.MustCompile(`(?i)(^\s*error:|:\s*(fatal error|error):|^\s*CMake Error|undefined reference|cannot find -l|killed signal terminated|out of memory|^\s*ninja: error|^\s*fatal:)`)

func buildFailureLine(line string) bool { return buildFailurePattern.MatchString(line) }
