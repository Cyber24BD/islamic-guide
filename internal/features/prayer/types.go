package prayer

// Adjustments are minute offsets added to computed prayer times.
type Adjustments struct {
	Imsak    int `json:"imsak"`
	Fajr     int `json:"fajr"`
	Sunrise  int `json:"sunrise"`
	Dhuhr    int `json:"dhuhr"`
	Asr      int `json:"asr"`
	Maghrib  int `json:"maghrib"`
	Isha     int `json:"isha"`
	Midnight int `json:"midnight"`
}

// Reminder configures an in-app reminder for one prayer.
type Reminder struct {
	Enabled   bool `json:"enabled"`
	OffsetMin int  `json:"offsetMin"`
}

// Settings is the persisted prayer calculation configuration.
type Settings struct {
	LocationID     string               `json:"locationId"`
	Manual         bool                 `json:"manual"`
	NameBn         string               `json:"nameBn"`
	NameEn         string               `json:"nameEn"`
	Lat            float64              `json:"lat"`
	Lon            float64              `json:"lon"`
	Timezone       string               `json:"timezone"`
	Method         string               `json:"method"`
	FajrAngle      float64              `json:"fajrAngle"`
	IshaAngle      float64              `json:"ishaAngle"`
	IshaMinutes    int                  `json:"ishaMinutes"`
	ImsakOffset    int                  `json:"imsakOffset"`
	MaghribDelay   int                  `json:"maghribDelay"`
	Madhab         string               `json:"madhab"`
	HighLat        string               `json:"highLat"`
	Adjustments    Adjustments          `json:"adjustments"`
	Reminders      map[string]Reminder  `json:"reminders"`
	MethodNameBn   string               `json:"methodNameBn"`
	UpdatedAt      string               `json:"updatedAt"`
}

// DayTimes holds formatted prayer times for one date (24h HH:MM).
type DayTimes struct {
	Date       string `json:"date"`
	Imsak      string `json:"imsak"`
	Fajr       string `json:"fajr"`
	Sunrise    string `json:"sunrise"`
	Dhuhr      string `json:"dhuhr"`
	Asr        string `json:"asr"`
	Sunset     string `json:"sunset"`
	Maghrib    string `json:"maghrib"`
	Isha       string `json:"isha"`
	Midnight   string `json:"midnight"`
	FirstThird string `json:"firstThird"`
	LastThird  string `json:"lastThird"`
}

// NextPrayerInfo describes the upcoming prayer relative to a moment in time.
type NextPrayerInfo struct {
	Prayer           string `json:"prayer"`
	NameBn           string `json:"nameBn"`
	Date             string `json:"date"`
	Time             string `json:"time"`
	RemainingSeconds int    `json:"remainingSeconds"`
	Tomorrow         bool   `json:"tomorrow"`
	Timezone         string `json:"timezone"`
}

// QiblaInfo is the qibla direction and distance for the current location.
type QiblaInfo struct {
	Bearing      float64 `json:"bearing"`
	DistanceKm   float64 `json:"distanceKm"`
	LocationName string  `json:"locationName"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
}

// City is one selectable city.
type City struct {
	ID        string  `json:"id"`
	NameBn    string  `json:"nameBn"`
	NameEn    string  `json:"nameEn"`
	CountryBn string  `json:"countryBn"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Timezone  string  `json:"timezone"`
}

// MethodInfo is the public description of a calculation method.
type MethodInfo struct {
	ID        string  `json:"id"`
	NameBn    string  `json:"nameBn"`
	FajrAngle float64 `json:"fajrAngle"`
	IshaAngle float64 `json:"ishaAngle"`
	IshaMins  int     `json:"ishaMinutes"`
	Madhab    string  `json:"madhab"`
}
