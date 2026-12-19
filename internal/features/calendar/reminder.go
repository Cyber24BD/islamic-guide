package calendar

import (
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
)

// EmitDue checks events whose reminder window has arrived and emits a
// reminder:fired event for each (at most once per event). It returns how many
// reminders fired.
func (s *Service) EmitDue(now time.Time) int {
	loc := s.location()
	local := now.In(loc)
	today := local.Format("2006-01-02")
	horizon := local.AddDate(0, 0, 9).Format("2006-01-02")
	rows, err := s.st.DB().Query(`SELECT id, title, start_date, start_time, reminder_minutes FROM calendar_events
		WHERE reminder_minutes > 0 AND reminder_sent_at = '' AND start_date >= ? AND start_date <= ?`, today, horizon)
	if err != nil {
		return 0
	}
	type due struct {
		id        int64
		title     string
		startDate string
		startTime string
		trigger   time.Time
		windowEnd time.Time
	}
	var list []due
	for rows.Next() {
		var d due
		var rem int
		if err := rows.Scan(&d.id, &d.title, &d.startDate, &d.startTime, &rem); err != nil {
			continue
		}
		y, m, day, ok := parseISODate(d.startDate)
		if !ok {
			continue
		}
		hh, mm := 0, 0
		if d.startTime != "" {
			if t, err := time.Parse("15:04", d.startTime); err == nil {
				hh, mm = t.Hour(), t.Minute()
			}
		}
		d.trigger = time.Date(y, time.Month(m), day, hh, mm, 0, 0, loc).Add(-time.Duration(rem) * time.Minute)
		d.windowEnd = d.trigger.Add(10 * time.Minute)
		start := time.Date(y, time.Month(m), day, hh, mm, 0, 0, loc)
		if start.Before(d.windowEnd) {
			d.windowEnd = start
		}
		list = append(list, d)
	}
	_ = rows.Close()
	fired := 0
	nowStr := s.stamp()
	for _, d := range list {
		if local.Before(d.trigger) || !local.Before(d.windowEnd) {
			continue
		}
		res, err := s.st.DB().Exec(`UPDATE calendar_events SET reminder_sent_at=? WHERE id=? AND reminder_sent_at=''`, nowStr, d.id)
		if err != nil {
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		fired++
		body := strings.TrimSpace(d.title)
		dueTime := d.startTime
		if dueTime == "" {
			dueTime = "00:00"
		}
		if s.bus != nil {
			s.bus.Emit(events.ReminderFired, events.ReminderPayload{
				Module: "calendar", EntityID: d.id, Title: "ক্যালেন্ডার রিমাইন্ডার", Body: body,
				DueDate: d.startDate, DueTime: dueTime,
			})
		}
	}
	return fired
}
