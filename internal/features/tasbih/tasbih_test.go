package tasbih

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

func newTasbihSvc(t *testing.T) *Service {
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
	return m.Service()
}

func TestPresetsSessionsCountResetResume(t *testing.T) {
	svc := newTasbihSvc(t)
	presets, err := svc.ListPresets()
	if err != nil || len(presets) != 6 {
		t.Fatalf("presets=%d err=%v", len(presets), err)
	}
	if presets[0].IsCustom || presets[0].Target != 33 {
		t.Fatalf("first preset unexpected: %+v", presets[0])
	}
	if err := svc.DeletePreset(1); err != ErrBuiltin {
		t.Fatalf("delete builtin err = %v", err)
	}
	custom, err := svc.CreatePreset("  ইয়া রাহমান  ", 10)
	if err != nil || !custom.IsCustom || custom.Target != 10 {
		t.Fatalf("create preset: %+v err=%v", custom, err)
	}
	if _, err := svc.CreatePreset("", 10); err == nil {
		t.Fatal("empty name must fail")
	}
	if _, err := svc.CreatePreset("x", 0); err == nil {
		t.Fatal("bad target must fail")
	}
	sess, err := svc.StartSession(1, 0)
	if err != nil || sess.Target != 33 || !sess.Active || sess.Count != 0 {
		t.Fatalf("start: %+v err=%v", sess, err)
	}
	// Count with id 0 uses the active session.
	for i := 0; i < 5; i++ {
		if sess, err = svc.Count(0); err != nil {
			t.Fatal(err)
		}
	}
	if sess.Count != 5 {
		t.Fatalf("count = %d", sess.Count)
	}
	// Resume after "restart": a new service instance sees the active session.
	svc2 := &Service{st: svc.st, bus: svc.bus, now: svc.now}
	active, err := svc2.ActiveSession()
	if err != nil || active == nil || active.ID != sess.ID || active.Count != 5 {
		t.Fatalf("resume: %+v err=%v", active, err)
	}
	// Reset reopens and zeroes.
	reset, err := svc.ResetSession(sess.ID)
	if err != nil || reset.Count != 0 || !reset.Active || reset.Completed {
		t.Fatalf("reset: %+v err=%v", reset, err)
	}
	// Complete the session: auto ends at target and further counts fail.
	if _, err := svc.StartSession(custom.ID, 3); err != nil {
		t.Fatal(err)
	}
	if active, _ := svc.ActiveSession(); active == nil || active.ID == sess.ID {
		t.Fatalf("old session should have ended, active=%+v", active)
	}
	newActive, _ := svc.ActiveSession()
	for i := 0; i < 3; i++ {
		if _, err := svc.Count(newActive.ID); err != nil {
			t.Fatal(err)
		}
	}
	done, _ := svc.GetSession(newActive.ID)
	if !done.Completed || done.Active || done.Count != 3 {
		t.Fatalf("completed session: %+v", done)
	}
	if _, err := svc.Count(newActive.ID); err == nil {
		t.Fatal("counting a completed session must fail")
	}
	if active, _ := svc.ActiveSession(); active != nil {
		t.Fatalf("no session should be active: %+v", active)
	}
	// End early.
	s3, _ := svc.StartSession(2, 33)
	if ended, err := svc.EndSession(s3.ID); err != nil || ended.Active {
		t.Fatalf("end: %+v err=%v", ended, err)
	}
	if _, err := svc.EndSession(9999); err != ErrNotFound {
		t.Fatalf("end missing err=%v", err)
	}
	hist, err := svc.History(10)
	if err != nil || len(hist) < 2 {
		t.Fatalf("history=%d err=%v", len(hist), err)
	}
	if hist[0].ID != s3.ID {
		t.Fatalf("history not newest first: %+v", hist)
	}
	// Deleting a custom preset leaves history intact.
	if err := svc.DeletePreset(custom.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartSession(custom.ID, 0); err != ErrNotFound {
		t.Fatalf("start deleted preset err=%v", err)
	}
}

func TestSummaryAndTools(t *testing.T) {
	svc := newTasbihSvc(t)
	base := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return base })
	s1, _ := svc.StartSession(1, 3)
	for i := 0; i < 3; i++ {
		_, _ = svc.Count(s1.ID)
	}
	svc.SetClock(func() time.Time { return base.Add(24 * time.Hour) })
	s2, _ := svc.StartSession(2, 5)
	_, _ = svc.CountBy(s2.ID, 2)
	sum, err := svc.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalCount != 5 || sum.TotalSessions != 2 || sum.TodayCount != 2 {
		t.Fatalf("summary = %+v", sum)
	}
	if sum.Active == nil || sum.Active.ID != s2.ID {
		t.Fatalf("summary active = %+v", sum.Active)
	}
	if len(sum.ByDhikr) != 2 || sum.ByDhikr[0].DhikrName != "সুবহানাল্লাহ" {
		t.Fatalf("byDhikr = %+v", sum.ByDhikr)
	}
	reg := tools.NewRegistry()
	registerTools(reg, svc)
	ctx := context.Background()
	names := map[string]bool{}
	for _, n := range []string{"tasbih_list_presets", "tasbih_get_session", "tasbih_summary", "tasbih_start_session", "tasbih_count", "tasbih_reset", "tasbih_create_preset", "tasbih_delete_preset"} {
		tool, err := reg.Get(n)
		if err != nil {
			t.Fatalf("missing tool %s", n)
		}
		names[n] = true
		if n == "tasbih_delete_preset" && tool.Kind != tools.KindDelete {
			t.Fatalf("delete tool kind = %s", tool.Kind)
		}
	}
	if env := reg.Call(ctx, "tasbih_list_presets", map[string]any{}); !env.OK {
		t.Fatalf("list failed: %+v", env)
	}
	env := reg.Call(ctx, "tasbih_get_session", map[string]any{})
	if !env.OK {
		t.Fatalf("get session failed: %+v", env)
	}
	env = reg.Call(ctx, "tasbih_start_session", map[string]any{"presetId": 1, "target": 2})
	if !env.OK {
		t.Fatalf("start failed: %+v", env)
	}
	env = reg.Call(ctx, "tasbih_count", map[string]any{})
	if !env.OK {
		t.Fatalf("count failed: %+v", env)
	}
	env = reg.Call(ctx, "tasbih_create_preset", map[string]any{"name": "সুবহানাল্লাহি ওয়া বিহামদিহি", "target": 100})
	if !env.OK {
		t.Fatalf("create preset failed: %+v", env)
	}
	env = reg.Call(ctx, "tasbih_summary", map[string]any{})
	if !env.OK {
		t.Fatalf("summary failed: %+v", env)
	}
	env = reg.Call(ctx, "tasbih_delete_preset", map[string]any{"id": 1})
	if env.OK {
		t.Fatalf("deleting builtin via tool should fail: %+v", env)
	}
}
