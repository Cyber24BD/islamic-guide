package widgets

import (
	"errors"

	"islamic-guide/internal/kernel/ports"
)

// DailyDay is one precomputed date's ayah and/or hadith selection.
type DailyDay struct {
	Date   string        `json:"date"`
	Ayah   *ports.Ayah   `json:"ayah,omitempty"`
	Hadith *ports.Hadith `json:"hadith,omitempty"`
}

// DailyData is the data payload of the daily_card widget kind.
type DailyData struct {
	Days []DailyDay `json:"days"`
}

// DayAt selects the slot for a local date (YYYY-MM-DD).
func (d DailyData) DayAt(date string) (DailyDay, bool) {
	for _, day := range d.Days {
		if day.Date == date {
			return day, true
		}
	}
	return DailyDay{}, false
}

func dailySpec() kindSpec {
	return kindSpec{
		info: KindInfo{
			ID:             "daily_card",
			NameBn:         "দৈনিক আয়াত ও হাদিস",
			DescriptionBn:  "প্রতিদিনের নির্বাচিত আয়াত ও হাদিস; আয়াত, হাদিস বা দুটোই দেখানো যায়।",
			DefaultOptions: map[string]any{"show": "both"},
			DefaultSize:    "M",
			Sizes:          Sizes,
		},
		build: buildDaily,
	}
}

func buildDaily(c *buildCtx) (buildResult, error) {
	if c.deps.Daily == nil {
		return buildResult{}, errors.New("widgets: daily port unavailable")
	}
	show := stringOption(c.options, "show", "both")
	local := c.now.In(c.loc)
	days := make([]DailyDay, 0, WindowDays)
	for i := 0; i < WindowDays; i++ {
		date := local.AddDate(0, 0, i).Format("2006-01-02")
		card, err := c.deps.Daily.Card(date)
		if err != nil {
			return buildResult{}, err
		}
		day := DailyDay{Date: date}
		if show == "both" || show == "ayah" {
			a := card.Ayah
			day.Ayah = &a
		}
		if show == "both" || show == "hadith" {
			h := card.Hadith
			day.Hadith = &h
		}
		days = append(days, day)
	}
	return buildResult{data: DailyData{Days: days}, next: nextMidnight(c.now, c.loc)}, nil
}
