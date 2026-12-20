package shell

import (
	"io/fs"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"

	"islamic-guide/internal/app"
)

// newAssetHandler serves the embedded frontend assets plus read-only, range-
// capable cached Quran audio from the same origin (so CSP media-src 'self' is
// enough and offline playback works inside the WebView).
func newAssetHandler(rt *app.Runtime, assets fs.FS) http.Handler {
	web := application.AssetFileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rt != nil && rt.Quran != nil && rt.Quran.ServeAudio(w, r) {
			return
		}
		web.ServeHTTP(w, r)
	})
}
