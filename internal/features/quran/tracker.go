package quran

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"islamic-guide/internal/kernel/events"
)

type rowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}

var errInvalidTrackerMode = errors.New("tracker: mode must be reading or listening")

func normalizeTrackerMode(mode string) (string, error) {
	switch mode {
	case TrackerModeReading, TrackerModeListening:
		return mode, nil
	default:
		return "", errInvalidTrackerMode
	}
}

func (s *Service) trackerLocation() *time.Location {
	tz := s.st.GetSettingDefault("timezone", "Asia/Dhaka")
	if loc, err := time.LoadLocation(tz); err == nil {
		return loc
	}
	return time.Local
}

func (s *Service) emitTracker(p events.TrackerEventPayload) {
	if s.bus != nil {
		s.bus.Emit(events.QuranTrackerUpdated, p)
	}
}

func defaultTrackerSettings() TrackerSettings {
	return TrackerSettings{ReadingMonthlyGoal: 1, ListeningMonthlyGoal: 1, KhatmTargetDays: 30}
}

func loadTrackerSettingsRow(q rowQuerier) (TrackerSettings, error) {
	var st TrackerSettings
	err := q.QueryRow(`SELECT reading_monthly_goal, listening_monthly_goal, khatm_target_days
		FROM quran_tracker_settings WHERE id=1`).
		Scan(&st.ReadingMonthlyGoal, &st.ListeningMonthlyGoal, &st.KhatmTargetDays)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultTrackerSettings(), nil
	}
	if err != nil {
		return TrackerSettings{}, err
	}
	return st, nil
}

// GetTrackerSettings returns the saved tracker goals and target duration.
func (s *Service) GetTrackerSettings() (TrackerSettings, error) {
	return loadTrackerSettingsRow(s.st.DB())
}

// UpdateTrackerSettings validates and persists reading/listening goals and khatm target days.
func (s *Service) UpdateTrackerSettings(in TrackerSettings) (TrackerSettings, error) {
	if in.ReadingMonthlyGoal < 0 || in.ReadingMonthlyGoal > 100 {
		return TrackerSettings{}, errors.New("tracker: reading monthly goal must be between 0 and 100")
	}
	if in.ListeningMonthlyGoal < 0 || in.ListeningMonthlyGoal > 100 {
		return TrackerSettings{}, errors.New("tracker: listening monthly goal must be between 0 and 100")
	}
	if in.KhatmTargetDays < 1 || in.KhatmTargetDays > 365 {
		return TrackerSettings{}, errors.New("tracker: khatm target days must be between 1 and 365")
	}
	if _, err := s.st.DB().Exec(`INSERT INTO quran_tracker_settings(id, reading_monthly_goal, listening_monthly_goal, khatm_target_days, updated_at)
		VALUES(1,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET reading_monthly_goal=excluded.reading_monthly_goal,
			listening_monthly_goal=excluded.listening_monthly_goal,
			khatm_target_days=excluded.khatm_target_days,
			updated_at=excluded.updated_at`,
		in.ReadingMonthlyGoal, in.ListeningMonthlyGoal, in.KhatmTargetDays, nowUTC()); err != nil {
		return TrackerSettings{}, err
	}
	s.emitTracker(events.TrackerEventPayload{Action: "settings_updated"})
	return in, nil
}

