package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopDiscoveryAcrossEnvironments(t *testing.T) {
	root := t.TempDir()
	user := filepath.Join(root, "user")
	system := filepath.Join(root, "system")
	ll := filepath.Join(root, "ll")
	fp := filepath.Join(root, "fp")
	for _, d := range []string{user, system, ll, fp} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	put := func(dir, id, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, id), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	app := func(name, command, categories string) string {
		return "[Desktop Entry]\nType=Application\nName=" + name + "\nExec=" + command + "\nCategories=" + categories + "\n"
	}
	put(user, "jetbrains-studio.desktop", app("Android Studio", `"/home/u/.local/share/JetBrains/Toolbox/apps/Android Studio/bin/studio" %f`, "Development;IDE;"))
	put(user, "appimage-game.desktop", app("Unknown Game", `"/home/u/Games/Unknown Game.AppImage"`, "Game;"))
	put(user, "bad.desktop", "[Desktop Entry]\nHidden=true\n")
	put(system, "bad.desktop", app("Masked", "masked", "Graphics;"))
	put(system, "hidden.desktop", app("Hidden", "hidden", "Game;")+"NoDisplay=true\n")
	put(system, "utility.desktop", app("Utility", "utility", "Utility;"))
	put(system, "anydesk.desktop", app("AnyDesk", "anydesk", "Network;"))
	put(system, "onlyoffice.desktop", app("ONLYOFFICE Desktop Editors", "desktopeditors %U", "Office;"))
	put(system, "google-chrome.desktop", app("Google Chrome", "google-chrome-stable %U", "Network;WebBrowser;"))
	put(system, "missing.desktop", app("Stale", "stale", "Graphics;")+"TryExec=/definitely-not-present/graphics-manager-test\n")
	put(ll, "org.mozilla.firefox.desktop", app("Firefox", "/usr/bin/ll-cli run org.mozilla.firefox -- /opt/apps/org.mozilla.firefox/files/bin/firefox %U", "Network;WebBrowser;"))
	put(ll, "org.deepin.browser.desktop", app("Deepin Browser", "/usr/bin/ll-cli run org.deepin.browser -- browser", "Network;WebBrowser;"))
	put(ll, "org.blender.desktop", app("Blender", "/usr/bin/ll-cli run org.blender -- blender", "Graphics;3DGraphics;"))
	put(fp, "org.inkscape.Inkscape.desktop", app("Inkscape", "/usr/bin/flatpak run --branch=stable --command=inkscape org.inkscape.Inkscape %F", "Graphics;VectorGraphics;")+"X-Flatpak=org.inkscape.Inkscape\n")
	put(fp, "unknown-editor.desktop", app("Unregistered Editor", "/usr/bin/flatpak run org.unknown.Editor", "Graphics;"))
	desks := scanGraphicsDesktops([]graphicsDesktopRoot{{user, "Sistema"}, {system, "Sistema"}, {ll, "Linglong"}, {fp, "Flatpak"}})
	known := discoverGraphicsApps(map[string]map[string]bool{"Linglong": {"org.blender": true}}, func(cmd string) (string, bool, bool) {
		return "/usr/bin/google-chrome-stable", cmd == "google-chrome-stable", true
	})
	got := mergeGraphicsDesktops(known, desks)
	results := map[string]appInstance{}
	for _, a := range got {
		k := a.app.name + "/" + a.runtime
		if _, ok := results[k]; ok {
			t.Fatal("duplicate", k)
		}
		results[k] = a
	}
	for _, k := range []string{"Android Studio/Sistema", "Unknown Game/Sistema", "AnyDesk/Sistema", "ONLYOFFICE/Sistema", "Google Chrome/Sistema", "Firefox/Linglong", "Deepin Browser/Linglong", "Blender/Linglong", "Inkscape/Flatpak", "Unregistered Editor/Flatpak"} {
		if _, ok := results[k]; !ok {
			t.Errorf("missing %s: %#v", k, results)
		}
	}
	if len(results) != 10 {
		t.Fatalf("unexpected results: %#v", results)
	}
	if results["Blender/Linglong"].app.probe != "blender" {
		t.Fatal("existing approved probe lost")
	}
	if results["Google Chrome/Sistema"].app.probe != "chromium" {
		t.Fatal("registered browser probe lost")
	}
	for k, a := range results {
		if k != "Blender/Linglong" && k != "Google Chrome/Sistema" && a.app.probe != "" {
			t.Fatalf("desktop metadata granted a probe: %s", k)
		}
	}
}
func TestDesktopMetadataDoesNotGrantExecution(t *testing.T) {
	d, ok, _ := parseGraphicsDesktop(strings.NewReader("[Desktop Entry]\nType=Application\nName=Blender\nExec=sh -c \"arbitrary command\"\nCategories=Graphics;\n[Desktop Action Other]\nName=Other\n"), "blender.desktop", "Sistema")
	if !ok || d.name != "Blender" {
		t.Fatal(d)
	}
	got := mergeGraphicsDesktops(nil, []graphicsDesktop{d})
	if len(got) != 1 || got[0].app.probe != "" || got[0].direct {
		t.Fatal(got)
	}
}
func TestDesktopRoots(t *testing.T) {
	got := graphicsDesktopRoots("/home/u", "relative", "/opt/custom/share:/var/lib/linglong/entries/share:relative")
	if got[0].dir != "/home/u/.local/share/applications" {
		t.Fatal(got)
	}
	found := false
	for _, d := range got {
		if d.dir == "/var/lib/linglong/entries/share/applications" && d.runtime == "Linglong" {
			found = true
		}
	}
	if !found {
		t.Fatal(got)
	}
}
func TestFFmpegFailureReason(t *testing.T) {
	for _, tc := range []struct{ out, contains string }{{"Unknown encoder 'h264_vaapi'", "codificador"}, {"Permission denied", "permisos"}, {"Failed to initialise VAAPI connection", "inicializar"}, {"libva.so: cannot open shared object file", "dependencia"}, {"frame=3\nprogress=continue", "No se completó"}} {
		if !strings.Contains(ffmpegFailure(tc.out), tc.contains) {
			t.Fatal(tc)
		}
	}
}

