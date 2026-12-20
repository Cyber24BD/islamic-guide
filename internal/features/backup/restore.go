package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"islamic-guide/internal/kernel/store"
)

var settingKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,60}$`)

// RestoreBackup validates, extracts and applies a backup archive. A pre-restore
// safety backup is created first unless SkipSafetyBackup is set.
func (s *Service) RestoreBackup(ctx context.Context, path string, opts RestoreOptions) (RestoreResult, error) {
	if !s.opMu.TryLock() {
		return RestoreResult{}, ErrBusy
	}
	defer s.opMu.Unlock()
	s.running.Store(true)
	defer s.running.Store(false)
	return s.restoreLocked(ctx, path, opts)
}

func (s *Service) restoreLocked(ctx context.Context, path string, opts RestoreOptions) (RestoreResult, error) {
	var result RestoreResult
	if err := ctx.Err(); err != nil {
		return result, err
	}
	s.emitProgress(0, "validate", 5, "")
	info, err := inspectArchive(path, s.limits, s)
	if err != nil {
		return result, err
	}

	stagingDir, err := os.MkdirTemp(s.dataDir(), "islamic-guide-restore-*")
	if err != nil {
		return result, fmt.Errorf("backup: create restore staging: %w", err)
	}
	defer func() { _ = os.RemoveAll(stagingDir) }()

	s.emitProgress(0, "extract", 15, "")
	stagedDB, stagedAttach, err := extractArchive(path, stagingDir, s.limits, info.manifest)
	if err != nil {
		return result, err
	}

	// Extract before the safety backup: retention pruning during the safety
	// backup may remove the source archive from the target folder.
	var safety *Item
	if !opts.SkipSafetyBackup {
		s.emitProgress(0, "safety_backup", 30, "")
		item, err := s.createBackupLocked(ctx, TriggerPreRestore)
		if err != nil {
			return result, fmt.Errorf("backup: pre-restore safety backup failed: %w", err)
		}
		safety = &item
	}

	dbPath := s.paths.DBPath
	if dbPath == "" && s.st != nil {
		dbPath = s.st.Path()
	}
	if dbPath == "" {
		return result, errors.New("backup: database path is unknown")
	}
	attachDir := s.paths.AttachDir
	if attachDir == "" {
		attachDir = filepath.Join(s.dataDir(), "attachments")
	}

	// Remember the source archive's run metadata before swapping the database;
	// the restored snapshot does not contain the run row recorded after it was
	// created, so it is re-inserted to keep triggers accurate in the list.
	var sourceRun *Run
	if runs := s.runsByPath(); len(runs) > 0 {
		if r, ok := runs[path]; ok {
			cp := r
			sourceRun = &cp
		}
	}

	// Keep this device's backup folder across restore; the archived database may
	// carry a path from another machine.
	var localFolder string
	if s.st != nil && s.st.DB() != nil {
		localFolder = s.st.GetSettingDefault("backup_folder", "")
	}

	host := s.hostImpl()
	s.emitProgress(0, "quiesce", 45, "")
	if err := host.BeforeRestore(ctx); err != nil {
		return result, fmt.Errorf("backup: pause services: %w", err)
	}

	s.emitProgress(0, "swap", 55, "")
	swapped, err := swapIn(dbPath, attachDir, stagedDB, stagedAttach)
	if err != nil {
		_ = host.AfterRestore(context.Background())
		_ = host.Resume(context.Background())
		return result, fmt.Errorf("backup: replace data files: %w", err)
	}

	if err := host.AfterRestore(ctx); err != nil {
		// The restored database could not be opened/migrated; put the old
		// database and attachments back so the app remains usable.
		_ = host.BeforeRestore(context.Background())
		swapped.rollback()
		_ = host.AfterRestore(context.Background())
		_ = host.Resume(context.Background())
		return result, fmt.Errorf("backup: reopen restored database: %w", err)
	}
	swapped.commit()

	// Carry run metadata for the safety backup and source archive into the
	// restored database so ListBackups keeps showing the right triggers.
	if safety != nil {
		if id, err := s.insertRunRecord(safety.Path, safety.SizeBytes, TriggerPreRestore, StatusOK, "", safety.CreatedAt); err == nil {
			safety.RunID = id
		}
	}
	if sourceRun != nil {
		if _, ok := s.runsByPath()[sourceRun.Path]; !ok {
			_, _ = s.insertRunRecord(sourceRun.Path, sourceRun.SizeBytes, sourceRun.Trigger, StatusOK, "", sourceRun.CreatedAt)
		}
	}

	s.emitProgress(0, "settings", 70, "")
	applied, err := s.applyRestoredSettings(info.settings)
	if err != nil {
		_ = host.Resume(context.Background())
		return result, fmt.Errorf("backup: restore settings: %w", err)
	}
	s.preserveLocalFolder(localFolder)

	s.emitProgress(0, "packs", 85, "")
	diff := s.reconcilePacks(ctx, info.manifest.Packs)
	_ = host.Resume(ctx)

	result = RestoreResult{
		RestoredFrom:    path,
		SafetyBackup:    safety,
		AppliedSettings: applied,
		Packs:           diff,
		RestoredAt:      nowText(s.now()),
	}
	s.emitProgress(0, "done", 100, "")
	if s.bus != nil {
		s.bus.Changed("backup", "restored")
		s.bus.Changed("settings", "restored")
		s.bus.Changed("content", "restored")
	}
	return result, nil
}

// applyRestoredSettings upserts non-secret, compatible settings from the backup.
// Machine-specific keys (backup_folder) are skipped so restore never points the
// target folder at a path from another device.
func (s *Service) applyRestoredSettings(restored map[string]string) (int, error) {
	if len(restored) == 0 {
		return 0, nil
	}
	if s.st.DB() == nil {
		return 0, errors.New("store: database is closed")
	}
	updates := map[string]string{}
	for k, v := range restored {
		if isSecretSetting(k) || k == "backup_folder" {
			continue
		}
		if !settingKeyPattern.MatchString(k) {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) > 8192 {
			continue
		}
		if err := store.ValidateSetting(k, v); err != nil {
			continue
		}
		updates[k] = v
	}
	if len(updates) == 0 {
		return 0, nil
	}
	if err := s.st.SetSettings(updates); err != nil {
		return 0, err
	}
	return len(updates), nil
}

// preserveLocalFolder restores the pre-restore machine-specific backup folder
// setting, since the archived database may hold a path from another device.
func (s *Service) preserveLocalFolder(local string) {
	if s.st == nil || s.st.DB() == nil {
		return
	}
	cur, ok, err := s.st.GetSetting("backup_folder")
	if err != nil {
		return
	}
	local = strings.TrimSpace(local)
	if (!ok && local == "") || (ok && strings.TrimSpace(cur) == local) {
		return
	}
	if local == "" {
		_ = s.st.DeleteSetting("backup_folder")
		return
	}
	_ = s.st.SetSetting("backup_folder", local)
}

// reconcilePacks re-installs bundled packs that are missing in the restored
// database and reports packs that were added or are still missing.
func (s *Service) reconcilePacks(ctx context.Context, fromManifest []ManifestPack) PackDiff {
	var diff PackDiff
	if s.packs == nil {
		return diff
	}
	_ = s.packs.EnsureBundled(ctx)
	installed, err := s.packs.InstalledPacks(ctx)
	if err != nil {
		return diff
	}
	inManifest := map[string]bool{}
	for _, p := range fromManifest {
		inManifest[p.ID] = true
	}
	inInstalled := map[string]bool{}
	for _, p := range installed {
		inInstalled[p.ID] = true
		if !inManifest[p.ID] {
			diff.Added = append(diff.Added, p.ID)
		}
	}
	for _, p := range fromManifest {
		if !inInstalled[p.ID] {
			diff.Missing = append(diff.Missing, p.ID)
		}
	}
	sort.Strings(diff.Added)
	sort.Strings(diff.Missing)
	return diff
}

// swapState tracks the live files replaced during a restore so they can be
// rolled back when reopening the restored database fails.
type swapState struct {
	dbPath, attachDir string
	dbOld, attachOld  string
	hadDB, hadAttach  bool
}

func swapIn(dbPath, attachDir, stagedDB, stagedAttach string) (*swapState, error) {
	st := &swapState{
		dbPath:    dbPath,
		attachDir: attachDir,
		dbOld:     dbPath + ".restore-old",
		attachOld: attachDir + ".restore-old",
	}
	_ = os.Remove(st.dbOld)
	_ = os.RemoveAll(st.attachOld)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	if _, err := os.Stat(dbPath); err == nil {
		if err := os.Rename(dbPath, st.dbOld); err != nil {
			return nil, err
		}
		st.hadDB = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := moveFile(stagedDB, dbPath); err != nil {
		st.rollback()
		return nil, err
	}
	if _, err := os.Stat(attachDir); err == nil {
		if err := os.Rename(attachDir, st.attachOld); err != nil {
			st.rollback()
			return nil, err
		}
		st.hadAttach = true
	} else if !errors.Is(err, os.ErrNotExist) {
		st.rollback()
		return nil, err
	}
	if err := moveDir(stagedAttach, attachDir); err != nil {
		st.rollback()
		return nil, err
	}
	return st, nil
}

func (st *swapState) rollback() {
	_ = os.Remove(st.dbPath)
	_ = os.Remove(st.dbPath + "-wal")
	_ = os.Remove(st.dbPath + "-shm")
	if st.hadDB {
		if _, err := os.Stat(st.dbOld); err == nil {
			_ = os.Rename(st.dbOld, st.dbPath)
		}
	}
	_ = os.RemoveAll(st.attachDir)
	if st.hadAttach {
		if _, err := os.Stat(st.attachOld); err == nil {
			_ = os.Rename(st.attachOld, st.attachDir)
		}
	}
}

func (st *swapState) commit() {
	if st.hadDB {
		_ = os.Remove(st.dbOld)
	}
	if st.hadAttach {
		_ = os.RemoveAll(st.attachOld)
	}
}

func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	tmp := dst + ".restore-new"
	_ = os.Remove(tmp)
	if err := copyFile(src, tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func moveDir(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if _, err := copyDirFiles(src, dst); err != nil {
		_ = os.RemoveAll(dst)
		return err
	}
	return nil
}
