package app_test

import (
	"context"
	"strings"
	"testing"

	"islamic-guide/internal/app"
	"islamic-guide/internal/features/duas"
)

func startTestRuntime(t *testing.T) *app.Runtime {
	t.Helper()
	rt, err := app.Start(app.Config{DataDir: t.TempDir(), DisableServer: true})
	if err != nil {
		t.Fatalf("start runtime: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return rt
}

func TestBundledPacksImportedOnFirstStart(t *testing.T) {
	rt := startTestRuntime(t)
	packs := rt.Content.InstalledPacks()
	want := map[string]bool{"quran-text": true, "quran-translation-bn-default": true, "quran-surah-info": true, "hadith-bukhari": true, "duas-core": true}
	for _, p := range packs {
		delete(want, p)
	}
	if len(want) > 0 {
		t.Fatalf("bundled packs missing: %v (installed: %v)", want, packs)
	}
	surahs, err := rt.Quran.ListSurahs()
	if err != nil {
		t.Fatal(err)
	}
	if len(surahs) != 114 {
		t.Fatalf("surahs = %d, want 114", len(surahs))
	}
	if surahs[0].NameBn == "" || surahs[0].AyahCount != 7 {
		t.Fatalf("unexpected surah 1: %+v", surahs[0])
	}
	s1, err := rt.Quran.GetSurah(1, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(s1.Ayahs) != 7 || !strings.Contains(s1.Ayahs[0].TextAr, "بِسۡمِ") || !strings.Contains(s1.Ayahs[0].TextBn, "আল্লাহর") {
		t.Fatalf("unexpected surah 1 detail: %d ayahs, first=%+v", len(s1.Ayahs), s1.Ayahs[0])
	}
	trs, err := rt.Quran.ListTranslations()
	if err != nil {
		t.Fatal(err)
	}
	if len(trs) != 1 || !trs[0].IsDefault {
		t.Fatalf("translations = %+v", trs)
	}
	for id := 1; id <= 114; id++ {
		info, err := rt.Quran.GetSurahInfo(id)
		if err != nil {
			t.Fatalf("surah info %d: %v", id, err)
		}
		if info.ContextBn == "" || info.CentralThemeBn == "" || len(info.Topics) == 0 || len(info.Highlights) == 0 || len(info.Lessons) == 0 {
			t.Fatalf("surah info %d incomplete: %+v", id, info)
		}
		if info.RevelationOrder < 1 || info.PagesBn == "" || info.AyahCount < 1 {
			t.Fatalf("surah info %d metadata invalid: order=%d pages=%q ayahs=%d", id, info.RevelationOrder, info.PagesBn, info.AyahCount)
		}
		if info.SurahID != id || info.NameBn == "" {
			t.Fatalf("surah info %d joined surah metadata missing: %+v", id, info)
		}
	}
}

func TestQuranSearchBothScripts(t *testing.T) {
	rt := startTestRuntime(t)
	// Bangla meaning search.
	res, err := rt.Quran.Search("করুণাময়", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) == 0 || res.Total == 0 {
		t.Fatalf("expected Bangla search hits, got %+v", res)
	}
	if res.Hits[0].TextBn == "" || res.Hits[0].SurahNameBn == "" {
		t.Fatalf("incomplete hit: %+v", res.Hits[0])
	}
	// Arabic search without diacritics.
	ar, err := rt.Quran.Search("الرحمن", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(ar.Hits) == 0 {
		t.Fatalf("expected Arabic search hits")
	}
	if ar.Hits[0].Matched != "arabic" {
		t.Fatalf("first arabic search hit matched=%q", ar.Hits[0].Matched)
	}
	// Pagination should not repeat.
	page1, _ := rt.Quran.Search("الله", "", 5, 0)
	page2, _ := rt.Quran.Search("الله", "", 5, 5)
	if len(page1.Hits) == 0 || len(page2.Hits) == 0 {
		t.Fatalf("expected paged hits, got %d and %d", len(page1.Hits), len(page2.Hits))
	}
	if page1.Hits[0].SurahID == page2.Hits[0].SurahID && page1.Hits[0].Ayah == page2.Hits[0].Ayah {
		t.Fatalf("pagination repeated the first hit")
	}
	// Too-short query returns empty.
	short, _ := rt.Quran.Search("ا", "", 10, 0)
	if len(short.Hits) != 0 {
		t.Fatalf("short query should return no hits")
	}
}

func TestQuranBookmarksAndLastRead(t *testing.T) {
	rt := startTestRuntime(t)
	b, err := rt.Quran.AddBookmark(2, 255, "আয়াতুল কুরসি")
	if err != nil {
		t.Fatal(err)
	}
	if b.ID == 0 || b.SurahNameBn == "" || b.TextAr == "" {
		t.Fatalf("bad bookmark: %+v", b)
	}
	// Upsert same verse updates note without duplicating.
	b2, err := rt.Quran.AddBookmark(2, 255, "note 2")
	if err != nil || b2.ID != b.ID {
		t.Fatalf("upsert failed: %+v, %v", b2, err)
	}
	list, _ := rt.Quran.ListBookmarks()
	if len(list) != 1 || list[0].Note != "note 2" {
		t.Fatalf("bookmarks = %+v", list)
	}
	if err := rt.Quran.DeleteBookmark(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := rt.Quran.DeleteBookmark(b.ID); err == nil {
		t.Fatal("expected not found on second delete")
	}
	lr, err := rt.Quran.SetLastRead(18, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !lr.Exists || lr.SurahID != 18 || lr.Ayah != 10 {
		t.Fatalf("last read = %+v", lr)
	}
	// Invalid verse rejected.
	if _, err := rt.Quran.SetLastRead(115, 1); err == nil {
		t.Fatal("expected error for invalid surah")
	}
}

func TestHadithImportSearchAndBookmarks(t *testing.T) {
	rt := startTestRuntime(t)
	cols, err := rt.Hadith.ListCollections()
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 || cols[0].ID != "bukhari" || cols[0].HadithCount != 7589 {
		t.Fatalf("collections = %+v", cols)
	}
	books, err := rt.Hadith.ListBooks("bukhari")
	if err != nil || len(books) == 0 {
		t.Fatalf("books = %d, err %v", len(books), err)
	}
	page, err := rt.Hadith.ListHadiths("bukhari", 1, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 7 || len(page.Items) != 5 {
		t.Fatalf("book 1 page = total %d items %d", page.Total, len(page.Items))
	}
	h, err := rt.Hadith.GetHadith("bukhari", "1")
	if err != nil {
		t.Fatal(err)
	}
	if h.TextAr == "" || h.TextBn == "" || h.Reference == "" {
		t.Fatalf("hadith 1 incomplete: %+v", h)
	}
	// Fractional hadith number exists in Bukhari (402.2).
	if _, err := rt.Hadith.GetHadith("bukhari", "402.2"); err != nil {
		t.Fatalf("fractional hadith: %v", err)
	}
	res, err := rt.Hadith.Search("নামায", "bukhari", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) == 0 || res.Total == 0 {
		t.Fatalf("expected hadith search hits")
	}
	// Short queries use the LIKE path and also work on plain builds.
	short, err := rt.Hadith.Search("সা", "bukhari", 5, 0)
	if err != nil || len(short.Hits) == 0 {
		t.Fatalf("short hadith search: %v %d", err, len(short.Hits))
	}
	bm, err := rt.Hadith.AddBookmark("bukhari", "1", "note")
	if err != nil {
		t.Fatal(err)
	}
	if bm.Reference == "" || bm.CollectionName != "সহিহ বুখারি" {
		t.Fatalf("bookmark = %+v", bm)
	}
	if err := rt.Hadith.DeleteBookmark(bm.ID); err != nil {
		t.Fatal(err)
	}
	// Optional pack install/remove.
	ctx := context.Background()
	if _, err := rt.Content.InstallEmbedded(ctx, "hadith-nawawi"); err != nil {
		t.Fatal(err)
	}
	cols, _ = rt.Hadith.ListCollections()
	if len(cols) != 2 {
		t.Fatalf("after nawawi install collections = %d", len(cols))
	}
	if err := rt.Content.Remove(ctx, "hadith-nawawi"); err != nil {
		t.Fatal(err)
	}
	cols, _ = rt.Hadith.ListCollections()
	if len(cols) != 1 {
		t.Fatalf("after nawawi remove collections = %d", len(cols))
	}
	if err := rt.Content.Remove(ctx, "hadith-bukhari"); err == nil {
		t.Fatal("bundled pack must not be removable")
	}
}

func TestDuasDailyAdhkarProgress(t *testing.T) {
	rt := startTestRuntime(t)
	cats, err := rt.Duas.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 10 {
		t.Fatalf("categories = %d, want 10 (9 pack + custom)", len(cats))
	}
	if cats[len(cats)-1].Slug != "custom" || cats[len(cats)-1].ID != duas.CustomCategoryID {
		t.Fatalf("last category should be custom: %+v", cats[len(cats)-1])
	}
	items, err := rt.Duas.GetDailyAdhkar("2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("expected daily adhkar items")
	}
	first := items[0]
	done, err := rt.Duas.ToggleAdhkarItem("2026-12-20", first.ID)
	if err != nil || !done {
		t.Fatalf("toggle: %v %v", done, err)
	}
	p, err := rt.Duas.GetAdhkarProgress("2026-12-20")
	if err != nil || p.Done != 1 || p.Total != len(items) {
		t.Fatalf("progress = %+v, %v", p, err)
	}
	// Another date is untouched.
	p2, _ := rt.Duas.GetAdhkarProgress("2026-12-21")
	if p2.Done != 0 {
		t.Fatalf("progress leaked to another date: %+v", p2)
	}
	res, err := rt.Duas.Search("রহমত", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) == 0 {
		t.Fatalf("expected dua search hits")
	}
	bm, err := rt.Duas.AddBookmark(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Duas.DeleteBookmark(bm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Duas.ToggleAdhkarItem("bad-date", first.ID); err == nil {
		t.Fatal("expected invalid date error")
	}
}

func TestToolsRegisteredAndCallable(t *testing.T) {
	rt := startTestRuntime(t)
	names := rt.Tools.Names()
	for _, want := range []string{
		"quran_search", "quran_get_ayah", "quran_get_surah", "quran_get_surah_info", "quran_list_translations", "quran_list_bookmarks",
		"quran_get_last_read", "quran_add_bookmark", "quran_set_last_read", "quran_delete_bookmark",
		"hadith_search", "hadith_get", "hadith_list_collections", "hadith_list_bookmarks", "hadith_add_bookmark", "hadith_delete_bookmark",
		"duas_search", "duas_list_categories", "duas_get", "duas_get_daily_adhkar", "duas_add_bookmark", "duas_toggle_adhkar_item", "duas_delete_bookmark",
	} {
		found := false
		for _, n := range names {
			if n == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("tool %s not registered (have %v)", want, names)
		}
	}
	ctx := context.Background()
	env := rt.Tools.Call(ctx, "quran_get_ayah", map[string]any{"surah": float64(1), "ayah": float64(1)})
	if !env.OK {
		t.Fatalf("quran_get_ayah failed: %+v", env)
	}
	infoEnv := rt.Tools.Call(ctx, "quran_get_surah_info", map[string]any{"surah": float64(1)})
	if !infoEnv.OK {
		t.Fatalf("quran_get_surah_info failed: %+v", infoEnv)
	}
	// Strict schema: unknown property rejected.
	bad := rt.Tools.Call(ctx, "quran_get_ayah", map[string]any{"surah": float64(1), "ayah": float64(1), "extra": "x"})
	if bad.OK {
		t.Fatal("expected schema rejection for unknown property")
	}
	// Missing required arg rejected.
	bad = rt.Tools.Call(ctx, "hadith_get", map[string]any{"collectionId": "bukhari"})
	if bad.OK {
		t.Fatal("expected schema rejection for missing hadithNumber")
	}
	// Delete tool kind is delete.
	tool, err := rt.Tools.Get("quran_delete_bookmark")
	if err != nil || string(tool.Kind) != "delete" {
		t.Fatalf("quran_delete_bookmark kind = %v, err %v", tool.Kind, err)
	}
}
