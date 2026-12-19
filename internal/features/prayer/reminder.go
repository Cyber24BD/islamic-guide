package prayer

import (
	"fmt"
	"sync"
	"time"

	"islamic-guide/internal/features/prayer/engine"
	"islamic-guide/internal/kernel/events"
)

// ReminderChecker tracks which prayer reminders have already fired today so the
// scheduler can poll every few seconds without repeating notifications.
type ReminderChecker struct {
	mu   sync.Mutex
	seen map[string]bool
}

// NewReminderChecker creates an empty checker.
func NewReminderChecker() *ReminderChecker {
	return &ReminderChecker{seen: map[string]bool{}}
}

// FiredReminder is one reminder that should be shown to the user.
type FiredReminder struct {
	Prayer  string `json:"prayer"`
	Date    string `json:"date"`
	Time    string `json:"time"`
	Offset  int    `json:"offsetMin"`
	TitleBn string `json:"titleBn"`
	BodyBn  string `json:"bodyBn"`
}

// Due returns reminders whose moment has arrived at now and that have not fired yet.
func (s *Service) Due(now time.Time) []FiredReminder {
	settings, err := s.GetSettings()
	if err != nil {
		return nil
	}
	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		return nil
	}
	local := now.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	t, err := s.compute(settings, day, loc)
	if err != nil {
		return nil
	}
	times := map[string]float64{"fajr": t.Fajr, "dhuhr": t.Dhuhr, "asr": t.Asr, "maghrib": t.Maghrib, "isha": t.Isha}
	var out []FiredReminder
	for _, key := range prayerOrder {
		rem, ok := settings.Reminders[key]
		if !ok || !rem.Enabled {
			continue
		}
		target := day.Add(time.Duration(int(times[key]+float64(rem.OffsetMin)) * int(time.Minute)))
		diff := local.Sub(target)
		if diff < 0 || diff > 10*time.Minute {
			continue
		}
		date := day.Format("2006-01-02")
		if s.checker != nil && s.checker.Mark(date, key, rem.OffsetMin) {
			out = append(out, firedFor(key, rem.OffsetMin, date, engine.Clock(times[key])))
		}
	}
	return out
}

func firedFor(key string, offset int, date, clock string) FiredReminder {
	name := PrayerNameBn(key)
	body := fmt.Sprintf("%s ওয়াক্ত শুরু হয়েছে — %s", name, clock)
	if offset < 0 {
		body = fmt.Sprintf("%s ওয়াক্তের %d মিনিট বাকি — %s", name, -offset, clock)
	} else if offset > 0 {
		body = fmt.Sprintf("%s ওয়াক্ত শুরু হয়েছে %d মিনিট আগে — %s", name, offset, clock)
	}
	return FiredReminder{Prayer: key, Date: date, Time: clock, Offset: offset, TitleBn: name + " ওয়াক্ত", BodyBn: body}
}

// Mark records a reminder key and reports whether it was new (true = fire now).
func (c *ReminderChecker) Mark(date, prayer string, offset int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.seen) > 64 {
		c.seen = map[string]bool{}
	}
	key := fmt.Sprintf("%s|%s|%d", date, prayer, offset)
	if c.seen[key] {
		return false
	}
	c.seen[key] = true
	return true
}

// Emit fires reminder events for all due reminders.
func (s *Service) EmitDue(now time.Time) int {
	due := s.Due(now)
	if s.bus == nil {
		return 0
	}
	for i, d := range due {
		s.bus.Emit(events.ReminderFired, events.ReminderPayload{
			Module: "prayer", EntityID: int64(i), Title: d.TitleBn, Body: d.BodyBn,
			DueDate: d.Date, DueTime: d.Time,
		})
	}
	return len(due)
}
