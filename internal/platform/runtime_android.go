//go:build android

package platform

import "log"

// Android notification/lifecycle/sensor/haptics bridges are installed by the host.
var (
	AndroidNotify       func(title, body string) error
	AndroidOnForeground func(fn func())
	AndroidOnBackground func(fn func())
	AndroidCompassSub   func(fn func(heading float64)) (cancel func())
	AndroidHapticTick   func()
	AndroidHapticOk     func()
	// AndroidWidgetsRefresh is installed by the Android host to nudge native
	// AppWidgetProviders after a snapshot rebuild.
	AndroidWidgetsRefresh func(kind string)
)

type androidNotifier struct{}

func (androidNotifier) Notify(title, body string) error {
	if AndroidNotify == nil {
		log.Printf("notify (foreground): %s — %s", title, body)
		return nil
	}
	return AndroidNotify(title, body)
}

// NewNotifier returns the Android notifier implementation.
func NewNotifier() Notifier { return androidNotifier{} }

type androidLifecycle struct{}

func (androidLifecycle) OnForeground(fn func()) {
	if AndroidOnForeground != nil {
		AndroidOnForeground(fn)
	}
}

func (androidLifecycle) OnBackground(fn func()) {
	if AndroidOnBackground != nil {
		AndroidOnBackground(fn)
	}
}

// NewLifecycle returns the Android lifecycle implementation.
func NewLifecycle() Lifecycle { return androidLifecycle{} }

type androidCompass struct{}

func (androidCompass) Available() bool { return AndroidCompassSub != nil }

func (androidCompass) Subscribe(fn func(float64)) (cancel func()) {
	if AndroidCompassSub == nil {
		return func() {}
	}
	return AndroidCompassSub(fn)
}

// NewCompass returns the Android compass bridge (manual fallback when absent).
func NewCompass() Compass { return androidCompass{} }

type androidHaptics struct{}

func (androidHaptics) Tick() {
	if AndroidHapticTick != nil {
		AndroidHapticTick()
	}
}

func (androidHaptics) Success() {
	if AndroidHapticOk != nil {
		AndroidHapticOk()
	}
}

// NewHaptics returns the Android haptics bridge.
func NewHaptics() Haptics { return androidHaptics{} }

type androidWidgets struct{}

func (androidWidgets) RequestRefresh(kind string) {
	if AndroidWidgetsRefresh != nil {
		AndroidWidgetsRefresh(kind)
	}
}

// NewWidgets returns the Android home-screen widget refresh bridge.
func NewWidgets() Widgets { return androidWidgets{} }
