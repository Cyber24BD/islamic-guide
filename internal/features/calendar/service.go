// Package calendar owns Hijri/Gregorian/Bangla date conversion, Islamic
// observances and user calendar events with reminders.
package calendar

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/textnorm"
)

// Service implements calendar operations.
type Service struct {
	st  *store.Store
	bus *events.Bus
	now func() time.Time
}

// NewService creates the calendar service.
func NewService(st *store.Store, bus *events.Bus) *Service {
	return &Service{st: st, bus: bus, now: time.Now}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

func (s *Service) changed(action string, id int64) {
	if s.bus != nil {
		s.bus.Changed("calendar", action, id)
	}
}

func (s *Service) location() *time.Location {
	tz := s.st.GetSettingDefault("timezone", "Asia/Dhaka")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

func (s *Service) today() string { return s.now().In(s.location()).Format("2006-01-02") }

// HijriAdjustment returns the configured -1/0/+1 day adjustment.
func (s *Service) HijriAdjustment() int {
	v := s.st.GetSettingDefault("hijri_adjustment", "0")
	n, err := strconv.Atoi(v)
	if err != nil || n < -1 || n > 1 {
		return 0
	}
	return n
}

// SetHijriAdjustment stores the ±1 day Hijri adjustment.
func (s *Service) SetHijriAdjustment(days int) error {
	if days < -1 || days > 1 {
		return fmt.Errorf("%w: adjustment must be -1, 0 or 1", ErrValidation)
	}
	if err := s.st.SetSettings(map[string]string{"hijri_adjustment": strconv.Itoa(days)}); err != nil {
		return err
	}
	s.changed("adjustment", 0)
	return nil
}

func (s *Service) toHijri(y, m, d int) (Hijri, error) {
	if !validCivil(y, m, d) {
		return Hijri{}, fmt.Errorf("%w: invalid Gregorian date", ErrValidation)
	}
	return hijriFromRJD(gregorianToRJD(y, m, d) + s.HijriAdjustment())
}

func (s *Service) toGregorian(h Hijri) (int, int, int, error) {
	rjd, err := hijriToRJD(h)
	if err != nil {
		return 0, 0, 0, err
	}
	y, m, d := rjdToCivil(rjd - s.HijriAdjustment())
	return y, m, d, nil
}

func isoDate(y, m, d int) string { return fmt.Sprintf("%04d-%02d-%02d", y, m, d) }

func parseISODate(date string) (int, int, int, bool) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(date))
	if err != nil {
		return 0, 0, 0, false
	}
	return t.Year(), int(t.Month()), t.Day(), true
}

func (s *Service) hijriInfoFor(y, m, d int) (HijriDate, error) {
	h, err := s.toHijri(y, m, d)
	if err != nil {
		return HijriDate{}, err
	}
	g := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	b, err := GregorianToBangla(y, m, d)
	if err != nil {
		return HijriDate{}, err
	}
	return HijriDate{
		Year: h.Year, Month: h.Month, Day: h.Day,
		MonthBn: HijriMonthNameBn(h.Month), WeekdayBn: weekdayNamesBn[int(g.Weekday())],
		Formatted: FormatHijriBn(h.Year, h.Month, h.Day),
		Gregorian: isoDate(y, m, d), BanglaDate: FormatBanglaDateBn(b),
	}, nil
}

func banglaInfoFor(y, m, d int) (BanglaInfo, error) {
	b, err := GregorianToBangla(y, m, d)
	if err != nil {
		return BanglaInfo{}, err
	}
	g := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	return BanglaInfo{
		Year: b.Year, Month: b.Month, Day: b.Day,
		MonthBn: BanglaMonthName(b.Month), WeekdayBn: weekdayNamesBn[int(g.Weekday())],
		Formatted: FormatBanglaDateBn(b),
	}, nil
}

// HijriToday returns today's Hijri date with Bangla labels (in the configured timezone).
func (s *Service) HijriToday() (HijriDate, error) {
	n := s.now().In(s.location())
	return s.hijriInfoFor(n.Year(), int(n.Month()), n.Day())
}

