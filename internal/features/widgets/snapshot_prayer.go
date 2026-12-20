package widgets

import (
	"errors"
	"time"
)

// PrayerMoment is one upcoming prayer inside a precomputed day.
type PrayerMoment struct {
	Prayer string `json:"prayer"`
	NameBn string `json:"nameBn"`
	At     string `json:"at"`
}

// PrayerDay is one precomputed local day of prayer times.
type PrayerDay struct {
	Date  string            `json:"date"`
	Hijri string            `json:"hijri,omitempty"`
	Times map[string]string `json:"times"`
	Next  *PrayerMoment     `json:"next,omitempty"`
}

// PrayerData is the data payload of the prayer_times widget kind.
type PrayerData struct {
	CityBn string      `json:"cityBn"`
	Days   []PrayerDay `json:"days"`
}

// DayAt selects the slot for a local date (YYYY-MM-DD).
func (d PrayerData) DayAt(date string) (PrayerDay, bool) {
	for _, day := range d.Days {
		if day.Date == date {
			return day, true
		}
	}
	return PrayerDay{}, false
}

var prayerNameBn = map[string]string{
	"fajr":    "ফজর",
	"dhuhr":   "যোহর",
	"asr":     "আসর",
	"maghrib": "মাগরিব",
	"isha":    "ইশা",
}

var prayerOrder = []string{"fajr", "dhuhr", "asr", "maghrib", "isha"}

func prayerSpec() kindSpec {
	return kindSpec{
		info: KindInfo{
			ID:             "prayer_times",
			NameBn:         "নামাজের সময়",
			DescriptionBn:  "আজ ও পরের দিনগুলোর নামাজের সময় এবং পরবর্তী ওয়াক্তের কাউন্টডাউন।",
			DefaultOptions: map[string]any{"showSunrise": false},
			DefaultSize:    "M",
			Sizes:          Sizes,
		},
		build: buildPrayer,
	}
}

func prayerTimeAt(day, clock string, loc *time.Location) (time.Time, bool) {
	if clock == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+clock, loc)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func buildPrayer(c *buildCtx) (buildResult, error) {
	if c.deps.Prayer == nil {
		return buildResult{}, errors.New("widgets: prayer port unavailable")
	}
	first, err := c.deps.Prayer.Day(c.date)
	if err != nil {
		return buildResult{}, err
	}
	loc, tz := c.loc, c.tz
	if first.Timezone != "" && first.Timezone != tz {
		if loaded, lerr := time.LoadLocation(first.Timezone); lerr == nil {
			loc, tz = loaded, first.Timezone
		}
	}
	base := c.now.In(loc)
	showSunrise := boolOption(c.options, "showSunrise", false)
	city := first.CityBn
	days := make([]PrayerDay, 0, WindowDays)
	for i := 0; i < WindowDays; i++ {
		date := base.AddDate(0, 0, i).Format("2006-01-02")
		pt := first
		if pt.Date != date {
			pt, err = c.deps.Prayer.Day(date)
			if err != nil {
				return buildResult{}, err
			}
		}
		if city == "" {
			city = pt.CityBn
		}
		times := map[string]string{}
		keys := append([]string(nil), prayerOrder...)
		if showSunrise {
			keys = []string{"fajr", "sunrise", "dhuhr", "asr", "maghrib", "isha"}
		}
		for _, k := range keys {
			if v := pt.Times[k]; v != "" {
				times[k] = v
			}
		}
		day := PrayerDay{Date: date, Times: times}
		if c.deps.Calendar != nil {
			if h, herr := c.deps.Calendar.HijriFor(date); herr == nil {
				day.Hijri = h.Formatted
			}
		}
		days = append(days, day)
	}

	var nextAt time.Time
	today := days[0]
	for _, k := range prayerOrder {
		at, ok := prayerTimeAt(today.Date, today.Times[k], loc)
		if ok && at.After(base) {
			today.Next = &PrayerMoment{Prayer: k, NameBn: prayerNameBn[k], At: today.Times[k]}
			nextAt = at
			break
		}
	}
	days[0] = today
	for i := 1; i < len(days); i++ {
		if clock := days[i].Times["fajr"]; clock != "" {
			days[i].Next = &PrayerMoment{Prayer: "fajr", NameBn: prayerNameBn["fajr"], At: clock}
		}
	}
	if nextAt.IsZero() {
		if len(days) > 1 {
			if at, ok := prayerTimeAt(days[1].Date, days[1].Times["fajr"], loc); ok {
				nextAt = at
			}
		}
	}
	if nextAt.IsZero() {
		nextAt = nextMidnight(c.now, loc)
	}
	return buildResult{data: PrayerData{CityBn: city, Days: days}, next: nextAt, tz: tz}, nil
}
