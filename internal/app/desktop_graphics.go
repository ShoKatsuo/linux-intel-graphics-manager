package app

import (
	"bufio"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Desktop metadata is inventory only. Never execute the Exec field or expand a shell command.
type graphicsDesktopRoot struct{ dir, runtime string }
type graphicsDesktop struct {
	id, name, runtime, packageID, executable string
	tryExec, icon, executablePath            string
	categories                               []string
}

func graphicsDesktopRoots(home, dataHome, dataDirs string) []graphicsDesktopRoot {
	if !filepath.IsAbs(dataHome) {
		dataHome = filepath.Join(home, ".local/share")
	}
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	var roots []graphicsDesktopRoot
	seen := map[string]bool{}
	add := func(dir, runtime string) {
		if !filepath.IsAbs(dir) {
			return
		}
		dir = filepath.Clean(dir)
		if seen[dir] {
			return
		}
		seen[dir] = true
		roots = append(roots, graphicsDesktopRoot{dir, runtime})
	}
	add(filepath.Join(dataHome, "applications"), "Sistema")
	for _, d := range filepath.SplitList(dataDirs) {
		if !filepath.IsAbs(d) {
			continue
		}
		add(filepath.Join(d, "applications"), desktopRootRuntime(d))
	}
	add(filepath.Join(home, ".local/share/flatpak/exports/share/applications"), "Flatpak")
	add("/var/lib/flatpak/exports/share/applications", "Flatpak")
	add("/var/lib/snapd/desktop/applications", "Snap")
	add("/var/lib/linglong/entries/share/applications", "Linglong")
	add("/var/lib/linyaps/entries/share/applications", "Linglong")
	return roots
}
func desktopRootRuntime(path string) string {
	switch {
	case strings.Contains(path, "/flatpak/exports/"):
		return "Flatpak"
	case strings.Contains(path, "/snapd/desktop"):
		return "Snap"
	case strings.Contains(path, "/linglong/entries/") || strings.Contains(path, "/linyaps/entries/"):
		return "Linglong"
	default:
		return "Sistema"
	}
}

// Tokenize for identity only. This is deliberately not a shell parser or launcher.
func desktopExecTokens(s string) []string {
	var out []string
	var b strings.Builder
	var quote rune
	escaped := false
	flush := func() {
		if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	for _, r := range s {
		if escaped {
			b.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				b.WriteRune(r)
			}
			continue
		}
		if r == '"' || r == '\'' {
			quote = r
			continue
		}
		if r == ' ' || r == '\t' {
			flush()
			continue
		}
		b.WriteRune(r)
	}
	if quote != 0 || escaped {
		return nil
	}
	flush()
	return out
}
func desktopExecIdentity(value string) (string, string, string) {
	tokens := desktopExecTokens(value)
	if len(tokens) == 0 {
		return "", "", ""
	}
	// Recognize simple env assignments, not arbitrary shell programs.
	i := 0
	if filepath.Base(tokens[0]) == "env" {
		i++
		for i < len(tokens) && strings.Contains(tokens[i], "=") && !strings.HasPrefix(tokens[i], "-") {
			i++
		}
	}
	if i >= len(tokens) {
		return "", "", ""
	}
	cmd := filepath.Base(tokens[i])
	args := tokens[i+1:]
	if strings.HasPrefix(tokens[i], "/snap/bin/") {
		return cmd, "Snap", cmd
	}
	switch cmd {
	case "ll-cli", "flatpak", "snap":
		runtime := map[string]string{"ll-cli": "Linglong", "flatpak": "Flatpak", "snap": "Snap"}[cmd]
		if len(args) > 0 && args[0] == "run" {
			for _, a := range args[1:] {
				if a == "--" {
					break
				}
				if strings.HasPrefix(a, "-") {
					continue
				}
				if strings.Contains(a, "/") || strings.HasPrefix(a, "%") {
					break
				}
				return cmd, runtime, a
			}
		}
		return cmd, runtime, ""
	}
	return cmd, "", ""
}

// This path is used only to match an already running process, never to launch
// a program from desktop metadata.
func desktopNativeExecutable(value, runtime string) string {
	if runtime != "Sistema" {
		return ""
	}
	tokens := desktopExecTokens(value)
	if len(tokens) == 0 {
		return ""
	}
	i := 0
	if filepath.Base(tokens[0]) == "env" {
		i++
		for i < len(tokens) && strings.Contains(tokens[i], "=") && !strings.HasPrefix(tokens[i], "-") {
			i++
		}
	}
	if i >= len(tokens) {
		return ""
	}
	path := tokens[i]
	switch filepath.Base(path) {
	case "env", "sh", "bash", "dash", "zsh", "flatpak", "snap", "ll-cli", "electron", "java", "python", "python3", "node", "xdg-open":
		return ""
	}
	if !filepath.IsAbs(path) {
		if strings.Contains(path, "/") {
			return ""
		}
		p, e := exec.LookPath(path)
		if e != nil {
			return ""
		}
		path = p
	}
	real, e := filepath.EvalSymlinks(path)
	if e != nil || !filepath.IsAbs(real) {
		return ""
	}
	return real
}
func parseGraphicsDesktop(r io.Reader, id, runtime string) (graphicsDesktop, bool, bool) {
	// hidden is returned separately so higher-priority entries mask system entries.
	scanner := bufio.NewScanner(io.LimitReader(r, 256*1024))
	section := false
	fields := map[string]string{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			section = line == "[Desktop Entry]"
			continue
		}
		if !section || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok {
			fields[k] = v
		}
	}
	if scanner.Err() != nil {
		return graphicsDesktop{}, false, false
	}
	if strings.EqualFold(fields["Hidden"], "true") || strings.EqualFold(fields["NoDisplay"], "true") {
		return graphicsDesktop{}, false, true
	}
	if fields["Type"] != "Application" || fields["Name"] == "" || (fields["Exec"] == "" && fields["DBusActivatable"] != "true") {
		return graphicsDesktop{}, false, false
	}
	cmd, detected, pkg := desktopExecIdentity(fields["Exec"])
	if detected != "" {
		runtime = detected
	}
	if fields["X-Flatpak"] != "" {
		runtime = "Flatpak"
		pkg = fields["X-Flatpak"]
	}
	if fields["X-SnapInstanceName"] != "" {
		runtime = "Snap"
		pkg = fields["X-SnapInstanceName"]
	}
	if runtime != "Sistema" && pkg == "" {
		pkg = strings.TrimSuffix(id, ".desktop")
	}
	return graphicsDesktop{id: id, name: fields["Name"], runtime: runtime, packageID: pkg, executable: cmd, executablePath: desktopNativeExecutable(fields["Exec"], runtime), tryExec: fields["TryExec"], icon: fields["Icon"], categories: strings.Split(fields["Categories"], ";")}, true, false
}
func scanGraphicsDesktops(roots []graphicsDesktopRoot) []graphicsDesktop {
	var out []graphicsDesktop
	seen := map[string]bool{}
	for _, root := range roots {
		// Exported root itself may be a symlink. Follow only that root, not arbitrary directory symlinks.
		dir, err := filepath.EvalSymlinks(root.dir)
		if err != nil {
			continue
		}
		count := 0
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			count++
			if count > 20000 {
				return fs.SkipAll
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".desktop") {
				return nil
			}
			rel, e := filepath.Rel(dir, path)
			if e != nil {
				return nil
			}
			id := strings.ReplaceAll(rel, string(filepath.Separator), "-")
			if seen[id] {
				return nil
			}
			info, e := os.Stat(path)
			if e != nil || !info.Mode().IsRegular() || info.Size() > 256*1024 {
				return nil
			}
			f, e := os.Open(path)
			if e != nil {
				return nil
			}
			app, ok, hidden := parseGraphicsDesktop(f, id, root.runtime)
			f.Close()
			// Honor precedence, including entries explicitly hidden by the user.
			if ok || hidden {
				seen[id] = true
			}
			if ok {
				if app.tryExec != "" && app.runtime == "Sistema" {
					if _, err := exec.LookPath(app.tryExec); err != nil {
						return nil
					}
				}
				out = append(out, app)
			}
			return nil
		})
	}
	return out
}
func graphicsDesktopCandidate(d graphicsDesktop) bool {
	for _, cat := range d.categories {
		switch cat {
		case "Graphics", "2DGraphics", "3DGraphics", "RasterGraphics", "VectorGraphics", "Viewer", "Photography", "Game", "Emulator", "AudioVideo", "Video", "TV", "Player", "Recorder", "WebBrowser", "Office", "IDE", "RemoteAccess", "X-RemoteAccess":
			return true
		}
	}
	return false
}
func knownDesktopApp(d graphicsDesktop) (graphicsApp, bool) {
	keys := []string{strings.TrimSuffix(d.id, ".desktop"), d.executable, d.packageID, d.name}
	// Versioned Toolbox launchers describe the same product as product-info.json.
	name := strings.ToLower(strings.TrimSpace(d.name))
	if d.runtime == "Sistema" && (d.id == "toolbox:AI" ||
		((name == "android studio" || strings.HasPrefix(name, "android studio ")) &&
			(d.executable == "studio" || d.executable == "studio.sh" || d.executable == "android-studio" || strings.HasPrefix(strings.ToLower(d.id), "jetbrains-studio") || strings.HasPrefix(strings.ToLower(d.id), "jetbrains-android-studio")))) {
		keys = append(keys, "Android Studio")
	}
	for _, a := range graphicsApps {
		aliases := append([]string{a.name}, a.native...)
		aliases = append(aliases, a.linglong...)
		aliases = append(aliases, a.flatpak...)
		aliases = append(aliases, a.snap...)
		for _, k := range keys {
			if k == "" {
				continue
			}
			for _, alias := range aliases {
				if strings.EqualFold(k, alias) {
					return a, true
				}
			}
		}
	}
	return graphicsApp{}, false
}
func mergeGraphicsDesktops(apps []appInstance, desktops []graphicsDesktop) []appInstance {
	seen := map[string]bool{}
	key := func(runtime, id string) string { return runtime + "\x00" + strings.ToLower(id) }
	for _, a := range apps {
		seen[key(a.runtime, a.app.name)] = true
		seen[key(a.runtime, a.id)] = true
	}
	for _, d := range desktops {
		a, known := knownDesktopApp(d)
		if !known && !graphicsDesktopCandidate(d) {
			continue
		}
		identity := d.id
		if d.packageID != "" {
			identity = d.packageID
		}
		if seen[key(d.runtime, identity)] || (known && seen[key(d.runtime, a.name)]) || (strings.HasPrefix(d.id, "toolbox:") && seen[key(d.runtime, d.name)]) {
			continue
		}
		if !known {
			a = graphicsApp{name: d.name}
		}
		// Desktop-only discovery never grants permission to execute a probe.
		a.probe = ""
		apps = append(apps, appInstance{a, d.runtime, identity, false})
		seen[key(d.runtime, identity)] = true
		seen[key(d.runtime, a.name)] = true
	}
	return apps
}

