// Package engine implements pure-Go prayer time calculations (NOAA solar
// position), high-latitude rules and great-circle qibla bearing.
package engine

import (
	"math"
	"time"
)

// Method is one named calculation convention.
type Method struct {
	ID              string  `json:"id"`
	NameBn          string  `json:"nameBn"`
	FajrAngle       float64 `json:"fajrAngle"`
	IshaAngle       float64 `json:"ishaAngle"`
	IshaMinutes     int     `json:"ishaMinutes"`
	MaghribDelayMin int     `json:"maghribDelayMin"`
	ImsakOffsetMin  int     `json:"imsakOffsetMin"`
	DefaultMadhab   string  `json:"defaultMadhab"`
}

// Methods lists supported calculation methods (IFB first, the app default).
var Methods = []Method{
	{ID: "ifb", NameBn: "ইসলামিক ফাউন্ডেশন বাংলাদেশ", FajrAngle: 18.5, IshaAngle: 18.5, ImsakOffsetMin: 10, DefaultMadhab: "hanafi"},
	{ID: "mwl", NameBn: "মুসলিম ওয়ার্ল্ড লিগ", FajrAngle: 18, IshaAngle: 17, ImsakOffsetMin: 10, DefaultMadhab: "shafi"},
	{ID: "umm_al_qura", NameBn: "উম্মুল কুরা", FajrAngle: 18.5, IshaMinutes: 90, ImsakOffsetMin: 10, DefaultMadhab: "shafi"},
	{ID: "karachi", NameBn: "কারাচি", FajrAngle: 18, IshaAngle: 18, ImsakOffsetMin: 10, DefaultMadhab: "hanafi"},
	{ID: "isna", NameBn: "ইসনা", FajrAngle: 15, IshaAngle: 15, ImsakOffsetMin: 10, DefaultMadhab: "shafi"},
	{ID: "egypt", NameBn: "মিশরীয়", FajrAngle: 19.5, IshaAngle: 17.5, ImsakOffsetMin: 10, DefaultMadhab: "shafi"},
	{ID: "custom", NameBn: "কাস্টম", FajrAngle: 18, IshaAngle: 18, ImsakOffsetMin: 10, DefaultMadhab: "hanafi"},
}

// MethodByID finds a method by id.
func MethodByID(id string) (Method, bool) {
	for _, m := range Methods {
		if m.ID == id {
			return m, true
		}
	}
	return Method{}, false
}

// Params are the calculation inputs after merging a method with user overrides.
type Params struct {
	Method          string
	FajrAngle       float64
	IshaAngle       float64
	IshaMinutes     int
	MaghribDelayMin int
	ImsakOffsetMin  int
	AsrMadhab       string // "hanafi" (factor 2) or "shafi" (factor 1)
	HighLatRule     string // "none", "middle_of_night", "seventh_of_night", "angle_based"
	AdjustImsak     int
	AdjustFajr      int
	AdjustSunrise   int
	AdjustDhuhr     int
	AdjustAsr       int
	AdjustMaghrib   int
	AdjustIsha      int
	AdjustMidnight  int
}

// Times holds local-time clock values in minutes after local midnight.
type Times struct {
	Date       string  `json:"date"`
	Imsak      float64 `json:"-"`
	Fajr       float64 `json:"-"`
	Sunrise    float64 `json:"-"`
	Dhuhr      float64 `json:"-"`
	Asr        float64 `json:"-"`
	Sunset     float64 `json:"-"`
	Maghrib    float64 `json:"-"`
	Isha       float64 `json:"-"`
	Midnight   float64 `json:"-"`
	FirstThird float64 `json:"-"`
	LastThird  float64 `json:"-"`
}

// Clock formats minutes after midnight as HH:MM (24h, wrapped, Bangla-ready digits left to UI).
func Clock(min float64) string {
	m := int(math.Round(min)) % 1440
	if m < 0 {
		m += 1440
	}
	h := m / 60
	mm := m % 60
	return two(h) + ":" + two(mm)
}

