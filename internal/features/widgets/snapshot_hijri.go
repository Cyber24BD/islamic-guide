package widgets

import "errors"

// HijriDay is one precomputed Hijri and Bangla calendar date.
type HijriDay struct {
	Date       string `json:"date"`
	Year       int    `json:"hijriYear"`
	Month      int    `json:"hijriMonth"`
	Day        int    `json:"hijriDay"`
	MonthBn    string `json:"monthBn"`
	WeekdayBn  string `json:"weekdayBn"`
	Formatted  string `json:"formatted"`
	BanglaDate string `json:"banglaDate"`
}

// HijriData is the data payload of the hijri_date widget kind.
type HijriData struct {
	Days []HijriDay `json:"days"`
}

// DayAt selects the slot for a local date (YYYY-MM-DD).
func (d HijriData) DayAt(date string) (HijriDay, bool) {
	for _, day := range d.Days {
		if day.Date == date {
			return day, true
		}
	}
	return HijriDay{}, false
}

func hijriSpec() kindSpec {
	return kindSpec{
		info: KindInfo{
			ID:             "hijri_date",
			NameBn:         "হিজরি ও বাংলা তারিখ",
			DescriptionBn:  "আজকের হিজরি ও বাংলা তারিখ এক নজরে।",
			DefaultOptions: map[string]any{},
			DefaultSize:    "S",
			Sizes:          Sizes,
		},
		build: buildHijri,
	}
}

func buildHijri(c *buildCtx) (buildResult, error) {
	if c.deps.Calendar == nil {
		return buildResult{}, errors.New("widgets: calendar port unavailable")
	}
	local := c.now.In(c.loc)
	days := make([]HijriDay, 0, WindowDays)
	for i := 0; i < WindowDays; i++ {
		date := local.AddDate(0, 0, i).Format("2006-01-02")
		h, err := c.deps.Calendar.HijriFor(date)
		if err != nil {
			return buildResult{}, err
		}
		days = append(days, HijriDay{
			Date: date, Year: h.Year, Month: h.Month, Day: h.Day,
			MonthBn: h.MonthBn, WeekdayBn: h.WeekdayBn, Formatted: h.Formatted, BanglaDate: h.BanglaDate,
		})
	}
	return buildResult{data: HijriData{Days: days}, next: nextMidnight(c.now, c.loc)}, nil
}
