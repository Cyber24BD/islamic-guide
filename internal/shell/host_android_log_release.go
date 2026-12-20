//go:build android && production

package shell

import (
	"io"
	"log/slog"
)

// androidHostLogger discards host logs in production builds.
func androidHostLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
