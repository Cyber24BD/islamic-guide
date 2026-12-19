package engine

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

type aladhanFile struct {
	Data []struct {
		Timings map[string]string `json:"timings"`
		Date    struct {
			Gregorian struct {
				Date string `json:"date"`
			} `json:"gregorian"`
		} `json:"date"`
	} `json:"data"`
}

func parseHM(t *testing.T, s string) float64 {
	t.Helper()
	s = strings.TrimSpace(strings.Split(s, " ")[0])
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		t.Fatalf("bad time %q", s)
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return float64(h*60 + m)
}

func circularDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	if d > 720 {
		d = 1440 - d
	}
	return d
}

func TestDhakaDecemberMatchesAladhanReference(t *testing.T) {
	raw, err := os.ReadFile("testdata/aladhan-dhaka-dec-2026.json")
	if err != nil {
		t.Fatal(err)
	}
	var ref aladhanFile
	if err := json.Unmarshal(raw, &ref); err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		t.Skip("tzdata unavailable:", err)
	}
	p := Params{
		Method: "karachi", FajrAngle: 18, IshaAngle: 18, ImsakOffsetMin: 10,
		AsrMadhab: "hanafi", HighLatRule: "angle_based",
	}
	if len(ref.Data) == 0 {
		t.Fatal("no reference days")
	}
	fields := []struct {
		name string
		ref  string
		get  func(Times) float64
	}{
		{"Fajr", "Fajr", func(x Times) float64 { return x.Fajr }},
		{"Sunrise", "Sunrise", func(x Times) float64 { return x.Sunrise }},
		{"Dhuhr", "Dhuhr", func(x Times) float64 { return x.Dhuhr }},
		{"Asr", "Asr", func(x Times) float64 { return x.Asr }},
		{"Sunset", "Sunset", func(x Times) float64 { return x.Sunset }},
		{"Maghrib", "Maghrib", func(x Times) float64 { return x.Maghrib }},
		{"Isha", "Isha", func(x Times) float64 { return x.Isha }},
		{"Imsak", "Imsak", func(x Times) float64 { return x.Imsak }},
		{"Midnight", "Midnight", func(x Times) float64 { return x.Midnight }},
		{"Firstthird", "Firstthird", func(x Times) float64 { return x.FirstThird }},
		{"Lastthird", "Lastthird", func(x Times) float64 { return x.LastThird }},
	}
	worst := map[string]float64{}
	for _, day := range ref.Data {
		// DD-MM-YYYY
		parts := strings.Split(day.Date.Gregorian.Date, "-")
		d, _ := strconv.Atoi(parts[0])
		m, _ := strconv.Atoi(parts[1])
		y, _ := strconv.Atoi(parts[2])
		date := time.Date(y, time.Month(m), d, 12, 0, 0, 0, loc)
		got := Compute(date, 23.8103, 90.4125, loc, p)
		for _, f := range fields {
			refVal := parseHM(t, day.Timings[f.ref])
			diff := circularDiff(f.get(got), refVal)
			if diff > worst[f.name] {
				worst[f.name] = diff
			}
			if diff > 2.0 {
				t.Errorf("%s on %s: got %s want %s (diff %.1f min)", f.name, day.Date.Gregorian.Date, Clock(f.get(got)), Clock(refVal), diff)
			}
		}
	}
	for name, w := range worst {
		t.Logf("%s worst diff: %.2f min", name, w)
	}
}

func TestHighLatitudeRulesAndAsrMadhab(t *testing.T) {
	loc := time.UTC
	date := time.Date(2026, 6, 21, 12, 0, 0, 0, loc)
	base := Params{Method: "mwl", FajrAngle: 18, IshaAngle: 17, ImsakOffsetMin: 10, AsrMadhab: "shafi", HighLatRule: "angle_based"}
	london := Compute(date, 51.5074, -0.1278, loc, base)
	if london.Fajr >= london.Sunrise || london.Isha <= london.Maghrib {
		t.Fatalf("angle-based high latitude invalid: fajr=%s sunrise=%s isha=%s maghrib=%s", Clock(london.Fajr), Clock(london.Sunrise), Clock(london.Isha), Clock(london.Maghrib))
	}
	mid := base
	mid.HighLatRule = "middle_of_night"
	lm := Compute(date, 59.3293, 18.0686, time.UTC, mid)
	if lm.Fajr >= lm.Sunrise || lm.Isha <= lm.Maghrib || lm.Isha-lm.Maghrib > 300 {
		t.Fatalf("middle-of-night rule unexpected: fajr=%s isha=%s maghrib=%s", Clock(lm.Fajr), Clock(lm.Isha), Clock(lm.Maghrib))
	}
	// Hanafi Asr is later than Shafi Asr at mid latitudes.
	dhaka, _ := time.LoadLocation("Asia/Dhaka")
	d := time.Date(2026, 12, 1, 12, 0, 0, 0, dhaka)
	shafi := Compute(d, 23.8103, 90.4125, dhaka, base)
	han := base
	han.AsrMadhab = "hanafi"
	hanafi := Compute(d, 23.8103, 90.4125, dhaka, han)
	if hanafi.Asr <= shafi.Asr {
		t.Fatalf("hanafi asr %s should be after shafi asr %s", Clock(hanafi.Asr), Clock(shafi.Asr))
	}
	// Umm al-Qura: Isha 90 minutes after Maghrib.
	uq, _ := MethodByID("umm_al_qura")
	up := Params{Method: uq.ID, FajrAngle: uq.FajrAngle, IshaMinutes: uq.IshaMinutes, ImsakOffsetMin: 10, AsrMadhab: "shafi", HighLatRule: "none"}
	ut := Compute(d, 23.8103, 90.4125, dhaka, up)
	if diff := ut.Isha - ut.Maghrib; math.Abs(diff-90) > 0.01 {
		t.Fatalf("umm al-qura isha-maghrib = %.1f min", diff)
	}
	// Adjustments shift the target time only.
	adj := base
	adj.AdjustFajr = 3
	at := Compute(d, 23.8103, 90.4125, dhaka, adj)
	bt := Compute(d, 23.8103, 90.4125, dhaka, base)
	if math.Abs((at.Fajr-bt.Fajr)-3) > 0.001 {
		t.Fatalf("fajr adjustment not applied")
	}
}

func TestQiblaBearings(t *testing.T) {
	cases := []struct {
		name      string
		lat, lng  float64
		want      float64
		wantDistK float64
	}{
		{"Dhaka", 23.8103, 90.4125, 277.6, 5240},
		{"Jakarta", -6.2088, 106.8456, 295.1, 7930},
		{"London", 51.5074, -0.1278, 118.9, 4800},
		{"New York", 40.7128, -74.0060, 58.5, 10300},
		{"Cairo", 30.0444, 31.2357, 137.0, 1290},
	}
	for _, c := range cases {
		b, dist := Qibla(c.lat, c.lng)
		if math.Abs(b-c.want) > 1.5 {
			t.Errorf("%s bearing = %.2f, want ~%.1f", c.name, b, c.want)
		}
		if math.Abs(dist-c.wantDistK) > c.wantDistK*0.03 {
			t.Errorf("%s distance = %.0f km, want ~%.0f", c.name, dist, c.wantDistK)
		}
	}
	// From the Kaaba itself distance is ~0.
	if _, d := Qibla(KaabaLat, KaabaLon); d > 1 {
		t.Errorf("distance from Kaaba = %.2f km", d)
	}
}
