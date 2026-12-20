package services

import (
	"context"

	"islamic-guide/internal/app"
	"islamic-guide/internal/features/backup"
)

// BackupService is the Wails-bound facade for backup creation, listing,
// validation and restore.
type BackupService struct{ rt *app.Runtime }

// NewBackupService creates the backup facade.
func NewBackupService(rt *app.Runtime) *BackupService { return &BackupService{rt: rt} }

// Status returns backup settings and health.
func (s *BackupService) Status() (backup.Status, error) { return s.rt.Backup.Status() }

// ListBackups lists backup archives in the target folder, newest first.
func (s *BackupService) ListBackups() ([]backup.Item, error) { return s.rt.Backup.ListBackups() }

// ValidateBackup checks an archive before restoring.
func (s *BackupService) ValidateBackup(path string) backup.Validation {
	return s.rt.Backup.ValidateBackup(path)
}

// BackupNow creates a manual backup.
func (s *BackupService) BackupNow() (backup.Item, error) {
	return s.rt.Backup.CreateBackup(context.Background(), backup.TriggerManual)
}

// RestoreBackup restores a backup archive after creating a safety backup.
func (s *BackupService) RestoreBackup(path string, opts backup.RestoreOptions) (backup.RestoreResult, error) {
	return s.rt.Backup.RestoreBackup(context.Background(), path, opts)
}

// DeleteBackup removes one archive from the target folder.
func (s *BackupService) DeleteBackup(path string) error {
	return s.rt.Backup.DeleteBackup(path)
}

// SetRetention updates how many backups are kept in the target folder.
func (s *BackupService) SetRetention(n int) (backup.Config, error) {
	return s.rt.Backup.SetRetention(n)
}

// SetAuto toggles automatic daily backups and sets the time (HH:MM).
func (s *BackupService) SetAuto(enabled bool, timeHHMM string) (backup.Config, error) {
	return s.rt.Backup.SetAuto(enabled, timeHHMM)
}

// SetTargetFolder changes the backup target folder.
func (s *BackupService) SetTargetFolder(dir string) (backup.Config, error) {
	return s.rt.Backup.SetTargetFolder(dir)
}
