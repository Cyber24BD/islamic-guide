// Package backup implements backup creation, validation and restore for the
// local data directory (SQLite snapshot, attachments, manifest, settings).
package backup

import (
	"context"
	"errors"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

const (
	// FormatName identifies Islamic Guide backup archives.
	FormatName = "islamic-guide-backup"
	// FormatVersion is the archive layout version written by this build.
	FormatVersion = 1

	// Triggers recorded in backup_runs.trigger.
	TriggerManual     = "manual"
	TriggerScheduled  = "schedule"
	TriggerPreRestore = "pre_restore"

	// Run statuses recorded in backup_runs.status.
	StatusRunning = "running"
	StatusOK      = "ok"
	StatusFailed  = "failed"

	// DefaultRetention is the number of backup files kept per target folder.
	DefaultRetention = 10
	// DefaultAutoTime is the local time of the daily automatic backup.
	DefaultAutoTime = "02:00"

	filePrefix = "islamic-guide-backup-"
	fileSuffix = ".zip"
	fileLayout = "20060102-150405"

	dbEntryName       = "islamic-guide.db"
	manifestEntryName = "manifest.json"
	settingsEntryName = "settings.json"
	attachEntryPrefix = "attachments/"
)

var (
	// ErrBusy marks a backup/restore request while another operation is running.
	ErrBusy = errors.New("backup: another backup or restore is in progress")
	// ErrNotFound marks a missing server/backup file.
	ErrNotFound = errors.New("backup: not found")
	// ErrValidation marks invalid input or an unsupported manifest.
	ErrValidation = errors.New("backup: validation error")
	// ErrUnsafeArchive marks an archive that violates the safety limits.
	ErrUnsafeArchive = errors.New("backup: unsafe archive")
	// ErrSchemaNewer marks a backup created by a newer app schema.
	ErrSchemaNewer = errors.New("backup: archive schema is newer than this app")
	// ErrChecksum marks a database checksum mismatch.
	ErrChecksum = errors.New("backup: database checksum mismatch")
)

// Paths carries the data-directory locations the backup feature needs. The app
// composition root fills it from platform.Paths.
type Paths struct {
	DataDir           string
	DBPath            string
	AttachDir         string
	DefaultBackupsDir string
}

// Item is one backup archive visible in the target folder.
type Item struct {
	RunID     int64  `json:"runId,omitempty"`
	Path      string `json:"path"`
	FileName  string `json:"fileName"`
	SizeBytes int64  `json:"sizeBytes"`
	Trigger   string `json:"trigger"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// Run is one backup_runs row.
type Run struct {
	ID        int64  `json:"id"`
	Path      string `json:"path"`
	SizeBytes int64  `json:"sizeBytes"`
	Trigger   string `json:"trigger"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"createdAt"`
}

// Config is the backup-related settings view.
type Config struct {
	TargetFolder string `json:"targetFolder"`
	Retention    int    `json:"retention"`
	AutoEnabled  bool   `json:"autoEnabled"`
	AutoTime     string `json:"autoTime"`
}

// Status summarizes backup health for Settings.
type Status struct {
	Config       Config `json:"config"`
	Backups      int    `json:"backups"`
	TotalBytes   int64  `json:"totalBytes"`
	Running      bool   `json:"running"`
	LastRun      *Run   `json:"lastRun,omitempty"`
	NextAutoAt   string `json:"nextAutoAt,omitempty"`
	LastBackupAt string `json:"lastBackupAt,omitempty"`
}

// ManifestPack is one installed content pack recorded in manifest.json.
type ManifestPack struct {
	ID       string `json:"packId"`
	Version  string `json:"version"`
	Checksum string `json:"checksum"`
}

// ManifestMigration is one applied schema migration recorded in manifest.json.
type ManifestMigration struct {
	Module  string `json:"module"`
	Version int    `json:"version"`
}

// Manifest is the manifest.json payload of a backup archive.
type Manifest struct {
	Format        string              `json:"format"`
	FormatVersion int                 `json:"formatVersion"`
	AppVersion    string              `json:"appVersion"`
	SchemaVersion int                 `json:"schemaVersion"`
	CreatedAt     string              `json:"createdAt"`
	Packs         []ManifestPack      `json:"packs"`
	RowCounts     map[string]int64    `json:"rowCounts"`
	Migrations    []ManifestMigration `json:"migrations"`
	DBFile        string              `json:"dbFile"`
	DBSize        int64               `json:"dbSize"`
	DBSHA256      string              `json:"dbSha256"`
}

// Validation is the user-facing result of checking a backup archive.
type Validation struct {
	OK          bool      `json:"ok"`
	Path        string    `json:"path"`
	FileName    string    `json:"fileName"`
	SizeBytes   int64     `json:"sizeBytes"`
	Entries     int       `json:"entries"`
	Attachments int       `json:"attachments"`
	Manifest    *Manifest `json:"manifest,omitempty"`
	Problems    []string  `json:"problems,omitempty"`
}

// PackDiff lists pack catalogue differences after a restore.
type PackDiff struct {
	Missing []string `json:"missing,omitempty"`
	Added   []string `json:"added,omitempty"`
}

// RestoreResult is returned after a successful restore.
type RestoreResult struct {
	RestoredFrom    string   `json:"restoredFrom"`
	SafetyBackup    *Item    `json:"safetyBackup,omitempty"`
	AppliedSettings int      `json:"appliedSettings"`
	Packs           PackDiff `json:"packs"`
	RestoredAt      string   `json:"restoredAt"`
}

// RestoreOptions controls restore behaviour.
type RestoreOptions struct {
	// SkipSafetyBackup disables the automatic pre_restore backup (not recommended).
	SkipSafetyBackup bool `json:"skipSafetyBackup,omitempty"`
}

// Host mediates the runtime lifecycle steps of a restore (stop jobs/streams,
// close the database, reopen + migrate it and restart services afterwards).
type Host interface {
	BeforeRestore(ctx context.Context) error
	AfterRestore(ctx context.Context) error
	Resume(ctx context.Context) error
}

// PackSource reads installed packs for the manifest and re-installs bundled
// packs after a restore (implemented in the app layer over content.Registry).
type PackSource interface {
	InstalledPacks(ctx context.Context) ([]ManifestPack, error)
	EnsureBundled(ctx context.Context) error
}

// Deps configures the backup service.
type Deps struct {
	Paths      Paths
	Store      *store.Store
	Bus        *events.Bus
	Packs      PackSource
	Host       Host
	AppVersion string
	Migrations []store.Migration
	Now        func() time.Time
}

func nowText(t time.Time) string { return t.UTC().Format(time.RFC3339) }
