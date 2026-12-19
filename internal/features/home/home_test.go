package home

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

type fakeQuran struct {
	ayah ports.Ayah
	ok   bool
	err  error
}

func (f fakeQuran) Ayah(int, int) (ports.Ayah, error) { return f.ayah, f.err }
func (f fakeQuran) LastRead() (ports.Ayah, bool, error) {
	return f.ayah, f.ok, f.err
}

type fakePrayer struct {
	times ports.PrayerTimes
	err   error
}

func (f fakePrayer) Today() (ports.PrayerTimes, error) { return f.times, f.err }

type fakeWorship struct {
	summary ports.WorshipSummary
	err     error
}

func (f fakeWorship) Summary(string) (ports.WorshipSummary, error) { return f.summary, f.err }

type fakeCalendar struct {
	hijri ports.HijriDate
	err   error
}

func (f fakeCalendar) HijriFor(string) (ports.HijriDate, error) { return f.hijri, f.err }

type fakeDaily struct {
	card ports.DailyCard
	err  error
	date string
}

func (f *fakeDaily) Card(date string) (ports.DailyCard, error) {
	f.date = date
	return f.card, f.err
}

func newHomeService(t *testing.T, deps Deps) *Service {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "home.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := NewService(st, events.NewBus(), deps)
	// 2026-12-20 10:00 Asia/Dhaka (04:00 UTC) = Sunday morning.
	svc.SetClock(func() time.Time { return time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC) })
	return svc
}

func TestGreetingByPartOfDay(t *testing.T) {
	daily := &fakeDaily{}
	svc := newHomeService(t, Deps{Daily: daily})
	if g := svc.Greeting(); g.PartOfDay != "morning" || g.TextBn != "শুভ সকাল" || g.Name != "" {
		t.Fatalf("morning greeting = %+v", g)
	}
	if err := svc.st.SetSetting("profile_name", "আব্দুল্লাহ"); err != nil {
		t.Fatal(err)
	}
	if g := svc.Greeting(); g.TextBn != "শুভ সকাল, আব্দুল্লাহ" || g.Name != "আব্দুল্লাহ" {
		t.Fatalf("named greeting = %+v", g)
	}
	cases := []struct {
		utcHour int
		key     string
		part    string
	}{
		{6, "noon", "দুপুর"},       // 12:00 Dhaka
		{11, "afternoon", "বিকাল"}, // 17:00 Dhaka
		{13, "evening", "সন্ধ্যা"}, // 19:00 Dhaka
		{17, "night", "রাত"},       // 23:00 Dhaka
		{22, "morning", "সকাল"},    // 04:00 Dhaka next day
	}
	for _, c := range cases {
		svc2 := newHomeService(t, Deps{})
		svc2.SetClock(func() time.Time { return time.Date(2026, 12, 20, c.utcHour, 0, 0, 0, time.UTC) })
		g := svc2.Greeting()
		if g.PartOfDay != c.key || g.TextBn != "শুভ "+c.part {
			t.Fatalf("hour %d UTC -> %+v want %s/%s", c.utcHour, g, c.key, c.part)
		}
	}
}

