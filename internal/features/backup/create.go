package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (s *Service) dataDir() string {
	if s.paths.DataDir != "" {
		return s.paths.DataDir
	}
	if s.paths.DBPath != "" {
		return filepath.Dir(s.paths.DBPath)
	}
	if s.st != nil {
		return s.st.DataDir()
	}
	return "."
}

// CreateBackup creates a complete backup archive and returns its metadata.
func (s *Service) CreateBackup(ctx context.Context, trigger string) (Item, error) {
	switch trigger {
	case TriggerManual, TriggerScheduled, TriggerPreRestore:
	default:
		return Item{}, fmt.Errorf("%w: unknown backup trigger %q", ErrValidation, trigger)
	}
	if !s.opMu.TryLock() {
		return Item{}, ErrBusy
	}
	defer s.opMu.Unlock()
	s.running.Store(true)
	defer s.running.Store(false)
	return s.createBackupLocked(ctx, trigger)
}

// createBackupLocked assumes s.opMu is held.
func (s *Service) createBackupLocked(ctx context.Context, trigger string) (Item, error) {
	if err := ctx.Err(); err != nil {
		return Item{}, err
	}
	now := s.now()
	stagingDir, err := os.MkdirTemp(s.dataDir(), "islamic-guide-backup-*")
	if err != nil {
		return Item{}, fmt.Errorf("backup: create staging folder: %w", err)
	}
	defer func() { _ = os.RemoveAll(stagingDir) }()

	// 1. Consistent database snapshot via VACUUM INTO. The run row is inserted
	// after the snapshot so the archived database never contains a phantom
	// "running" backup_runs row for the backup that is being created.
	s.emitProgress(0, "snapshot", 5, "")
	dbFile := filepath.Join(stagingDir, dbEntryName)
	if err := s.vacuumInto(dbFile); err != nil {
		err = fmt.Errorf("backup: snapshot database: %w", err)
		if id, ierr := s.insertRun(trigger); ierr == nil {
			_ = s.finishRun(id, "", 0, StatusFailed, err.Error())
		}
		s.emitProgress(0, "error", 100, err.Error())
		return Item{}, err
	}
	if err := ctx.Err(); err != nil {
		return Item{}, err
	}

	runID, err := s.insertRun(trigger)
	if err != nil {
		return Item{}, err
	}
	item := Item{RunID: runID, Trigger: trigger, Status: StatusOK, CreatedAt: nowText(now)}
	fail := func(err error) (Item, error) {
		_ = s.finishRun(runID, "", 0, StatusFailed, err.Error())
		s.emitProgress(runID, "error", 100, err.Error())
		s.changed("failed", runID)
		return Item{}, err
	}

	// 2. Attachments (regular files only, symlinks skipped).
	s.emitProgress(runID, "attachments", 25, "")
	attachDir := s.paths.AttachDir
	if attachDir == "" {
		attachDir = filepath.Join(s.dataDir(), "attachments")
	}
	if _, err := copyDirFiles(attachDir, filepath.Join(stagingDir, "attachments")); err != nil {
		return fail(fmt.Errorf("backup: copy attachments: %w", err))
	}
	if err := ctx.Err(); err != nil {
		return fail(err)
	}

	// 3. manifest.json with schema info, packs, row counts and DB checksum.
	s.emitProgress(runID, "manifest", 55, "")
	manifest, err := s.buildManifest(dbFile, now)
	if err != nil {
		return fail(err)
	}
	if err := writeJSONFile(filepath.Join(stagingDir, manifestEntryName), manifest); err != nil {
		return fail(fmt.Errorf("backup: write manifest: %w", err))
	}

	// 4. settings.json without credential-like keys.
	settings, err := s.exportSettings()
	if err != nil {
		return fail(fmt.Errorf("backup: read settings: %w", err))
	}
	if err := writeJSONFile(filepath.Join(stagingDir, settingsEntryName), settings); err != nil {
		return fail(fmt.Errorf("backup: write settings: %w", err))
	}

	// 5. Zip staging and save to the target.
	s.emitProgress(runID, "zip", 75, "")
	zipFile, err := os.CreateTemp(s.dataDir(), ".backup-archive-*.zip.tmp")
	if err != nil {
		return fail(fmt.Errorf("backup: create zip temp: %w", err))
	}
	zipPath := zipFile.Name()
	_ = zipFile.Close()
	defer func() { _ = os.Remove(zipPath) }()
	if err := buildZip(stagingDir, zipPath, now); err != nil {
		return fail(fmt.Errorf("backup: build zip: %w", err))
	}
	target, err := s.target()
	if err != nil {
		return fail(err)
	}
	files, err := target.List(ctx)
	if err != nil {
		return fail(fmt.Errorf("backup: list target: %w", err))
	}
	existing := map[string]bool{}
	for _, f := range files {
		existing[f.Name] = true
	}
	name := uniqueBackupName(existing, now)
	f, err := os.Open(zipPath)
	if err != nil {
		return fail(err)
	}
	savedPath, size, saveErr := target.Save(ctx, name, f)
	_ = f.Close()
	if saveErr != nil {
		return fail(fmt.Errorf("backup: save archive: %w", saveErr))
	}

	// 6/7. Record the run and prune old archives beyond retention.
	if err := s.finishRun(runID, savedPath, size, StatusOK, ""); err != nil {
		return fail(fmt.Errorf("backup: record run: %w", err))
	}
	cfg := s.Config()
	s.pruneTarget(ctx, target, cfg.Retention, savedPath)

	item.Path = savedPath
	item.FileName = name
	item.SizeBytes = size
	item.Status = StatusOK
	item.CreatedAt = nowText(now)
	s.emitProgress(runID, "done", 100, "")
	s.changed("created", runID)
	return item, nil
}

