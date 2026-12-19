package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Target is one version location that must equal internal/app/version.go.
type Target struct {
	Name    string
	Path    string
	Pattern *regexp.Regexp
}

// Mismatch records a target whose version differs from the canonical version.
type Mismatch struct {
	Target string
	Got    string
	Want   string
}

// VersionTargets returns the canonical version target followed by every synced location.
func VersionTargets() []Target {
	semver := `([0-9]+\.[0-9]+\.[0-9]+)`
	return []Target{
		{"internal/app/version.go", "internal/app/version.go", regexp.MustCompile(`(?m)^\s*(?:const\s+)?Version\s*=\s*"` + semver + `"`)},
		{"build/config.yml", "build/config.yml", regexp.MustCompile(`(?m)^\s*version:\s*["']?` + semver)},
		{"build/windows/info.json", "build/windows/info.json", regexp.MustCompile(`"ProductVersion":\s*"` + semver + `"`)},
		{"build/linux/nfpm/nfpm.yaml", "build/linux/nfpm/nfpm.yaml", regexp.MustCompile(`(?m)^version:\s*["']?v?` + semver)},
		{"build/android/app/build.gradle", "build/android/app/build.gradle", regexp.MustCompile(`versionName\s+["']` + semver + `["']`)},
		{"frontend/package.json", "frontend/package.json", regexp.MustCompile(`"version":\s*"` + semver + `"`)},
	}
}

func readVersion(path string, re *regexp.Regexp) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	m := re.FindSubmatch(data)
	if len(m) < 2 {
		return "", fmt.Errorf("version pattern not found in %s", path)
	}
	return string(m[1]), nil
}

// Check compares every target with the canonical version in internal/app/version.go.
func Check(root string) ([]Mismatch, string, error) {
	targets := VersionTargets()
	want, err := readVersion(filepath.Join(root, filepath.FromSlash(targets[0].Path)), targets[0].Pattern)
	if err != nil {
		return nil, "", err
	}
	want = strings.TrimSpace(want)
	var out []Mismatch
	for _, t := range targets[1:] {
		got, err := readVersion(filepath.Join(root, filepath.FromSlash(t.Path)), t.Pattern)
		if err != nil {
			out = append(out, Mismatch{Target: t.Name, Got: "missing/invalid", Want: want})
			continue
		}
		if strings.TrimSpace(got) != want {
			out = append(out, Mismatch{Target: t.Name, Got: strings.TrimSpace(got), Want: want})
		}
	}
	return out, want, nil
}
