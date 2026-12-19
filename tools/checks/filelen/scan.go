package main

import (
	"bufio"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Violation describes one code file that exceeds its allowed physical lines.
type Violation struct {
	Path  string
	Lines int
	Max   int
}

// codeExtensions are the only file types counted by rule R1.
var codeExtensions = map[string]bool{
	".go": true, ".svelte": true, ".ts": true, ".js": true, ".css": true,
	".html": true, ".sql": true, ".java": true, ".kt": true, ".gradle": true,
}

// ignoredDirs are generated, vendored, dependency or build folders.
var ignoredDirs = map[string]bool{
	".git": true, "node_modules": true, "dist": true, "bindings": true,
	"bin": true, "build": false, ".svelte-kit": true, ".vite": true,
	"vendor": true, "jniLibs": true, ".gradle": true, "tmp": true,
}

// ignoredPathFragments excludes generated trees even when the folder name is generic.
var ignoredPathFragments = []string{
	"frontend/dist/", "frontend/bindings/", "frontend/node_modules/",
	"build/android/app/build/", "build/android/.gradle/", "build/android/build/",
	"build/android/gradle/wrapper/", "internal/content/bundled/", "internal/content/optional/",
	"packs/", "tools/checks/filelen/testdata/",
}

// ReadAllowlist parses lines of the form `path/to/file.go 650 reason` (only paths listed are exempt).
func ReadAllowlist(path string) (map[string]int, error) {
	out := map[string]int{}
	if path == "" {
		return out, nil
	}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		var max int
		for _, r := range fields[1] {
			if r < '0' || r > '9' {
				max = 0
				break
			}
			max = max*10 + int(r-'0')
		}
		if max > 500 {
			out[filepath.ToSlash(fields[0])] = max
		}
	}
	return out, sc.Err()
}

// Check scans root and returns every file that exceeds the cap (500 by default, or its allowlist cap).
func Check(root, allowlistPath string) ([]Violation, error) {
	allow, err := ReadAllowlist(allowlistPath)
	if err != nil {
		return nil, err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var violations []Violation
	scanned := 0
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if ignoreDir(relSlash) {
				return filepath.SkipDir
			}
			return nil
		}
		if !codeExtensions[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		if ignoredByPath(relSlash) || strings.HasSuffix(relSlash, ".d.ts") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := countLines(data)
		scanned++
		max := 500
		if v, ok := allow[relSlash]; ok {
			max = v
		}
		if lines > max {
			violations = append(violations, Violation{Path: relSlash, Lines: lines, Max: max})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if scanned == 0 {
		return nil, fs.ErrNotExist
	}
	sort.Slice(violations, func(i, j int) bool { return violations[i].Path < violations[j].Path })
	return violations, nil
}

func ignoreDir(rel string) bool {
	if ignoredDirs[rel] {
		return true
	}
	base := filepath.Base(rel)
	if base == "node_modules" || base == ".git" {
		return true
	}
	for _, frag := range ignoredPathFragments {
		if strings.HasPrefix(rel+"/", frag) {
			return true
		}
	}
	return false
}

func ignoredByPath(rel string) bool {
	for _, frag := range ignoredPathFragments {
		if strings.HasPrefix(rel, frag) {
			return true
		}
	}
	// Gradle wrapper and build output inside Android host.
	parts := strings.Split(rel, "/")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == "build" && (parts[i+1] == "generated" || parts[i+1] == "intermediates") {
			return true
		}
		if parts[i] == "gradle" && parts[i+1] == "wrapper" {
			return true
		}
	}
	return false
}

func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	n := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		n++
	}
	return n
}
