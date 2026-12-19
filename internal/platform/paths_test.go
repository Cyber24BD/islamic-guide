//go:build !android

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDataDirUsesEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDataDir, dir)
	if got := DefaultDataDir(); got != dir {
		t.Fatalf("DefaultDataDir() = %q, want %q", got, dir)
	}
	p := ResolvePaths(DefaultDataDir())
	if p.DBPath != filepath.Join(dir, "islamic-guide.db") {
		t.Fatalf("unexpected DB path %q", p.DBPath)
	}
	if p.Fallback != filepath.Join(dir, "secrets.fallback") {
		t.Fatalf("unexpected fallback path %q", p.Fallback)
	}
	if err := EnsureDirs(p); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{p.Backups, p.Staging, p.Attach, p.Widgets} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			t.Fatalf("expected dir %s: %v", d, err)
		}
	}
}

func TestDefaultDataDirFallsBackToPlatformDir(t *testing.T) {
	t.Setenv(EnvDataDir, "")
	got := DefaultDataDir()
	if got == "" || filepath.Base(got) != "IslamicGuide" {
		t.Fatalf("unexpected default data dir %q", got)
	}
}

func TestLocalServerSupportedOnDesktop(t *testing.T) {
	if !LocalServerSupported() {
		t.Fatal("desktop must support the loopback server")
	}
}
