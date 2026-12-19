package secrets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"islamic-guide/internal/platform"
)

func newFallbackManager(t *testing.T) *Manager {
	t.Helper()
	return New(nil, filepath.Join(t.TempDir(), "secrets.fallback"))
}

func TestFallbackRoundTrip(t *testing.T) {
	m := newFallbackManager(t)
	if m.Has("ai_provider_1") {
		t.Fatal("key should not exist yet")
	}
	if err := m.Set("ai_provider_1", "sk-test-123"); err != nil {
		t.Fatal(err)
	}
	if !m.Has("ai_provider_1") {
		t.Fatal("key should exist")
	}
	got, err := m.Get("ai_provider_1")
	if err != nil || got != "sk-test-123" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	// A fresh manager reads the file.
	m2 := New(nil, m.path)
	if got, _ := m2.Get("ai_provider_1"); got != "sk-test-123" {
		t.Fatalf("reloaded = %q", got)
	}
	if err := m2.Delete("ai_provider_1"); err != nil {
		t.Fatal(err)
	}
	if m2.Has("ai_provider_1") {
		t.Fatal("key should be deleted")
	}
	if err := m2.Delete("ai_provider_1"); err != nil {
		t.Fatalf("deleting missing key must be a no-op: %v", err)
	}
}

func TestFallbackFilePermissions(t *testing.T) {
	m := newFallbackManager(t)
	if err := m.Set("token", "abc"); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(m.path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("fallback file is group/world accessible: %o", fi.Mode().Perm())
	}
	data, _ := os.ReadFile(m.path)
	var raw map[string]string
	if err := json.Unmarshal(data, &raw); err != nil || raw["token"] != "abc" {
		t.Fatalf("unexpected fallback payload: %s", data)
	}
}

func TestInvalidKeyRejected(t *testing.T) {
	m := newFallbackManager(t)
	for _, k := range []string{"", "UPPER", "bad key", "a/b c", "../x"} {
		if err := m.Set(k, "v"); err == nil {
			t.Fatalf("key %q should be rejected", k)
		}
	}
}

type fakeSecure struct{ vals map[string]string }

func (f *fakeSecure) Set(_, k, v string) error { f.vals[k] = v; return nil }
func (f *fakeSecure) Get(_, k string) (string, error) { return f.vals[k], nil }
func (f *fakeSecure) Delete(_, k string) error { delete(f.vals, k); return nil }

type deadSecure struct{}

func (deadSecure) Set(string, string, string) error       { return platform.ErrUnavailable{Reason: "test"} }
func (deadSecure) Get(string, string) (string, error)     { return "", platform.ErrUnavailable{Reason: "test"} }
func (deadSecure) Delete(string, string) error            { return platform.ErrUnavailable{Reason: "test"} }

func TestSecurePreferredAndFallbackOnUnavailable(t *testing.T) {
	fs := &fakeSecure{vals: map[string]string{}}
	m := New(fs, filepath.Join(t.TempDir(), "fb.json"))
	if err := m.Set("k1", "secret"); err != nil {
		t.Fatal(err)
	}
	if fs.vals["k1"] != "secret" {
		t.Fatal("secure store should be used when available")
	}
	if _, err := os.Stat(m.path); !os.IsNotExist(err) {
		t.Fatal("fallback file should not be written when secure store works")
	}

	m2 := New(deadSecure{}, filepath.Join(t.TempDir(), "fb2.json"))
	if err := m2.Set("k2", "v2"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m2.Get("k2"); got != "v2" {
		t.Fatalf("fallback get = %q", got)
	}
}
