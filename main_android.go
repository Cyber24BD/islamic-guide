//go:build android

package main

import (
	"embed"
	"os"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"islamic-guide/internal/shell"
)

// assets holds the built frontend (vite build output).
//
//go:embed all:frontend/dist
var assets embed.FS

// mainOnce keeps the Go runtime boot to one attempt per process. The activity
// can be recreated by the system (for example right after an install); every
// new WailsBridge calls nativeInit, which re-invokes the registered main.
var mainOnce sync.Once

// Android runs as a c-shared library: the Go runtime does not call main on its
// own. Register it so Wails' JNI entry point (WailsBridge.nativeInit) starts the
// shared app runtime on the first call.
func init() {
	application.RegisterAndroidMain(main)
}

func main() {
	mainOnce.Do(func() {
		if err := shell.RunAndroid(assets); err != nil {
			application.DefaultLogger(nil).Error("islamic-guide android host stopped", "error", err)
			os.Exit(1)
		}
	})
}
