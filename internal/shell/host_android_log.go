//go:build android && !production

package shell

import (
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// androidHostLogger forwards host logs to logcat (tag "Wails") in debug builds.
// Go's stdout/stderr are not routed to logcat on Android.
func androidHostLogger() *slog.Logger { return application.DefaultLogger(nil) }
