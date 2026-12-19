package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTree(t *testing.T, version string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"internal/app/version.go":        "package app\n\nconst Version = \"" + version + "\"\n",
		"build/config.yml":               "info:\n  version: \"" + version + "\"\n",
		"build/windows/info.json":        "{\"info\":{\"0409\":{\"ProductVersion\": \"" + version + "\"}}}",
		"build/linux/nfpm/nfpm.yaml":     "name: \"islamic-guide\"\nversion: \"v" + version + "\"\n",
		"build/android/app/build.gradle": "android {\n  defaultConfig {\n    versionName \"" + version + "\"\n  }\n}\n",
		"frontend/package.json":          "{\n  \"name\": \"islamic-guide-frontend\",\n  \"version\": \"" + version + "\"\n}\n",
	}
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckInSync(t *testing.T) {
	dir := newTree(t, "0.1.0")
	m, v, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 0 || v != "0.1.0" {
		t.Fatalf("expected synced, got %v %q", m, v)
	}
}

func TestCheckMismatch(t *testing.T) {
	dir := newTree(t, "0.1.0")
	p := filepath.Join(dir, "frontend", "package.json")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.ReplaceAll(string(data), "0.1.0", "0.2.0")), 0o644); err != nil {
		t.Fatal(err)
	}
	m, _, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 1 || m[0].Target != "frontend/package.json" || m[0].Got != "0.2.0" {
		t.Fatalf("unexpected mismatch: %+v", m)
	}
}

func TestMissingTargetReported(t *testing.T) {
	dir := newTree(t, "0.1.0")
	if err := os.Remove(filepath.Join(dir, "build", "config.yml")); err != nil {
		t.Fatal(err)
	}
	m, _, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 1 || m[0].Target != "build/config.yml" {
		t.Fatalf("expected missing target, got %+v", m)
	}
}
