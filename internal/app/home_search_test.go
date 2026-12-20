package app_test

import (
	"testing"
	"time"

	"islamic-guide/internal/features/journal"
)

func TestHomeDashboardThroughPorts(t *testing.T) {
	rt := startTestRuntime(t)
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	rt.SetNow(func() time.Time { return now })
	rt.Home.SetClock(func() time.Time { return now })
	rt.Prayer.SetClock(func() time.Time { return now })
	rt.Daily.SetClock(func() time.Time { return now })
	rt.Worship.SetClock(func() time.Time { return now })
	rt.Journal.SetClock(func() time.Time { return now })

	if _, err := rt.Quran.SetLastRead(1, 3); err != nil {
		t.Fatal(err)
	}
	d, err := rt.Home.Dashboard()
	if err != nil {
		t.Fatal(err)
	}
	if d.Date != "2026-12-20" || d.Greeting.PartOfDay != "morning" {
		t.Fatalf("date/greeting = %+v %+v", d.Date, d.Greeting)
	}
	if d.Hijri == nil || d.Hijri.Gregorian != "2026-12-20" || d.Hijri.Formatted == "" || d.Hijri.BanglaDate == "" {
		t.Fatalf("hijri = %+v", d.Hijri)
	}
	if d.Prayer == nil || d.Prayer.Next == nil || len(d.Prayer.Times) == 0 || d.Prayer.CityBn == "" {
		t.Fatalf("prayer = %+v", d.Prayer)
	}
	if d.Daily == nil || d.Daily.Ayah.Reference == "" || d.Daily.Hadith.Reference == "" {
		t.Fatalf("daily = %+v (warnings: %v)", d.Daily, d.Warnings)
	}
	if d.LastRead == nil || d.LastRead.Surah != 1 || d.LastRead.Ayah != 3 {
		t.Fatalf("last read = %+v", d.LastRead)
	}
	if d.Worship == nil || d.Worship.FarzTotal != 5 {
		t.Fatalf("worship = %+v", d.Worship)
	}
	if len(d.Warnings) != 0 {
		t.Fatalf("warnings: %v", d.Warnings)
	}
}

func TestGlobalSearchAcrossFeatures(t *testing.T) {
	rt := startTestRuntime(t)
	if _, err := rt.Journal.Create(journal.EntryInput{Title: "রমজানের প্রস্তুতি ও দোয়ার তালিকা", Body: "করুণাময় আল্লাহর রহমত"}); err != nil {
		t.Fatal(err)
	}
	res, err := rt.Search.Global("করুণাময়", 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Partial || len(res.Groups) == 0 {
		t.Fatalf("search result = %+v", res)
	}
	kinds := map[string]bool{}
	for _, g := range res.Groups {
		kinds[g.Kind] = true
		if len(g.Hits) == 0 || len(g.Hits) > 3 {
			t.Fatalf("bad group %s: %d hits", g.Kind, len(g.Hits))
		}
		for _, h := range g.Hits {
			if h.Route == "" || h.Title == "" {
				t.Fatalf("incomplete hit in %s: %+v", g.Kind, h)
			}
		}
	}
	if !kinds["quran"] {
		t.Fatalf("expected quran hits, got %v", kinds)
	}
	// Journal hit with its entry id param.
	jr, err := rt.Search.Global("রমজানের প্রস্তুতি", 5)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, g := range jr.Groups {
		if g.Kind != "journal" {
			continue
		}
		for _, h := range g.Hits {
			if h.Route == "journal" && h.Params["entryId"] != nil {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("journal hit missing: %+v", jr.Groups)
	}
}
