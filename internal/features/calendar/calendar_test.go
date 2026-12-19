package calendar

import (
	"path/filepath"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

func newCalendarModule(t *testing.T) *Module {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	m := NewModule(st, bus)
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	return m
}

func newCalendarSvc(t *testing.T) *Service {
	t.Helper()
	svc := newCalendarModule(t).Service()
	// 2026-12-20 10:00 Asia/Dhaka (04:00 UTC)
	svc.SetClock(func() time.Time { return time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC) })
	return svc
}

func TestHijriConversionAnchorsAndRoundTrips(t *testing.T) {
	anchors := []struct {
		h   Hijri
		iso string
	}{
		{Hijri{1343, 1, 1}, "1924-08-01"},
		{Hijri{1447, 1, 1}, "2025-06-26"},
		{Hijri{1447, 9, 1}, "2026-02-18"},
		{Hijri{1447, 10, 1}, "2026-03-20"},
		{Hijri{1447, 12, 10}, "2026-05-27"},
		{Hijri{1448, 1, 1}, "2026-06-16"},
		{Hijri{1500, 12, 30}, "2077-11-16"},
	}
	for _, a := range anchors {
		y, m, d, err := HijriToGregorian(a.h)
		if err != nil {
			t.Fatalf("%+v: %v", a.h, err)
		}
		if got := isoDate(y, m, d); got != a.iso {
			t.Fatalf("%+v -> %s want %s", a.h, got, a.iso)
		}
		back, err := GregorianToHijri(y, m, d)
		if err != nil || back != a.h {
			t.Fatalf("%s -> %+v want %+v err=%v", a.iso, back, a.h, err)
		}
	}
	// Round-trip every day across 1447-1448 AH.
	sy, sm, sd, _ := HijriToGregorian(Hijri{1447, 1, 1})
	cur := time.Date(sy, time.Month(sm), sd, 0, 0, 0, 0, time.UTC)
	endY, endM, endD, _ := HijriToGregorian(Hijri{1449, 1, 1})
	end := time.Date(endY, time.Month(endM), endD, 0, 0, 0, 0, time.UTC)
	count := 0
	for d := cur; d.Before(end); d = d.AddDate(0, 0, 1) {
		h, err := GregorianToHijri(d.Year(), int(d.Month()), d.Day())
		if err != nil {
			t.Fatal(err)
		}
		y, m, day, err := HijriToGregorian(h)
		if err != nil {
			t.Fatal(err)
		}
		if isoDate(y, m, day) != d.Format("2006-01-02") {
			t.Fatalf("round trip failed for %s -> %+v -> %s", d.Format("2006-01-02"), h, isoDate(y, m, day))
		}
		count++
	}
	if count < 700 || count > 720 {
		t.Fatalf("unexpected two-year day count %d", count)
	}
	// Month and year lengths are valid and sum correctly.
	for year := 1343; year <= 1500; year++ {
		total := 0
		for m := 1; m <= 12; m++ {
			l, err := HijriMonthLength(year, m)
			// The KACST Umm al-Qura table has a handful of 28/31-day months in
			// the early historical range, so allow 28-31 with a 29/30 norm.
			if err != nil || l < 28 || l > 31 {
				t.Fatalf("month length %d-%d = %d err=%v", year, m, l, err)
			}
			total += l
		}
		yl, err := HijriYearLength(year)
		if err != nil || yl != total || yl < 353 || yl > 356 {
			t.Fatalf("year %d length=%d sum=%d err=%v", year, yl, total, err)
		}
	}
	// Invalid input.
	if _, err := GregorianToHijri(1900, 1, 1); err == nil {
		t.Fatal("out-of-range Gregorian date must fail")
	}
	if _, _, _, err := HijriToGregorian(Hijri{1447, 12, 30}); err == nil {
		// Dhu al-Hijjah 1447 has 29 days in Umm al-Qura; day 30 must be rejected.
		t.Fatal("invalid Hijri day must fail")
	}
	if _, err := GregorianToHijri(2026, 2, 30); err == nil {
		t.Fatal("invalid civil date must fail")
	}
}

