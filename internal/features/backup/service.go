package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// Service owns backup creation, listing, validation and restore.
type Service struct {
	paths       Paths
	st          *store.Store
	bus         *events.Bus
	packs       PackSource
	host        Host
	appVersion  string
	now         func() time.Time
	migrations  []store.Migration
	knownSchema map[string]int
	knownMax    int
	limits      archiveLimits

	opMu    sync.Mutex
	running atomic.Bool

	autoMu       sync.Mutex
	lastAutoFail time.Time
}

// NewService creates the backup service.
func NewService(d Deps) *Service {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	s := &Service{
		paths: d.Paths, st: d.Store, bus: d.Bus, packs: d.Packs, host: d.Host,
		appVersion: d.AppVersion, now: now, limits: defaultLimits(),
		knownSchema: map[string]int{"core": 1}, knownMax: 1,
	}
	s.migrations = append([]store.Migration(nil), d.Migrations...)
	for _, m := range s.migrations {
		if m.Module != "" && m.Version > s.knownSchema[m.Module] {
			s.knownSchema[m.Module] = m.Version
		}
		if m.Version > s.knownMax {
			s.knownMax = m.Version
		}
	}
	if d.AppVersion == "" {
		s.appVersion = "0.0.0"
	}
	return s
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) hostImpl() Host {
	if s.host != nil {
		return s.host
	}
	return defaultHost{svc: s}
}

func (s *Service) changed(action string, ids ...int64) {
	if s.bus != nil {
		s.bus.Changed("backup", action, ids...)
	}
}

func (s *Service) emitProgress(runID int64, stage string, percent int, message string) {
	if s.bus == nil {
		return
	}
	s.bus.Emit(events.BackupProgress, events.BackupProgressPayload{
		RunID: runID, Stage: stage, Percent: percent, Message: message,
	})
}

// Config returns the effective backup settings.
func (s *Service) Config() Config {
	cfg := Config{TargetFolder: s.paths.DefaultBackupsDir, Retention: DefaultRetention, AutoTime: DefaultAutoTime}
	if s.st == nil || s.st.DB() == nil {
		return cfg
	}
	folder := strings.TrimSpace(s.st.GetSettingDefault("backup_folder", ""))
	if folder == "" {
		folder = s.paths.DefaultBackupsDir
	}
	if abs, err := filepath.Abs(folder); err == nil {
		folder = abs
	}
	retention := DefaultRetention
	if n, err := strconv.Atoi(strings.TrimSpace(s.st.GetSettingDefault("backup_retention", ""))); err == nil && n >= 1 && n <= 100 {
		retention = n
	}
	autoEnabled := s.st.GetSettingDefault("backup_auto_enabled", "0") == "1"
	autoTime := strings.TrimSpace(s.st.GetSettingDefault("backup_time", DefaultAutoTime))
	if _, err := time.Parse("15:04", autoTime); err != nil {
		autoTime = DefaultAutoTime
	}
	cfg.TargetFolder = folder
	cfg.Retention = retention
	cfg.AutoEnabled = autoEnabled
	cfg.AutoTime = autoTime
	return cfg
}

// SetRetention updates how many backup files are kept in the target folder.
func (s *Service) SetRetention(n int) (Config, error) {
	if n < 1 || n > 100 {
		return s.Config(), fmt.Errorf("%w: retention must be between 1 and 100", ErrValidation)
	}
	if err := s.st.SetSetting("backup_retention", strconv.Itoa(n)); err != nil {
		return s.Config(), err
	}
	s.opMu.Lock()
	if target, err := s.target(); err == nil {
		s.pruneTarget(context.Background(), target, n, "")
	}
	s.opMu.Unlock()
	s.changed("settings")
	return s.Config(), nil
}

