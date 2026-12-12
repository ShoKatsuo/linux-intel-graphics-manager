package main

import (
	"embed"
	"graphicsmanager.local/community/internal/app"
)

//go:embed payload/*
var payload embed.FS

func main() { binary, _ := payload.ReadFile("payload/manager"); app.Run("installer", binary) }
