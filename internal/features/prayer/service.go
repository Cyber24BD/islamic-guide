// Package prayer owns prayer-time settings, calculation, qibla direction and reminders.
package prayer

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"islamic-guide/internal/features/prayer/engine"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// ErrNotFound is returned when a requested city or record does not exist.
var ErrNotFound = errors.New("prayer: not found")

// Service implements prayer calculations and settings persistence.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	now     func() time.Time
	checker *ReminderChecker
}

// NewService creates the prayer service.
func NewService(st *store.Store, bus *events.Bus) *Service {
	return &Service{st: st, bus: bus, now: time.Now, checker: NewReminderChecker()}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

// MethodList returns supported calculation methods.
func (s *Service) MethodList() []MethodInfo {
	out := make([]MethodInfo, 0, len(engine.Methods))
	for _, m := range engine.Methods {
		out = append(out, MethodInfo{ID: m.ID, NameBn: m.NameBn, FajrAngle: m.FajrAngle, IshaAngle: m.IshaAngle, IshaMins: m.IshaMinutes, Madhab: m.DefaultMadhab})
	}
	return out
}

// GetSettings returns the current prayer settings.
func (s *Service) GetSettings() (Settings, error) {
	var x Settings
	var manual int
	var adjJSON, remJSON string
	err := s.st.DB().QueryRow(`SELECT location_id, manual, name_bn, name_en, lat, lon, timezone, method, fajr_angle, isha_angle,
		isha_minutes, imsak_offset, maghrib_delay, madhab, high_lat, adjustments_json, reminders_json, updated_at
		FROM prayer_settings WHERE id=1`).Scan(&x.LocationID, &manual, &x.NameBn, &x.NameEn, &x.Lat, &x.Lon, &x.Timezone,
		&x.Method, &x.FajrAngle, &x.IshaAngle, &x.IshaMinutes, &x.ImsakOffset, &x.MaghribDelay, &x.Madhab, &x.HighLat,
		&adjJSON, &remJSON, &x.UpdatedAt)
	if err != nil {
		return x, err
	}
	x.Manual = manual == 1
	_ = json.Unmarshal([]byte(adjJSON), &x.Adjustments)
	x.Reminders = defaultReminders()
	_ = json.Unmarshal([]byte(remJSON), &x.Reminders)
	if m, ok := engine.MethodByID(x.Method); ok {
		x.MethodNameBn = m.NameBn
	}
	return x, nil
}

func defaultReminders() map[string]Reminder {
	return map[string]Reminder{
		"fajr": {Enabled: true}, "dhuhr": {Enabled: true}, "asr": {Enabled: true},
		"maghrib": {Enabled: true}, "isha": {Enabled: true},
	}
}

func validateTZ(tz string) (*time.Location, error) {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		return nil, errors.New("timezone is required")
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("unknown timezone %q", tz)
	}
	return loc, nil
}

func validateLatLon(lat, lon float64) error {
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return errors.New("latitude/longitude out of range")
	}
	return nil
}

// SetLocationCity sets the current location from the built-in city list.
func (s *Service) SetLocationCity(cityID string) (Settings, error) {
	c, ok := CityByID(strings.TrimSpace(cityID))
	if !ok {
		return Settings{}, ErrNotFound
	}
	if _, err := s.st.DB().Exec(`UPDATE prayer_settings SET location_id=?, manual=0, name_bn=?, name_en=?, lat=?, lon=?, timezone=?, updated_at=? WHERE id=1`,
		c.ID, c.NameBn, c.NameEn, c.Lat, c.Lon, c.Timezone, nowUTC()); err != nil {
		return Settings{}, err
	}
	return s.saved("location")
}

