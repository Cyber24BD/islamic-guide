//go:build android

package platform

import (
	"os"
	"path/filepath"
)

// EnvDataDir overrides the Android data directory (used by tests).
const EnvDataDir = "ISLAMIC_GUIDE_DATA_DIR"

// androidFilesDir is set by the Android host bridge at startup (filesDir of the app).
var androidFilesDir string

// SetAndroidFilesDir is called from the Android host bridge with the app's files directory.
func SetAndroidFilesDir(dir string) { androidFilesDir = dir }

// DefaultDataDir returns <filesDir>/IslamicGuide on Android, or the env override.
func DefaultDataDir() string {
	if v := os.Getenv(EnvDataDir); v != "" {
		return v
	}
	base := androidFilesDir
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "IslamicGuide")
}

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

// EnsureDirs creates the runtime folders.
func EnsureDirs(p Paths) error {
	for _, dir := range []string{p.DataDir, p.Backups, p.Staging, p.Attach, p.Widgets, p.Downloads} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}
