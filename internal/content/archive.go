// Package content owns content packs: safe archive handling, checksum-verified
// imports into allowlisted tables, the installed-pack registry and bundled packs.
package content

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"islamic-guide/internal/kernel/packs"
)

// Archive safety limits (untrusted input).
const (
	MaxEntries       = 32
	MaxFileBytes     = 128 << 20 // 128 MB per entry
	MaxTotalBytes    = 256 << 20 // 256 MB uncompressed total
	MaxManifestBytes = 64 << 10
	MaxArchiveBytes  = 96 << 20 // compressed archive cap for local installs
)

// ErrUnsafeArchive marks archives that fail structural/safety validation.
var ErrUnsafeArchive = errors.New("unsafe pack archive")

// Archive is a validated zip archive held in memory (packs are size-bounded).
type Archive struct {
	raw     []byte
	files   map[string][]byte
	names   []string
	sha256  string
	entries int
}

// OpenArchive parses and validates zip bytes without extracting anything to disk.
// Symlinks, path traversal, oversized entries and zip bombs are rejected.
func OpenArchive(raw []byte) (*Archive, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsafeArchive, err)
	}
	if len(zr.File) == 0 || len(zr.File) > MaxEntries {
		return nil, fmt.Errorf("%w: entry count %d out of range", ErrUnsafeArchive, len(zr.File))
	}
	sum := sha256.Sum256(raw)
	a := &Archive{raw: raw, files: map[string][]byte{}, sha256: hex.EncodeToString(sum[:]), entries: len(zr.File)}
	var total uint64
	for _, f := range zr.File {
		name := f.Name
		if strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || path.Clean(name) != name {
			return nil, fmt.Errorf("%w: bad entry path", ErrUnsafeArchive)
		}
		if strings.Contains(name, "..") || name == "" {
			return nil, fmt.Errorf("%w: path traversal entry", ErrUnsafeArchive)
		}
		mode := f.Mode()
		if mode&0o170000 == 0o120000 { // symlink
			return nil, fmt.Errorf("%w: symlink entry %s", ErrUnsafeArchive, name)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if mode&0o170000 != 0 && mode&0o170000 != 0o100000 {
			return nil, fmt.Errorf("%w: special file entry %s", ErrUnsafeArchive, name)
		}
		if _, dup := a.files[name]; dup {
			return nil, fmt.Errorf("%w: duplicate entry %s", ErrUnsafeArchive, name)
		}
		limit := uint64(MaxFileBytes)
		if name == "manifest.json" {
			limit = MaxManifestBytes
		}
		if f.UncompressedSize64 > limit {
			return nil, fmt.Errorf("%w: entry %s exceeds size limit", ErrUnsafeArchive, name)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnsafeArchive, err)
		}
		data, err := io.ReadAll(io.LimitReader(rc, int64(limit)+1))
		_ = rc.Close()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnsafeArchive, err)
		}
		if uint64(len(data)) > limit {
			return nil, fmt.Errorf("%w: entry %s exceeds size limit", ErrUnsafeArchive, name)
		}
		total += uint64(len(data))
		if total > MaxTotalBytes {
			return nil, fmt.Errorf("%w: archive uncompressed size exceeds limit", ErrUnsafeArchive)
		}
		a.files[name] = data
		a.names = append(a.names, name)
	}
	if _, ok := a.files["manifest.json"]; !ok {
		return nil, fmt.Errorf("%w: manifest.json missing", ErrUnsafeArchive)
	}
	return a, nil
}

// SHA256 returns the archive checksum.
func (a *Archive) SHA256() string { return a.sha256 }

// Raw returns the archive bytes.
func (a *Archive) Raw() []byte { return a.raw }

// Manifest parses manifest.json.
func (a *Archive) Manifest() (packs.Manifest, error) {
	var m packs.Manifest
	data, ok := a.files["manifest.json"]
	if !ok {
		return m, fmt.Errorf("%w: manifest.json missing", ErrUnsafeArchive)
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%w: manifest.json invalid: %v", ErrUnsafeArchive, err)
	}
	return m, nil
}

// Open returns a pack file's bytes after checking the file is listed in the manifest.
func (a *Archive) Open(m packs.Manifest, name string) ([]byte, error) {
	allowed := false
	for _, f := range m.Files {
		if f.File == name {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, fmt.Errorf("%w: file %s not listed in manifest", ErrUnsafeArchive, name)
	}
	data, ok := a.files[name]
	if !ok {
		return nil, fmt.Errorf("%w: file %s missing", ErrUnsafeArchive, name)
	}
	return data, nil
}

// VerifyFile checks a data file's SHA-256 against the manifest.
func VerifyFile(f packs.FileSpec, data []byte) error {
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), f.SHA256) {
		return fmt.Errorf("checksum mismatch for %s", f.File)
	}
	return nil
}

// BuildArchive creates a reproducible pack zip (fixed timestamps, sorted entries).
func BuildArchive(manifest packs.Manifest, files map[string][]byte) ([]byte, error) {
	if err := packs.ValidateManifest(manifest); err != nil {
		return nil, err
	}
	mb, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	names := []string{"manifest.json"}
	for _, f := range manifest.Files {
		names = append(names, f.File)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		var data []byte
		if name == "manifest.json" {
			data = mb
		} else {
			var ok bool
			data, ok = files[name]
			if !ok {
				return nil, fmt.Errorf("missing pack file %s", name)
			}
		}
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
		hdr.SetModTime(fixedTime)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
