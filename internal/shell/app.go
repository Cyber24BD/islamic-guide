// Package shell is the Wails-facing edge of the application. Nothing outside
// this package (except platform Android stubs and the entry files) imports Wails.
package shell

import (
	"embed"
	"fmt"
	"io/fs"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"islamic-guide/internal/app"
	"islamic-guide/internal/shell/services"
)

// Run starts the desktop application and blocks until the window closes.
func Run(assets embed.FS) error {
	rt, err := app.Start(app.Config{})
	if err != nil {
		return fmt.Errorf("start runtime: %w", err)
	}
	defer rt.Close()

	sub, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		return fmt.Errorf("frontend assets: %w", err)
	}

	wailsApp := application.New(application.Options{
		Name:        app.AppName,
		Description: app.Description,
		Services:    services.All(rt),
		Assets: application.AssetOptions{
			Handler: newAssetHandler(rt, sub),
		},
		OnShutdown: func() {
			_ = rt.Close()
		},
	})
	services.SetApp(wailsApp)
	wireBus(rt, wailsApp)

	win := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            app.AppNameBn,
		Width:            1360,
		Height:           860,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(248, 244, 234),
		URL:              "/",
	})
	_ = win

	// The MCP service applies the saved mcp_port, binds 127.0.0.1 and emits
	// server:status. On Android the server is disabled by the runtime.
	if rt.MCP.Status().Available {
		go func() {
			if _, err := rt.MCP.StartServer(); err != nil {
				log.Printf("local server: %v", err)
			}
		}()
	}

	err = wailsApp.Run()
	_ = rt.Close()
	return err
}

// RunAndroid starts the application on Android through the mobile entrypoint.
// The shared runtime disables the loopback server on Android.
func RunAndroid(assets embed.FS) error {
	return runMobile(assets)
}
