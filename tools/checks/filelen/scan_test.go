package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLines(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := strings.Repeat("// line\n", n-1) + "// last"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCountLines(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0}, {"a", 1}, {"a\n", 1}, {"a\nb", 2}, {"a\nb\n", 2}, {"\n\n", 2},
	}
	for _, c := range cases {
		if got := countLines([]byte(c.in)); got != c.want {
			t.Errorf("countLines(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestCheckLimitsAndIgnores(t *testing.T) {
	root := t.TempDir()
	writeLines(t, filepath.Join(root, "ok.go"), 500)
	writeLines(t, filepath.Join(root, "bad.ts"), 501)
	writeLines(t, filepath.Join(root, "node_modules", "pkg", "index.js"), 900)
	writeLines(t, filepath.Join(root, "frontend", "bindings", "x.ts"), 900)
	writeLines(t, filepath.Join(root, "frontend", "dist", "app.js"), 900)
	writeLines(t, filepath.Join(root, "packs", "x", "a.js"), 900)
	writeLines(t, filepath.Join(root, "notes.md"), 900)
	allow := filepath.Join(root, "allow.txt")
	if err := os.WriteFile(allow, []byte("# comment\nbad.ts 600 approved exception\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// With an exception, nothing violates.
	v, err := Check(root, allow)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 0 {
		t.Fatalf("expected allowlisted clean scan, got %+v", v)
	}
	// Without an exception, only bad.ts violates.
	v, err = Check(root, filepath.Join(root, "missing.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].Path != "bad.ts" || v[0].Lines != 501 || v[0].Max != 500 {
		t.Fatalf("unexpected violations: %+v", v)
	}
}

func TestAllowlistOnlyRaisesCaps(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "allow.txt")
	if err := os.WriteFile(p, []byte("a.go 200 x\nb.go 900 okay\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := ReadAllowlist(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m["a.go"]; ok {
		t.Fatal("allowlist must never lower a cap")
	}
	if m["b.go"] != 900 {
		t.Fatalf("expected 900, got %v", m)
	}
}

func TestOverSoftBudget(t *testing.T) {
	if OverSoftBudget(350) || !OverSoftBudget(351) || fmt.Sprint(MaxLines) != "500" {
		t.Fatal("soft budget helper mismatch")
	}
}
