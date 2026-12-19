package prayer

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

func newPrayerSvc(t *testing.T) (*Service, *store.Store, *events.Bus) {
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
	return m.Service(), st, bus
}

func TestDefaultSettingsAndDhakaTimes(t *testing.T) {
	svc, _, _ := newPrayerSvc(t)
	set, err := svc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if set.LocationID != "bd-dhaka" || set.Method != "ifb" || set.Madhab != "hanafi" || set.Manual {
		t.Fatalf("unexpected defaults: %+v", set)
	}
	if set.MethodNameBn == "" || len(set.Reminders) != 5 {
		t.Fatalf("missing method name or reminders: %+v", set)
	}
	if _, err := svc.SetMethod("karachi", "hanafi", "angle_based", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	day, err := svc.GetTimes("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"fajr": "05:04", "sunrise": "06:24", "dhuhr": "11:47", "asr": "15:35",
		"maghrib": "17:11", "isha": "18:30", "imsak": "04:54",
	}
	got := map[string]string{
		"fajr": day.Fajr, "sunrise": day.Sunrise, "dhuhr": day.Dhuhr, "asr": day.Asr,
		"maghrib": day.Maghrib, "isha": day.Isha, "imsak": day.Imsak,
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %s, want %s", k, got[k], w)
		}
	}
	if _, err := svc.GetTimes("01-12-2026"); err == nil {
		t.Fatal("expected date format validation")
	}
	month, err := svc.GetMonth(2026, 12)
	if err != nil || len(month) != 31 {
		t.Fatalf("month len=%d err=%v", len(month), err)
	}
	if _, err := svc.GetMonth(2026, 13); err == nil {
		t.Fatal("expected month validation")
	}
}

func TestLocationAndMethodValidation(t *testing.T) {
	svc, _, _ := newPrayerSvc(t)
	if _, err := svc.SetLocationCity("bd-chattogram"); err != nil {
		t.Fatal(err)
	}
	set, _ := svc.GetSettings()
	if set.NameBn != "চট্টগ্রাম" || set.LocationID != "bd-chattogram" {
		t.Fatalf("city not applied: %+v", set)
	}
	if _, err := svc.SetLocationCity("nowhere"); err != ErrNotFound {
		t.Fatalf("unknown city err = %v", err)
	}
	set, err := svc.SetManualLocation("আমার গ্রাম", 24.5, 89.5, "Asia/Dhaka")
	if err != nil || !set.Manual || set.LocationID != "" {
		t.Fatalf("manual location failed: %+v err=%v", set, err)
	}
	if _, err := svc.SetManualLocation("x", 95, 0, "Asia/Dhaka"); err == nil {
		t.Fatal("expected latitude validation")
	}
	if _, err := svc.SetManualLocation("x", 24, 89, "Mars/Base"); err == nil {
		t.Fatal("expected timezone validation")
	}
	if _, err := svc.SetMethod("bogus", "", "", nil, nil, nil); err == nil {
		t.Fatal("expected method validation")
	}
	if _, err := svc.SetMethod("custom", "shafi", "none", nil, nil, nil); err == nil {
		t.Fatal("custom method without angles must fail")
	}
	fa, ia := 19.0, 17.0
	set, err = svc.SetMethod("custom", "shafi", "angle_based", &fa, &ia, nil)
	if err != nil || set.FajrAngle != 19 || set.IshaAngle != 17 || set.Madhab != "shafi" {
		t.Fatalf("custom method failed: %+v err=%v", set, err)
	}
	if _, err := svc.SetMethod("mwl", "bogus", "", nil, nil, nil); err == nil {
		t.Fatal("expected madhab validation")
	}
	if _, err := svc.SetAdjustments(Adjustments{Fajr: 10, Isha: -5}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetAdjustments(Adjustments{Fajr: 200}); err == nil {
		t.Fatal("expected adjustment range validation")
	}
	if _, err := svc.SetReminders(map[string]Reminder{"fajr": {Enabled: false, OffsetMin: -5}}); err != nil {
		t.Fatal(err)
	}
	set, _ = svc.GetSettings()
	if set.Reminders["fajr"].Enabled || set.Reminders["fajr"].OffsetMin != -5 || !set.Reminders["dhuhr"].Enabled {
		t.Fatalf("reminders not saved: %+v", set.Reminders)
	}
	if _, err := svc.SetReminders(map[string]Reminder{"tahajjud": {Enabled: true}}); err == nil {
		t.Fatal("unknown prayer reminder must fail")
	}
}

func TestNextPrayerQiblaAndCities(t *testing.T) {
	svc, _, _ := newPrayerSvc(t)
	dhaka, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		t.Skip("tzdata unavailable")
	}
	// 10:00 Dhaka on 2026-12-01 -> next is Dhuhr 11:47.
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, dhaka)
	next, err := svc.GetNextPrayer(now)
	if err != nil {
		t.Fatal(err)
	}
	if next.Prayer != "dhuhr" || next.Time != "11:47" || next.RemainingSeconds != 107*60 || next.Tomorrow {
		t.Fatalf("next prayer = %+v", next)
	}
	// After Isha -> tomorrow's Fajr.
	late := time.Date(2026, 12, 1, 23, 0, 0, 0, dhaka)
	next, err = svc.GetNextPrayer(late)
	if err != nil {
		t.Fatal(err)
	}
	if next.Prayer != "fajr" || !next.Tomorrow || next.Date != "2026-12-02" {
		t.Fatalf("next after isha = %+v", next)
	}
	q, err := svc.GetQibla()
	if err != nil {
		t.Fatal(err)
	}
	if q.Bearing < 276 || q.Bearing > 279 || q.DistanceKm < 5100 || q.DistanceKm > 5350 {
		t.Fatalf("Dhaka qibla = %+v", q)
	}
	if _, err := svc.QiblaAt(200, 0); err == nil {
		t.Fatal("expected coordinate validation")
	}
	all := svc.ListCities("")
	if len(all) < 90 {
		t.Fatalf("city count = %d", len(all))
	}
	bds := svc.ListCities("বাংলাদেশ")
	if len(bds) != 64 {
		t.Fatalf("Bangladesh cities = %d, want 64", len(bds))
	}
	if got := svc.ListCities("sylhet"); len(got) != 1 || got[0].ID != "bd-sylhet" {
		t.Fatalf("English search: %+v", got)
	}
	if got := svc.ListCities("ঢাকা"); len(got) != 1 {
		t.Fatalf("Bangla search: %+v", got)
	}
	methods := svc.MethodList()
	if len(methods) != len(methodsListIDs()) {
		t.Fatalf("method list = %d", len(methods))
	}
	if id, err := svc.SaveManualLocation("বাড়ি", 23.7, 90.4, "Asia/Dhaka"); err != nil || id == 0 {
		t.Fatalf("save manual location: id=%d err=%v", id, err)
	}
}

