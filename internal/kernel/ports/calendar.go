package ports

// HijriDate is the Hijri calendar date with Bangla labels.
type HijriDate struct {
	Year       int    `json:"year"`
	Month      int    `json:"month"`
	Day        int    `json:"day"`
	MonthBn    string `json:"monthBn"`
	WeekdayBn  string `json:"weekdayBn"`
	Formatted  string `json:"formatted"`
	Gregorian  string `json:"gregorian"`
	BanglaDate string `json:"banglaDate"`
}

// Calendar exposes Hijri conversion for Home, daily and widgets.
type Calendar interface {
	HijriFor(gregorianDate string) (HijriDate, error)
}