func TestBanglaCalendar(t *testing.T) {
	cases := []struct {
		iso string
		b   Bangla
	}{
		{"2024-04-14", Bangla{1431, 1, 1}},
		{"2024-04-13", Bangla{1430, 12, 30}},
		{"2023-04-14", Bangla{1430, 1, 1}},
		{"2024-02-13", Bangla{1430, 11, 1}},
		{"2024-03-14", Bangla{1430, 11, 31}}, // Falgun 1430 has 31 days
		{"2024-03-15", Bangla{1430, 12, 1}},
		{"2023-03-14", Bangla{1429, 11, 30}}, // Falgun 1429 has 30 days
		{"2023-03-15", Bangla{1429, 12, 1}},
		{"2026-12-20", Bangla{1433, 9, 6}},
	}
	for _, c := range cases {
		y, m, d, _ := parseISODate(c.iso)
		got, err := GregorianToBangla(y, m, d)
		if err != nil || got != c.b {
			t.Fatalf("%s -> %+v want %+v err=%v", c.iso, got, c.b, err)
		}
		gy, gm, gd, err := BanglaToGregorian(c.b.Year, c.b.Month, c.b.Day)
		if err != nil || isoDate(gy, gm, gd) != c.iso {
			t.Fatalf("%+v -> %s want %s err=%v", c.b, isoDate(gy, gm, gd), c.iso, err)
		}
	}
	for year := 1425; year <= 1440; year++ {
		total := 0
		for m := 1; m <= 12; m++ {
			total += banglaMonthLength(year, m)
		}
		want := 365
		if isLeapYear(year + 594) {
			want = 366
		}
		if total != want || banglaYearLength(year) != want {
			t.Fatalf("Bangla year %d total=%d want=%d", year, total, want)
		}
		y, m, d, err := BanglaToGregorian(year, 1, 1)
		if err != nil || isoDate(y, m, d) != isoDate(year+593, 4, 14) {
			t.Fatalf("Boishakh 1 of %d = %s err=%v", year, isoDate(y, m, d), err)
		}
	}
	if _, _, _, err := BanglaToGregorian(1430, 11, 32); err == nil {
		t.Fatal("Falgun 32 must fail")
	}
	if got := BanglaMonthName(1); got != "বৈশাখ" {
		t.Fatalf("month name = %q", got)
	}
}

func TestHijriTodayConvertAdjustmentAndObservances(t *testing.T) {
	svc := newCalendarSvc(t)
	today, err := svc.HijriToday()
	if err != nil {
		t.Fatal(err)
	}
	// 2026-12-20 (Dhaka) = 11 Rajab 1448 AH, 6 Poush 1433 Bangla.
	if today.Year != 1448 || today.Month != 7 || today.Day != 11 || today.Gregorian != "2026-12-20" {
		t.Fatalf("today = %+v", today)
	}
	if today.MonthBn != "রজব" || today.WeekdayBn != "রবিবার" || today.Formatted != "১১ রজব, ১৪৪৮ হিজরি" {
		t.Fatalf("today labels = %+v", today)
	}
	if today.BanglaDate != "৬ পৌষ, ১৪৩৩ বঙ্গাব্দ" {
		t.Fatalf("bangla date = %q", today.BanglaDate)
	}
	// Gregorian -> Hijri conversion with an observance on Eid al-Fitr 1447.
	res, err := svc.ConvertDate("2026-03-20", "gregorian")
	if err != nil {
		t.Fatal(err)
	}
	if res.Hijri.Year != 1447 || res.Hijri.Month != 10 || res.Hijri.Day != 1 || len(res.Observances) != 1 || res.Observances[0].Key != "eid_ul_fitr" {
		t.Fatalf("eid convert = %+v", res)
	}
	// Hijri -> Gregorian conversion.
	res2, err := svc.ConvertDate("1447-09-01", "hijri")
	if err != nil || res2.Gregorian != "2026-02-18" || res2.Hijri.MonthBn != "রমজান" || len(res2.Observances) != 1 || res2.Observances[0].Key != "ramadan_start" {
		t.Fatalf("ramadan convert = %+v err=%v", res2, err)
	}
	if _, err := svc.ConvertDate("2026-03-20", "bogus"); err == nil {
		t.Fatal("bad from must fail")
	}
	if _, err := svc.ConvertDate("20-03-2026", ""); err == nil {
		t.Fatal("bad date must fail")
	}
	// Observances for 1447 AH: 10 entries, sorted by Gregorian date.
	obs, err := svc.ListObservances(1447)
	if err != nil || len(obs) != 10 {
		t.Fatalf("observances=%d err=%v", len(obs), err)
	}
	for i := 1; i < len(obs); i++ {
		if obs[i].GregorianDate < obs[i-1].GregorianDate {
			t.Fatalf("observances not sorted: %+v", obs)
		}
	}
	foundEidFitr, foundEidAdha := false, false
	for _, o := range obs {
		if o.Key == "eid_ul_fitr" && o.GregorianDate == "2026-03-20" && o.HijriYear == 1447 {
			foundEidFitr = true
		}
		if o.Key == "eid_ul_adha" && o.GregorianDate == "2026-05-27" {
			foundEidAdha = true
		}
	}
	if !foundEidFitr || !foundEidAdha {
		t.Fatalf("expected eid dates in 1447: %+v", obs)
	}
	if cur, err := svc.ListObservances(0); err != nil || len(cur) != 10 {
		t.Fatalf("current-year observances=%d err=%v", len(cur), err)
	}
	// Adjustment +1 shifts Hijri forward by one day and round-trips.
	if err := svc.SetHijriAdjustment(2); err == nil {
		t.Fatal("adjustment 2 must fail")
	}
	if err := svc.SetHijriAdjustment(1); err != nil {
		t.Fatal(err)
	}
	adj, err := svc.HijriToday()
	if err != nil || adj.Day != 12 || svc.HijriAdjustment() != 1 {
		t.Fatalf("adjusted today = %+v err=%v", adj, err)
	}
	// Hijri 1448-07-12 under +1 adjustment maps back to 2026-12-20.
	back, err := svc.ConvertDate("1448-07-12", "hijri")
	if err != nil || back.Gregorian != "2026-12-20" {
		t.Fatalf("adjusted hijri->greg = %+v err=%v", back, err)
	}
	if err := svc.SetHijriAdjustment(0); err != nil {
		t.Fatal(err)
	}
	// Invalid requests.
	if _, err := svc.ListObservances(1300); err == nil {
		t.Fatal("out of range year must fail")
	}
	if _, err := svc.MonthView(1300, 1); err == nil {
		t.Fatal("month view out of range must fail")
	}
	if _, err := svc.MonthView(1448, 13); err == nil {
		t.Fatal("bad month view month must fail")
	}
}

