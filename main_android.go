//go:build android

package main

import (
	"embed"
	"log"

	"islamic-guide/internal/shell"
)

// assets holds the built frontend (vite build output).
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := shell.RunAndroid(assets); err != nil {
		log.Fatalf("islamic-guide: %v", err)
	}
}
