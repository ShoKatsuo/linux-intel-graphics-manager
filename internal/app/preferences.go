package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type savedProfile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Mode string `json:"mode"`
	GPU  string `json:"gpu"`
}

type preferences struct {
	Profiles          []savedProfile `json:"profiles,omitempty"`
	Language          string         `json:"language"`
	Theme             string         `json:"theme"`
	HideMenu          uint8          `json:"hideMenu"`
	ReduceMotion      bool           `json:"reduceMotion"`
	Tray              bool           `json:"tray"`
	MuteNotifications bool           `json:"muteNotifications"`
	UpdateMode        string         `json:"updateMode"`
	Dismissed         string         `json:"dismissed"`
}

func validPreferences(p preferences) bool {
	if len(p.Profiles) > 20 {
		return false
	}
	for _, v := range p.Profiles {
		if len(v.Name) == 0 || len(v.Name) > 80 || len(v.Path) > 1024 || !filepath.IsAbs(v.Path) || strings.ContainsAny(v.Name+v.Path, "\x00\n\r") || !in([]string{"system", "graphics", "compute", "media"}, v.Mode) || !(v.GPU == "auto" || regexp.MustCompile(`^[0-9a-fA-F]{4}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}\.[0-7]$`).MatchString(v.GPU)) {
			return false
		}
	}
	return p.HideMenu < 128 && len(p.Dismissed) <= 512 && in([]string{"", "notification", "manual"}, p.UpdateMode) && in([]string{"auto", "es", "en", "pt", "fr", "it", "ro", "ca", "gl", "de", "nl", "ru", "uk", "pl", "zh-Hans", "zh-Hant", "ja", "ko", "ar", "hi", "tr", "id", "vi", "qu"}, p.Language) && in([]string{"auto", "dark", "light"}, p.Theme)
}

func loadPreferences(dir string) preferences {
	fallback := preferences{Language: "auto", Theme: "auto"}
	file := filepath.Join(dir, "manager-preferences.json")
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32768 {
		return fallback
	}
	data, err := os.ReadFile(file)
	p := fallback
	if err != nil || json.Unmarshal(data, &p) != nil || !validPreferences(p) {
		return fallback
	}
	return normalizeProfiles(p)
}

func normalizeProfiles(p preferences) preferences {
	p.Profiles = append([]savedProfile(nil), p.Profiles...)
	for i := range p.Profiles {
		if p.Profiles[i].Mode == "compute" {
			p.Profiles[i].Mode = "system"
		}
	}
	return p
}
func savePreferences(dir string, p preferences) error {
	if !validPreferences(p) {
		return errors.New("invalid preferences")
	}
	data, err := json.Marshal(normalizeProfiles(p))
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