// SetManualLocation stores user-entered coordinates with a label and IANA timezone.
func (s *Service) SetManualLocation(nameBn string, lat, lon float64, tz string) (Settings, error) {
	if err := validateLatLon(lat, lon); err != nil {
		return Settings{}, err
	}
	if _, err := validateTZ(tz); err != nil {
		return Settings{}, err
	}
	nameBn = strings.TrimSpace(nameBn)
	if nameBn == "" {
		nameBn = "নির্বাচিত স্থান"
	}
	if len([]rune(nameBn)) > 80 {
		return Settings{}, errors.New("location name is too long")
	}
	if _, err := s.st.DB().Exec(`UPDATE prayer_settings SET location_id='', manual=1, name_bn=?, name_en='', lat=?, lon=?, timezone=?, updated_at=? WHERE id=1`,
		nameBn, lat, lon, tz, nowUTC()); err != nil {
		return Settings{}, err
	}
	return s.saved("location")
}

// SetMethod updates calculation method, madhab, high-latitude rule and optional custom values.
func (s *Service) SetMethod(method, madhab, highLat string, fajrAngle, ishaAngle *float64, ishaMinutes *int) (Settings, error) {
	m, ok := engine.MethodByID(method)
	if !ok {
		return Settings{}, errors.New("unknown calculation method")
	}
	fajr, isha := m.FajrAngle, m.IshaAngle
	ishaMin := m.IshaMinutes
	if method == "custom" && fajrAngle == nil && ishaAngle == nil && ishaMinutes == nil {
		return Settings{}, errors.New("custom method needs fajr/isha angles or isha minutes")
	}
	if method == "custom" || fajrAngle != nil || ishaAngle != nil || ishaMinutes != nil {
		if fajrAngle != nil {
			fajr = *fajrAngle
		}
		if ishaAngle != nil {
			isha = *ishaAngle
		}
		if ishaMinutes != nil {
			ishaMin = *ishaMinutes
		}
	}
	if fajr < 0 || fajr > 30 || isha < 0 || isha > 30 || ishaMin < 0 || ishaMin > 180 {
		return Settings{}, errors.New("angles or minutes out of range")
	}
	if fajr == 0 && isha == 0 && ishaMin == 0 {
		return Settings{}, errors.New("custom method needs fajr/isha angles or isha minutes")
	}
	if madhab == "" {
		madhab = m.DefaultMadhab
	}
	switch madhab {
	case "hanafi", "shafi":
	default:
		return Settings{}, errors.New("madhab must be hanafi or shafi")
	}
	switch highLat {
	case "":
		highLat = "angle_based"
	case "none", "middle_of_night", "seventh_of_night", "angle_based":
	default:
		return Settings{}, errors.New("invalid high-latitude rule")
	}
	if _, err := s.st.DB().Exec(`UPDATE prayer_settings SET method=?, fajr_angle=?, isha_angle=?, isha_minutes=?, madhab=?, high_lat=?, updated_at=? WHERE id=1`,
		m.ID, fajr, isha, ishaMin, madhab, highLat, nowUTC()); err != nil {
		return Settings{}, err
	}
	return s.saved("method")
}

// SetAdjustments stores per-prayer minute adjustments.
func (s *Service) SetAdjustments(a Adjustments) (Settings, error) {
	vals := []int{a.Imsak, a.Fajr, a.Sunrise, a.Dhuhr, a.Asr, a.Maghrib, a.Isha, a.Midnight}
	for _, v := range vals {
		if v < -60 || v > 60 {
			return Settings{}, errors.New("adjustment must be between -60 and 60 minutes")
		}
	}
	raw, _ := json.Marshal(a)
	if _, err := s.st.DB().Exec(`UPDATE prayer_settings SET adjustments_json=?, updated_at=? WHERE id=1`, string(raw), nowUTC()); err != nil {
		return Settings{}, err
	}
	return s.saved("adjustments")
}

