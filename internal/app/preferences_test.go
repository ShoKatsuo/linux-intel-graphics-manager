package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPreferencesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if got := loadPreferences(dir); !reflect.DeepEqual(got, preferences{Language: "auto", Theme: "auto"}) {
		t.Fatal(got)
	}
	desired := preferences{Language: "qu", Theme: "light", HideMenu: 4, ReduceMotion: true, Tray: true, MuteNotifications: true, UpdateMode: "manual"}
	if err := savePreferences(dir, desired); err != nil {
		t.Fatal(err)
	}
	if got := loadPreferences(dir); !reflect.DeepEqual(got, desired) {
		t.Fatal(got)
	}
	if err := savePreferences(dir, preferences{Language: "unknown", Theme: "light"}); err == nil {
		t.Fatal("invalid language accepted")
	}
	if got := loadPreferences(dir); !reflect.DeepEqual(got, desired) {
		t.Fatal(got)
	}
	if err := os.WriteFile(filepath.Join(dir, "manager-preferences.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadPreferences(dir); !reflect.DeepEqual(got, preferences{Language: "auto", Theme: "auto"}) {
		t.Fatal(got)
	}
}

func TestSavedProfiles(t *testing.T) {
	dir := t.TempDir()
	p := preferences{Language: "es", Theme: "auto", Profiles: []savedProfile{{Name: "Example", Path: "/opt/example/application", Mode: "compute", GPU: "auto"}}}
	if e := savePreferences(dir, p); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(loadPreferences(dir), normalizeProfiles(p)) {
		t.Fatal("profile lost")
	}
	p.Profiles[0].Path = "relative"
	if validPreferences(p) {
		t.Fatal("relative profile accepted")
	}
}
