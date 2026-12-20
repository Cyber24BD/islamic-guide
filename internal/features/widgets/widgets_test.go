package widgets

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
)

type fakeQuran struct {
	ayah ports.Ayah
	ok   bool
}

func (f fakeQuran) Ayah(int, int) (ports.Ayah, error) { return f.ayah, nil }
func (f fakeQuran) LastRead() (ports.Ayah, bool, error) {
	return f.ayah, f.ok, nil
}

type fakePrayer struct{}

func (fakePrayer) Today() (ports.PrayerTimes, error) {
	return fakePrayer{}.Day("2026-12-20")
}

func (fakePrayer) Day(date string) (ports.PrayerTimes, error) {
	return ports.PrayerTimes{
		Date: date, CityBn: "ঢাকা", Timezone: "Asia/Dhaka",
		Times: map[string]string{
			"fajr": "05:10", "sunrise": "06:30", "dhuhr": "12:00",
			"asr": "15:10", "maghrib": "17:15", "isha": "18:30",
		},
	}, nil
}

type fakeDaily struct{}

func (fakeDaily) Card(date string) (ports.DailyCard, error) {
	return ports.DailyCard{
		Date:   date,
		Ayah:   ports.Ayah{Surah: 2, Ayah: 255, SurahName: "আল-বাকারা", TextBn: "আয়াত", Reference: "2:255"},
		Hadith: ports.Hadith{Collection: "সহিহ বুখারি", Number: "1", TextBn: "হাদিস", Reference: "বুখারি ১"},
	}, nil
}

type fakeCalendar struct{}

func (fakeCalendar) HijriFor(date string) (ports.HijriDate, error) {
	return ports.HijriDate{Year: 1448, Month: 7, Day: 11, MonthBn: "রজব", WeekdayBn: "রবিবার", Formatted: "১১ রজব, ১৪৪৮ হিজরি", Gregorian: date, BanglaDate: "৫ পৌষ, ১৪৩৩ বাংলা"}, nil
}

type fakeWorship struct{}

func (fakeWorship) Summary(date string) (ports.WorshipSummary, error) {
	return ports.WorshipSummary{FarzDone: 3, FarzTotal: 5, QazaRemaining: 2, HabitsDone: 1, HabitsTotal: 4}, nil
}

type fakeTasbih struct{}

func (fakeTasbih) Overview() (ports.TasbihOverview, error) {
	return ports.TasbihOverview{
		Active:     &ports.TasbihSession{PresetID: 1, DhikrName: "সুবহানাল্লাহ", Count: 12, Target: 33},
		TodayCount: 40, TotalCount: 1200,
	}, nil
}

type harness struct {
	svc     *Service
	bus     *events.Bus
	dir     string
	clock   *time.Time
	refresh []string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "widgets.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	h := &harness{bus: bus, dir: filepath.Join(t.TempDir(), "widgets")}
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	h.clock = &now
	m := NewModule(st, bus, Deps{
		Dir:      h.dir,
		Refresh:  func(kind string) { h.refresh = append(h.refresh, kind) },
		Quran:    fakeQuran{ayah: ports.Ayah{Surah: 2, Ayah: 255, SurahName: "আল-বাকারা", Reference: "2:255"}, ok: true},
		Prayer:   fakePrayer{},
		Daily:    fakeDaily{},
		Calendar: fakeCalendar{},
		Worship:  fakeWorship{},
		Tasbih:   fakeTasbih{},
	})
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	h.svc = m.Service()
	h.svc.SetClock(func() time.Time { return *h.clock })
	return h
}

