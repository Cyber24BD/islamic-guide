package worship

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

func newWorshipSvc(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	m := NewModule(st, events.NewBus())
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	svc := m.Service()
	svc.SetClock(func() time.Time { return time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC) })
	return svc
}

func TestChecklistDayMarking(t *testing.T) {
	svc := newWorshipSvc(t)
	items, err := svc.ListItems()
	if err != nil || len(items) != 14 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
	day, err := svc.GetDay("")
	if err != nil {
		t.Fatal(err)
	}
	if day.Date != "2026-12-20" || day.FarzTotal != 5 || day.TotalCount != 14 || day.DoneCount != 0 {
		t.Fatalf("day = %+v", day)
	}
	view, err := svc.MarkItem("2026-12-20", 1, "done")
	if err != nil {
		t.Fatal(err)
	}
	if view.FarzDone != 1 || view.DoneCount != 1 || view.Items[0].Status != "done" {
		t.Fatalf("after mark: %+v", view)
	}
	if view, err = svc.MarkItem("2026-12-20", 1, "missed"); err != nil || view.Items[0].Status != "missed" {
		t.Fatalf("missed: %+v err=%v", view, err)
	}
	if view, err = svc.MarkItem("2026-12-20", 1, "clear"); err != nil || view.Items[0].Status != "" || view.DoneCount != 0 {
		t.Fatalf("clear: %+v err=%v", view, err)
	}
	if _, err := svc.MarkItem("2026-12-20", 999, "done"); err != ErrNotFound {
		t.Fatalf("unknown item err=%v", err)
	}
	if _, err := svc.MarkItem("bad-date", 1, "done"); err == nil {
		t.Fatal("expected date validation")
	}
	if _, err := svc.MarkItem("2026-12-20", 1, "weird"); err == nil {
		t.Fatal("expected status validation")
	}
	// Another date is independent.
	other, _ := svc.GetDay("2026-12-19")
	if other.DoneCount != 0 {
		t.Fatalf("other date shares state: %+v", other)
	}
}

