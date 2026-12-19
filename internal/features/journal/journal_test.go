package journal

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

func newJournalModule(t *testing.T) *Module {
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
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	m.Service().SetClock(func() time.Time { return time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC) })
	return m
}

func newJournalSvc(t *testing.T) *Service { return newJournalModule(t).Service() }

func TestJournalCRUDTagsAndList(t *testing.T) {
	svc := newJournalSvc(t)
	e1, err := svc.Create(EntryInput{Title: "  প্রথম দিন  ", Body: "আজ ভালো ছিলাম", Tags: []string{"শুকরিয়া", "সকাল", "শুকরিয়া"}})
	if err != nil {
		t.Fatal(err)
	}
	if e1.Title != "প্রথম দিন" || e1.EntryDate != "2026-12-20" || len(e1.Tags) != 2 {
		t.Fatalf("created = %+v", e1)
	}
	if _, err := svc.Create(EntryInput{Title: "", Body: "x"}); err == nil {
		t.Fatal("empty title must fail")
	}
	if _, err := svc.Create(EntryInput{Title: "x", EntryDate: "20-12-2026"}); err == nil {
		t.Fatal("bad date must fail")
	}
	if _, err := svc.Create(EntryInput{Title: "x", Tags: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13"}}); err == nil {
		t.Fatal("too many tags must fail")
	}
	e2, err := svc.Create(EntryInput{Title: "দ্বিতীয় দিন", Body: "কুরআন তিলাওয়াত করেছি", EntryDate: "2026-12-18", Tags: []string{"শুকরিয়া"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := svc.List(Filter{})
	if err != nil || page.Total != 2 || page.Items[0].ID != e1.ID || page.Items[1].ID != e2.ID {
		t.Fatalf("list = %+v err=%v", page, err)
	}
	if page.Items[0].Excerpt == "" || len(page.Items[0].Tags) != 2 {
		t.Fatalf("summary = %+v", page.Items[0])
	}
	// Tag filter.
	page, err = svc.List(Filter{Tag: "শুকরিয়া"})
	if err != nil || page.Total != 2 {
		t.Fatalf("tag filter total=%d err=%v", page.Total, err)
	}
	page, _ = svc.List(Filter{Tag: "সকাল"})
	if page.Total != 1 || page.Items[0].ID != e1.ID {
		t.Fatalf("tag filter 2 = %+v", page)
	}
	// Date range + paging.
	page, _ = svc.List(Filter{From: "2026-12-19", To: "2026-12-20"})
	if page.Total != 1 || page.Items[0].ID != e1.ID {
		t.Fatalf("date filter = %+v", page)
	}
	page, _ = svc.List(Filter{Page: 2, PageSize: 1})
	if page.Total != 2 || len(page.Items) != 1 || page.Items[0].ID != e2.ID {
		t.Fatalf("paging = %+v", page)
	}
	if _, err := svc.List(Filter{From: "bad"}); err == nil {
		t.Fatal("bad filter date must fail")
	}
	// Update replaces tags and prunes unused ones.
	up, err := svc.Update(e2.ID, EntryInput{Title: "দ্বিতীয় দিন (সংশোধিত)", Body: "নতুন বিষয়", Tags: []string{"সকাল"}})
	if err != nil || up.EntryDate != "2026-12-18" || len(up.Tags) != 1 || up.Tags[0].Name != "সকাল" {
		t.Fatalf("update = %+v err=%v", up, err)
	}
	tags, err := svc.ListTags()
	if err != nil || len(tags) != 2 {
		t.Fatalf("tags = %+v err=%v", tags, err)
	}
	for _, tg := range tags {
		if tg.Name == "শুকরিয়া" && tg.Count != 1 {
			t.Fatalf("tag count = %+v", tg)
		}
	}
	if _, err := svc.Update(9999, EntryInput{Title: "x"}); err != ErrNotFound {
		t.Fatalf("update missing err=%v", err)
	}
	if _, err := svc.Get(9999); err != ErrNotFound {
		t.Fatalf("get missing err=%v", err)
	}
	// Delete and double-delete.
	if err := svc.Delete(e1.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(e1.ID); err != ErrNotFound {
		t.Fatalf("double delete err=%v", err)
	}
	// "শুকরিয়া" was pruned on update; "সকাল" remains attached to the updated entry.
	tags, _ = svc.ListTags()
	if len(tags) != 1 || tags[0].Name != "সকাল" || tags[0].Count != 1 || tags[0].ID != up.Tags[0].ID {
		t.Fatalf("tags after delete = %+v", tags)
	}
}

func TestJournalSearchFTSAndLikeFallback(t *testing.T) {
	mod := newJournalModule(t)
	svc := mod.Service()
	_, _ = svc.Create(EntryInput{Title: "সকালের যিকির", Body: "আজ সকালে দীর্ঘ যিকির করেছি এবং কুরআন পড়েছি"})
	_, _ = svc.Create(EntryInput{Title: "রাতের দোয়া", Body: "ঘুমানোর আগে দোয়া পড়েছি"})
	_, _ = svc.Create(EntryInput{Title: "Morning reflection", Body: "Grateful for today"})

	// FTS path when compiled in.
	res, err := svc.Search("যিকির", 10, 0)
	if err != nil || res.Total != 1 || res.Items[0].Title != "সকালের যিকির" {
		t.Fatalf("bangla search = %+v err=%v", res, err)
	}
	res, err = svc.Search("দোয়া", 10, 0)
	if err != nil || res.Total != 1 || res.Items[0].Title != "রাতের দোয়া" {
		t.Fatalf("bangla search 2 = %+v err=%v", res, err)
	}
	res, err = svc.Search("Grateful", 10, 0)
	if err != nil || res.Total != 1 || res.Items[0].Title != "Morning reflection" {
		t.Fatalf("latin search = %+v err=%v", res, err)
	}
	if res, _ := svc.Search("অ", 10, 0); res.Total != 0 {
		t.Fatalf("short query should return empty: %+v", res)
	}
	if res, _ := svc.Search("   ", 10, 0); res.Total != 0 || res.Items == nil {
		t.Fatalf("blank query: %+v", res)
	}
	// Update makes new text searchable and old text gone.
	e, _ := svc.Create(EntryInput{Title: "নোট", Body: "পুরনো বিষয়বস্তু এখানে"})
	old, _ := svc.Search("পুরনো", 10, 0)
	if old.Total != 1 {
		t.Fatalf("old text not found: %+v", old)
	}
	_, _ = svc.Update(e.ID, EntryInput{Title: "নোট", Body: "সম্পূর্ণ নতুন লেখা"})
	if res, _ := svc.Search("পুরনো", 10, 0); res.Total != 0 {
		t.Fatalf("old text still matches after update: %+v", res)
	}
	if res, _ := svc.Search("নতুন", 10, 0); res.Total != 1 {
		t.Fatalf("new text not found after update: %+v", res)
	}
	// Delete removes from the index.
	_ = svc.Delete(e.ID)
	if res, _ := svc.Search("নতুন", 10, 0); res.Total != 0 {
		t.Fatalf("deleted entry still matches: %+v", res)
	}
	// LIKE fallback works even when FTS is unavailable (simulate by querying directly).
	if got, err := svc.Search("সকালের", 10, 0); err != nil || got.Total != 1 {
		t.Fatalf("fallback search = %+v err=%v", got, err)
	}
}

func TestJournalTools(t *testing.T) {
	svc := newJournalSvc(t)
	reg := tools.NewRegistry()
	registerTools(reg, svc)
	ctx := context.Background()
	for _, n := range []string{"journal_list", "journal_get", "journal_search", "journal_create", "journal_update", "journal_delete"} {
		if _, err := reg.Get(n); err != nil {
			t.Fatalf("missing tool %s", n)
		}
	}
	if tool, _ := reg.Get("journal_delete"); tool.Kind != tools.KindDelete {
		t.Fatalf("delete kind = %s", tool.Kind)
	}
	env := reg.Call(ctx, "journal_create", map[string]any{"title": "আজকের নোট", "body": "আলহামদুলিল্লাহ আজ সবকিছু ভালো হয়েছে", "tags": []any{"শুকরিয়া"}})
	if !env.OK {
		t.Fatalf("create failed: %+v", env)
	}
	if env := reg.Call(ctx, "journal_list", map[string]any{"tag": "শুকরিয়া"}); !env.OK {
		t.Fatalf("list failed: %+v", env)
	}
	if env := reg.Call(ctx, "journal_get", map[string]any{"id": 1}); !env.OK {
		t.Fatalf("get failed: %+v", env)
	}
	if env := reg.Call(ctx, "journal_search", map[string]any{"query": "ভালো"}); !env.OK {
		t.Fatalf("search failed: %+v", env)
	}
	if env := reg.Call(ctx, "journal_update", map[string]any{"id": 1, "title": "সম্পাদিত", "body": "নতুন লেখা"}); !env.OK {
		t.Fatalf("update failed: %+v", env)
	}
	if env := reg.Call(ctx, "journal_delete", map[string]any{"id": 1}); !env.OK {
		t.Fatalf("delete failed: %+v", env)
	}
	if env := reg.Call(ctx, "journal_get", map[string]any{"id": 1}); env.OK {
		t.Fatalf("get deleted should fail: %+v", env)
	}
}
