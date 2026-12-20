package quran

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

func newTrackerTestSvc(t *testing.T) (*Service, *events.Bus) {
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
	if err := st.SetSetting("timezone", "UTC"); err != nil {
		t.Fatal(err)
	}
	svc := m.Service()
	return svc, bus
}

func atDate(svc *Service, y int, m time.Month, d int) time.Time {
	t := time.Date(y, m, d, 12, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return t })
	return t
}

func completeCycle(t *testing.T, svc *Service, mode string) MarkSurahResult {
	t.Helper()
	var last MarkSurahResult
	for s := 1; s <= 114; s++ {
		res, err := svc.MarkSurahFinished(mode, s)
		if err != nil {
			t.Fatalf("mark %s %d: %v", mode, s, err)
		}
		last = res
	}
	if !last.KhatmCompleted || last.CompletedSurahs != 114 {
		t.Fatalf("last mark = %+v, want completed", last)
	}
	return last
}

func TestTrackerMarksReadingAndListeningSeparately(t *testing.T) {
	svc, bus := newTrackerTestSvc(t)
	atDate(svc, 2026, time.December, 20)
	var eventActions []string
	bus.Subscribe(events.QuranTrackerUpdated, func(_ string, p any) {
		if pe, ok := p.(events.TrackerEventPayload); ok {
			eventActions = append(eventActions, pe.Action)
		}
	})

	for s := 1; s <= 113; s++ {
		if _, err := svc.MarkSurahFinished("reading", s); err != nil {
			t.Fatal(err)
		}
	}
	// Duplicate marks are idempotent and do not advance the cycle.
	res, err := svc.MarkSurahFinished("reading", 1)
	if err != nil || res.CompletedSurahs != 113 || res.KhatmCompleted {
		t.Fatalf("duplicate mark = %+v err=%v", res, err)
	}
	res, err = svc.MarkSurahFinished("reading", 114)
	if err != nil || !res.KhatmCompleted || res.CycleID != 1 {
		t.Fatalf("completing mark = %+v err=%v", res, err)
	}
	// Listening is independent.
	res, err = svc.MarkSurahFinished("listening", 1)
	if err != nil || res.CompletedSurahs != 1 || res.KhatmCompleted || res.CycleID != 1 {
		t.Fatalf("listening mark = %+v err=%v", res, err)
	}
	// Next reading cycle starts at 0.
	dash, err := svc.GetTrackerDashboard(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if dash.Current.Reading.CycleID != 2 || dash.Current.Reading.CompletedSurahs != 0 || dash.Current.Reading.StartedAt == "" {
		t.Fatalf("reading cycle after completion = %+v", dash.Current.Reading)
	}
	if dash.Current.Listening.CycleID != 1 || dash.Current.Listening.CompletedSurahs != 1 {
		t.Fatalf("listening cycle = %+v", dash.Current.Listening)
	}
	if dash.ThisMonth.Reading != 1 || dash.ThisMonth.Listening != 0 {
		t.Fatalf("this month = %+v", dash.ThisMonth)
	}
	if len(eventActions) == 0 || eventActions[len(eventActions)-1] != "surah_finished" {
		t.Fatalf("events = %v", eventActions)
	}
	foundCompleted := false
	for _, a := range eventActions {
		if a == "khatm_completed" {
			foundCompleted = true
		}
	}
	if !foundCompleted {
		t.Fatalf("missing khatm_completed event: %v", eventActions)
	}
	if _, err := svc.MarkSurahFinished("both", 1); !errors.Is(err, errInvalidTrackerMode) {
		t.Fatalf("bad mode err = %v", err)
	}
	if _, err := svc.MarkSurahFinished("reading", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bad surah err = %v", err)
	}
}

func TestTrackerSettingsValidation(t *testing.T) {
	svc, _ := newTrackerTestSvc(t)
	atDate(svc, 2026, time.December, 20)
	got, err := svc.GetTrackerSettings()
	if err != nil || got.ReadingMonthlyGoal != 1 || got.ListeningMonthlyGoal != 1 || got.KhatmTargetDays != 30 {
		t.Fatalf("defaults = %+v err=%v", got, err)
	}
	for _, bad := range []TrackerSettings{
		{ReadingMonthlyGoal: -1, ListeningMonthlyGoal: 1, KhatmTargetDays: 30},
		{ReadingMonthlyGoal: 101, ListeningMonthlyGoal: 1, KhatmTargetDays: 30},
		{ReadingMonthlyGoal: 1, ListeningMonthlyGoal: 101, KhatmTargetDays: 30},
		{ReadingMonthlyGoal: 1, ListeningMonthlyGoal: 1, KhatmTargetDays: 0},
		{ReadingMonthlyGoal: 1, ListeningMonthlyGoal: 1, KhatmTargetDays: 366},
	} {
		if _, err := svc.UpdateTrackerSettings(bad); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}
	saved, err := svc.UpdateTrackerSettings(TrackerSettings{ReadingMonthlyGoal: 2, ListeningMonthlyGoal: 0, KhatmTargetDays: 45})
	if err != nil || saved.ReadingMonthlyGoal != 2 || saved.ListeningMonthlyGoal != 0 || saved.KhatmTargetDays != 45 {
		t.Fatalf("saved = %+v err=%v", saved, err)
	}
	dash, err := svc.GetTrackerDashboard(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if dash.Settings != saved || dash.Current.Reading.TargetDays != 45 || dash.Current.Listening.TargetDays != 45 {
		t.Fatalf("dashboard settings/cycles = %+v / %+v", dash.Settings, dash.Current)
	}
}

func TestTrackerMonthlyYearlyLifetimeHistory(t *testing.T) {
	svc, _ := newTrackerTestSvc(t)
	// November 2026 reading khatm: starts 1 Nov, ends 20 Nov (20 days).
	atDate(svc, 2026, time.November, 1)
	for s := 1; s <= 57; s++ {
		if _, err := svc.MarkSurahFinished("reading", s); err != nil {
			t.Fatal(err)
		}
	}
	atDate(svc, 2026, time.November, 20)
	for s := 58; s <= 114; s++ {
		if _, err := svc.MarkSurahFinished("reading", s); err != nil {
			t.Fatal(err)
		}
	}
	// December 2026: one listening khatm and two reading khatms.
	atDate(svc, 2026, time.December, 5)
	completeCycle(t, svc, "listening")
	completeCycle(t, svc, "reading")
	atDate(svc, 2026, time.December, 20)
	completeCycle(t, svc, "reading")
	// Previous year: one listening khatm (31 Dec 2025, 1 day).
	atDate(svc, 2025, time.December, 31)
	completeCycle(t, svc, "listening")

	atDate(svc, 2026, time.December, 20)
	dash, err := svc.GetTrackerDashboard(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if dash.Today != "2026-12-20" || dash.SelectedYear != 2026 || dash.SelectedMonth != 12 {
		t.Fatalf("period = today %s sel %d/%d", dash.Today, dash.SelectedYear, dash.SelectedMonth)
	}
	if dash.ThisMonth.Reading != 2 || dash.ThisMonth.Listening != 1 || dash.ThisMonth.Total != 3 {
		t.Fatalf("this month = %+v", dash.ThisMonth)
	}
	if dash.PreviousMonth.Reading != 1 || dash.PreviousMonth.Listening != 0 || dash.PreviousMonth.ReadingDays != 20 {
		t.Fatalf("previous month = %+v", dash.PreviousMonth)
	}
	if dash.ThisYear.Reading != 3 || dash.ThisYear.Listening != 1 || dash.ThisYear.Total != 4 {
		t.Fatalf("this year = %+v", dash.ThisYear)
	}
	if dash.PreviousYear.Reading != 0 || dash.PreviousYear.Listening != 1 || dash.PreviousYear.Total != 1 {
		t.Fatalf("previous year = %+v", dash.PreviousYear)
	}
	if dash.Lifetime.Reading != 3 || dash.Lifetime.Listening != 2 || dash.Lifetime.Total != 5 {
		t.Fatalf("lifetime = %+v", dash.Lifetime)
	}
	if dash.Lifetime.FirstAt == "" || dash.Lifetime.LastAt == "" {
		t.Fatalf("lifetime span missing: %+v", dash.Lifetime)
	}
	if len(dash.Months) != 12 || dash.Months[10].Reading != 1 || dash.Months[10].ReadingDays != 20 ||
		dash.Months[11].Reading != 2 || dash.Months[11].Listening != 1 || dash.Months[0].Reading != 0 {
		t.Fatalf("months = %+v", dash.Months)
	}
	if len(dash.Years) != 2 || dash.Years[0] != 2026 || dash.Years[1] != 2025 {
		t.Fatalf("years = %v", dash.Years)
	}
	if len(dash.Recent) != 5 || dash.Recent[0].Mode != "reading" {
		t.Fatalf("recent = %+v", dash.Recent)
	}
	// Browsing an older year/month returns its stats and that year's months.
	old, err := svc.GetTrackerDashboard(2025, 12)
	if err != nil {
		t.Fatal(err)
	}
	if old.SelectedStats.Listening != 1 || old.Months[11].Listening != 1 || old.Months[11].Reading != 0 {
		t.Fatalf("selected 2025 = %+v months=%+v", old.SelectedStats, old.Months[11])
	}
	if old.ThisMonth.Reading != 2 || old.ThisMonth.Listening != 1 {
		t.Fatalf("current numbers must stay current when browsing history: %+v", old.ThisMonth)
	}
	if old.Current.Reading.CycleID != 4 || old.Current.Listening.CycleID != 3 {
		t.Fatalf("current cycles = %+v", old.Current)
	}
}