// SetAuto toggles the daily automatic backup and sets its local time (HH:MM).
func (s *Service) SetAuto(enabled bool, timeHHMM string) (Config, error) {
	timeHHMM = strings.TrimSpace(timeHHMM)
	if _, err := time.Parse("15:04", timeHHMM); err != nil || len(timeHHMM) != 5 {
		return s.Config(), fmt.Errorf("%w: time must use HH:MM", ErrValidation)
	}
	flag := "0"
	if enabled {
		flag = "1"
	}
	if err := s.st.SetSettings(map[string]string{"backup_auto_enabled": flag, "backup_time": timeHHMM}); err != nil {
		return s.Config(), err
	}
	s.changed("settings")
	return s.Config(), nil
}

// SetTargetFolder changes where backup archives are stored. An empty value
// restores the default folder under the data directory.
func (s *Service) SetTargetFolder(dir string) (Config, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		if err := s.st.DeleteSetting("backup_folder"); err != nil {
			return s.Config(), err
		}
		s.changed("settings")
		return s.Config(), nil
	}
	if len(dir) > 500 || strings.ContainsAny(dir, "\x00") {
		return s.Config(), fmt.Errorf("%w: invalid folder path", ErrValidation)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return s.Config(), fmt.Errorf("%w: invalid folder path", ErrValidation)
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return s.Config(), fmt.Errorf("%w: %v", ErrValidation, err)
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return s.Config(), fmt.Errorf("%w: folder does not exist", ErrValidation)
	}
	if err := s.st.SetSetting("backup_folder", abs); err != nil {
		return s.Config(), err
	}
	s.changed("settings")
	return s.Config(), nil
}

func (s *Service) target() (Target, error) {
	return NewFolderTarget(s.Config().TargetFolder)
}

// Status summarizes backup state for Settings.
func (s *Service) Status() (Status, error) {
	cfg := s.Config()
	st := Status{Config: cfg, Running: s.running.Load()}
	if cfg.AutoEnabled {
		st.NextAutoAt = nowText(s.nextAutoTime(cfg.AutoTime))
	}
	t, err := s.target()
	if err != nil {
		return st, err
	}
	files, err := t.List(context.Background())
	if err != nil {
		return st, err
	}
	st.Backups = len(files)
	for _, f := range files {
		st.TotalBytes += f.SizeBytes
	}
	if run, err := s.latestRun(); err == nil && run != nil {
		st.LastRun = run
		if run.Status == StatusOK {
			st.LastBackupAt = run.CreatedAt
		}
	}
	return st, nil
}

func (s *Service) latestRun() (*Run, error) {
	db := s.st.DB()
	if db == nil {
		return nil, nil
	}
	var r Run
	err := db.QueryRow(`SELECT id, path, size_bytes, trigger, status, error, created_at FROM backup_runs ORDER BY id DESC LIMIT 1`).
		Scan(&r.ID, &r.Path, &r.SizeBytes, &r.Trigger, &r.Status, &r.Error, &r.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func (s *Service) runsByPath() map[string]Run {
	out := map[string]Run{}
	db := s.st.DB()
	if db == nil {
		return out
	}
	rows, err := db.Query(`SELECT id, path, size_bytes, trigger, status, error, created_at FROM backup_runs ORDER BY id`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ID, &r.Path, &r.SizeBytes, &r.Trigger, &r.Status, &r.Error, &r.CreatedAt); err != nil {
			continue
		}
		out[r.Path] = r
	}
	return out
}

// ListBackups lists backup archives in the target folder, newest first.
func (s *Service) ListBackups() ([]Item, error) {
	t, err := s.target()
	if err != nil {
		return nil, err
	}
	files, err := t.List(context.Background())
	if err != nil {
		return nil, err
	}
	runs := s.runsByPath()
	items := make([]Item, 0, len(files))
	for _, f := range files {
		it := Item{Path: f.Path, FileName: f.Name, SizeBytes: f.SizeBytes, Trigger: TriggerManual, Status: StatusOK}
		if run, ok := runs[f.Path]; ok {
			it.RunID, it.Trigger, it.Status, it.CreatedAt = run.ID, run.Trigger, run.Status, run.CreatedAt
		}
		if it.CreatedAt == "" {
			it.CreatedAt = createdAtFromName(f.Name, f.ModTime, s.now).UTC().Format(time.RFC3339)
		}
		items = append(items, it)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].CreatedAt != items[j].CreatedAt {
			return items[i].CreatedAt > items[j].CreatedAt
		}
		return items[i].FileName > items[j].FileName
	})
	return items, nil
}