// SetReminders stores reminder toggles/offsets for the five prayers.
func (s *Service) SetReminders(in map[string]Reminder) (Settings, error) {
	clean := defaultReminders()
	for k, v := range in {
		if _, ok := clean[k]; !ok {
			return Settings{}, fmt.Errorf("unknown prayer %q", k)
		}
		if v.OffsetMin < -120 || v.OffsetMin > 120 {
			return Settings{}, errors.New("reminder offset out of range")
		}
		clean[k] = v
	}
	raw, _ := json.Marshal(clean)
	if _, err := s.st.DB().Exec(`UPDATE prayer_settings SET reminders_json=?, updated_at=? WHERE id=1`, string(raw), nowUTC()); err != nil {
		return Settings{}, err
	}
	return s.saved("reminders")
}

func (s *Service) saved(action string) (Settings, error) {
	x, err := s.GetSettings()
	if err != nil {
		return x, err
	}
	if s.bus != nil {
		s.bus.Changed("prayer", action)
	}
	return x, nil
}

func paramsFromSettings(x Settings) engine.Params {
	return engine.Params{
		Method: x.Method, FajrAngle: x.FajrAngle, IshaAngle: x.IshaAngle, IshaMinutes: x.IshaMinutes,
		MaghribDelayMin: x.MaghribDelay, ImsakOffsetMin: x.ImsakOffset, AsrMadhab: x.Madhab, HighLatRule: x.HighLat,
		AdjustImsak: x.Adjustments.Imsak, AdjustFajr: x.Adjustments.Fajr, AdjustSunrise: x.Adjustments.Sunrise,
		AdjustDhuhr: x.Adjustments.Dhuhr, AdjustAsr: x.Adjustments.Asr, AdjustMaghrib: x.Adjustments.Maghrib,
		AdjustIsha: x.Adjustments.Isha, AdjustMidnight: x.Adjustments.Midnight,
	}
}

func toDayTimes(t engine.Times) DayTimes {
	return DayTimes{
		Date: t.Date, Imsak: engine.Clock(t.Imsak), Fajr: engine.Clock(t.Fajr), Sunrise: engine.Clock(t.Sunrise),
		Dhuhr: engine.Clock(t.Dhuhr), Asr: engine.Clock(t.Asr), Sunset: engine.Clock(t.Sunset), Maghrib: engine.Clock(t.Maghrib),
		Isha: engine.Clock(t.Isha), Midnight: engine.Clock(t.Midnight), FirstThird: engine.Clock(t.FirstThird), LastThird: engine.Clock(t.LastThird),
	}
}

func (s *Service) compute(x Settings, date time.Time, loc *time.Location) (engine.Times, error) {
	p := paramsFromSettings(x)
	d := date.In(loc)
	noon := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, loc)
	return engine.Compute(noon, x.Lat, x.Lon, loc, p), nil
}

// GetTimes returns prayer times for date (YYYY-MM-DD, empty = today in the settings timezone).
func (s *Service) GetTimes(date string) (DayTimes, error) {
	x, err := s.GetSettings()
	if err != nil {
		return DayTimes{}, err
	}
	loc, err := time.LoadLocation(x.Timezone)
	if err != nil {
		return DayTimes{}, err
	}
	day, err := parseDateOrToday(date, loc, s.now)
	if err != nil {
		return DayTimes{}, err
	}
	t, err := s.compute(x, day, loc)
	if err != nil {
		return DayTimes{}, err
	}
	return toDayTimes(t), nil
}

func parseDateOrToday(date string, loc *time.Location, now func() time.Time) (time.Time, error) {
	if strings.TrimSpace(date) == "" {
		n := now().In(loc)
		return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc), nil
	}
	d, err := time.ParseInLocation("2006-01-02", date, loc)
	if err != nil {
		return time.Time{}, errors.New("date must be YYYY-MM-DD")
	}
	return d, nil
}

