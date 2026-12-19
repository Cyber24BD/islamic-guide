package calendar

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var colorRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

const eventSelect = `SELECT id, title, description, start_date, start_time, end_date, all_day, basis,
	hijri_year, hijri_month, hijri_day, reminder_minutes, color, tag, created_at, updated_at FROM calendar_events`

type rowScanner interface{ Scan(dest ...any) error }

func scanEvent(r rowScanner) (Event, error) {
	var e Event
	var allDay int
	err := r.Scan(&e.ID, &e.Title, &e.Description, &e.StartDate, &e.StartTime, &e.EndDate, &allDay, &e.Basis,
		&e.HijriYear, &e.HijriMonth, &e.HijriDay, &e.ReminderMinutes, &e.Color, &e.Tag, &e.CreatedAt, &e.UpdatedAt)
	e.AllDay = allDay == 1
	return e, err
}

func validateEventInput(in EventInput) error {
	n := len([]rune(strings.TrimSpace(in.Title)))
	if n < 1 || n > 200 {
		return fmt.Errorf("%w: title must be 1-200 characters", ErrValidation)
	}
	if len([]rune(in.Description)) > 5000 {
		return fmt.Errorf("%w: description is too long", ErrValidation)
	}
	if in.ReminderMinutes < 0 || in.ReminderMinutes > 10080 {
		return fmt.Errorf("%w: reminderMinutes must be between 0 and 10080", ErrValidation)
	}
	if in.Color != "" && !colorRe.MatchString(in.Color) {
		return fmt.Errorf("%w: color must be a palette name", ErrValidation)
	}
	if len([]rune(strings.TrimSpace(in.Tag))) > 40 {
		return fmt.Errorf("%w: tag is too long", ErrValidation)
	}
	if in.Basis != "" && in.Basis != "gregorian" && in.Basis != "hijri" {
		return fmt.Errorf("%w: basis must be gregorian or hijri", ErrValidation)
	}
	return nil
}

// normalizeEvent validates the input and resolves dates/times to a stored Event.
func (s *Service) normalizeEvent(in EventInput) (Event, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.StartTime = strings.TrimSpace(in.StartTime)
	in.StartDate = strings.TrimSpace(in.StartDate)
	in.EndDate = strings.TrimSpace(in.EndDate)
	in.Color = strings.TrimSpace(in.Color)
	in.Tag = strings.TrimSpace(in.Tag)
	in.Basis = strings.ToLower(strings.TrimSpace(in.Basis))
	if in.Basis == "" {
		in.Basis = "gregorian"
	}
	if err := validateEventInput(in); err != nil {
		return Event{}, err
	}
	ev := Event{
		Title: in.Title, Description: in.Description, Basis: in.Basis, AllDay: in.AllDay,
		ReminderMinutes: in.ReminderMinutes, Color: in.Color, Tag: in.Tag,
	}
	switch in.Basis {
	case "gregorian":
		y, m, d, ok := parseISODate(in.StartDate)
		if !ok || !validCivil(y, m, d) {
			return Event{}, fmt.Errorf("%w: startDate must be a valid YYYY-MM-DD date", ErrValidation)
		}
		ev.StartDate = isoDate(y, m, d)
		ev.EndDate = ev.StartDate
		if in.EndDate != "" {
			ey, em, ed, ok := parseISODate(in.EndDate)
			if !ok || !validCivil(ey, em, ed) {
				return Event{}, fmt.Errorf("%w: endDate must be a valid YYYY-MM-DD date", ErrValidation)
			}
			ev.EndDate = isoDate(ey, em, ed)
		}
		if ev.EndDate < ev.StartDate {
			return Event{}, fmt.Errorf("%w: endDate must not be before startDate", ErrValidation)
		}
	case "hijri":
		if in.HijriYear == 0 {
			today, err := s.HijriToday()
			if err != nil {
				return Event{}, err
			}
			in.HijriYear = today.Year
		}
		gy, gm, gd, err := s.toGregorian(Hijri{Year: in.HijriYear, Month: in.HijriMonth, Day: in.HijriDay})
		if err != nil {
			return Event{}, err
		}
		ev.StartDate = isoDate(gy, gm, gd)
		ev.EndDate = ev.StartDate
		ev.HijriYear, ev.HijriMonth, ev.HijriDay = in.HijriYear, in.HijriMonth, in.HijriDay
	}
	if ev.AllDay {
		ev.StartTime = ""
	} else if in.StartTime != "" {
		if _, err := time.Parse("15:04", in.StartTime); err != nil {
			return Event{}, fmt.Errorf("%w: startTime must be HH:MM", ErrValidation)
		}
		ev.StartTime = in.StartTime
	}
	return ev, nil
}

