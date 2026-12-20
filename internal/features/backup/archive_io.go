package backup

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func readZipEntry(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: entry %q exceeds its size limit", ErrUnsafeArchive, f.Name)
	}
	return data, nil
}

func hashZipEntry(f *zip.File, limit uint64) (string, int64, error) {
	rc, err := f.Open()
	if err != nil {
		return "", 0, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	defer rc.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(rc, int64(limit)+1))
	if err != nil {
		return "", 0, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	if uint64(n) > limit {
		return "", 0, fmt.Errorf("%w: entry %q is too large", ErrUnsafeArchive, f.Name)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// extractArchive extracts a validated archive into stagingDir with bounded
// reads and a second checksum verification of the extracted database.
func extractArchive(path, stagingDir string, lim archiveLimits, want Manifest) (string, string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", "", fmt.Errorf("%w: অবৈধ ZIP আর্কাইভ", ErrValidation)
	}
	defer zr.Close()
	var total uint64
	var stagedDB, stagedAttach string
	seen := map[string]bool{}
	for _, f := range zr.File {
		if seen[f.Name] {
			return "", "", fmt.Errorf("%w: duplicate entry %q", ErrUnsafeArchive, f.Name)
		}
		seen[f.Name] = true
		kind, err := classifyEntry(f.Name)
		if err != nil {
			return "", "", err
		}
		if kind == entryDir {
			continue
		}
		if f.UncompressedSize64 > lim.maxEntryBytes {
			return "", "", fmt.Errorf("%w: entry %q is too large", ErrUnsafeArchive, f.Name)
		}
		total += f.UncompressedSize64
		if total > lim.maxTotalBytes {
			return "", "", fmt.Errorf("%w: archive expands beyond the size limit", ErrUnsafeArchive)
		}
		var dest string
		switch kind {
		case entryManifest:
			dest = filepath.Join(stagingDir, manifestEntryName)
		case entrySettings:
			dest = filepath.Join(stagingDir, settingsEntryName)
		case entryDB:
			dest = filepath.Join(stagingDir, dbEntryName)
			stagedDB = dest
		case entryAttachment:
			rel := filepath.FromSlash(strings.TrimPrefix(f.Name, attachEntryPrefix))
			dest = filepath.Join(stagingDir, "attachments", rel)
			if stagedAttach == "" {
				stagedAttach = filepath.Join(stagingDir, "attachments")
			}
		}
		if err := writeZipEntry(f, stagingDir, dest, lim); err != nil {
			return "", "", err
		}
	}
	if stagedDB == "" {
		return "", "", fmt.Errorf("%w: database entry is missing", ErrValidation)
	}
	sum, size, err := hashFile(stagedDB)
	if err != nil {
		return "", "", err
	}
	if size != int64(want.DBSize) || !strings.EqualFold(sum, want.DBSHA256) {
		return "", "", fmt.Errorf("%w: extracted database does not match the manifest", ErrChecksum)
	}
	if stagedAttach == "" {
		stagedAttach = filepath.Join(stagingDir, "attachments")
		if err := os.MkdirAll(stagedAttach, 0o700); err != nil {
			return "", "", err
		}
	}
	return stagedDB, stagedAttach, nil
}

func writeZipEntry(f *zip.File, stagingDir, dest string, lim archiveLimits) error {
	rel, err := filepath.Rel(stagingDir, dest)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("%w: entry %q escapes the staging folder", ErrUnsafeArchive, f.Name)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrValidation, err)
	}
	defer rc.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrValidation, err)
	}
	limit := int64(lim.maxEntryBytes)
	if limit > int64(f.UncompressedSize64) {
		limit = int64(f.UncompressedSize64)
	}
	n, copyErr := io.Copy(out, io.LimitReader(rc, limit+1))
	closeErr := out.Close()
	if copyErr != nil {
		return fmt.Errorf("%w: %v", ErrUnsafeArchive, copyErr)
	}
	if closeErr != nil {
		return closeErr
	}
	if n > limit || n != int64(f.UncompressedSize64) {
		return fmt.Errorf("%w: entry %q size mismatch", ErrUnsafeArchive, f.Name)
	}
	return nil
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// buildZip packs the staging folder (manifest.json, settings.json, db,
// attachments) into a zip file on disk without buffering the archive in memory.
func buildZip(stagingDir, destZip string, modified time.Time) error {
	var files []string
	err := filepath.WalkDir(stagingDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(files)
	out, err := os.OpenFile(destZip, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(out)
	for _, path := range files {
		rel, err := filepath.Rel(stagingDir, path)
		if err != nil {
			_ = zw.Close()
			_ = out.Close()
			return err
		}
		header := &zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate, Modified: modified}
		w, err := zw.CreateHeader(header)
		if err != nil {
			_ = zw.Close()
			_ = out.Close()
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			_ = zw.Close()
			_ = out.Close()
			return err
		}
		_, copyErr := io.Copy(w, src)
		_ = src.Close()
		if copyErr != nil {
			_ = zw.Close()
			_ = out.Close()
			return copyErr
		}
	}
	if err := zw.Close(); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
