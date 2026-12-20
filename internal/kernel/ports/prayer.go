package ports

// PrayerTimes is a compact prayer-time summary for aggregate screens.
type PrayerTimes struct {
	Date     string            `json:"date"`
	Times    map[string]string `json:"times"`
	Next     *NextPrayer       `json:"next,omitempty"`
	Qibla    float64           `json:"qiblaBearing"`
	CityBn   string            `json:"cityBn"`
	Timezone string            `json:"timezone,omitempty"`
}

// NextPrayer describes the upcoming prayer.
type NextPrayer struct {
	Prayer           string `json:"prayer"`
	NameBn           string `json:"nameBn"`
	Time             string `json:"time"`
	RemainingSeconds int    `json:"remainingSeconds"`
	Tomorrow         bool   `json:"tomorrow"`
}

// Prayer exposes read-only prayer info for Home and widgets.
type Prayer interface {
	Today() (PrayerTimes, error)
}

// PrayerSchedule exposes per-date prayer times so widgets can precompute
// upcoming days without reaching into the prayer feature.
type PrayerSchedule interface {
	Day(date string) (PrayerTimes, error)
}