// GetEvent loads one event by id.
func (s *Service) GetEvent(id int64) (Event, error) {
	ev, err := scanEvent(s.st.DB().QueryRow(eventSelect+` WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Event{}, ErrNotFound
	}
	return ev, err
}

// ListEvents lists events overlapping [from, to] (both optional, inclusive).
func (s *Service) ListEvents(from, to string) ([]Event, error) {
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	q := eventSelect + ` WHERE 1=1`
	args := []any{}
	if from != "" {
		if _, _, _, ok := parseISODate(from); !ok {
			return nil, fmt.Errorf("%w: from must be YYYY-MM-DD", ErrValidation)
		}
		q += ` AND end_date >= ?`
		args = append(args, from)
	}
	if to != "" {
		if _, _, _, ok := parseISODate(to); !ok {
			return nil, fmt.Errorf("%w: to must be YYYY-MM-DD", ErrValidation)
		}
		q += ` AND start_date <= ?`
		args = append(args, to)
	}
	q += ` ORDER BY start_date, start_time, id`
	rows, err := s.st.DB().Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		ev, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// EventsOn returns events active on a Gregorian date.
func (s *Service) EventsOn(date string) ([]Event, error) {
	if _, _, _, ok := parseISODate(strings.TrimSpace(date)); !ok {
		return nil, fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	date = strings.TrimSpace(date)
	return s.ListEvents(date, date)
}

// Upcoming returns events ending on or after today, soonest first.
func (s *Service) Upcoming(limit int) ([]Event, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := s.st.DB().Query(eventSelect+` WHERE end_date >= ? ORDER BY start_date, start_time, id LIMIT ?`, s.today(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		ev, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// CreateEvent validates and stores a new event.
func (s *Service) CreateEvent(in EventInput) (Event, error) {
	ev, err := s.normalizeEvent(in)
	if err != nil {
		return Event{}, err
	}
	now := s.stamp()
	allDay := 0
	if ev.AllDay {
		allDay = 1
	}
	res, err := s.st.DB().Exec(`INSERT INTO calendar_events(title, description, start_date, start_time, end_date, all_day, basis,
		hijri_year, hijri_month, hijri_day, reminder_minutes, color, tag, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		ev.Title, ev.Description, ev.StartDate, ev.StartTime, ev.EndDate, allDay, ev.Basis,
		ev.HijriYear, ev.HijriMonth, ev.HijriDay, ev.ReminderMinutes, ev.Color, ev.Tag, now, now)
	if err != nil {
		return Event{}, err
	}
	id, _ := res.LastInsertId()
	s.changed("event_created", id)
	return s.GetEvent(id)
}

// UpdateEvent replaces an existing event's fields and resets its reminder state.
func (s *Service) UpdateEvent(id int64, in EventInput) (Event, error) {
	if _, err := s.GetEvent(id); err != nil {
		return Event{}, err
	}
	ev, err := s.normalizeEvent(in)
	if err != nil {
		return Event{}, err
	}
	allDay := 0
	if ev.AllDay {
		allDay = 1
	}
	res, err := s.st.DB().Exec(`UPDATE calendar_events SET title=?, description=?, start_date=?, start_time=?, end_date=?, all_day=?,
		basis=?, hijri_year=?, hijri_month=?, hijri_day=?, reminder_minutes=?, color=?, tag=?, reminder_sent_at='', updated_at=? WHERE id=?`,
		ev.Title, ev.Description, ev.StartDate, ev.StartTime, ev.EndDate, allDay, ev.Basis,
		ev.HijriYear, ev.HijriMonth, ev.HijriDay, ev.ReminderMinutes, ev.Color, ev.Tag, s.stamp(), id)
	if err != nil {
		return Event{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Event{}, ErrNotFound
	}
	s.changed("event_updated", id)
	return s.GetEvent(id)
}

// DeleteEvent removes an event.
func (s *Service) DeleteEvent(id int64) error {
	res, err := s.st.DB().Exec(`DELETE FROM calendar_events WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	s.changed("event_deleted", id)
	return nil
}
