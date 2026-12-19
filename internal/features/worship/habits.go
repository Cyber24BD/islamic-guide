package worship

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

func validateHabitFields(name, targetType string, targetValue int) (string, error) {
	name = strings.TrimSpace(name)
	n := len([]rune(name))
	if n < 1 || n > 80 {
		return "", fmt.Errorf("%w: habit name must be 1-80 characters", ErrValidation)
	}
	if targetType == "" {
		targetType = "check"
	}
	if targetType != "check" && targetType != "count" {
		return "", fmt.Errorf("%w: targetType must be check or count", ErrValidation)
	}
	if targetValue < 1 || targetValue > 10000 {
		return "", fmt.Errorf("%w: targetValue must be between 1 and 10000", ErrValidation)
	}
	return name, nil
}

// ListHabits returns habits in creation order. Archived habits are excluded unless requested.
func (s *Service) ListHabits(includeArchived bool) ([]Habit, error) {
	q := `SELECT id, name_bn, icon, target_type, target_value, schedule, created_at, updated_at, archived_at FROM habits`
	if !includeArchived {
		q += ` WHERE archived_at=''`
	}
	q += ` ORDER BY archived_at != '', id`
	rows, err := s.st.DB().Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Habit{}
	for rows.Next() {
		h, err := scanHabit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

type rowScanner interface{ Scan(dest ...any) error }

func scanHabit(r rowScanner) (Habit, error) {
	var h Habit
	err := r.Scan(&h.ID, &h.NameBn, &h.Icon, &h.TargetType, &h.TargetValue, &h.Schedule, &h.CreatedAt, &h.UpdatedAt, &h.ArchivedAt)
	return h, err
}

// GetHabit loads one habit by id.
func (s *Service) GetHabit(id int64) (Habit, error) {
	h, err := scanHabit(s.st.DB().QueryRow(`SELECT id, name_bn, icon, target_type, target_value, schedule, created_at, updated_at, archived_at FROM habits WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Habit{}, ErrNotFound
	}
	return h, err
}

// AddHabit creates a habit.
func (s *Service) AddHabit(name, icon, targetType string, targetValue int) (Habit, error) {
	name, err := validateHabitFields(name, targetType, targetValue)
	if err != nil {
		return Habit{}, err
	}
	if targetType == "" {
		targetType = "check"
	}
	icon = strings.TrimSpace(icon)
	if len([]rune(icon)) > 40 {
		icon = string([]rune(icon)[:40])
	}
	now := s.stamp()
	res, err := s.st.DB().Exec(`INSERT INTO habits(name_bn, icon, target_type, target_value, schedule, created_at, updated_at) VALUES(?,?,?,?,'daily',?,?)`,
		name, icon, targetType, targetValue, now, now)
	if err != nil {
		return Habit{}, err
	}
	id, _ := res.LastInsertId()
	s.changed("habit_added", id)
	return s.GetHabit(id)
}

// UpdateHabit changes a habit's name, icon and target.
func (s *Service) UpdateHabit(id int64, name, icon, targetType string, targetValue int) (Habit, error) {
	if _, err := s.GetHabit(id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return Habit{}, err
		}
		return Habit{}, err
	}
	name, err := validateHabitFields(name, targetType, targetValue)
	if err != nil {
		return Habit{}, err
	}
	if targetType == "" {
		targetType = "check"
	}
	if _, err := s.st.DB().Exec(`UPDATE habits SET name_bn=?, icon=?, target_type=?, target_value=?, updated_at=? WHERE id=?`,
		name, strings.TrimSpace(icon), targetType, targetValue, s.stamp(), id); err != nil {
		return Habit{}, err
	}
	s.changed("habit_updated", id)
	return s.GetHabit(id)
}

// ArchiveHabit soft-deletes a habit, keeping its log history.
func (s *Service) ArchiveHabit(id int64) (Habit, error) {
	if _, err := s.GetHabit(id); err != nil {
		return Habit{}, err
	}
	now := s.stamp()
	if _, err := s.st.DB().Exec(`UPDATE habits SET archived_at=?, updated_at=? WHERE id=? AND archived_at=''`, now, now, id); err != nil {
		return Habit{}, err
	}
	s.changed("habit_archived", id)
	return s.GetHabit(id)
}

// DeleteHabit permanently deletes a habit and its logs.
func (s *Service) DeleteHabit(id int64) error {
	res, err := s.st.DB().Exec(`DELETE FROM habits WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	s.changed("habit_deleted", id)
	return nil
}

// LogHabit records a habit value for a date (empty = today). A value <= 0 clears the log.
func (s *Service) LogHabit(habitID int64, date string, value int) (HabitLog, error) {
	h, err := s.GetHabit(habitID)
	if err != nil {
		return HabitLog{}, err
	}
	if h.ArchivedAt != "" {
		return HabitLog{}, fmt.Errorf("%w: habit is archived", ErrValidation)
	}
	d, err := s.normalizeDate(date)
	if err != nil {
		return HabitLog{}, err
	}
	if value < 0 || value > 10000 {
		return HabitLog{}, fmt.Errorf("%w: value must be between 0 and 10000", ErrValidation)
	}
	if value == 0 {
		if _, err := s.st.DB().Exec(`DELETE FROM habit_logs WHERE habit_id=? AND date=?`, habitID, d); err != nil {
			return HabitLog{}, err
		}
		s.changed("habit_logged", habitID)
		return HabitLog{HabitID: habitID, Date: d, Value: 0}, nil
	}
	if _, err := s.st.DB().Exec(`INSERT INTO habit_logs(habit_id, date, value, created_at) VALUES(?,?,?,?)
		ON CONFLICT(habit_id, date) DO UPDATE SET value=excluded.value`,
		habitID, d, value, s.stamp()); err != nil {
		return HabitLog{}, err
	}
	s.changed("habit_logged", habitID)
	var log HabitLog
	err = s.st.DB().QueryRow(`SELECT id, habit_id, date, value, note, created_at FROM habit_logs WHERE habit_id=? AND date=?`, habitID, d).
		Scan(&log.ID, &log.HabitID, &log.Date, &log.Value, &log.Note, &log.CreatedAt)
	return log, err
}

// HabitHistory returns logs between from and to (inclusive, optional) plus computed streaks.
func (s *Service) HabitHistory(habitID int64, from, to string) (HabitHistory, error) {
	h, err := s.GetHabit(habitID)
	if err != nil {
		return HabitHistory{}, err
	}
	for _, d := range []string{from, to} {
		if d != "" && !validDate(d) {
			return HabitHistory{}, fmt.Errorf("%w: dates must be YYYY-MM-DD", ErrValidation)
		}
	}
	q := `SELECT id, habit_id, date, value, note, created_at FROM habit_logs WHERE habit_id=?`
	args := []any{habitID}
	if from != "" {
		q += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		q += ` AND date <= ?`
		args = append(args, to)
	}
	q += ` ORDER BY date`
	rows, err := s.st.DB().Query(q, args...)
	if err != nil {
		return HabitHistory{}, err
	}
	defer rows.Close()
	out := HabitHistory{Habit: h, Logs: []HabitLog{}}
	for rows.Next() {
		var l HabitLog
		if err := rows.Scan(&l.ID, &l.HabitID, &l.Date, &l.Value, &l.Note, &l.CreatedAt); err != nil {
			return HabitHistory{}, err
		}
		out.Logs = append(out.Logs, l)
	}
	if err := rows.Err(); err != nil {
		return HabitHistory{}, err
	}
	streak, best, done := s.computeStreaks(habitID, h.TargetValue)
	out.Streak, out.BestStreak, out.DoneDays = streak, best, done
	return out, nil
}

// habitProgress computes today's progress for one habit.
func (s *Service) habitProgress(h Habit, date string) (HabitProgress, error) {
	p := HabitProgress{Habit: h}
	err := s.st.DB().QueryRow(`SELECT value FROM habit_logs WHERE habit_id=? AND date=?`, h.ID, date).Scan(&p.Value)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	p.Done = p.Value >= h.TargetValue
	if h.TargetValue > 0 {
		p.Percent = round1(float64(p.Value) * 100 / float64(h.TargetValue))
		if p.Percent > 100 {
			p.Percent = 100
		}
	}
	streak, _, _ := s.computeStreaks(h.ID, h.TargetValue)
	p.Streak = streak
	return p, nil
}

// computeStreaks returns (current streak ending today or yesterday, best streak, total done days).
func (s *Service) computeStreaks(habitID int64, target int) (int, int, int) {
	rows, err := s.st.DB().Query(`SELECT date, value FROM habit_logs WHERE habit_id=? AND value >= ? ORDER BY date`, habitID, target)
	if err != nil {
		return 0, 0, 0
	}
	defer rows.Close()
	days := map[string]bool{}
	var dates []string
	for rows.Next() {
		var d string
		var v int
		if err := rows.Scan(&d, &v); err != nil {
			continue
		}
		days[d] = true
		dates = append(dates, d)
	}
	done := len(dates)
	best, run := 0, 0
	var prev time.Time
	for _, d := range dates {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			continue
		}
		if !prev.IsZero() && t.Equal(prev.AddDate(0, 0, 1)) {
			run++
		} else {
			run = 1
		}
		if run > best {
			best = run
		}
		prev = t
	}
	now := s.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	cursor := today
	if !days[cursor.Format("2006-01-02")] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	streak := 0
	for days[cursor.Format("2006-01-02")] {
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak, best, done
}