// GetMonth returns prayer times for every day of a Gregorian month.
func (s *Service) GetMonth(year, month int) ([]DayTimes, error) {
	if year < 1900 || year > 2200 || month < 1 || month > 12 {
		return nil, errors.New("invalid year or month")
	}
	x, err := s.GetSettings()
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(x.Timezone)
	if err != nil {
		return nil, err
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	next := start.AddDate(0, 1, 0)
	out := make([]DayTimes, 0, 31)
	for d := start; d.Before(next); d = d.AddDate(0, 0, 1) {
		t, _ := s.compute(x, d, loc)
		out = append(out, toDayTimes(t))
	}
	return out, nil
}

var prayerOrder = []string{"fajr", "dhuhr", "asr", "maghrib", "isha"}

var prayerNamesBn = map[string]string{
	"fajr": "ফজর", "sunrise": "সূর্যোদয়", "dhuhr": "যোহর", "asr": "আসর", "maghrib": "মাগরিব", "isha": "এশা",
}

// PrayerNameBn returns the Bangla label for a prayer key.
func PrayerNameBn(key string) string { return prayerNamesBn[key] }

// GetNextPrayer returns the next of the five daily prayers after now.
func (s *Service) GetNextPrayer(now time.Time) (NextPrayerInfo, error) {
	x, err := s.GetSettings()
	if err != nil {
		return NextPrayerInfo{}, err
	}
	loc, err := time.LoadLocation(x.Timezone)
	if err != nil {
		return NextPrayerInfo{}, err
	}
	local := now.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	for offset := 0; offset < 3; offset++ {
		d := day.AddDate(0, 0, offset)
		t, _ := s.compute(x, d, loc)
		raw := map[string]float64{"fajr": t.Fajr, "dhuhr": t.Dhuhr, "asr": t.Asr, "maghrib": t.Maghrib, "isha": t.Isha}
		for _, key := range prayerOrder {
			at := timeFromMinutes(d, raw[key], loc)
			if at.After(local) {
				return NextPrayerInfo{
					Prayer: key, NameBn: prayerNamesBn[key], Date: d.Format("2006-01-02"),
					Time: engine.Clock(raw[key]), RemainingSeconds: int(at.Sub(local).Seconds()),
					Tomorrow: offset > 0, Timezone: x.Timezone,
				}, nil
			}
		}
	}
	return NextPrayerInfo{}, errors.New("could not compute next prayer")
}

func timeFromMinutes(day time.Time, minutes float64, loc *time.Location) time.Time {
	secs := int(minutes * 60)
	// Round to the nearest minute to match displayed times.
	secs = ((secs + 30) / 60) * 60
	return day.Add(time.Duration(secs) * time.Second)
}

// GetQibla returns the qibla bearing and distance for the current location.
func (s *Service) GetQibla() (QiblaInfo, error) {
	x, err := s.GetSettings()
	if err != nil {
		return QiblaInfo{}, err
	}
	return qiblaFor(x.Lat, x.Lon, x.NameBn), nil
}

func qiblaFor(lat, lon float64, name string) QiblaInfo {
	b, d := engine.Qibla(lat, lon)
	return QiblaInfo{Bearing: b, DistanceKm: d, LocationName: name, Lat: lat, Lon: lon}
}

// QiblaAt computes the qibla for arbitrary coordinates.
func (s *Service) QiblaAt(lat, lon float64) (QiblaInfo, error) {
	if err := validateLatLon(lat, lon); err != nil {
		return QiblaInfo{}, err
	}
	return qiblaFor(lat, lon, "নির্বাচিত স্থান"), nil
}

// ListCities searches the built-in city list.
func (s *Service) ListCities(query string) []City { return ListCities(query) }

// SaveManualLocation stores a custom location in prayer_locations for reuse.
func (s *Service) SaveManualLocation(nameBn string, lat, lon float64, tz string) (int64, error) {
	if err := validateLatLon(lat, lon); err != nil {
		return 0, err
	}
	if _, err := validateTZ(tz); err != nil {
		return 0, err
	}
	res, err := s.st.DB().Exec(`INSERT INTO prayer_locations(name_bn, lat, lon, timezone, created_at) VALUES(?,?,?,?,?)`,
		strings.TrimSpace(nameBn), lat, lon, tz, nowUTC())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

var _ = sql.ErrNoRows
