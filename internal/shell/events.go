package shell

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"islamic-guide/internal/app"
)

// wireBus forwards runtime bus events (change, progress, reminder, status) to
// the WebView as Wails custom events.
func wireBus(rt *app.Runtime, wailsApp *application.App) {
	if rt == nil || rt.Bus == nil || wailsApp == nil || wailsApp.Event == nil {
		return
	}
	rt.Bus.SetEmit(func(name string, payload any) {
		wailsApp.Event.Emit(name, payload)
	})
}
