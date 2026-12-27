package app

import (
	"strings"
	"testing"
)

func TestApplicationInventoryExactAndDeduplicated(t *testing.T) {
	inventory := map[string]map[string]bool{
		"Linglong": inventoryIDs("ID Name Version\norg.blender Blender 5.3\norg.blender.fake Test\n"),
		"Flatpak":  inventoryIDs("Application ID\norg.mozilla.firefox\norg.blender.Blender\norg.blender.Blender\n"),
		"Snap":     inventoryIDs("Name Version\nvlc 1\nblender-helper 1\n"),
	}
	lookup := func(command string) (string, bool, bool) {
		switch command {
		case "blender":
			return "/home/u/.local/bin/blender", true, false
		case "ffmpeg":
			return "/usr/bin/ffmpeg", true, true
		default:
			return "", false, false
		}
	}
	got := discoverGraphicsApps(inventory, lookup)
	if len(got) != 5 {
		t.Fatalf("unexpected apps: %#v", got)
	}
	for _, a := range got {
		if a.app.name == "Blender" && a.runtime == "Sistema" {
			t.Fatal("wrapper duplicated store installation")
		}
	}
}
func TestNativeAndStoreCanCoexist(t *testing.T) {
	got := discoverGraphicsApps(map[string]map[string]bool{"Flatpak": {"org.blender.Blender": true}}, func(command string) (string, bool, bool) { return "/usr/bin/blender", command == "blender", true })
	if len(got) != 2 {
		t.Fatal(got)
	}
}
func TestOnlyKnownBlenderCommands(t *testing.T) {
	for _, tc := range []struct {
		a    appInstance
		tool string
		ok   bool
	}{
		{appInstance{runtime: "Sistema", id: "/usr/bin/blender", direct: true}, "/usr/bin/blender", true},
		{appInstance{runtime: "Sistema", id: "/home/u/wrapper"}, "", false},
		{appInstance{runtime: "Linglong", id: "org.blender"}, "ll-cli", true},
		{appInstance{runtime: "Linglong", id: "org.blender.Blender"}, "", false},
		{appInstance{runtime: "Flatpak", id: "org.blender.Blender"}, "flatpak", true},
		{appInstance{runtime: "Snap", id: "blender"}, "snap", true},
		{appInstance{runtime: "Flatpak", id: "untrusted"}, "", false},
	} {
		tool, args, ok := blenderAppCommand(tc.a)
		if tool != tc.tool || ok != tc.ok {
			t.Fatal(tc, tool, ok)
		}
		if ok && (!strings.Contains(strings.Join(args, " "), "--factory-startup --disable-autoexec --python-exit-code 9") || args[len(args)-1] != blenderOneAPITest) {
			t.Fatal("unsafe or incomplete probe", args)
		}
	}
}

func TestGeneralHealthDoesNotLaunchApplicationChecks(t *testing.T) {
	if got := strings.Join(healthPlan("health-all"), ","); got != "graphics,compute,media,video" {
		t.Fatal(got)
	}
	if got := strings.Join(healthPlan("compatibility"), ","); got != "compatibility" {
		t.Fatal(got)
	}
	if len(healthPlan("unknown")) != 0 {
		t.Fatal("unknown action accepted")
	}
}

func TestFFmpegLocalSuccessDoesNotHideNativeFailure(t *testing.T) {
	native := healthResult(healthFail, "native failed", "native")
	local := healthResult(healthPass, "local passed", "local")
	got := combineFFmpegChecks(native, &local)
	if got.State != healthFail || len(got.Subchecks) != 2 || got.Subchecks[0].State != healthFail || got.Subchecks[1].State != healthPass || got.Detail == native.Detail {
		t.Fatal(got)
	}
	if got := combineFFmpegChecks(local, nil); got.State != healthPass || len(got.Subchecks) != 0 {
		t.Fatal(got)
	}
}
