//go:build !android

package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

// EnvDataDir overrides the default data directory (tests and portable smoke runs).
const EnvDataDir = "ISLAMIC_GUIDE_DATA_DIR"

// ResolvePaths computes every runtime path from the data dir.
func ResolvePaths(dataDir string) Paths {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		abs = dataDir
	}
	clean := func(parts ...string) string { return filepath.Join(append([]string{abs}, parts...)...) }
	return Paths{
		DataDir:   abs,
		DBPath:    clean("islamic-guide.db"),
		Backups:   clean("backups"),
		Staging:   clean("staging"),
		Attach:    clean("attachments"),
		Widgets:   clean("widgets"),
		Fallback:  clean("secrets.fallback"),
		Downloads: clean("downloads"),
	}
}

// DefaultDataDir returns the per-user data directory for the current OS.
func DefaultDataDir() string {
	if v := os.Getenv(EnvDataDir); v != "" {
		return v
	}
	switch runtime.GOOS {
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "IslamicGuide")
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Library", "Application Support", "IslamicGuide")
		}
	default:
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return filepath.Join(xdg, "IslamicGuide")
		}
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".local", "share", "IslamicGuide")
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".islamic-guide")
	}
	return "IslamicGuide"
}

// EnsureDirs creates the runtime folders with user-only permissions.
func EnsureDirs(p Paths) error {
	for _, dir := range []string{p.DataDir, p.Backups, p.Staging, p.Attach, p.Widgets, p.Downloads} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}
