// Package platform is the only OS-specific Go package. Everything else talks to
// these small capability interfaces so features stay platform-neutral.
package platform

// Paths describes the runtime data locations. All paths derive from the data dir
// (ISLAMIC_GUIDE_DATA_DIR override, else the per-OS default).
type Paths struct {
	DataDir   string
	DBPath    string
	Backups   string
	Staging   string
	Attach    string
	Widgets   string
	Fallback  string
	Downloads string
}

// Notifier shows a user-visible notification (desktop toast/banner, Android notification).
type Notifier interface {
	Notify(title, body string) error
}

// Lifecycle lets the shell tell the runtime about foreground/background changes.
type Lifecycle interface {
	OnForeground(fn func())
	OnBackground(fn func())
}

// Compass reports the device heading in degrees (0 = north) when hardware is available.
type Compass interface {
	Available() bool
	Subscribe(fn func(heading float64)) (cancel func())
}

// Haptics provides short tactile feedback; desktop is a no-op.
type Haptics interface {
	Tick()
	Success()
}

// Widgets asks the host to refresh native home-screen widgets for a kind.
// Desktop is a no-op because desktop widget windows read snapshots directly.
type Widgets interface {
	RequestRefresh(kind string)
}

// SecureStore is the OS keychain abstraction. Implementations may return
// ErrUnavailable, in which case kernel/secrets falls back to a 0600 file.
type SecureStore interface {
	Set(service, key, value string) error
	Get(service, key string) (string, error)
	Delete(service, key string) error
}

// ErrUnavailable indicates the OS secure store is not usable in this environment.
type ErrUnavailable struct{ Reason string }

func (e ErrUnavailable) Error() string { return "secure store unavailable: " + e.Reason }