// vacuumInto writes a consistent snapshot of the open database to dest.
func (s *Service) vacuumInto(dest string) error {
	db := s.st.DB()
	if db == nil {
		return errors.New("store: database is closed")
	}
	escaped := strings.ReplaceAll(dest, "'", "''")
	_, err := db.Exec(`VACUUM INTO '` + escaped + `'`)
	return err
}

func (s *Service) buildManifest(dbFile string, now time.Time) (Manifest, error) {
	sum, size, err := hashFile(dbFile)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: hash database: %w", err)
	}
	schemaVersion, migrations, err := s.schemaInfo()
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: schema info: %w", err)
	}
	packs := []ManifestPack{}
	if s.packs != nil {
		packs, err = s.packs.InstalledPacks(context.Background())
		if err != nil {
			return Manifest{}, fmt.Errorf("backup: list packs: %w", err)
		}
	}
	if packs == nil {
		packs = []ManifestPack{}
	}
	return Manifest{
		Format:        FormatName,
		FormatVersion: FormatVersion,
		AppVersion:    s.appVersion,
		SchemaVersion: schemaVersion,
		CreatedAt:     nowText(now),
		Packs:         packs,
		RowCounts:     s.tableRowCounts(),
		Migrations:    migrations,
		DBFile:        dbEntryName,
		DBSize:        size,
		DBSHA256:      sum,
	}, nil
}

func (s *Service) exportSettings() (map[string]string, error) {
	all, err := s.st.AllSettings()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for k, v := range all {
		if isSecretSetting(k) {
			continue
		}
		out[k] = v
	}
	return out, nil
}

// tableRowCounts returns row counts for application tables (FTS shadow tables
// and SQLite internals are omitted).
func (s *Service) tableRowCounts() map[string]int64 {
	out := map[string]int64{}
	db := s.st.DB()
	if db == nil {
		return out
	}
	skip := map[string]bool{}
	if rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND sql LIKE 'CREATE VIRTUAL TABLE%'`); err == nil {
		suffixes := []string{"_data", "_idx", "_content", "_docsize", "_config", "_segments", "_segdir", "_stat"}
		for rows.Next() {
			var name string
			if rows.Scan(&name) == nil {
				for _, suffix := range suffixes {
					skip[name+suffix] = true
				}
			}
		}
		_ = rows.Close()
	}
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return out
	}
	var names []string
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			names = append(names, name)
		}
	}
	_ = rows.Close()
	sort.Strings(names)
	for _, name := range names {
		if skip[name] {
			continue
		}
		quoted := `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
		var n int64
		if err := db.QueryRow(`SELECT COUNT(*) FROM ` + quoted).Scan(&n); err == nil {
			out[name] = n
		}
	}
	return out
}

func (s *Service) pruneTarget(ctx context.Context, target Target, retention int, keepPath string) {
	if retention < 1 {
		retention = DefaultRetention
	}
	files, err := target.List(ctx)
	if err != nil || len(files) <= retention {
		return
	}
	sort.SliceStable(files, func(i, j int) bool {
		ti := createdAtFromName(files[i].Name, files[i].ModTime, s.now)
		tj := createdAtFromName(files[j].Name, files[j].ModTime, s.now)
		if ti.Equal(tj) {
			return files[i].Name > files[j].Name
		}
		return ti.After(tj)
	})
	kept := 0
	for _, f := range files {
		if f.Path == keepPath {
			kept++
			continue
		}
		if kept < retention {
			kept++
			continue
		}
		if err := target.Delete(ctx, f.Path); err != nil {
			continue
		}
		if db := s.st.DB(); db != nil {
			_, _ = db.Exec(`DELETE FROM backup_runs WHERE path=?`, f.Path)
		}
	}
}

func (s *Service) pruneTargetForRetention(ctx context.Context, retention int) error {
	target, err := s.target()
	if err != nil {
		return err
	}
	s.pruneTarget(ctx, target, retention, "")
	return nil
}

// copyDirFiles copies regular files from srcDir to dstDir (creating dstDir
// even when the source is missing or empty). Symlinks and special files are skipped.
func copyDirFiles(srcDir, dstDir string) (int, error) {
	if err := os.MkdirAll(dstDir, 0o700); err != nil {
		return 0, err
	}
	if _, err := os.Stat(srcDir); errors.Is(err, os.ErrNotExist) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}
	count := 0
	err := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			return fmt.Errorf("path escapes source folder: %s", path)
		}
		dest := filepath.Join(dstDir, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
			return err
		}
		if err := copyFile(path, dest, 0o600); err != nil {
			return err
		}
		count++
		return nil
	})
	return count, err
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func writeJSONFile(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o600)
}