// ConvertDate converts a YYYY-MM-DD date from "gregorian" or "hijri" into all representations.
func (s *Service) ConvertDate(date, from string) (ConvertResult, error) {
	from = strings.ToLower(strings.TrimSpace(from))
	if from == "" {
		from = "gregorian"
	}
	y, m, d, ok := parseISODate(date)
	if !ok {
		return ConvertResult{}, fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	var gy, gm, gd int
	switch from {
	case "gregorian":
		gy, gm, gd = y, m, d
		if !validCivil(gy, gm, gd) {
			return ConvertResult{}, fmt.Errorf("%w: invalid Gregorian date", ErrValidation)
		}
		if _, err := s.toHijri(gy, gm, gd); err != nil {
			return ConvertResult{}, err
		}
	case "hijri":
		g1, g2, g3, err := s.toGregorian(Hijri{Year: y, Month: m, Day: d})
		if err != nil {
			return ConvertResult{}, err
		}
		gy, gm, gd = g1, g2, g3
	default:
		return ConvertResult{}, fmt.Errorf("%w: from must be gregorian or hijri", ErrValidation)
	}
	hijri, err := s.hijriInfoFor(gy, gm, gd)
	if err != nil {
		return ConvertResult{}, err
	}
	bangla, err := banglaInfoFor(gy, gm, gd)
	if err != nil {
		return ConvertResult{}, err
	}
	obs, err := s.observancesOn(hijri.Year, hijri.Month, hijri.Day, hijri.Gregorian)
	if err != nil {
		return ConvertResult{}, err
	}
	return ConvertResult{Gregorian: hijri.Gregorian, Hijri: hijri, Bangla: bangla, WeekdayBn: hijri.WeekdayBn, Observances: obs}, nil
}

func (s *Service) observancesOn(hijriYear, month, day int, gregDate string) ([]Observance, error) {
	rows, err := s.st.DB().Query(`SELECT id, key, title_bn, description_bn, hijri_month, hijri_day, kind
		FROM calendar_observances WHERE hijri_month=? AND hijri_day=? ORDER BY sort_order, id`, month, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Observance{}
	t, _ := time.Parse("2006-01-02", gregDate)
	wd := ""
	if !t.IsZero() {
		wd = weekdayNamesBn[int(t.Weekday())]
	}
	for rows.Next() {
		o := Observance{HijriYear: hijriYear, GregorianDate: gregDate, WeekdayBn: wd}
		if err := rows.Scan(&o.ID, &o.Key, &o.TitleBn, &o.DescriptionBn, &o.HijriMonth, &o.HijriDay, &o.Kind); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Service) observanceDefs() ([]Observance, error) {
	rows, err := s.st.DB().Query(`SELECT id, key, title_bn, description_bn, hijri_month, hijri_day, kind
		FROM calendar_observances ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Observance{}
	for rows.Next() {
		var o Observance
		if err := rows.Scan(&o.ID, &o.Key, &o.TitleBn, &o.DescriptionBn, &o.HijriMonth, &o.HijriDay, &o.Kind); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// ListObservances returns every observance occurrence in a Hijri year (0 = current Hijri year),
// sorted by Gregorian date.
func (s *Service) ListObservances(hijriYear int) ([]Observance, error) {
	defs, err := s.observanceDefs()
	if err != nil {
		return nil, err
	}
	if hijriYear == 0 {
		today, err := s.HijriToday()
		if err != nil {
			return nil, err
		}
		hijriYear = today.Year
	}
	if hijriYear < hijriMinYear || hijriYear > hijriMaxYear {
		return nil, fmt.Errorf("%w: Hijri year must be between %d and %d", ErrValidation, hijriMinYear, hijriMaxYear)
	}
	out := []Observance{}
	for _, o := range defs {
		y, m, d, err := s.toGregorian(Hijri{Year: hijriYear, Month: o.HijriMonth, Day: o.HijriDay})
		if err != nil {
			continue // e.g. day 30 in a 29-day month
		}
		o.HijriYear = hijriYear
		o.GregorianDate = isoDate(y, m, d)
		t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		o.WeekdayBn = weekdayNamesBn[int(t.Weekday())]
		out = append(out, o)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].GregorianDate < out[j].GregorianDate })
	return out, nil
}

func (s *Service) eventCountsByDate(first, last string) (map[string]int, error) {
	counts := map[string]int{}
	rows, err := s.st.DB().Query(`SELECT start_date, end_date FROM calendar_events WHERE start_date <= ? AND end_date >= ?`, last, first)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sd, ed string
		if err := rows.Scan(&sd, &ed); err != nil {
			return nil, err
		}
		t, err := time.Parse("2006-01-02", sd)
		if err != nil {
			continue
		}
		end, err := time.Parse("2006-01-02", ed)
		if err != nil || end.Before(t) {
			end = t
		}
		for i := 0; i < 400 && !t.After(end); i++ {
			key := t.Format("2006-01-02")
			if key >= first && key <= last {
				counts[key]++
			}
			t = t.AddDate(0, 0, 1)
		}
	}
	return counts, rows.Err()
}

// MonthView returns one Hijri month with Gregorian/Bangla overlays, observance markers and event counts.
func (s *Service) MonthView(hijriYear, hijriMonth int) (MonthView, error) {
	if hijriYear < hijriMinYear || hijriYear > hijriMaxYear {
		return MonthView{}, fmt.Errorf("%w: Hijri year must be between %d and %d", ErrValidation, hijriMinYear, hijriMaxYear)
	}
	if hijriMonth < 1 || hijriMonth > 12 {
		return MonthView{}, fmt.Errorf("%w: Hijri month must be between 1 and 12", ErrValidation)
	}
	length, err := HijriMonthLength(hijriYear, hijriMonth)
	if err != nil {
		return MonthView{}, err
	}
	firstY, firstM, firstD, err := s.toGregorian(Hijri{Year: hijriYear, Month: hijriMonth, Day: 1})
	if err != nil {
		return MonthView{}, err
	}
	lastY, lastM, lastD, err := s.toGregorian(Hijri{Year: hijriYear, Month: hijriMonth, Day: length})
	if err != nil {
		return MonthView{}, err
	}
	first, last := isoDate(firstY, firstM, firstD), isoDate(lastY, lastM, lastD)
	counts, err := s.eventCountsByDate(first, last)
	if err != nil {
		return MonthView{}, err
	}
	today := s.today()
	view := MonthView{HijriYear: hijriYear, HijriMonth: hijriMonth, MonthBn: HijriMonthNameBn(hijriMonth), Days: make([]MonthDay, 0, length)}
	view.PrevYear, view.PrevMonth = hijriYear, hijriMonth-1
	if view.PrevMonth < 1 {
		view.PrevMonth, view.PrevYear = 12, hijriYear-1
	}
	view.NextYear, view.NextMonth = hijriYear, hijriMonth+1
	if view.NextMonth > 12 {
		view.NextMonth, view.NextYear = 1, hijriYear+1
	}
	for day := 1; day <= length; day++ {
		y, m, d, err := s.toGregorian(Hijri{Year: hijriYear, Month: hijriMonth, Day: day})
		if err != nil {
			return MonthView{}, err
		}
		greg := isoDate(y, m, d)
		g := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		b, err := GregorianToBangla(y, m, d)
		if err != nil {
			return MonthView{}, err
		}
		obs, err := s.observancesOn(hijriYear, hijriMonth, day, greg)
		if err != nil {
			return MonthView{}, err
		}
		wd := int(g.Weekday())
		view.Days = append(view.Days, MonthDay{
			HijriDay: day, Gregorian: greg, Weekday: wd, WeekdayBn: weekdayNamesBn[wd],
			BanglaDay: b.Day, BanglaMonthBn: BanglaMonthName(b.Month), BanglaDate: FormatBanglaDateBn(b),
			IsToday: greg == today, IsFriday: wd == 5, Observances: obs, EventCount: counts[greg],
		})
	}
	return view, nil
}

// GregorianMonthView returns one Gregorian month with Hijri and Bangla overlays.
func (s *Service) GregorianMonthView(year, month int) (GregorianMonthView, error) {
	if year < 1900 || year > 2100 || month < 1 || month > 12 {
		return GregorianMonthView{}, fmt.Errorf("%w: invalid Gregorian month", ErrValidation)
	}
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	daysInMonth := first.AddDate(0, 1, -1).Day()
	firstStr := isoDate(year, month, 1)
	lastStr := isoDate(year, month, daysInMonth)
	counts, err := s.eventCountsByDate(firstStr, lastStr)
	if err != nil {
		return GregorianMonthView{}, err
	}
	today := s.today()
	view := GregorianMonthView{Year: year, Month: month, MonthBn: GregorianMonthNameBn(month), Days: make([]GregorianMonthDay, 0, daysInMonth)}
	for day := 1; day <= daysInMonth; day++ {
		greg := isoDate(year, month, day)
		h, err := s.toHijri(year, month, day)
		if err != nil {
			return GregorianMonthView{}, err
		}
		b, err := GregorianToBangla(year, month, day)
		if err != nil {
			return GregorianMonthView{}, err
		}
		obs, err := s.observancesOn(h.Year, h.Month, h.Day, greg)
		if err != nil {
			return GregorianMonthView{}, err
		}
		g := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		wd := int(g.Weekday())
		view.Days = append(view.Days, GregorianMonthDay{
			Date: greg, Day: day, Weekday: wd, WeekdayBn: weekdayNamesBn[wd],
			HijriDay: h.Day, HijriMonth: h.Month, HijriMonthBn: HijriMonthNameBn(h.Month), HijriYear: h.Year,
			HijriLabel: textnorm.ToBanglaDigits(fmt.Sprintf("%d %s", h.Day, HijriMonthNameBn(h.Month))),
			BanglaDate: FormatBanglaDateBn(b), IsToday: greg == today, IsFriday: wd == 5,
			Observances: obs, EventCount: counts[greg],
		})
	}
	return view, nil
}
