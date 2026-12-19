package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/calendar"
)

// CalendarService is the Wails-bound facade for the calendar module.
type CalendarService struct{ rt *app.Runtime }

// NewCalendarService creates the calendar facade.
func NewCalendarService(rt *app.Runtime) *CalendarService { return &CalendarService{rt: rt} }

// HijriToday returns today's Hijri date with Bangla labels.
func (s *CalendarService) HijriToday() (calendar.HijriDate, error) {
	return s.rt.Calendar.HijriToday()
}

// ConvertDate converts a date from Gregorian or Hijri to all representations.
func (s *CalendarService) ConvertDate(date, from string) (calendar.ConvertResult, error) {
	return s.rt.Calendar.ConvertDate(date, from)
}

// MonthView returns a Hijri month with Gregorian and Bangla overlays.
func (s *CalendarService) MonthView(hijriYear, hijriMonth int) (calendar.MonthView, error) {
	return s.rt.Calendar.MonthView(hijriYear, hijriMonth)
}

// GregorianMonthView returns a Gregorian month with Hijri and Bangla overlays.
func (s *CalendarService) GregorianMonthView(year, month int) (calendar.GregorianMonthView, error) {
	return s.rt.Calendar.GregorianMonthView(year, month)
}

// ListObservances lists observance occurrences for a Hijri year.
func (s *CalendarService) ListObservances(hijriYear int) ([]calendar.Observance, error) {
	return s.rt.Calendar.ListObservances(hijriYear)
}

// ListEvents lists events overlapping a date range.
func (s *CalendarService) ListEvents(from, to string) ([]calendar.Event, error) {
	return s.rt.Calendar.ListEvents(from, to)
}

// EventsOn lists events active on a date.
func (s *CalendarService) EventsOn(date string) ([]calendar.Event, error) {
	return s.rt.Calendar.EventsOn(date)
}

// Upcoming lists upcoming events.
func (s *CalendarService) Upcoming(limit int) ([]calendar.Event, error) {
	return s.rt.Calendar.Upcoming(limit)
}

// GetEvent returns one event.
func (s *CalendarService) GetEvent(id int64) (calendar.Event, error) {
	return s.rt.Calendar.GetEvent(id)
}

// CreateEvent creates a calendar event.
func (s *CalendarService) CreateEvent(in calendar.EventInput) (calendar.Event, error) {
	return s.rt.Calendar.CreateEvent(in)
}

// UpdateEvent updates a calendar event.
func (s *CalendarService) UpdateEvent(id int64, in calendar.EventInput) (calendar.Event, error) {
	return s.rt.Calendar.UpdateEvent(id, in)
}

// DeleteEvent deletes a calendar event.
func (s *CalendarService) DeleteEvent(id int64) error { return s.rt.Calendar.DeleteEvent(id) }

// HijriAdjustment returns the configured Hijri day adjustment.
func (s *CalendarService) HijriAdjustment() int { return s.rt.Calendar.HijriAdjustment() }

// SetHijriAdjustment sets the Hijri day adjustment (-1, 0 or 1).
func (s *CalendarService) SetHijriAdjustment(days int) error {
	return s.rt.Calendar.SetHijriAdjustment(days)
}
