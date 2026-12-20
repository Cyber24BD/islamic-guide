// Command checksums writes SHA-256 checksums for packaged artifacts.
//
// Usage:
//
//	go run ./tools/checksums -dir bin -out SHA256SUMS.txt [-filter "islamic-guide*.exe"]
//
// Output format matches sha256sum: "<lowercase-hex>  <file-name>\n", sorted by
// file name, so it works on Windows, Linux, and macOS alike.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	dir := flag.String("dir", "bin", "directory that holds the artifacts")
	out := flag.String("out", "SHA256SUMS.txt", "output file name (relative to -dir)")
	filter := flag.String("filter", "", "optional comma-separated glob patterns for file names")
	flag.Parse()

	if err := run(*dir, *out, *filter); err != nil {
		fmt.Fprintln(os.Stderr, "checksums:", err)
		os.Exit(1)
	}
}

func run(dir, out, filter string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	patterns := splitFilter(filter)
	var names []string
	for _, e := range entries {
		if e.IsDir() || e.Name() == out || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if len(patterns) > 0 && !matchesAny(e.Name(), patterns) {
			continue
		}
		names = append(names, e.Name())
	}
	if len(names) == 0 {
		return fmt.Errorf("no artifacts found in %s", dir)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, name := range names {
		sum, err := hashFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s  %s\n", sum, name)
	}
	target := filepath.Join(dir, out)
	if err := os.WriteFile(target, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("checksums: wrote %d entries to %s\n", len(names), target)
	return nil
}

func splitFilter(raw string) []string {
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func matchesAny(name string, patterns []string) bool {
	for _, p := range patterns {
		if ok, _ := filepath.Match(p, name); ok {
			return true
		}
	}
	return false
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
