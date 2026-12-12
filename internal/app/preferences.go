package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type preferences struct {
	Language string `json:"language"`
	Theme    string `json:"theme"`
}

func validPreferences(p preferences) bool {
	return in([]string{"auto", "es", "en", "pt", "fr", "it", "ro", "ca", "gl", "de", "nl", "ru", "uk", "pl", "zh-Hans", "zh-Hant", "ja", "ko", "ar", "hi", "tr", "id", "vi", "qu"}, p.Language) && in([]string{"auto", "dark", "light"}, p.Theme)
}

func loadPreferences(dir string) preferences {
	fallback := preferences{Language: "auto", Theme: "auto"}
	file := filepath.Join(dir, "manager-preferences.json")
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return fallback
	}
	data, err := os.ReadFile(file)
	var p preferences
	if err != nil || json.Unmarshal(data, &p) != nil || !validPreferences(p) {
		return fallback
	}
	return p
}

func savePreferences(dir string, p preferences) error {
	if !validPreferences(p) {
		return errors.New("invalid preferences")
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".preferences-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, "manager-preferences.json"))
}
