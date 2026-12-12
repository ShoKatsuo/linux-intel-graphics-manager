package presentation

import (
	"embed"
	"html"
	"os"
	"strings"
)

//go:embed assets/*/*
var assets embed.FS

func Page(product, version string) string {
	if product != "installer" && product != "manager" {
		return ""
	}
	root := "assets/" + product + "/"
	read := func(name string) string {
		b, err := assets.ReadFile(root + name)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
	script := read("app.js")
	if product == "installer" {
		script = strings.ReplaceAll(read("i18n.js"), "__LOCALE__", SystemLanguage(os.Getenv)) + "\n" + script
	}
	return strings.NewReplacer("__STYLE__", read("style.css"), "__SCRIPT__", script, "__VERSION__", html.EscapeString(version)).Replace(read("index.html"))
}

// SystemLanguage selects a supported UI language without changing the command locale.
func SystemLanguage(getenv func(string) string) string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		value := strings.ToLower(strings.TrimSpace(getenv(key)))
		if value == "" {
			continue
		}
		for _, locale := range strings.Split(value, ":") {
			if strings.HasPrefix(locale, "zh") {
				if strings.Contains(locale, "tw") || strings.Contains(locale, "hk") || strings.Contains(locale, "mo") || strings.Contains(locale, "hant") {
					return "zh-Hant"
				}
				return "zh-Hans"
			}
			code := strings.FieldsFunc(locale, func(r rune) bool { return r == '_' || r == '-' || r == '.' || r == '@' })
			if len(code) == 0 {
				continue
			}
			switch code[0] {
			case "quz", "quy", "qus", "qve":
				return "qu"
			case "es", "en", "pt", "fr", "it", "ro", "ca", "gl", "de", "nl", "ru", "uk", "pl", "ja", "ko", "ar", "hi", "tr", "id", "vi", "qu":
				return code[0]
			}
		}
		return "en"
	}
	return "en"
}
