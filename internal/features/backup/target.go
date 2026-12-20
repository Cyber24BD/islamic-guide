package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Target stores finished backup archives. FolderTarget is the v1 provider;
// future providers (cloud sync) reuse the same zip builder.
type Target interface {
	Save(ctx context.Context, name string, r io.Reader) (path string, size int64, err error)
	List(ctx context.Context) ([]TargetFile, error)
	Delete(ctx context.Context, path string) error
}

// TargetFile is one archive stored in a target.
type TargetFile struct {
	Name      string
	Path      string
	SizeBytes int64
	ModTime   time.Time
}

// FolderTarget stores backup archives as files in one directory.
type FolderTarget struct{ Dir string }

// NewFolderTarget opens (creating when needed) a folder target.
func NewFolderTarget(dir string) (*FolderTarget, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" || strings.ContainsAny(dir, "\x00") {
		return nil, fmt.Errorf("%w: backup folder is invalid", ErrValidation)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("%w: backup folder is invalid", ErrValidation)
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return nil, fmt.Errorf("backup: create folder: %w", err)
	}
	return &FolderTarget{Dir: abs}, nil
}

func validBackupFileName(name string) bool {
	if name == "" || name != filepath.Base(name) || strings.ContainsAny(name, `/\:`) {
		return false
	}
	return strings.HasPrefix(name, filePrefix) && strings.HasSuffix(name, fileSuffix) && len(name) > len(filePrefix)+len(fileSuffix)
}

// Save writes a new archive atomically; existing files are never overwritten.
func (t *FolderTarget) Save(ctx context.Context, name string, r io.Reader) (string, int64, error) {
	if err := ctx.Err(); err != nil {
		return "", 0, err
	}
	if !validBackupFileName(name) {
		return "", 0, fmt.Errorf("%w: invalid backup file name", ErrValidation)
	}
	dest := filepath.Join(t.Dir, name)
	if _, err := os.Lstat(dest); err == nil {
		return "", 0, fmt.Errorf("%w: backup file already exists", ErrValidation)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", 0, err
	}
	tmp, err := os.CreateTemp(t.Dir, ".backup-*.tmp")
	if err != nil {
		return "", 0, err
	}
	tmpName := tmp.Name()
	fail := func(err error) (string, int64, error) {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", 0, err
	}
	n, err := io.Copy(tmp, r)
	if err != nil {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", 0, err
	}
	_ = os.Chmod(tmpName, 0o600)
	if err := os.Rename(tmpName, dest); err != nil {
		_ = os.Remove(tmpName)
		return "", 0, err
	}
	return dest, n, nil
}

// List returns backup archives in the folder (other files are ignored).
func (t *FolderTarget) List(ctx context.Context) ([]TargetFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(t.Dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []TargetFile{}, nil
		}
		return nil, err
	}
	out := []TargetFile{}
	for _, e := range entries {
		if e.IsDir() || !validBackupFileName(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		out = append(out, TargetFile{
			Name: e.Name(), Path: filepath.Join(t.Dir, e.Name()), SizeBytes: info.Size(), ModTime: info.ModTime(),
		})
	}
	return out, nil
}

// Delete removes one backup archive inside the folder.
func (t *FolderTarget) Delete(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("%w: invalid backup path", ErrValidation)
	}
	rel, err := filepath.Rel(t.Dir, abs)
	if err != nil || rel == "." || rel != filepath.Base(rel) || !validBackupFileName(rel) {
		return fmt.Errorf("%w: backup path is outside the target folder", ErrValidation)
	}
	if err := os.Remove(abs); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// createdAtFromName parses islamic-guide-backup-YYYYMMDD-HHmmss[-N].zip.
func createdAtFromName(name string, mod time.Time, now func() time.Time) time.Time {
	base := strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileSuffix)
	loc := now().Location()
	if t, err := time.ParseInLocation(fileLayout, base, loc); err == nil {
		return t
	}
	if i := strings.LastIndex(base, "-"); i > 0 {
		if t, err := time.ParseInLocation(fileLayout, base[:i], loc); err == nil {
			return t
		}
	}
	return mod
}

// uniqueBackupName returns an unused archive name for the given service time.
func uniqueBackupName(existing map[string]bool, now time.Time) string {
	base := filePrefix + now.Format(fileLayout)
	if !existing[base+fileSuffix] {
		return base + fileSuffix
	}
	for i := 2; i < 1000; i++ {
		name := fmt.Sprintf("%s-%d%s", base, i, fileSuffix)
		if !existing[name] {
			return name
		}
	}
	return fmt.Sprintf("%s-%d%s", base, now.UnixNano(), fileSuffix)
}
