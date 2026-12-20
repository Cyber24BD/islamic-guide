package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/daily"
)

// DailyService is the Wails-bound facade for the daily module.
type DailyService struct{ rt *app.Runtime }

// NewDailyService creates the daily facade.
func NewDailyService(rt *app.Runtime) *DailyService { return &DailyService{rt: rt} }

// GetToday returns today's daily card.
func (s *DailyService) GetToday() (daily.Card, error) { return s.rt.Daily.GetToday() }

// GetByDate returns the daily card for a date.
func (s *DailyService) GetByDate(date string) (daily.Card, error) {
	return s.rt.Daily.GetByDate(date)
}

// MarkRead marks the ayah or hadith of a date as read and returns the next one.
func (s *DailyService) MarkRead(date, kind string) (daily.Card, error) {
	return s.rt.Daily.MarkRead(date, kind)
}

// Next replaces the ayah or hadith of a date with a new one.
func (s *DailyService) Next(date, kind string) (daily.Card, error) {
	return s.rt.Daily.Next(date, kind)
}

// ToggleSaved toggles the saved flag.
func (s *DailyService) ToggleSaved(date, kind string) (daily.Card, error) {
	return s.rt.Daily.ToggleSaved(date, kind)
}

// History lists daily read/saved records.
func (s *DailyService) History(from, to string) ([]daily.HistoryItem, error) {
	return s.rt.Daily.History(from, to)
}

// GetReminderSettings returns daily reminder settings.
func (s *DailyService) GetReminderSettings() daily.ReminderSettings {
	return s.rt.Daily.GetReminderSettings()
}

// SetReminderSettings updates daily reminder settings.
func (s *DailyService) SetReminderSettings(r daily.ReminderSettings) (daily.ReminderSettings, error) {
	return s.rt.Daily.SetReminderSettings(r)
}