func TestMonthViews(t *testing.T) {
	svc := newCalendarSvc(t)
	mv, err := svc.MonthView(1448, 7)
	if err != nil {
		t.Fatal(err)
	}
	if mv.MonthBn != "রজব" || len(mv.Days) < 29 || mv.PrevYear != 1448 || mv.PrevMonth != 6 || mv.NextMonth != 8 {
		t.Fatalf("month view = %+v", mv)
	}
	todayFound := false
	for i, d := range mv.Days {
		if d.HijriDay != i+1 {
			t.Fatalf("day order broken at %d: %+v", i, d)
		}
		if d.Gregorian == "2026-12-20" {
			todayFound = d.IsToday && d.Weekday == 0 && d.WeekdayBn == "রবিবার" && d.BanglaDay == 6 && d.BanglaMonthBn == "পৌষ"
		}
	}
	if !todayFound {
		t.Fatalf("today not flagged in month view: %+v", mv.Days)
	}
	// Muharram wraps previous year to Dhu al-Hijjah.
	prev, _ := svc.MonthView(1448, 1)
	if prev.PrevYear != 1447 || prev.PrevMonth != 12 || prev.NextMonth != 2 {
		t.Fatalf("wrap = %+v", prev)
	}
	// Ramadan 1447 marks Ramadan start and Laylatul Qadr.
	rm, err := svc.MonthView(1447, 9)
	if err != nil {
		t.Fatal(err)
	}
	marked := 0
	for _, d := range rm.Days {
		marked += len(d.Observances)
	}
	if marked != 2 {
		t.Fatalf("ramadan observance markers = %d", marked)
	}
	// Gregorian overlay month.
	gm, err := svc.GregorianMonthView(2026, 3)
	if err != nil {
		t.Fatal(err)
	}
	if gm.MonthBn != "মার্চ" || len(gm.Days) != 31 || gm.Days[0].Weekday != 0 {
		t.Fatalf("gregorian month = %+v", gm)
	}
	// 2026-03-20 is Eid al-Fitr 1447-10-01.
	d20 := gm.Days[19]
	if d20.Date != "2026-03-20" || d20.HijriMonth != 10 || d20.HijriDay != 1 || len(d20.Observances) != 1 || d20.Observances[0].Key != "eid_ul_fitr" {
		t.Fatalf("gregorian overlay eid = %+v", d20)
	}
	if _, err := svc.GregorianMonthView(2026, 13); err == nil {
		t.Fatal("bad gregorian month must fail")
	}
}
