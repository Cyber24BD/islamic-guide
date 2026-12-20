//go:build android

package shell

import (
	"encoding/json"
	"fmt"
	"math"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"islamic-guide/internal/platform"
)

// androidCompassEvent is the custom event the Java CompassSensor emits through
// WailsBridge.emitEvent with {"heading": degrees, "accuracy": int}.
const androidCompassEvent = "islamic-guide:compass"

const androidSecureKeyMax = 256

var (
	androidHooksOnce sync.Once

	androidStateMu    sync.Mutex
	androidForeground bool
	androidFgHooks    []func()
	androidBgHooks    []func()

	compassMu          sync.Mutex
	compassSubscribers = map[int]func(float64){}
	compassNextID      int
)

// installAndroidPlatformHooks binds internal/platform's Android capability
// variables to the Wails v3 native bridge (WailsBridge public methods reached
// through JNI). It runs once, before app.Start, so the data directory resolves
// from the app's private files directory.
func installAndroidPlatformHooks() {
	androidHooksOnce.Do(func() {
		if dir := application.Android.StoragePath(); dir != "" {
			platform.SetAndroidFilesDir(dir)
		}

		platform.AndroidNotify = func(title, body string) error {
			payload, err := json.Marshal(map[string]string{"title": title, "body": body})
			if err != nil {
				return err
			}
			application.Android.Notify(string(payload))
			return nil
		}

		platform.AndroidHapticTick = func() { application.Android.Haptic("selection") }
		platform.AndroidHapticOk = func() { application.Android.Haptic("success") }

		platform.AndroidSecureSet = func(service, key, value string) error {
			full, err := androidSecureKey(service, key)
			if err != nil {
				return err
			}
			return application.Android.SecureSet(full, value)
		}
		platform.AndroidSecureGet = func(service, key string) (string, error) {
			full, err := androidSecureKey(service, key)
			if err != nil {
				return "", err
			}
			value, found, err := application.Android.SecureGet(full)
			if err != nil {
				return "", err
			}
			if !found {
				return "", nil
			}
			return value, nil
		}
		platform.AndroidSecureDelete = func(service, key string) error {
			full, err := androidSecureKey(service, key)
			if err != nil {
				return err
			}
			return application.Android.SecureDelete(full)
		}

		platform.AndroidOnForeground = func(fn func()) {
			androidStateMu.Lock()
			androidFgHooks = append(androidFgHooks, fn)
			active := androidForeground
			androidStateMu.Unlock()
			if active {
				fn()
			}
		}
		platform.AndroidOnBackground = func(fn func()) {
			androidStateMu.Lock()
			androidBgHooks = append(androidBgHooks, fn)
			androidStateMu.Unlock()
		}

		platform.AndroidCompassSub = func(fn func(heading float64)) (cancel func()) {
			compassMu.Lock()
			compassNextID++
			id := compassNextID
			compassSubscribers[id] = fn
			compassMu.Unlock()
			return func() {
				compassMu.Lock()
				delete(compassSubscribers, id)
				compassMu.Unlock()
			}
		}
	})
}

// wireAndroidEvents connects Android lifecycle callbacks and native sensor
// events to the platform hooks installed by installAndroidPlatformHooks.
func wireAndroidEvents(wailsApp *application.App) {
	if wailsApp == nil || wailsApp.Event == nil {
		return
	}
	onForeground := func(*application.ApplicationEvent) { setAndroidForeground(true) }
	onBackground := func(*application.ApplicationEvent) { setAndroidForeground(false) }

	// Wails maps ActivityCreated to Common.ApplicationStarted once the app is
	// ready to serve the WebView, so foreground hooks registered during startup
	// fire from here.
	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, onForeground)
	wailsApp.Event.OnApplicationEvent(events.Android.ActivityStarted, onForeground)
	wailsApp.Event.OnApplicationEvent(events.Android.ActivityResumed, onForeground)
	wailsApp.Event.OnApplicationEvent(events.Android.ActivityPaused, onBackground)
	wailsApp.Event.OnApplicationEvent(events.Android.ActivityStopped, onBackground)

	// Native compass readings arrive as a custom event and are fanned out to
	// Go subscribers registered through platform.Compass.
	wailsApp.Event.On(androidCompassEvent, func(event *application.CustomEvent) {
		if event == nil {
			return
		}
		heading, ok := compassHeading(event.Data)
		if !ok {
			return
		}
		compassMu.Lock()
		subs := make([]func(float64), 0, len(compassSubscribers))
		for _, fn := range compassSubscribers {
			subs = append(subs, fn)
		}
		compassMu.Unlock()
		for _, fn := range subs {
			fn(heading)
		}
	})
}

// setAndroidForeground updates the cached lifecycle state and fires the hooks
// for the transition (no-op when the state has not changed).
func setAndroidForeground(active bool) {
	androidStateMu.Lock()
	if androidForeground == active {
		androidStateMu.Unlock()
		return
	}
	androidForeground = active
	source := androidFgHooks
	if !active {
		source = androidBgHooks
	}
	hooks := append([]func(){}, source...)
	androidStateMu.Unlock()
	for _, fn := range hooks {
		fn()
	}
}

// androidSecureKey namespaces a platform secure-store key by service. The
// result must stay within the Java bridge's key-length limit.
func androidSecureKey(service, key string) (string, error) {
	full := service + ":" + key
	if len(full) > androidSecureKeyMax {
		return "", fmt.Errorf("secure key exceeds %d characters", androidSecureKeyMax)
	}
	return full, nil
}

// compassHeading extracts the finite heading angle from a compass event
// payload ({"heading": float64, "accuracy": int}).
func compassHeading(data any) (float64, bool) {
	payload, ok := data.(map[string]any)
	if !ok {
		return 0, false
	}
	var heading float64
	switch v := payload["heading"].(type) {
	case float64:
		heading = v
	case int:
		heading = float64(v)
	default:
		return 0, false
	}
	if math.IsNaN(heading) || math.IsInf(heading, 0) {
		return 0, false
	}
	return heading, true
}
