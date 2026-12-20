//go:build android

package shell

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"

	"islamic-guide/internal/app"
	"islamic-guide/internal/shell/services"
)

// runAndroidHost boots the Wails v3 Android host. The Go runtime is compiled
// as libwails.so (buildmode=c-shared) and started by WailsBridge.nativeInit
// through application.RegisterAndroidMain in main_android.go. MainActivity owns
// the WebView and loads the embedded assets through the Go asset handler.
func runAndroidHost(assets embed.FS) error {
	logger := androidHostLogger()

	// Install the native capability bridges first so app.Start resolves the
	// data directory from the app's private files dir on Android.
	installAndroidPlatformHooks()

	rt, err := app.Start(app.Config{})
	if err != nil {
		return fmt.Errorf("start runtime: %w", err)
	}
	defer rt.Close()
	logger.Info("android host: runtime ready", "dataDir", rt.DataDir(), "version", app.Version)

	sub, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		return fmt.Errorf("frontend assets: %w", err)
	}

	wailsApp := application.New(application.Options{
		Name:        app.AppName,
		Description: app.Description,
		Logger:      logger,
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

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            app.AppNameBn,
		Width:            412,
		Height:           892,
		BackgroundColour: application.NewRGB(248, 244, 234),
		URL:              "/",
	})

	wireAndroidEvents(wailsApp)
	logger.Info("android host: starting application")
	if err := wailsApp.Run(); err != nil {
		logger.Error("android host: run failed", "error", err)
		return err
	}
	return nil
}