// MarkSurahFinished marks one surah completed for reading or listening. When all
// 114 surahs are finished in a cycle, a permanent khatm completion is recorded
// and the next cycle starts. Marking the same surah twice in a cycle is a no-op.
func (s *Service) MarkSurahFinished(mode string, surah int) (MarkSurahResult, error) {
	mode, err := normalizeTrackerMode(mode)
	if err != nil {
		return MarkSurahResult{}, err
	}
	if surah < 1 || surah > 114 {
		return MarkSurahResult{}, ErrNotFound
	}
	loc := s.trackerLocation()
	now := s.clock().In(loc)
	nowTS := now.UTC().Format(time.RFC3339)

	tx, err := s.st.DB().Begin()
	if err != nil {
		return MarkSurahResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	cycleID, startedAt, err := ensureTrackerCycle(tx, mode, nowTS)
	if err != nil {
		return MarkSurahResult{}, err
	}
	var already int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM quran_tracker_progress WHERE mode=? AND cycle_id=? AND surah_id=?`,
		mode, cycleID, surah).Scan(&already); err != nil {
		return MarkSurahResult{}, err
	}
	if already > 0 {
		count, err := trackerProgressCount(tx, mode, cycleID)
		if err != nil {
			return MarkSurahResult{}, err
		}
		return MarkSurahResult{Mode: mode, SurahID: surah, CycleID: cycleID, CompletedSurahs: count}, nil
	}
	if _, err := tx.Exec(`INSERT INTO quran_tracker_progress(mode, cycle_id, surah_id, completed_at) VALUES(?,?,?,?)`,
		mode, cycleID, surah, nowTS); err != nil {
		return MarkSurahResult{}, err
	}
	count, err := trackerProgressCount(tx, mode, cycleID)
	if err != nil {
		return MarkSurahResult{}, err
	}
	completed := count >= trackerTotalSurahs
	if completed {
		startTime, _ := time.Parse(time.RFC3339, startedAt)
		days := calendarDays(startTime.In(loc), now)
		if _, err := tx.Exec(`INSERT INTO quran_khatm_completions(mode, cycle_id, started_at, completed_at, year, month, duration_days)
			VALUES(?,?,?,?,?,?,?)`, mode, cycleID, startedAt, nowTS, now.Year(), int(now.Month()), days); err != nil {
			return MarkSurahResult{}, err
		}
		if _, err := tx.Exec(`DELETE FROM quran_tracker_progress WHERE mode=? AND cycle_id=?`, mode, cycleID); err != nil {
			return MarkSurahResult{}, err
		}
		if _, err := tx.Exec(`UPDATE quran_tracker_cycles SET cycle_id=?, started_at=?, updated_at=? WHERE mode=?`,
			cycleID+1, nowTS, nowTS, mode); err != nil {
			return MarkSurahResult{}, err
		}
	} else if _, err := tx.Exec(`UPDATE quran_tracker_cycles SET updated_at=? WHERE mode=?`, nowTS, mode); err != nil {
		return MarkSurahResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return MarkSurahResult{}, err
	}
	action := "surah_finished"
	if completed {
		action = "khatm_completed"
	}
	s.emitTracker(events.TrackerEventPayload{
		Mode: mode, Action: action, CycleID: cycleID, CompletedSurahs: count, KhatmCompleted: completed,
	})
	return MarkSurahResult{
		Mode: mode, SurahID: surah, CycleID: cycleID, CompletedSurahs: count, KhatmCompleted: completed,
	}, nil
}

func ensureTrackerCycle(tx *sql.Tx, mode, nowTS string) (int, string, error) {
	var cycleID int
	var startedAt string
	err := tx.QueryRow(`SELECT cycle_id, started_at FROM quran_tracker_cycles WHERE mode=?`, mode).Scan(&cycleID, &startedAt)
	if errors.Is(err, sql.ErrNoRows) {
		cycleID, startedAt = 1, nowTS
		if _, err := tx.Exec(`INSERT INTO quran_tracker_cycles(mode, cycle_id, started_at, updated_at) VALUES(?,1,?,?)`,
			mode, startedAt, nowTS); err != nil {
			return 0, "", err
		}
		return cycleID, startedAt, nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("tracker cycle: %w", err)
	}
	return cycleID, startedAt, nil
}

func trackerProgressCount(q rowQuerier, mode string, cycleID int) (int, error) {
	var n int
	if err := q.QueryRow(`SELECT COUNT(*) FROM quran_tracker_progress WHERE mode=? AND cycle_id=?`, mode, cycleID).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// calendarDays returns the inclusive number of local calendar days between two
// times (same day counts as 1 day).
func calendarDays(start, end time.Time) int {
	sy, sm, sd := start.Date()
	ey, em, ed := end.Date()
	a := time.Date(sy, sm, sd, 0, 0, 0, 0, time.UTC)
	b := time.Date(ey, em, ed, 0, 0, 0, 0, time.UTC)
	days := int(b.Sub(a).Hours()/24) + 1
	if days < 1 {
		days = 1
	}
	return days
}

func (s *Service) currentTrackerCycle(mode string, targetDays int) (TrackerCycle, error) {
	out := TrackerCycle{Mode: mode, CycleID: 1, TotalSurahs: trackerTotalSurahs, TargetDays: targetDays}
	var startedAt string
	err := s.st.DB().QueryRow(`SELECT cycle_id, started_at FROM quran_tracker_cycles WHERE mode=?`, mode).Scan(&out.CycleID, &startedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.StartedAt = startedAt
	count, err := trackerProgressCount(s.st.DB(), mode, out.CycleID)
	if err != nil {
		return out, err
	}
	out.CompletedSurahs = count
	out.Percent = float64(count) * 100 / float64(trackerTotalSurahs)
	return out, nil
}
