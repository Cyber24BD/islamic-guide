package daily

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

type fakeQuran struct{}

func (fakeQuran) Ayah(surah, ayah int) (ports.Ayah, error) {
	return ports.Ayah{Surah: surah, Ayah: ayah, SurahName: "সূরা", TextAr: "بِسْمِ", TextBn: "অনুবাদ", Reference: "x"}, nil
}

func (fakeQuran) LastRead() (ports.Ayah, bool, error) { return ports.Ayah{}, false, nil }

type fakeHadith struct{ missing map[string]bool }

func (f fakeHadith) Hadith(col, num string) (ports.Hadith, error) {
	if f.missing[col+":"+num] {
		return ports.Hadith{}, errors.New("not found")
	}
	return ports.Hadith{CollectionID: col, Collection: "সহিহ বুখারি", Number: num, Reference: "সহিহ বুখারি " + num, TextBn: "হাদিস", TextAr: "حديث"}, nil
}

func newDaily(t *testing.T, h ports.HadithReader) (*Service, *events.Bus) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	m := NewModule(st, bus, fakeQuran{}, h)
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	svc := m.Service()
	svc.SetClock(func() time.Time { return time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC) }) // 09:00 Dhaka
	return svc, bus
}

func TestDailyDeterministicSelection(t *testing.T) {
	svc, _ := newDaily(t, fakeHadith{})
	// Same date always yields the same refs.
	c1, err := svc.GetByDate("2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	c2, err := svc.GetByDate("2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	if c1.Ayah.Reference != c2.Ayah.Reference || c1.Hadith.Reference != c2.Hadith.Reference {
		t.Fatalf("not deterministic: %+v vs %+v", c1, c2)
	}
	// Sequential dates walk the pool without repeating until a full cycle.
	seenA := map[string]bool{}
	seenH := map[string]bool{}
	var firstA, firstH string
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < AyahPoolSize; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		card, err := svc.GetByDate(d)
		if err != nil {
			t.Fatal(err)
		}
		if seenA[card.Ayah.Reference] {
			t.Fatalf("ayah repeated within cycle on %s: %s", d, card.Ayah.Reference)
		}
		seenA[card.Ayah.Reference] = true
		if i == 0 {
			firstA = card.Ayah.Reference
		}
	}
	for i := 0; i < HadithPoolSize; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		card, err := svc.GetByDate(d)
		if err != nil {
			t.Fatal(err)
		}
		if seenH[card.Hadith.Reference] {
			t.Fatalf("hadith repeated within cycle on %s: %s", d, card.Hadith.Reference)
		}
		seenH[card.Hadith.Reference] = true
		if i == 0 {
			firstH = card.Hadith.Reference
		}
	}
	if len(seenA) != AyahPoolSize || len(seenH) != HadithPoolSize {
		t.Fatalf("cycle coverage ayah=%d hadith=%d", len(seenA), len(seenH))
	}
	// After a full cycle the selection wraps to the first ref.
	next := start.AddDate(0, 0, AyahPoolSize).Format("2006-01-02")
	card, _ := svc.GetByDate(next)
	if card.Ayah.Reference != firstA {
		t.Fatalf("cycle wrap ayah = %s want %s", card.Ayah.Reference, firstA)
	}
	nextH := start.AddDate(0, 0, HadithPoolSize).Format("2006-01-02")
	cardH, _ := svc.GetByDate(nextH)
	if cardH.Hadith.Reference != firstH {
		t.Fatalf("cycle wrap hadith = %s want %s", cardH.Hadith.Reference, firstH)
	}
	if _, err := svc.GetByDate("20-12-2026"); err == nil {
		t.Fatal("expected invalid date error")
	}
}