func decodeData[T any](t *testing.T, snap Snapshot) T {
	t.Helper()
	raw, err := json.Marshal(snap.Data)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func recordEvents(bus *events.Bus) (updates *[]events.WidgetsUpdatedPayload, snaps *[]events.WidgetsSnapshotPayload) {
	u := &[]events.WidgetsUpdatedPayload{}
	s := &[]events.WidgetsSnapshotPayload{}
	bus.Subscribe(events.WidgetsUpdated, func(_ string, p any) {
		if v, ok := p.(events.WidgetsUpdatedPayload); ok {
			*u = append(*u, v)
		}
	})
	bus.Subscribe(events.WidgetsSnapshot, func(_ string, p any) {
		if v, ok := p.(events.WidgetsSnapshotPayload); ok {
			*s = append(*s, v)
		}
	})
	return u, s
}

func TestAllKindsBuildAndWriteSnapshots(t *testing.T) {
	h := newHarness(t)
	updates, snaps := recordEvents(h.bus)
	if len(h.svc.ListKinds()) != 6 {
		t.Fatalf("expected 6 kinds, got %d", len(h.svc.ListKinds()))
	}
	for _, info := range h.svc.ListKinds() {
		inst, err := h.svc.Add(AddInput{Kind: info.ID})
		if err != nil {
			t.Fatalf("add %s: %v", info.ID, err)
		}
		if !inst.Enabled || inst.Size != info.DefaultSize || inst.Theme != "system" {
			t.Fatalf("%s defaults = %+v", info.ID, inst)
		}
		snap, err := h.svc.GetSnapshot(inst.ID)
		if err != nil {
			t.Fatalf("snapshot %s: %v", info.ID, err)
		}
		if snap.InstanceID != inst.ID || snap.Kind != info.ID || snap.Version != SnapshotVersion || snap.Timezone != "Asia/Dhaka" {
			t.Fatalf("%s snapshot header = %+v", info.ID, snap)
		}
		raw, err := os.ReadFile(filepath.Join(h.dir, inst.ID+".json"))
		if err != nil || !json.Valid(raw) {
			t.Fatalf("%s snapshot file invalid: %v", info.ID, err)
		}
	}
	if len(*updates) != 6 || len(*snaps) != 6 {
		t.Fatalf("events: %d updates, %d snapshots", len(*updates), len(*snaps))
	}
	if len(h.refresh) != 6 {
		t.Fatalf("refresh hook calls = %v", h.refresh)
	}
}

func TestPrayerSnapshotNextRefreshAndSlots(t *testing.T) {
	h := newHarness(t)
	inst, err := h.svc.Add(AddInput{Kind: "prayer_times"})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := h.svc.GetSnapshot(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 10:00 Dhaka -> next prayer is dhuhr 12:00 Dhaka (06:00 UTC).
	if snap.NextRefreshAt != "2026-12-20T06:00:00Z" {
		t.Fatalf("nextRefreshAt = %s", snap.NextRefreshAt)
	}
	data := decodeData[PrayerData](t, snap)
	if len(data.Days) != WindowDays || data.Days[0].Date != "2026-12-20" || data.Days[0].Hijri == "" {
		t.Fatalf("days = %+v", data.Days)
	}
	if data.Days[0].Next == nil || data.Days[0].Next.Prayer != "dhuhr" || data.Days[0].Next.At != "12:00" || data.Days[0].Next.NameBn != "যোহর" {
		t.Fatalf("today next = %+v", data.Days[0].Next)
	}
	if _, hasSunrise := data.Days[0].Times["sunrise"]; hasSunrise {
		t.Fatal("sunrise should be hidden by default")
	}
	if data.Days[1].Next == nil || data.Days[1].Next.Prayer != "fajr" {
		t.Fatalf("tomorrow next = %+v", data.Days[1].Next)
	}
	slot, ok := data.DayAt("2026-12-23")
	if !ok || slot.Date != "2026-12-23" || slot.Times["maghrib"] != "17:15" {
		t.Fatalf("slot selection = %+v ok=%v", slot, ok)
	}
	if _, ok := data.DayAt("2026-12-31"); ok {
		t.Fatal("date outside window should not resolve")
	}
	if snap.Stale(time.Date(2026, 12, 20, 5, 59, 0, 0, time.UTC)) {
		t.Fatal("snapshot should be fresh before nextRefreshAt")
	}
	if !snap.Stale(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC)) {
		t.Fatal("snapshot should be stale at nextRefreshAt")
	}
}

func TestConfigureOptionsAndDisable(t *testing.T) {
	h := newHarness(t)
	inst, err := h.svc.Add(AddInput{Kind: "prayer_times", Size: "S"})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := h.svc.Configure(inst.ID, ConfigureInput{Size: "L", Options: map[string]any{"showSunrise": true}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Size != "L" || updated.Options["showSunrise"] != true {
		t.Fatalf("configured = %+v", updated)
	}
	snap, _ := h.svc.GetSnapshot(inst.ID)
	if _, ok := decodeData[PrayerData](t, snap).Days[0].Times["sunrise"]; !ok {
		t.Fatal("sunrise option was not applied")
	}
	off := false
	if _, err := h.svc.Configure(inst.ID, ConfigureInput{Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(h.dir, inst.ID+".json")); !os.IsNotExist(err) {
		t.Fatalf("disabled widget snapshot should be removed, stat err = %v", err)
	}
	if _, err := h.svc.Refresh(inst.ID); !errors.Is(err, ErrValidation) {
		t.Fatalf("refresh disabled = %v", err)
	}
	on := true
	if _, err := h.svc.Configure(inst.ID, ConfigureInput{Enabled: &on}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(h.dir, inst.ID+".json")); err != nil {
		t.Fatalf("re-enabled widget snapshot missing: %v", err)
	}
}

func TestRemoveDeletesRowFileAndEmitsRemoved(t *testing.T) {
	h := newHarness(t)
	updates, _ := recordEvents(h.bus)
	inst, err := h.svc.Add(AddInput{Kind: "tasbih_quick"})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.svc.Remove(inst.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.GetSnapshot(inst.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get after remove = %v", err)
	}
	if _, err := os.Stat(filepath.Join(h.dir, inst.ID+".json")); !os.IsNotExist(err) {
		t.Fatal("snapshot file should be deleted")
	}
	last := (*updates)[len(*updates)-1]
	if !last.Removed || last.InstanceID != inst.ID || last.Kind != "tasbih_quick" {
		t.Fatalf("last update = %+v", last)
	}
}

func TestAddValidation(t *testing.T) {
	h := newHarness(t)
	if _, err := h.svc.Add(AddInput{Kind: "nope"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("unknown kind = %v", err)
	}
	if _, err := h.svc.Add(AddInput{Kind: "prayer_times", Size: "XL"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("bad size = %v", err)
	}
	if _, err := h.svc.Add(AddInput{Kind: "prayer_times", Options: map[string]any{"bogus": true}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("unknown option = %v", err)
	}
	if _, err := h.svc.Add(AddInput{Kind: "daily_card", Options: map[string]any{"show": "none"}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("bad enum option = %v", err)
	}
}

func TestCorruptSnapshotRebuildsAndWritesAtomically(t *testing.T) {
	h := newHarness(t)
	inst, err := h.svc.Add(AddInput{Kind: "hijri_date"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.dir, inst.ID+".json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := h.svc.GetSnapshot(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	data := decodeData[HijriData](t, snap)
	if len(data.Days) != WindowDays || data.Days[0].BanglaDate == "" {
		t.Fatalf("rebuilt hijri snapshot = %+v", snap.Data)
	}
	for i := 0; i < 3; i++ {
		if _, err := h.svc.Refresh(inst.ID); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(h.dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}

func TestGetSnapshotReturnsStaleAsIsUntilRefresh(t *testing.T) {
	h := newHarness(t)
	inst, err := h.svc.Add(AddInput{Kind: "prayer_times"})
	if err != nil {
		t.Fatal(err)
	}
	*clock(h) = time.Date(2026, 12, 20, 6, 1, 0, 0, time.UTC) // 12:01 Dhaka
	stale, err := h.svc.GetSnapshot(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stale.Stale(*clock(h)) || stale.GeneratedAt != "2026-12-20T04:00:00Z" {
		t.Fatalf("stale snapshot = %+v", stale)
	}
	fresh, err := h.svc.Refresh(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Stale(*clock(h)) || fresh.NextRefreshAt != "2026-12-20T09:10:00Z" {
		t.Fatalf("refreshed = %+v", fresh)
	}
}

func clock(h *harness) *time.Time { return h.clock }

func TestRefreshDueRebuildsOnlyWhenStale(t *testing.T) {
	h := newHarness(t)
	updates, _ := recordEvents(h.bus)
	inst, err := h.svc.Add(AddInput{Kind: "daily_card"})
	if err != nil {
		t.Fatal(err)
	}
	n := len(*updates)
	*clock(h) = time.Date(2026, 12, 20, 17, 59, 0, 0, time.UTC) // 23:59 Dhaka
	if err := h.svc.RefreshDue(); err != nil {
		t.Fatal(err)
	}
	if len(*updates) != n {
		t.Fatal("fresh snapshot should not rebuild")
	}
	*clock(h) = time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC) // 00:00 Dhaka next day
	if err := h.svc.RefreshDue(); err != nil {
		t.Fatal(err)
	}
	if len(*updates) != n+1 {
		t.Fatalf("stale snapshot should rebuild, updates = %d", len(*updates))
	}
	snap, _ := h.svc.GetSnapshot(inst.ID)
	data := decodeData[DailyData](t, snap)
	if data.Days[0].Date != "2026-12-21" || snap.NextRefreshAt != "2026-12-21T18:00:00Z" {
		t.Fatalf("rollover snapshot = %+v next=%s", data.Days[0], snap.NextRefreshAt)
	}
}

func TestChangedEventRebuildsAffectedKindsOnly(t *testing.T) {
	h := newHarness(t)
	updates, _ := recordEvents(h.bus)
	h.svc.Subscribe()
	prayer, err := h.svc.Add(AddInput{Kind: "prayer_times"})
	if err != nil {
		t.Fatal(err)
	}
	reading, err := h.svc.Add(AddInput{Kind: "continue_reading"})
	if err != nil {
		t.Fatal(err)
	}
	n := len(*updates)
	h.bus.Emit(events.Changed, events.ChangedPayload{Module: "quran", Action: "last_read"})
	if len(*updates) != n+1 || (*updates)[len(*updates)-1].InstanceID != reading.ID {
		t.Fatalf("quran change updates = %+v", (*updates)[n:])
	}
	h.bus.Emit(events.Changed, events.ChangedPayload{Module: "prayer", Action: "location"})
	if len(*updates) != n+2 || (*updates)[len(*updates)-1].InstanceID != prayer.ID {
		t.Fatalf("prayer change updates = %+v", (*updates)[n:])
	}
	h.bus.Emit(events.Changed, events.ChangedPayload{Module: "widgets", Action: "added"})
	h.bus.Emit(events.Changed, events.ChangedPayload{Module: "journal", Action: "created"})
	if len(*updates) != n+2 {
		t.Fatal("unrelated changes must not rebuild snapshots")
	}
}

func TestDailyShowOptionAndReadingData(t *testing.T) {
	h := newHarness(t)
	inst, err := h.svc.Add(AddInput{Kind: "daily_card", Options: map[string]any{"show": "hadith"}})
	if err != nil {
		t.Fatal(err)
	}
	snap, _ := h.svc.GetSnapshot(inst.ID)
	day := decodeData[DailyData](t, snap).Days[0]
	if day.Ayah != nil || day.Hadith == nil || day.Hadith.TextBn != "হাদিস" {
		t.Fatalf("hadith-only day = %+v", day)
	}
	rd, err := h.svc.Add(AddInput{Kind: "continue_reading"})
	if err != nil {
		t.Fatal(err)
	}
	rsnap, _ := h.svc.GetSnapshot(rd.ID)
	rdata := decodeData[ReadingData](t, rsnap)
	if !rdata.HasReading || rdata.Reading == nil || rdata.Reading.Reference != "2:255" {
		t.Fatalf("reading data = %+v", rdata)
	}
}
