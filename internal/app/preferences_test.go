package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreferencesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if got := loadPreferences(dir); got != (preferences{Language: "auto", Theme: "auto"}) {
		t.Fatal(got)
	}
	desired := preferences{Language: "qu", Theme: "light", HideMenu: 4, Tray: true, MuteNotifications: true, UpdateMode: "manual"}
	if err := savePreferences(dir, desired); err != nil {
		t.Fatal(err)
	}
	if got := loadPreferences(dir); got != desired {
		t.Fatal(got)
	}
	if err := savePreferences(dir, preferences{Language: "unknown", Theme: "light"}); err == nil {
		t.Fatal("invalid language accepted")
	}
	if got := loadPreferences(dir); got != desired {
		t.Fatal(got)
	}
	if err := os.WriteFile(filepath.Join(dir, "manager-preferences.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadPreferences(dir); got != (preferences{Language: "auto", Theme: "auto"}) {
		t.Fatal(got)
	}
}
