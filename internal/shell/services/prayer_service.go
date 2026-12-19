package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/prayer"
)

// PrayerService is the Wails-bound facade for the prayer module.
type PrayerService struct{ rt *app.Runtime }

// NewPrayerService creates the prayer facade.
func NewPrayerService(rt *app.Runtime) *PrayerService { return &PrayerService{rt: rt} }

// GetSettings returns current prayer settings.
func (s *PrayerService) GetSettings() (prayer.Settings, error) { return s.rt.Prayer.GetSettings() }

// SetLocationCity sets the location from the built-in city list.
func (s *PrayerService) SetLocationCity(cityID string) (prayer.Settings, error) {
	return s.rt.Prayer.SetLocationCity(cityID)
}

// SetManualLocation stores custom coordinates.
func (s *PrayerService) SetManualLocation(nameBn string, lat, lon float64, tz string) (prayer.Settings, error) {
	return s.rt.Prayer.SetManualLocation(nameBn, lat, lon, tz)
}

// SetMethod updates the calculation method.
func (s *PrayerService) SetMethod(method, madhab, highLat string, fajrAngle, ishaAngle *float64, ishaMinutes *int) (prayer.Settings, error) {
	return s.rt.Prayer.SetMethod(method, madhab, highLat, fajrAngle, ishaAngle, ishaMinutes)
}

// SetAdjustments updates per-prayer minute adjustments.
func (s *PrayerService) SetAdjustments(a prayer.Adjustments) (prayer.Settings, error) {
	return s.rt.Prayer.SetAdjustments(a)
}

// SetReminders updates prayer reminder configuration.
func (s *PrayerService) SetReminders(in map[string]prayer.Reminder) (prayer.Settings, error) {
	return s.rt.Prayer.SetReminders(in)
}

// GetTimes returns prayer times for a date (empty = today).
func (s *PrayerService) GetTimes(date string) (prayer.DayTimes, error) {
	return s.rt.Prayer.GetTimes(date)
}

// GetMonth returns prayer times for a Gregorian month.
func (s *PrayerService) GetMonth(year, month int) ([]prayer.DayTimes, error) {
	return s.rt.Prayer.GetMonth(year, month)
}

// GetNextPrayer returns the next upcoming prayer.
func (s *PrayerService) GetNextPrayer() (prayer.NextPrayerInfo, error) {
	return s.rt.Prayer.GetNextPrayer(s.rt.Now())
}

// GetQibla returns the qibla direction for the saved location.
func (s *PrayerService) GetQibla() (prayer.QiblaInfo, error) { return s.rt.Prayer.GetQibla() }

// QiblaAt returns the qibla direction for arbitrary coordinates.
func (s *PrayerService) QiblaAt(lat, lon float64) (prayer.QiblaInfo, error) {
	return s.rt.Prayer.QiblaAt(lat, lon)
}

// ListCities searches the built-in city list.
func (s *PrayerService) ListCities(query string) []prayer.City { return s.rt.Prayer.ListCities(query) }

// MethodList returns supported calculation methods.
func (s *PrayerService) MethodList() []prayer.MethodInfo { return s.rt.Prayer.MethodList() }

// SaveManualLocation stores a custom location for reuse.
func (s *PrayerService) SaveManualLocation(nameBn string, lat, lon float64, tz string) (int64, error) {
	return s.rt.Prayer.SaveManualLocation(nameBn, lat, lon, tz)
}
