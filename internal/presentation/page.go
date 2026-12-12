package presentation

import (
	"embed"
	"html"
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
	return strings.NewReplacer("__STYLE__", read("style.css"), "__SCRIPT__", read("app.js"), "__VERSION__", html.EscapeString(version)).Replace(read("index.html"))
}
