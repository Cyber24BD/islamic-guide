package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartAndCloseWithIsolatedDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	rt, err := Start(Config{DataDir: dir, DisableServer: true})
	if err != nil {
		t.Fatal(err)
	}
	if rt.DataDir() != dir {
		t.Fatalf("DataDir() = %q, want %q", rt.DataDir(), dir)
	}
	if err := rt.Store.IntegrityCheck(); err != nil {
		t.Fatal(err)
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}
	if !rt.Closed() {
		t.Fatal("runtime should be closed")
	}
	// Double close is safe.
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}
	// Reopening the same data dir works (migrations are idempotent).
	rt2, err := Start(Config{DataDir: dir, DisableServer: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rt2.Close() }()
	if rt2.Store.SchemaVersion() == 0 {
		t.Fatal("expected applied migrations")
	}
}

func TestStartBadDataDirFails(t *testing.T) {
	// A file where the data dir should be makes EnsureDirs fail.
	dir := t.TempDir()
	file := filepath.Join(dir, "blocked")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(Config{DataDir: file, DisableServer: true}); err == nil {
		t.Fatal("expected start failure when data dir is a file")
	}
}
