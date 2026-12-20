package backup

import (
	"context"
	"time"
)

// CheckAutoBackup runs a scheduled backup when automatic backups are enabled
// and the most recent scheduled time has passed without a successful backup.
// It is called by the scheduler job (first tick after start acts as the
// startup stale check) and returns true when a backup was created.
func (s *Service) CheckAutoBackup(ctx context.Context) (bool, error) {
	cfg := s.Config()
	if !cfg.AutoEnabled || s.running.Load() {
		return false, nil
	}
	now := s.now()
	threshold := mostRecentSchedule(cfg.AutoTime, now)
	items, err := s.ListBackups()
	if err != nil {
		return false, err
	}
	var latest time.Time
	for _, it := range items {
		if it.Status != "" && it.Status != StatusOK {
			continue
		}
		t, err := time.Parse(time.RFC3339, it.CreatedAt)
		if err == nil && t.After(latest) {
			latest = t
		}
	}
	if !latest.IsZero() && !latest.Before(threshold) {
		return false, nil
	}
	s.autoMu.Lock()
	recentFail := !s.lastAutoFail.IsZero() && now.Sub(s.lastAutoFail) < 15*time.Minute
	s.autoMu.Unlock()
	if recentFail {
		return false, nil
	}
	if _, err := s.CreateBackup(ctx, TriggerScheduled); err != nil {
		s.autoMu.Lock()
		s.lastAutoFail = now
		s.autoMu.Unlock()
		return false, err
	}
	s.autoMu.Lock()
	s.lastAutoFail = time.Time{}
	s.autoMu.Unlock()
	return true, nil
}

// mostRecentSchedule returns the latest HH:MM occurrence at or before now.
func mostRecentSchedule(hhmm string, now time.Time) time.Time {
	parsed, err := time.Parse("15:04", hhmm)
	if err != nil {
		parsed, _ = time.Parse("15:04", DefaultAutoTime)
	}
	t := time.Date(now.Year(), now.Month(), now.Day(), parsed.Hour(), parsed.Minute(), 0, 0, now.Location())
	if t.After(now) {
		t = t.AddDate(0, 0, -1)
	}
	return t
}

// nextAutoTime returns the next HH:MM occurrence after now.
func (s *Service) nextAutoTime(hhmm string) time.Time {
	now := s.now()
	parsed, err := time.Parse("15:04", hhmm)
	if err != nil {
		parsed, _ = time.Parse("15:04", DefaultAutoTime)
	}
	t := time.Date(now.Year(), now.Month(), now.Day(), parsed.Hour(), parsed.Minute(), 0, 0, now.Location())
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}