func TestQazaLedger(t *testing.T) {
	svc := newWorshipSvc(t)
	e1, err := svc.AddQaza("fajr", "farz", 10, "sick")
	if err != nil || e1.ID == 0 {
		t.Fatalf("add: %+v err=%v", e1, err)
	}
	if _, err := svc.AddQaza("dhuhr", "farz", 3, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddQaza("isha", "witr", 4, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddQaza("tahajjud", "farz", 1, ""); err == nil {
		t.Fatal("invalid prayer must fail")
	}
	if _, err := svc.AddQaza("fajr", "farz", 0, ""); err == nil {
		t.Fatal("zero count must fail")
	}
	sum, err := svc.GetQazaSummary()
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalRemaining != 17 || len(sum.Rows) != 3 {
		t.Fatalf("summary = %+v", sum)
	}
	if sum.Rows[0].PrayerBn != "ফজর" || sum.Rows[2].PrayerBn != "বিতর" {
		t.Fatalf("labels = %+v", sum.Rows)
	}
	// Make up 4 fajr -> 6 remaining.
	if _, err := svc.MarkQazaMadeUp("2026-12-20", "fajr", "farz", 4); err != nil {
		t.Fatal(err)
	}
	sum, _ = svc.GetQazaSummary()
	if sum.TotalRemaining != 13 || sum.Rows[0].Remaining != 6 || sum.Rows[0].MadeUp != 4 {
		t.Fatalf("after makeup = %+v", sum)
	}
	// Over-makeup clamps remaining at 0.
	if _, err := svc.MarkQazaMadeUp("", "dhuhr", "farz", 9); err != nil {
		t.Fatal(err)
	}
	sum, _ = svc.GetQazaSummary()
	if sum.Rows[1].Remaining != 0 || sum.TotalRemaining != 10 {
		t.Fatalf("after over-makeup = %+v", sum.Rows)
	}
	// Update and delete.
	if _, err := svc.UpdateQaza(e1.ID, 7, "updated"); err != nil {
		t.Fatal(err)
	}
	sum, _ = svc.GetQazaSummary()
	if sum.Entries[2].Count != 7 || sum.Entries[2].Note != "updated" {
		t.Fatalf("updated entry: %+v", sum.Entries)
	}
	if err := svc.DeleteQaza(e1.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteQaza(e1.ID); err != ErrNotFound {
		t.Fatalf("double delete err=%v", err)
	}
}

func TestHabitsStreaksAndSummary(t *testing.T) {
	svc := newWorshipSvc(t)
	h, err := svc.AddHabit("সকালের যিকির", "sun", "count", 3)
	if err != nil || h.TargetType != "count" || h.TargetValue != 3 {
		t.Fatalf("add habit: %+v err=%v", h, err)
	}
	if _, err := svc.AddHabit("", "", "", 1); err == nil {
		t.Fatal("empty name must fail")
	}
	if _, err := svc.AddHabit("x", "", "bogus", 1); err == nil {
		t.Fatal("bad target type must fail")
	}
	// Log 17, 18, 19 and 20 (today) as done; 16 not done -> streak 4, best 4.
	for _, d := range []string{"2026-12-17", "2026-12-18", "2026-12-19", "2026-12-20"} {
		if _, err := svc.LogHabit(h.ID, d, 3); err != nil {
			t.Fatal(err)
		}
	}
	// Partial log does not break streak? It is not counted as a done day; check best still 4.
	if _, err := svc.LogHabit(h.ID, "2026-12-16", 1); err != nil {
		t.Fatal(err)
	}
	hist, err := svc.HabitHistory(h.ID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if hist.Streak != 4 || hist.BestStreak != 4 || hist.DoneDays != 4 || len(hist.Logs) != 5 {
		t.Fatalf("history = streak %d best %d done %d logs %d", hist.Streak, hist.BestStreak, hist.DoneDays, len(hist.Logs))
	}
	// Clear today's log -> streak still 3 ending yesterday.
	if _, err := svc.LogHabit(h.ID, "2026-12-20", 0); err != nil {
		t.Fatal(err)
	}
	hist, _ = svc.HabitHistory(h.ID, "2026-12-17", "2026-12-19")
	if hist.Streak != 3 || len(hist.Logs) != 3 {
		t.Fatalf("after clear = streak %d logs %d", hist.Streak, len(hist.Logs))
	}
	if _, err := svc.LogHabit(h.ID, "bad", 1); err == nil {
		t.Fatal("bad date must fail")
	}
	if _, err := svc.LogHabit(999, "", 1); err != ErrNotFound {
		t.Fatalf("unknown habit err=%v", err)
	}
	// Mark today done again and build summary.
	if _, err := svc.LogHabit(h.ID, "2026-12-20", 3); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MarkItem("2026-12-20", 1, "done"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddQaza("fajr", "farz", 2, ""); err != nil {
		t.Fatal(err)
	}
	sum, err := svc.Summary("2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	if sum.FarzDone != 1 || sum.QazaRemaining != 2 || sum.HabitsTotal != 1 || sum.HabitsDone != 1 || len(sum.Habits) != 1 || sum.Habits[0].Streak != 4 {
		t.Fatalf("summary = %+v", sum)
	}
	// Archive hides from list/summary, delete removes.
	if _, err := svc.ArchiveHabit(h.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := svc.ListHabits(false); len(list) != 0 {
		t.Fatalf("archived habit still listed: %+v", list)
	}
	if list, _ := svc.ListHabits(true); len(list) != 1 || list[0].ArchivedAt == "" {
		t.Fatalf("includeArchived: %+v", list)
	}
	if err := svc.DeleteHabit(h.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteHabit(h.ID); err != ErrNotFound {
		t.Fatalf("double delete err=%v", err)
	}
}

func TestWorshipTools(t *testing.T) {
	svc := newWorshipSvc(t)
	reg := tools.NewRegistry()
	registerTools(reg, svc)
	ctx := context.Background()
	for _, n := range []string{
		"worship_get_day", "worship_list_items", "worship_summary", "worship_qaza_summary", "worship_list_habits", "worship_habit_history",
		"worship_mark_prayer", "worship_set_qaza", "worship_makeup_qaza", "worship_add_habit", "worship_log_habit",
		"worship_delete_habit", "worship_delete_qaza",
	} {
		if _, err := reg.Get(n); err != nil {
			t.Fatalf("missing tool %s", n)
		}
	}
	for _, n := range []string{"worship_delete_habit", "worship_delete_qaza"} {
		tool, _ := reg.Get(n)
		if tool.Kind != tools.KindDelete {
			t.Fatalf("%s kind = %s", n, tool.Kind)
		}
	}
	if env := reg.Call(ctx, "worship_mark_prayer", map[string]any{"itemId": 1, "status": "done"}); !env.OK {
		t.Fatalf("mark failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_set_qaza", map[string]any{"prayer": "fajr", "kind": "farz", "count": 5}); !env.OK {
		t.Fatalf("set qaza failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_makeup_qaza", map[string]any{"prayer": "fajr", "count": 2}); !env.OK {
		t.Fatalf("makeup failed: %+v", env)
	}
	env := reg.Call(ctx, "worship_add_habit", map[string]any{"name": "রাতের যিকির", "targetType": "count", "targetValue": 5})
	if !env.OK {
		t.Fatalf("add habit failed: %+v", env)
	}
	env = reg.Call(ctx, "worship_log_habit", map[string]any{"habitId": 1, "value": 5})
	if !env.OK {
		t.Fatalf("log habit failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_summary", map[string]any{}); !env.OK {
		t.Fatalf("summary failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_habit_history", map[string]any{"habitId": 1}); !env.OK {
		t.Fatalf("habit history failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_delete_qaza", map[string]any{"id": 1}); !env.OK {
		t.Fatalf("delete qaza failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_delete_habit", map[string]any{"id": 1}); !env.OK {
		t.Fatalf("delete habit failed: %+v", env)
	}
	if env := reg.Call(ctx, "worship_set_qaza", map[string]any{"prayer": "fajr", "kind": "bogus", "count": 2}); env.OK {
		t.Fatal("invalid kind should fail enum validation")
	}
}
