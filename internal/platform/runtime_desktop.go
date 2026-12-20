//go:build !android

package platform

import "log"

// DesktopNotifier logs reminders; in-app toasts are emitted by the runtime itself.
type DesktopNotifier struct{}

func (DesktopNotifier) Notify(title, body string) error {
	log.Printf("notify: %s — %s", title, body)
	return nil
}

// NewNotifier returns the desktop notifier implementation.
func NewNotifier() Notifier { return DesktopNotifier{} }

type desktopLifecycle struct{}

func (desktopLifecycle) OnForeground(func()) {}
func (desktopLifecycle) OnBackground(func()) {}

// NewLifecycle returns a desktop lifecycle implementation.
func NewLifecycle() Lifecycle { return desktopLifecycle{} }

type noCompass struct{}

func (noCompass) Available() bool                         { return false }
func (noCompass) Subscribe(func(float64)) (cancel func()) { return func() {} }

// NewCompass returns a compass without hardware (UI shows the manual bearing graphic).
func NewCompass() Compass { return noCompass{} }

type noHaptics struct{}

func (noHaptics) Tick()    {}
func (noHaptics) Success() {}

// NewHaptics returns the desktop no-op haptics implementation.
func NewHaptics() Haptics { return noHaptics{} }

type noWidgets struct{}

func (noWidgets) RequestRefresh(string) {}

// NewWidgets returns the desktop widget hook (snapshots are read from disk).
func NewWidgets() Widgets { return noWidgets{} }
