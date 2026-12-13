package desktop

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type App struct{ Name, Path string }

// DiscoverApps only interprets simple native executable entries. It never runs
// Exec strings, shell wrappers, or desktop-entry substitutions.
func DiscoverApps(home string) []App {
	dirs := []string{filepath.Join(home, ".local/share/applications"), "/usr/local/share/applications", "/usr/share/applications"}
	seen := map[string]bool{}
	out := []App{}
	for _, dir := range dirs {
		files, _ := filepath.Glob(filepath.Join(dir, "*.desktop"))
		for _, path := range files {
			if len(out) >= 200 {
				return out
			}
			if seen[filepath.Base(path)] {
				continue
			}
			seen[filepath.Base(path)] = true
			info, e := os.Stat(path)
			if e != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
				continue
			}
			f, e := os.Open(path)
			if e != nil {
				continue
			}
			a, ok := parseApp(bufio.NewScanner(f))
			f.Close()
			if !ok {
				continue
			}
			resolved, e := exec.LookPath(a.Path)
			if e != nil || !filepath.IsAbs(resolved) {
				continue
			}
			a.Path = resolved
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}
func parseApp(scan *bufio.Scanner) (App, bool) {
	fields := map[string]string{}
	section := false
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if strings.HasPrefix(line, "[") {
			if section {
				break
			}
			section = line == "[Desktop Entry]"
			continue
		}
		if !section {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok {
			fields[k] = v
		}
	}
	if scan.Err() != nil || fields["Type"] != "Application" || fields["Hidden"] == "true" || fields["NoDisplay"] == "true" || fields["Terminal"] == "true" {
		return App{}, false
	}
	name := fields["Name"]
	parts := strings.Fields(fields["Exec"])
	if name == "" || len(name) > 80 || len(parts) == 0 {
		return App{}, false
	}
	path := parts[0]
	// Arguments are intentionally not dropped: entries requiring arguments are not native profiles.
	for _, arg := range parts[1:] {
		if !strings.Contains("|%f|%F|%u|%U|", "|"+arg+"|") {
			return App{}, false
		}
	}
	if strings.ContainsAny(path, "\"'\\%$;|&<>`") || !filepath.IsAbs(path) && strings.Contains(path, "/") {
		return App{}, false
	}
	for _, bad := range []string{"sh", "bash", "dash", "zsh", "env", "sudo", "pkexec", "flatpak", "ll-cli", "snap", "wine", "steam", "python", "python3"} {
		if filepath.Base(path) == bad {
			return App{}, false
		}
	}
	return App{Name: name, Path: path}, true
}