func methodsListIDs() []string {
	return []string{"ifb", "mwl", "umm_al_qura", "karachi", "isna", "egypt", "custom"}
}

func TestRemindersFireOnce(t *testing.T) {
	svc, _, bus := newPrayerSvc(t)
	if _, err := svc.SetMethod("karachi", "hanafi", "angle_based", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	dhaka, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		t.Skip("tzdata unavailable")
	}
	var fired []string
	bus.Subscribe(events.ReminderFired, func(name string, payload any) {
		if p, ok := payload.(events.ReminderPayload); ok {
			fired = append(fired, p.Title)
		}
	})
	// Fajr is 05:04 on 2026-12-01; check 05:04:30 and again later.
	at := time.Date(2026, 12, 1, 5, 4, 30, 0, dhaka)
	if n := svc.EmitDue(at); n != 1 || len(fired) != 1 || !strings.Contains(fired[0], "ফজর") {
		t.Fatalf("emitted=%d fired=%v", n, fired)
	}
	if n := svc.EmitDue(at.Add(time.Minute)); n != 0 {
		t.Fatalf("reminder fired twice: %d", n)
	}
	// Dhuhr reminder at 11:47.
	if n := svc.EmitDue(time.Date(2026, 12, 1, 11, 47, 0, 0, dhaka)); n != 1 {
		t.Fatalf("dhuhr reminder not fired: %d", n)
	}
	// Next day fires again.
	if n := svc.EmitDue(time.Date(2026, 12, 2, 5, 5, 0, 0, dhaka)); n != 1 {
		t.Fatalf("next day reminder not fired: %d", n)
	}
	// Disabled or far-away times produce nothing.
	if n := svc.EmitDue(time.Date(2026, 12, 3, 3, 0, 0, 0, dhaka)); n != 0 {
		t.Fatalf("unexpected reminder at 03:00: %d", n)
	}
}

func TestPrayerTools(t *testing.T) {
	svc, _, _ := newPrayerSvc(t)
	reg := tools.NewRegistry()
	registerTools(reg, svc)
	ctx := context.Background()
	for _, name := range []string{"prayer_times_for_date", "prayer_month", "prayer_qibla", "prayer_get_settings", "prayer_list_cities", "prayer_set_location", "prayer_set_method"} {
		if _, err := reg.Get(name); err != nil {
			t.Errorf("missing tool %s", name)
		}
	}
	env := reg.Call(ctx, "prayer_set_location", map[string]any{"cityId": "bd-sylhet"})
	if !env.OK {
		t.Fatalf("set_location failed: %+v", env)
	}
	env = reg.Call(ctx, "prayer_set_location", map[string]any{"lat": "bad"})
	if env.OK {
		t.Fatal("expected schema rejection for non-number lat")
	}
	env = reg.Call(ctx, "prayer_set_location", map[string]any{"name": "x"})
	if env.OK {
		t.Fatal("manual location without coordinates must fail")
	}
	env = reg.Call(ctx, "prayer_times_for_date", map[string]any{"date": "2026-12-01"})
	if !env.OK {
		t.Fatalf("times failed: %+v", env)
	}
	env = reg.Call(ctx, "prayer_qibla", map[string]any{"lat": 23.8103, "lon": 90.4125})
	if !env.OK {
		t.Fatalf("qibla failed: %+v", env)
	}
	env = reg.Call(ctx, "prayer_set_method", map[string]any{"method": "mwl", "madhab": "shafi", "fajrAngle": 18.5})
	if !env.OK {
		t.Fatalf("set_method failed: %+v", env)
	}
	env = reg.Call(ctx, "prayer_set_method", map[string]any{"method": "nope"})
	if env.OK {
		t.Fatal("expected enum rejection")
	}
	env = reg.Call(ctx, "prayer_month", map[string]any{"year": 2026, "month": 12})
	if !env.OK {
		t.Fatalf("month failed: %+v", env)
	}
	env = reg.Call(ctx, "prayer_list_cities", map[string]any{"query": "dhaka"})
	if !env.OK {
		t.Fatalf("cities failed: %+v", env)
	}
}