// Toolbox registers desktop entries in most installations. Its standard managed
// apps tree is a bounded, read-only fallback for IDEs without a launcher.
func scanToolboxGraphicsApps(root string) []graphicsDesktop {
	if !filepath.IsAbs(root) {
		return nil
	}
	var found []graphicsDesktop
	count := 0
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		count++
		if count > 12000 {
			return fs.SkipAll
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return nil
		}
		if d.IsDir() {
			if rel != "." && strings.Count(rel, string(filepath.Separator)) >= 5 {
				return fs.SkipDir
			}
			switch d.Name() {
			case "lib", "plugins", "jbr", "bin", "help", "system", "cache", "caches":
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() != "product-info.json" || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, e := d.Info()
		if e != nil || !info.Mode().IsRegular() || info.Size() > 256*1024 {
			return nil
		}
		f, e := os.Open(path)
		if e != nil {
			return nil
		}
		defer f.Close()
		var product struct {
			Name   string `json:"name"`
			Code   string `json:"productCode"`
			Icon   string `json:"svgIconPath"`
			Launch []struct {
				Path string `json:"launcherPath"`
			} `json:"launch"`
		}
		if json.NewDecoder(io.LimitReader(f, 256*1024)).Decode(&product) != nil || product.Name == "" || product.Code == "" {
			return nil
		}
		// Validate at least one real local launcher, without running it.
		for _, launch := range product.Launch {
			if launch.Path == "" || filepath.IsAbs(launch.Path) {
				continue
			}
			target := filepath.Join(filepath.Dir(path), launch.Path)
			r, e := filepath.Rel(filepath.Dir(path), target)
			if e != nil || r == ".." || strings.HasPrefix(r, "../") {
				continue
			}
			st, e := os.Stat(target)
			if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 {
				continue
			}
			name := product.Name
			if product.Code == "AI" {
				name = "Android Studio"
			}
			icon := ""
			for _, relIcon := range []string{"bin/studio.png", "bin/idea.png", product.Icon, "bin/studio.svg"} {
				if relIcon == "" || filepath.IsAbs(relIcon) {
					continue
				}
				candidate := filepath.Join(filepath.Dir(path), relIcon)
				if rel, e := filepath.Rel(filepath.Dir(path), candidate); e == nil && rel != ".." && !strings.HasPrefix(rel, "../") && exists(candidate) {
					icon = candidate
					break
				}
			}
			found = append(found, graphicsDesktop{id: "toolbox:" + product.Code, name: name, runtime: "Sistema", executablePath: target, icon: icon, categories: []string{"IDE"}})
			break
		}
		return nil
	})
	return found
}