// DeleteBackup removes one backup archive from the target folder.
func (s *Service) DeleteBackup(path string) error {
	t, err := s.target()
	if err != nil {
		return err
	}
	if err := t.Delete(context.Background(), path); err != nil {
		return err
	}
	if db := s.st.DB(); db != nil {
		_, _ = db.Exec(`DELETE FROM backup_runs WHERE path=?`, path)
	}
	s.changed("deleted")
	return nil
}

func (s *Service) insertRun(trigger string) (int64, error) {
	res, err := s.st.DB().Exec(`INSERT INTO backup_runs(path, size_bytes, trigger, status, error, created_at) VALUES('',0,?,?, '',?)`,
		trigger, StatusRunning, nowText(s.now()))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// insertRunRecord inserts a fully populated backup_runs row (used to carry
// run metadata across a restore).
func (s *Service) insertRunRecord(path string, size int64, trigger, status, errMsg, createdAt string) (int64, error) {
	db := s.st.DB()
	if db == nil {
		return 0, errors.New("store: database is closed")
	}
	res, err := db.Exec(`INSERT INTO backup_runs(path, size_bytes, trigger, status, error, created_at) VALUES(?,?,?,?,?,?)`,
		path, size, trigger, status, errMsg, createdAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Service) finishRun(id int64, path string, size int64, status, errMsg string) error {
	_, err := s.st.DB().Exec(`UPDATE backup_runs SET path=?, size_bytes=?, status=?, error=? WHERE id=?`, path, size, status, errMsg, id)
	return err
}

func (s *Service) checkSchema(m Manifest) error {
	if m.SchemaVersion > s.knownMax {
		return fmt.Errorf("%w: backup schema v%d, supported v%d", ErrSchemaNewer, m.SchemaVersion, s.knownMax)
	}
	for _, mig := range m.Migrations {
		if known, ok := s.knownSchema[mig.Module]; !ok || mig.Version > known {
			return fmt.Errorf("%w: unknown migration %s v%d", ErrSchemaNewer, mig.Module, mig.Version)
		}
	}
	return nil
}

func (s *Service) schemaInfo() (int, []ManifestMigration, error) {
	rows, err := s.st.DB().Query(`SELECT module, version FROM schema_migrations ORDER BY module, version`)
	if err != nil {
		return 1, []ManifestMigration{}, nil
	}
	defer rows.Close()
	out := []ManifestMigration{}
	maxV := 1
	for rows.Next() {
		var m ManifestMigration
		if err := rows.Scan(&m.Module, &m.Version); err != nil {
			return 0, nil, err
		}
		if m.Version > maxV {
			maxV = m.Version
		}
		out = append(out, m)
	}
	return maxV, out, rows.Err()
}

// defaultHost is used in unit tests without an app runtime: it only closes and
// reopens the store and re-applies known migrations.
type defaultHost struct{ svc *Service }

func (h defaultHost) BeforeRestore(ctx context.Context) error { return h.svc.st.Close() }

func (h defaultHost) AfterRestore(ctx context.Context) error {
	if err := h.svc.st.Reopen(); err != nil {
		return err
	}
	if _, err := h.svc.st.Migrate(h.svc.migrations); err != nil {
		return err
	}
	return h.svc.st.RebuildAllFTS()
}

func (h defaultHost) Resume(ctx context.Context) error { return nil }