func TestDailyFallbackReadSavedHistory(t *testing.T) {
	// Block the first few hadith refs so selection falls back deterministically.
	base, _ := newDaily(t, fakeHadith{})
	first, _ := base.GetByDate("2026-12-20")
	missing := map[string]bool{}
	missing[first.Hadith.CollectionID+":"+first.Hadith.Number] = true
	svc, _ := newDaily(t, fakeHadith{missing: missing})
	card, err := svc.GetByDate("2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	if card.Hadith.Reference == first.Hadith.Reference {
		t.Fatalf("fallback did not skip missing ref: %s", card.Hadith.Reference)
	}
	// Read advances to the next item and resets its state for the new item.
	firstCard := card
	card, err = svc.MarkRead("2026-12-20", "ayah")
	if err != nil || card.Ayah.Read || card.Hadith.Read || card.BothRead {
		t.Fatalf("mark ayah: %+v err=%v", card, err)
	}
	if card.Ayah.Reference == firstCard.Ayah.Reference {
		t.Fatalf("mark ayah did not advance: %s", card.Ayah.Reference)
	}
	if card.Hadith.Reference != firstCard.Hadith.Reference {
		t.Fatalf("mark ayah changed hadith: %s vs %s", card.Hadith.Reference, firstCard.Hadith.Reference)
	}
	// The explicit next action also rotates the item without marking read.
	afterRead := card
	card, err = svc.Next("2026-12-20", "ayah")
	if err != nil || card.Ayah.Reference == afterRead.Ayah.Reference {
		t.Fatalf("next ayah: %+v err=%v", card, err)
	}
	if again, _ := svc.GetByDate("2026-12-20"); again.Ayah.Reference != card.Ayah.Reference {
		t.Fatalf("advanced ayah not persisted: %s vs %s", again.Ayah.Reference, card.Ayah.Reference)
	}
	afterNext := card
	card, _ = svc.MarkRead("2026-12-20", "hadith")
	if card.Hadith.Reference == firstCard.Hadith.Reference || card.Ayah.Reference != afterNext.Ayah.Reference {
		t.Fatalf("mark hadith did not advance correctly: %+v", card)
	}
	if !card.BothRead {
		t.Fatalf("both read expected after reading both: %+v", card)
	}
	card, err = svc.ToggleSaved("2026-12-20", "ayah")
	if err != nil || !card.Ayah.Saved {
		t.Fatalf("toggle saved: %+v err=%v", card, err)
	}
	card, _ = svc.ToggleSaved("2026-12-20", "ayah")
	if card.Ayah.Saved {
		t.Fatal("second toggle should unsave")
	}
	card, _ = svc.ToggleSaved("2026-12-20", "hadith")
	if !card.Hadith.Saved {
		t.Fatal("hadith should be saved")
	}
	if _, err := svc.MarkRead("2026-12-20", "bogus"); err == nil {
		t.Fatal("invalid kind must fail")
	}
	if _, err := svc.Next("2026-12-20", "bogus"); err == nil {
		t.Fatal("invalid next kind must fail")
	}
	hist, err := svc.History("2026-12-01", "2026-12-31")
	if err != nil || len(hist) != 2 {
		t.Fatalf("history=%d err=%v", len(hist), err)
	}
	if hist[0].ReadAt == "" && hist[1].ReadAt == "" {
		t.Fatal("history missing read state")
	}
	anySaved := hist[0].Saved || hist[1].Saved
	if !anySaved {
		t.Fatal("history missing saved state")
	}
	// History range excludes the date.
	empty, err := svc.History("2026-12-21", "")
	if err != nil || len(empty) != 0 {
		t.Fatalf("range filter: %d err=%v", len(empty), err)
	}
	// Today uses configured timezone (09:00 Dhaka is 2026-12-20).
	today, err := svc.GetToday()
	if err != nil || today.Date != "2026-12-20" {
		t.Fatalf("today = %s err=%v", today.Date, err)
	}
}

func TestDailyReminderAndTools(t *testing.T) {
	svc, bus := newDaily(t, fakeHadith{})
	var fired int
	bus.Subscribe(events.ReminderFired, func(name string, payload any) {
		if p, ok := payload.(events.ReminderPayload); ok && p.Module == "daily" {
			fired++
		}
	})
	// Default enabled at 08:00 local (Dhaka).
	dhaka, _ := time.LoadLocation("Asia/Dhaka")
	if !svc.EmitDue(time.Date(2026, 12, 20, 8, 0, 10, 0, dhaka)) || fired != 1 {
		t.Fatalf("expected daily reminder, fired=%d", fired)
	}
	if svc.EmitDue(time.Date(2026, 12, 20, 8, 0, 40, 0, dhaka)) {
		t.Fatal("reminder fired twice in same minute")
	}
	rs, err := svc.SetReminderSettings(ReminderSettings{Enabled: true, Time: "21:30"})
	if err != nil || rs.Time != "21:30" {
		t.Fatalf("set reminder: %+v err=%v", rs, err)
	}
	if _, err := svc.SetReminderSettings(ReminderSettings{Enabled: true, Time: "25:99"}); err == nil {
		t.Fatal("invalid time must fail")
	}
	if !svc.EmitDue(time.Date(2026, 12, 20, 21, 30, 0, 0, dhaka)) || fired != 2 {
		t.Fatalf("rescheduled reminder not fired, fired=%d", fired)
	}
	if _, err := svc.SetReminderSettings(ReminderSettings{Enabled: false, Time: "21:30"}); err != nil {
		t.Fatal(err)
	}
	if svc.EmitDue(time.Date(2026, 12, 21, 21, 30, 0, 0, dhaka)) {
		t.Fatal("disabled reminder must not fire")
	}

	reg := tools.NewRegistry()
	registerTools(reg, svc)
	ctx := context.Background()
	for _, n := range []string{"daily_get_today", "daily_get_card", "daily_get_history", "daily_mark_read", "daily_toggle_saved", "daily_get_reminder", "daily_set_reminder"} {
		if _, err := reg.Get(n); err != nil {
			t.Fatalf("missing tool %s", n)
		}
	}
	if env := reg.Call(ctx, "daily_get_today", map[string]any{}); !env.OK {
		t.Fatalf("today failed: %+v", env)
	}
	if env := reg.Call(ctx, "daily_mark_read", map[string]any{"kind": "ayah"}); !env.OK {
		t.Fatalf("mark failed: %+v", env)
	}
	if env := reg.Call(ctx, "daily_get_history", map[string]any{}); !env.OK {
		t.Fatalf("history failed: %+v", env)
	}
	if env := reg.Call(ctx, "daily_set_reminder", map[string]any{"enabled": true, "time": "07:15"}); !env.OK {
		t.Fatalf("set reminder tool failed: %+v", env)
	}
	if env := reg.Call(ctx, "daily_mark_read", map[string]any{"kind": "nope"}); env.OK {
		t.Fatal("expected enum validation")
	}
}