func TestDashboardAggregatesPorts(t *testing.T) {
	daily := &fakeDaily{card: ports.DailyCard{
		Date: "2026-12-20",
		Ayah: ports.Ayah{Surah: 1, Ayah: 1, TextAr: "بِسْمِ", TextBn: "শুরু করছি", Reference: "1:1"},
	}}
	deps := Deps{
		Quran: fakeQuran{ayah: ports.Ayah{Surah: 2, Ayah: 255, SurahName: "আল-বাকারা", Reference: "2:255"}, ok: true},
		Prayer: fakePrayer{times: ports.PrayerTimes{
			Date: "2026-12-20", Times: map[string]string{"fajr": "05:10"},
			Next:   &ports.NextPrayer{Prayer: "fajr", NameBn: "ফজর", Time: "05:10", RemainingSeconds: 600},
			CityBn: "ঢাকা", Qibla: 277.5,
		}},
		Worship:  fakeWorship{summary: ports.WorshipSummary{FarzDone: 3, FarzTotal: 5, QazaRemaining: 2, HabitsDone: 1, HabitsTotal: 4}},
		Calendar: fakeCalendar{hijri: ports.HijriDate{Year: 1448, Month: 7, Day: 11, MonthBn: "রজব", Formatted: "১১ রজব, ১৪৪৮ হিজরি", Gregorian: "2026-12-20", BanglaDate: "৬ পৌষ, ১৪৩৩ বঙ্গাব্দ"}},
		Daily:    daily,
	}
	svc := newHomeService(t, deps)
	d, err := svc.Dashboard()
	if err != nil {
		t.Fatal(err)
	}
	if d.Date != "2026-12-20" || d.Timezone != "Asia/Dhaka" || daily.date != "2026-12-20" {
		t.Fatalf("dashboard date = %+v daily.date=%s", d, daily.date)
	}
	if d.Greeting.PartOfDay != "morning" || d.Hijri == nil || d.Hijri.Formatted != "১১ রজব, ১৪৪৮ হিজরি" {
		t.Fatalf("hijri/greeting = %+v / %+v", d.Greeting, d.Hijri)
	}
	if d.Prayer == nil || d.Prayer.Next == nil || d.Prayer.Next.NameBn != "ফজর" || d.Prayer.Times["fajr"] != "05:10" {
		t.Fatalf("prayer = %+v", d.Prayer)
	}
	if d.Daily == nil || d.Daily.Ayah.TextBn != "শুরু করছি" {
		t.Fatalf("daily = %+v", d.Daily)
	}
	if d.LastRead == nil || d.LastRead.Reference != "2:255" {
		t.Fatalf("last read = %+v", d.LastRead)
	}
	if d.Worship == nil || d.Worship.FarzDone != 3 || d.Worship.QazaRemaining != 2 {
		t.Fatalf("worship = %+v", d.Worship)
	}
	if len(d.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", d.Warnings)
	}
	if txt := d.SummaryText(); txt == "" {
		t.Fatal("empty summary text")
	}
}

func TestDashboardDegradesOnPortFailures(t *testing.T) {
	deps := Deps{
		Quran:    fakeQuran{err: errors.New("quran down")},
		Prayer:   fakePrayer{err: errors.New("prayer down")},
		Worship:  fakeWorship{err: errors.New("worship down")},
		Calendar: fakeCalendar{err: errors.New("calendar down")},
		Daily:    &fakeDaily{err: errors.New("daily down")},
	}
	svc := newHomeService(t, deps)
	d, err := svc.Dashboard()
	if err != nil {
		t.Fatalf("dashboard should not fail on card errors: %v", err)
	}
	if d.Hijri != nil || d.Prayer != nil || d.Daily != nil || d.LastRead != nil || d.Worship != nil {
		t.Fatalf("expected nil cards: %+v", d)
	}
	if len(d.Warnings) != 5 {
		t.Fatalf("warnings = %v", d.Warnings)
	}
	// No deps at all is also safe.
	empty, err := newHomeService(t, Deps{}).Dashboard()
	if err != nil || empty.Hijri != nil || len(empty.Warnings) != 0 {
		t.Fatalf("empty deps = %+v err=%v", empty, err)
	}
	// Last-read absent is not a warning.
	noRead, err := newHomeService(t, Deps{Quran: fakeQuran{ok: false}}).Dashboard()
	if err != nil || noRead.LastRead != nil || len(noRead.Warnings) != 0 {
		t.Fatalf("no read = %+v err=%v", noRead, err)
	}
}

func TestHomeModuleAndTool(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "home.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	m := NewModule(st, events.NewBus(), Deps{})
	if m.Name() != "home" || len(m.Migrations()) != 0 || m.Service() == nil {
		t.Fatalf("unexpected module: %+v", m)
	}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := m.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	reg := tools.NewRegistry()
	m.RegisterTools(reg)
	env := reg.Call(context.Background(), "home_dashboard", map[string]any{})
	if !env.OK {
		t.Fatalf("home_dashboard failed: %+v", env)
	}
}
