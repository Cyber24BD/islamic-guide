package app_test

import (
	"context"
	"testing"
	"time"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/features/calendar"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/features/tasbih"
	"islamic-guide/internal/features/worship"
)

func TestAIUndoSpecs(t *testing.T) {
	rt := startTestRuntime(t)
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	rt.SetNow(func() time.Time { return now })
	rt.Journal.SetClock(func() time.Time { return now })
	ctx := context.Background()
	grd := rt.AI.Guard()
	run := func(tool string, args map[string]any) (int64, any) {
		t.Helper()
		env, id := grd.Run(ctx, guard.ActorAI, 0, tool, args)
		if !env.OK || id == 0 {
			t.Fatalf("run %s: ok=%v err=%q id=%d", tool, env.OK, env.Error, id)
		}
		return id, env.Data
	}
	undo := func(id int64) {
		t.Helper()
		if err := rt.AI.UndoAudit(id); err != nil {
			t.Fatalf("undo %d: %v", id, err)
		}
	}

	// Journal: create → undo deletes; update → undo restores; delete → undo recreates.
	id, data := run("journal_create", map[string]any{"title": "মূল শিরোনাম", "body": "মূল লেখা", "entryDate": "2026-12-20"})
	entryID := data.(journal.Entry).ID
	_ = id
	if _, err := rt.Journal.Get(entryID); err != nil {
		t.Fatal(err)
	}
	updID, _ := run("journal_update", map[string]any{"id": entryID, "title": "নতুন শিরোনাম"})
	undo(updID)
	e, _ := rt.Journal.Get(entryID)
	if e.Title != "মূল শিরোনাম" || e.Body != "মূল লেখা" {
		t.Fatalf("journal after update undo = %+v", e)
	}
	delID, _ := run("journal_delete", map[string]any{"id": entryID})
	undo(delID)
	page, _ := rt.Journal.List(journal.Filter{Page: 1, PageSize: 10})
	if len(page.Items) != 1 || page.Items[0].Title != "মূল শিরোনাম" {
		t.Fatalf("journal after delete undo = %+v", page)
	}

	// Calendar: create → update → undo updates; delete → undo recreates.
	calID, calData := run("calendar_create_event", map[string]any{"title": "পরীক্ষা ইভেন্ট", "startDate": "2026-12-25", "allDay": true, "basis": "gregorian"})
	event := calData.(calendar.Event)
	if event.ID == 0 || event.Title != "পরীক্ষা ইভেন্ট" {
		t.Fatalf("calendar event = %+v", event)
	}
	updCal, _ := run("calendar_update_event", map[string]any{"id": event.ID, "title": "পরিবর্তিত"})
	undo(updCal)
	if ev, err := rt.Calendar.GetEvent(event.ID); err != nil || ev.Title != "পরীক্ষা ইভেন্ট" {
		t.Fatalf("calendar after update undo = %+v err=%v", ev, err)
	}
	undo(calID)
	if _, err := rt.Calendar.GetEvent(event.ID); err == nil {
		t.Fatal("calendar event should be deleted after create undo")
	}
	secondCal, secondData := run("calendar_create_event", map[string]any{"title": "মুছতে হবে", "startDate": "2026-12-26", "allDay": true, "basis": "gregorian"})
	secondEvent := secondData.(calendar.Event)
	delCal, _ := run("calendar_delete_event", map[string]any{"id": secondEvent.ID})
	undo(delCal)
	if evs, err := rt.Calendar.ListEvents("2026-12-26", "2026-12-26"); err != nil || len(evs) != 1 || evs[0].Title != "মুছতে হবে" {
		t.Fatalf("calendar after delete undo = %+v err=%v", evs, err)
	}
	_ = secondCal

	// Quran bookmarks: add new → undo deletes; add existing → undo restores note; delete → undo restores.
	if _, err := rt.Quran.AddBookmark(2, 255, "পুরনো নোট"); err != nil {
		t.Fatal(err)
	}
	bmUpdateID, _ := run("quran_add_bookmark", map[string]any{"surah": 2, "ayah": 255, "note": "নতুন নোট"})
	undo(bmUpdateID)
	bms, _ := rt.Quran.ListBookmarks()
	if len(bms) != 1 || bms[0].Note != "পুরনো নোট" {
		t.Fatalf("bookmark after update undo = %+v", bms)
	}
	bmNewID, _ := run("quran_add_bookmark", map[string]any{"surah": 1, "ayah": 1, "note": "নতুন"})
	undo(bmNewID)
	if bms, _ = rt.Quran.ListBookmarks(); len(bms) != 1 {
		t.Fatalf("bookmark after create undo = %+v", bms)
	}
	bmDelID, _ := run("quran_delete_bookmark", map[string]any{"id": bms[0].ID})
	undo(bmDelID)
	bms, _ = rt.Quran.ListBookmarks()
	if len(bms) != 1 || bms[0].SurahID != 2 || bms[0].Note != "পুরনো নোট" {
		t.Fatalf("bookmark after delete undo = %+v", bms)
	}

	// Prayer settings: location and method restore.
	before, err := rt.Prayer.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	locID, _ := run("prayer_set_location", map[string]any{"cityId": "bd-chattogram"})
	undo(locID)
	after, _ := rt.Prayer.GetSettings()
	if after.LocationID != before.LocationID || after.Lat != before.Lat || after.Timezone != before.Timezone {
		t.Fatalf("location after undo = %+v (before %+v)", after, before)
	}
	methodID, _ := run("prayer_set_method", map[string]any{"method": "karachi", "madhab": "shafi"})
	undo(methodID)
	after, _ = rt.Prayer.GetSettings()
	if after.Method != before.Method || after.Madhab != before.Madhab || after.HighLat != before.HighLat {
		t.Fatalf("method after undo = %+v (before %+v)", after, before)
	}

	// Tasbih: create preset → undo deletes; delete preset → undo recreates.
	preID, preData := run("tasbih_create_preset", map[string]any{"name": "পরীক্ষা তাসবিহ", "target": 33})
	preset := preData.(tasbih.Preset)
	presetID := preset.ID
	undo(preID)
	presets, _ := rt.Tasbih.ListPresets()
	for _, p := range presets {
		if p.ID == presetID || p.NameBn == "পরীক্ষা তাসবিহ" {
			t.Fatalf("preset not removed after undo: %+v", p)
		}
	}
	extra, err := rt.Tasbih.CreatePreset("মুছতে হবে", 10)
	if err != nil {
		t.Fatal(err)
	}
	delPreID, _ := run("tasbih_delete_preset", map[string]any{"id": extra.ID})
	undo(delPreID)
	presets, _ = rt.Tasbih.ListPresets()
	foundPreset := false
	for _, p := range presets {
		if p.NameBn == "মুছতে হবে" && p.Target == 10 {
			foundPreset = true
		}
	}
	if !foundPreset {
		t.Fatalf("preset not recreated after undo: %+v", presets)
	}

	// Daily reminder restore.
	remBefore := rt.Daily.GetReminderSettings()
	remID, _ := run("daily_set_reminder", map[string]any{"enabled": !remBefore.Enabled, "time": "05:45"})
	undo(remID)
	if rem := rt.Daily.GetReminderSettings(); rem != remBefore {
		t.Fatalf("reminder after undo = %+v (before %+v)", rem, remBefore)
	}

	// Worship qaza ledger: add → undo deletes; update → undo restores count; delete → undo recreates.
	qID, qData := run("worship_set_qaza", map[string]any{"prayer": "fajr", "kind": "farz", "count": 3, "note": "প্রথম"})
	qEntry := qData.(worship.QazaEntry)
	qEntryID := qEntry.ID
	updQ, _ := run("worship_set_qaza", map[string]any{"id": qEntryID, "count": 9, "note": "দ্বিতীয়"})
	undo(updQ)
	sum, _ := rt.Worship.GetQazaSummary()
	if len(sum.Entries) != 1 || sum.Entries[0].Count != 3 || sum.Entries[0].Note != "প্রথম" {
		t.Fatalf("qaza after update undo = %+v", sum.Entries)
	}
	undo(qID)
	sum, _ = rt.Worship.GetQazaSummary()
	if len(sum.Entries) != 0 {
		t.Fatalf("qaza after create undo = %+v", sum.Entries)
	}
	addQ, addQData := run("worship_set_qaza", map[string]any{"prayer": "isha", "kind": "farz", "count": 2})
	addQEntryID := addQData.(worship.QazaEntry).ID
	delQ, _ := run("worship_delete_qaza", map[string]any{"id": addQEntryID})
	undo(delQ)
	sum, _ = rt.Worship.GetQazaSummary()
	if len(sum.Entries) != 1 || sum.Entries[0].Prayer != "isha" || sum.Entries[0].Count != 2 {
		t.Fatalf("qaza after delete undo = %+v", sum.Entries)
	}
	_ = addQ

	// Habit create → undo deletes; habit delete → undo recreates.
	habitID, habitData := run("worship_add_habit", map[string]any{"name": "পরীক্ষা অভ্যাস", "targetType": "check", "targetValue": 1})
	hID := habitData.(worship.Habit).ID
	undo(habitID)
	if _, err := rt.Worship.GetHabit(hID); err == nil {
		t.Fatal("habit should be deleted after undo")
	}
	habit, err := rt.Worship.AddHabit("রাখতে হবে", "", "count", 5)
	if err != nil {
		t.Fatal(err)
	}
	delHabit, _ := run("worship_delete_habit", map[string]any{"id": habit.ID})
	undo(delHabit)
	habits, _ := rt.Worship.ListHabits(false)
	recreated := false
	for _, h := range habits {
		if h.NameBn == "রাখতে হবে" && h.TargetValue == 5 && h.TargetType == "count" {
			recreated = true
		}
	}
	if !recreated {
		t.Fatalf("habit not recreated after undo: %+v", habits)
	}
}
