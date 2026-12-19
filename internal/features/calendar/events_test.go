package calendar

import (
	"context"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/tools"
)

func TestEventsCRUDAndViews(t *testing.T) {
	svc := newCalendarSvc(t)
	// All-day Gregorian event.
	ev, err := svc.CreateEvent(EventInput{Title: "পরিবারের সাথে দেখা", StartDate: "2026-12-25", AllDay: true, ReminderMinutes: 60, Color: "emerald", Tag: "পরিবার"})
	if err != nil {
		t.Fatal(err)
	}
	if ev.EndDate != "2026-12-25" || ev.Basis != "gregorian" || !ev.AllDay || ev.StartTime != "" {
		t.Fatalf("created = %+v", ev)
	}
	// Timed event spanning two days.
	ev2, err := svc.CreateEvent(EventInput{Title: "সেমিনার", StartDate: "2026-12-21", StartTime: "09:30", EndDate: "2026-12-22", AllDay: false})
	if err != nil {
		t.Fatal(err)
	}
	if ev2.StartTime != "09:30" || ev2.EndDate != "2026-12-22" {
		t.Fatalf("timed = %+v", ev2)
	}
	// Hijri-based event resolves to Gregorian using the current conversion.
	ev3, err := svc.CreateEvent(EventInput{Title: "রমজানের প্রস্তুতি", Basis: "hijri", HijriYear: 1448, HijriMonth: 9, HijriDay: 1, AllDay: true})
	if err != nil {
		t.Fatal(err)
	}
	conv, _ := svc.ConvertDate("1448-09-01", "hijri")
	if ev3.StartDate != conv.Gregorian || ev3.EndDate != conv.Gregorian || ev3.HijriMonth != 9 {
		t.Fatalf("hijri event = %+v conv=%s", ev3, conv.Gregorian)
	}
	// Hijri basis with zero year uses the current Hijri year.
	ev4, err := svc.CreateEvent(EventInput{Title: "আগামী রজব", Basis: "hijri", HijriMonth: 7, HijriDay: 20, AllDay: true})
	if err != nil || ev4.HijriYear != 1448 {
		t.Fatalf("hijri default year = %+v err=%v", ev4, err)
	}
	// Validation failures.
	bad := []EventInput{
		{Title: "", StartDate: "2026-12-25", AllDay: true},
		{Title: "x", StartDate: "2026-02-30", AllDay: true},
		{Title: "x", StartDate: "2026-12-25", EndDate: "2026-12-24", AllDay: true},
		{Title: "x", StartDate: "2026-12-25", StartTime: "25:00"},
		{Title: "x", StartDate: "2026-12-25", ReminderMinutes: -1},
		{Title: "x", StartDate: "2026-12-25", ReminderMinutes: 20000},
		{Title: "x", StartDate: "2026-12-25", Color: "#ff0000"},
		{Title: "x", Basis: "hijri", HijriMonth: 13, HijriDay: 1},
		{Title: "x", Basis: "hijri", HijriMonth: 12, HijriDay: 30, HijriYear: 1447},
		{Title: "x", Basis: "julian", StartDate: "2026-12-25"},
	}
	for i, in := range bad {
		if _, err := svc.CreateEvent(in); err == nil {
			t.Fatalf("bad input %d accepted: %+v", i, in)
		}
	}
	// ListEvents range + ordering + Upcoming.
	all, err := svc.ListEvents("2026-12-01", "2026-12-31")
	if err != nil || len(all) != 3 {
		t.Fatalf("december events = %d err=%v", len(all), err)
	}
	if all[0].ID != ev2.ID || all[1].ID != ev.ID {
		t.Fatalf("order = %+v", all)
	}
	one, _ := svc.ListEvents("2026-12-22", "2026-12-22")
	if len(one) != 1 || one[0].ID != ev2.ID {
		t.Fatalf("overlap = %+v", one)
	}
	up, err := svc.Upcoming(2)
	if err != nil || len(up) != 2 || up[0].EndDate < "2026-12-20" {
		t.Fatalf("upcoming = %+v err=%v", up, err)
	}
	if _, err := svc.ListEvents("bad", ""); err == nil {
		t.Fatal("bad from must fail")
	}
	// EventsOn and month-view event count (ev2 spans 21 and 22).
	on, _ := svc.EventsOn("2026-12-22")
	if len(on) != 1 || on[0].ID != ev2.ID {
		t.Fatalf("events on 22nd = %+v", on)
	}
	gm, _ := svc.GregorianMonthView(2026, 12)
	if gm.Days[20].EventCount != 1 || gm.Days[21].EventCount != 1 || gm.Days[24].EventCount != 1 || gm.Days[19].EventCount != 0 {
		t.Fatalf("event counts = day21:%d day22:%d day25:%d day20:%d", gm.Days[20].EventCount, gm.Days[21].EventCount, gm.Days[24].EventCount, gm.Days[19].EventCount)
	}
	// Update.
	upd, err := svc.UpdateEvent(ev.ID, EventInput{Title: "পরিবারের সাথে দেখা (পরিবর্তিত)", StartDate: "2026-12-26", AllDay: true, ReminderMinutes: 30})
	if err != nil || upd.Title != "পরিবারের সাথে দেখা (পরিবর্তিত)" || upd.StartDate != "2026-12-26" || upd.ReminderMinutes != 30 {
		t.Fatalf("updated = %+v err=%v", upd, err)
	}
	if _, err := svc.UpdateEvent(9999, EventInput{Title: "x", StartDate: "2026-12-26", AllDay: true}); err != ErrNotFound {
		t.Fatalf("update missing err=%v", err)
	}
	if _, err := svc.GetEvent(9999); err != ErrNotFound {
		t.Fatalf("get missing err=%v", err)
	}
	// Delete.
	if err := svc.DeleteEvent(ev.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteEvent(ev.ID); err != ErrNotFound {
		t.Fatalf("double delete err=%v", err)
	}
}

func TestEventReminders(t *testing.T) {
	svc := newCalendarSvc(t)
	dhaka, _ := time.LoadLocation("Asia/Dhaka")
	bus := svc.bus
	var fired []events.ReminderPayload
	bus.Subscribe(events.ReminderFired, func(name string, payload any) {
		if p, ok := payload.(events.ReminderPayload); ok && p.Module == "calendar" {
			fired = append(fired, p)
		}
	})
	ev, err := svc.CreateEvent(EventInput{Title: "দোয়ার মজলিস", StartDate: "2026-12-21", StartTime: "10:00", AllDay: false, ReminderMinutes: 60})
	if err != nil {
		t.Fatal(err)
	}
	// One minute before the trigger window: nothing.
	if n := svc.EmitDue(time.Date(2026, 12, 21, 8, 59, 0, 0, dhaka)); n != 0 {
		t.Fatalf("fired too early: %d", n)
	}
	// At 09:00 local the 60-minute reminder fires once.
	if n := svc.EmitDue(time.Date(2026, 12, 21, 9, 0, 0, 0, dhaka)); n != 1 || len(fired) != 1 {
		t.Fatalf("expected 1 reminder, n=%d fired=%d", n, len(fired))
	}
	if fired[0].EntityID != ev.ID || fired[0].DueDate != "2026-12-21" || fired[0].DueTime != "10:00" || fired[0].Body != "দোয়ার মজলিস" {
		t.Fatalf("payload = %+v", fired[0])
	}
	if n := svc.EmitDue(time.Date(2026, 12, 21, 9, 1, 0, 0, dhaka)); n != 0 {
		t.Fatalf("reminder fired twice: %d", n)
	}
	// An event with no reminder never fires.
	_, _ = svc.CreateEvent(EventInput{Title: "রিমাইন্ডার ছাড়া", StartDate: "2026-12-21", StartTime: "11:00", AllDay: false, ReminderMinutes: 0})
	if n := svc.EmitDue(time.Date(2026, 12, 21, 11, 0, 0, 0, dhaka)); n != 0 {
		t.Fatalf("unexpected reminder for 0 minutes: %d", n)
	}
	// All-day event with a 1-day reminder fires at 00:00 the day before.
	allday, err := svc.CreateEvent(EventInput{Title: "রোজা", StartDate: "2026-12-23", AllDay: true, ReminderMinutes: 1440})
	if err != nil {
		t.Fatal(err)
	}
	if n := svc.EmitDue(time.Date(2026, 12, 22, 0, 0, 30, 0, dhaka)); n != 1 {
		t.Fatalf("expected all-day reminder, n=%d", n)
	}
	last := fired[len(fired)-1]
	if last.EntityID != allday.ID || last.DueTime != "00:00" {
		t.Fatalf("all-day payload = %+v", last)
	}
	// Updating the event resets its reminder so it can fire again at the new time.
	_, _ = svc.UpdateEvent(ev.ID, EventInput{Title: "দোয়ার মজলিস", StartDate: "2026-12-22", StartTime: "10:00", AllDay: false, ReminderMinutes: 30})
	if n := svc.EmitDue(time.Date(2026, 12, 22, 9, 30, 0, 0, dhaka)); n != 1 {
		t.Fatalf("expected reminder after update, n=%d", n)
	}
}

func TestCalendarTools(t *testing.T) {
	svc := newCalendarSvc(t)
	reg := tools.NewRegistry()
	registerTools(reg, svc)
	ctx := context.Background()
	for _, n := range []string{"calendar_hijri_today", "calendar_convert_date", "calendar_list_events", "calendar_list_observances",
		"calendar_create_event", "calendar_update_event", "calendar_delete_event"} {
		if _, err := reg.Get(n); err != nil {
			t.Fatalf("missing tool %s", n)
		}
	}
	if tool, _ := reg.Get("calendar_delete_event"); tool.Kind != tools.KindDelete {
		t.Fatalf("delete kind = %s", tool.Kind)
	}
	if env := reg.Call(ctx, "calendar_hijri_today", map[string]any{}); !env.OK {
		t.Fatalf("today failed: %+v", env)
	}
	if env := reg.Call(ctx, "calendar_convert_date", map[string]any{"date": "1447-09-01", "from": "hijri"}); !env.OK {
		t.Fatalf("convert failed: %+v", env)
	}
	if env := reg.Call(ctx, "calendar_list_observances", map[string]any{"hijriYear": 1447}); !env.OK {
		t.Fatalf("observances failed: %+v", env)
	}
	env := reg.Call(ctx, "calendar_create_event", map[string]any{"title": "পরীক্ষা", "startDate": "2026-12-30", "allDay": true, "reminderMinutes": 15})
	if !env.OK {
		t.Fatalf("create failed: %+v", env)
	}
	// Create from Hijri basis via tool.
	env = reg.Call(ctx, "calendar_create_event", map[string]any{"title": "রমজান শুরু", "basis": "hijri", "hijriMonth": 9, "hijriDay": 1, "reminderMinutes": 1440})
	if !env.OK {
		t.Fatalf("create hijri failed: %+v", env)
	}
	if env := reg.Call(ctx, "calendar_list_events", map[string]any{"from": "2026-12-01", "to": "2027-12-31"}); !env.OK {
		t.Fatalf("list failed: %+v", env)
	}
	// Partial update keeps existing fields.
	env = reg.Call(ctx, "calendar_update_event", map[string]any{"id": 1, "title": "পরীক্ষা (স্থগিত)", "startTime": "10:00"})
	if !env.OK {
		t.Fatalf("update failed: %+v", env)
	}
	ev, _ := svc.GetEvent(1)
	if ev.Title != "পরীক্ষা (স্থগিত)" || ev.StartDate != "2026-12-30" || ev.StartTime != "10:00" || ev.AllDay || ev.ReminderMinutes != 15 {
		t.Fatalf("merged update = %+v", ev)
	}
	if env := reg.Call(ctx, "calendar_update_event", map[string]any{"id": 999, "title": "নেই"}); env.OK {
		t.Fatal("update missing should fail")
	}
	if env := reg.Call(ctx, "calendar_delete_event", map[string]any{"id": 1}); !env.OK {
		t.Fatalf("delete failed: %+v", env)
	}
	if env := reg.Call(ctx, "calendar_create_event", map[string]any{"title": "x", "basis": "hijri", "hijriMonth": 13, "hijriDay": 1}); env.OK {
		t.Fatal("invalid hijriMonth should fail schema validation")
	}
	if env := reg.Call(ctx, "calendar_create_event", map[string]any{"title": "x", "startDate": "2026-12-30", "basis": "bogus"}); env.OK {
		t.Fatal("invalid basis should fail enum validation")
	}
}
