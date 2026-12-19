package content

import (
	"context"
	"errors"
	"os"
)

// Compact runs VACUUM to reclaim free pages after pack removals and returns the
// database size in bytes before and after compaction.
func (r *Registry) Compact(ctx context.Context) (int64, int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	before := fileSize(r.store.Path())
	if _, err := r.store.DB().ExecContext(ctx, `VACUUM`); err != nil {
		return before, before, err
	}
	return before, fileSize(r.store.Path()), nil
}

// FreePages returns the SQLite freelist count (used by tests and diagnostics).
func (r *Registry) FreePages() int {
	var n int
	_ = r.store.DB().QueryRow(`PRAGMA freelist_count`).Scan(&n)
	return n
}

// InstallFromArchiveFile reads a pack zip from disk and installs it.
func (r *Registry) InstallFromArchiveFile(ctx context.Context, path string) (PackInfo, error) {
	st, err := os.Stat(path)
	if err != nil {
		return PackInfo{}, err
	}
	if st.IsDir() {
		return PackInfo{}, errors.New("content: expected a pack archive file")
	}
	if st.Size() > MaxArchiveBytes {
		return PackInfo{}, errors.New("content: pack archive exceeds size limit")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return PackInfo{}, err
	}
	return r.InstallArchive(ctx, raw, false)
}