func TestToolboxDiscoveryWithoutDesktopEntry(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "AndroidStudio", "ch-0", "123")
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin/studio"), []byte("never execute"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "product-info.json"), []byte(`{"name":"Android Studio","productCode":"AI","launch":[{"launcherPath":"bin/studio"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	found := scanToolboxGraphicsApps(root)
	if len(found) != 1 || found[0].name != "Android Studio" {
		t.Fatal(found)
	}
	apps := mergeGraphicsDesktops(nil, found)
	if len(apps) != 1 || apps[0].app.probe != "" {
		t.Fatal(apps)
	}
	if got := mergeGraphicsDesktops(apps, found); len(got) != 1 {
		t.Fatal(got)
	}
	if err := os.Remove(filepath.Join(dir, "bin/studio")); err != nil {
		t.Fatal(err)
	}
	if got := scanToolboxGraphicsApps(root); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestVersionedToolboxLauncherDeduplicated(t *testing.T) {
	d := graphicsDesktop{id: "jetbrains-studio-version.desktop", name: "Android Studio Quail 4 2026.1.4 Patch 1", runtime: "Sistema", executable: "studio", categories: []string{"IDE"}}
	tb := graphicsDesktop{id: "toolbox:AI", name: "Android Studio", runtime: "Sistema", categories: []string{"IDE"}}
	for _, ds := range [][]graphicsDesktop{{d, tb}, {tb, d}} {
		got := mergeGraphicsDesktops(nil, ds)
		if len(got) != 1 || got[0].app.name != "Android Studio" || got[0].app.probe != "" {
			t.Fatal(got)
		}
	}
}

func TestChromeAndStudioAcrossRuntimes(t *testing.T) {
	inv := map[string]map[string]bool{"Linglong": {"cn.google.chrome": true, "cn.androidgoogle.studio": true}, "Flatpak": {"com.google.Chrome": true}}
	apps := discoverGraphicsApps(inv, func(cmd string) (string, bool, bool) { return "", false, false })
	apps = mergeGraphicsDesktops(apps, []graphicsDesktop{{id: "google-chrome.desktop", name: "Google Chrome", runtime: "Sistema", executable: "google-chrome-stable"}, {id: "toolbox:AI", name: "Android Studio", runtime: "Sistema", categories: []string{"IDE"}}})
	seen := map[string]string{}
	for _, a := range apps {
		k := a.app.name + "/" + a.runtime
		if _, ok := seen[k]; ok {
			t.Fatal("duplicate", k)
		}
		seen[k] = a.id
	}
	if len(seen) != 5 || seen["Google Chrome/Linglong"] != "cn.google.chrome" || seen["Google Chrome/Flatpak"] != "com.google.Chrome" || seen["Android Studio/Linglong"] != "cn.androidgoogle.studio" || seen["Google Chrome/Sistema"] == "" || seen["Android Studio/Sistema"] == "" {
		t.Fatal(seen)
	}
}