func two(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

type solar struct {
	declRad float64 // radians
	eqMin   float64 // minutes
}

// julianDay returns the Julian date at 0h UT for a Gregorian date.
func julianDay(y int, m, d int) float64 {
	if m <= 2 {
		y--
		m += 12
	}
	a := y / 100
	b := 2 - a + a/4
	return math.Floor(365.25*float64(y+4716)) + math.Floor(30.6001*float64(m+1)) + float64(d) + float64(b) - 1524.5
}

// solarAt computes declination and equation of time for a Julian date (NOAA).
func solarAt(jd float64) solar {
	t := (jd - 2451545.0) / 36525.0
	l0 := mod360(280.46646 + t*(36000.76983+t*0.0003032))
	m := 357.52911 + t*(35999.05029-0.0001537*t)
	mr := rad(m)
	e := 0.016708634 - t*(0.000042037+0.0000001267*t)
	c := math.Sin(mr)*(1.914602-t*(0.004817+0.000014*t)) +
		math.Sin(2*mr)*(0.019993-0.000101*t) + math.Sin(3*mr)*0.000289
	trueLong := l0 + c
	omega := 125.04 - 1934.136*t
	lambda := trueLong - 0.00569 - 0.00478*math.Sin(rad(omega))
	meanObliq := 23 + (26+(21.448-t*(46.815+t*(0.00059-t*0.001813)))/60)/60
	obliq := meanObliq + 0.00256*math.Cos(rad(omega))
	decl := math.Asin(math.Sin(rad(obliq)) * math.Sin(rad(lambda)))
	y := math.Tan(rad(obliq / 2))
	y *= y
	eq := y*math.Sin(2*rad(l0)) - 2*e*math.Sin(mr) + 4*e*y*math.Sin(mr)*math.Cos(2*rad(l0)) -
		0.5*y*y*math.Sin(4*rad(l0)) - 1.25*e*e*math.Sin(2*mr)
	eqMin := 4 * deg(eq)
	return solar{declRad: decl, eqMin: eqMin}
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }

func mod360(d float64) float64 {
	d = math.Mod(d, 360)
	if d < 0 {
		d += 360
	}
	return d
}

// SolarDay returns the solar declination/equation for the date at local solar noon.
func SolarDay(y, m, d int, lng float64) solar {
	jd0 := julianDay(y, m, d)
	utHours := 12 - lng/15
	return solarAt(jd0 + utHours/24)
}

// dhuhrMinutes returns Dhuhr local clock minutes.
func dhuhrMinutes(s solar, lng, tzHours float64) float64 {
	return 720 - 4*lng - s.eqMin + tzHours*60
}

// hourAngleHours returns the hour-angle offset (hours) for a sun altitude angle
// (positive = below horizon) or false when the sun never reaches that angle.
func hourAngleHours(angle, lat, decl float64) (float64, bool) {
	latR, declR, aR := rad(lat), decl, rad(angle)
	cosH := (-math.Sin(aR) - math.Sin(latR)*math.Sin(declR)) / (math.Cos(latR) * math.Cos(declR))
	if cosH < -1 || cosH > 1 || math.IsNaN(cosH) {
		return 0, false
	}
	return deg(math.Acos(cosH)) / 15, true
}

// asrHourAngle returns the Asr hour-angle offset (hours) for a shadow factor.
func asrHourAngle(factor, lat, decl float64) (float64, bool) {
	alt := math.Atan(1 / (factor + math.Tan(math.Abs(rad(lat)-decl))))
	latR := rad(lat)
	cosH := (math.Sin(alt) - math.Sin(latR)*math.Sin(decl)) / (math.Cos(latR) * math.Cos(decl))
	if cosH < -1 || cosH > 1 || math.IsNaN(cosH) {
		return 0, false
	}
	return deg(math.Acos(cosH)) / 15, true
}

// Compute returns prayer times for the given local calendar date and location.
func Compute(date time.Time, lat, lng float64, loc *time.Location, p Params) Times {
	if loc == nil {
		loc = time.UTC
	}
	y, m, d := date.In(loc).Date()
	noon := time.Date(y, m, d, 12, 0, 0, 0, loc)
	_, off := noon.Zone()
	tz := float64(off) / 3600
	lat = clamp(lat, -89.9, 89.9)

	day := SolarDay(y, int(m), d, lng)
	dhuhr := dhuhrMinutes(day, lng, tz)
	sunriseH, okRise := hourAngleHours(0.833, lat, day.declRad)
	sunsetH, okSet := hourAngleHours(0.833, lat, day.declRad)
	if !okRise || !okSet {
		// Polar day/night: no meaningful sunrise; use 6h fallback for internal math.
		sunriseH, sunsetH = 6, 6
	}
	sunrise := dhuhr - sunriseH*60
	sunset := dhuhr + sunsetH*60
	maghrib := sunset + float64(p.MaghribDelayMin)

	// Tomorrow's sunrise gives the night length used by high-latitude rules and
	// midnight/third-of-night calculations.
	tom := time.Date(y, m, d+1, 12, 0, 0, 0, loc)
	ty, tm, td := tom.Date()
	tomDay := SolarDay(ty, int(tm), td, lng)
	tomDhuhr := dhuhrMinutes(tomDay, lng, tz)
	tomRiseH, ok := hourAngleHours(0.833, lat, tomDay.declRad)
	if !ok {
		tomRiseH = 6
	}
	nextSunrise := 1440 + tomDhuhr - tomRiseH*60
	nightStart := maghrib
	if p.MaghribDelayMin == 0 {
		nightStart = sunset
	}
	nightLen := nextSunrise - nightStart
	if nightLen <= 0 || nightLen > 1440 {
		nightLen = 720
	}

	fajrH, okF := hourAngleHours(p.FajrAngle, lat, day.declRad)
	var ishaH float64
	okI := true
	if p.IshaMinutes <= 0 {
		ishaH, okI = hourAngleHours(p.IshaAngle, lat, day.declRad)
	}
	var fajr, isha float64
	if okF && p.FajrAngle > 0 {
		fajr = dhuhr - fajrH*60
	} else {
		fajr = highLat(dhuhr-fajrH*60, sunrise, sunset, nightLen, p.FajrAngle, false, p.HighLatRule)
	}
	if p.IshaMinutes > 0 {
		isha = maghrib + float64(p.IshaMinutes)
	} else if okI {
		isha = dhuhr + ishaH*60
	} else {
		isha = highLat(dhuhr+ishaH*60, sunrise, sunset, nightLen, p.IshaAngle, true, p.HighLatRule)
	}

	factor := 1.0
	if p.AsrMadhab == "hanafi" {
		factor = 2.0
	}
	asrH, okA := asrHourAngle(factor, lat, day.declRad)
	if !okA {
		asrH = 2
	}
	asr := dhuhr + asrH*60
	imsak := fajr - float64(p.ImsakOffsetMin)
	midnight := nightStart + nightLen/2
	firstThird := nightStart + nightLen/3
	lastThird := nightStart + nightLen*2/3

	t := Times{
		Date:       date.In(loc).Format("2006-01-02"),
		Imsak:      imsak + float64(p.AdjustImsak),
		Fajr:       fajr + float64(p.AdjustFajr),
		Sunrise:    sunrise + float64(p.AdjustSunrise),
		Dhuhr:      dhuhr + float64(p.AdjustDhuhr),
		Asr:        asr + float64(p.AdjustAsr),
		Sunset:     sunset + float64(p.AdjustSunrise),
		Maghrib:    maghrib + float64(p.AdjustMaghrib),
		Isha:       isha + float64(p.AdjustIsha),
		Midnight:   midnight + float64(p.AdjustMidnight),
		FirstThird: firstThird + float64(p.AdjustMidnight),
		LastThird:  lastThird + float64(p.AdjustMidnight),
	}
	return t
}

func highLat(computed, sunrise, sunset, nightLen, angle float64, night bool, rule string) float64 {
	switch rule {
	case "none":
		// Extremely high latitudes without a rule: fall back to a seventh of the night.
		fallthrough
	case "seventh_of_night":
		if night {
			return sunset + nightLen/7
		}
		return sunrise - nightLen/7
	case "middle_of_night":
		if night {
			return sunset + nightLen/2
		}
		return sunrise - nightLen/2
	default: // angle_based
		portion := angle / 60
		if portion <= 0 || portion > 0.5 {
			portion = 1.0 / 7.0
		}
		if night {
			return sunset + nightLen*portion
		}
		return sunrise - nightLen*portion
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
