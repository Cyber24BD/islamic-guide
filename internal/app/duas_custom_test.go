package app_test

import (
	"testing"

	"islamic-guide/internal/features/duas"
)

func TestCustomDuasCRUDAndIsolation(t *testing.T) {
	rt := startTestRuntime(t)

	created, err := rt.Duas.CreateCustomDua(duas.CustomDuaInput{
		TitleBn:           "অভ্যাসগত সকালের দুআ",
		TextAr:            "اللَّهُمَّ بِكَ أَصْبَحْنَا",
		TransliterationBn: "আল্লাহুম্মা বিকা আসবাহনা",
		MeaningBn:         "হে আল্লাহ! আপনার সহায়তায় আমরা সকালে উপনীত হই।",
		ReferenceBn:       "তিরমিজি ৩৩৯১",
		RepeatCount:       3,
	})
	if err != nil {
		t.Fatalf("create custom dua: %v", err)
	}
	if created.ID < 2000000 || created.CategoryID != duas.CustomCategoryID || created.RepeatCount != 3 {
		t.Fatalf("unexpected created dua: %+v", created)
	}

	list, err := rt.Duas.ListDuas(duas.CustomCategoryID)
	if err != nil || len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("custom category list = %+v, %v", list, err)
	}
	cats, err := rt.Duas.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	last := cats[len(cats)-1]
	if last.ID != duas.CustomCategoryID || last.DuaCount != 1 {
		t.Fatalf("custom category count = %+v", last)
	}

	if _, err := rt.Duas.CreateCustomDua(duas.CustomDuaInput{TitleBn: "খালি"}); err == nil {
		t.Fatal("expected validation error when no content is given")
	}

	updated, err := rt.Duas.UpdateCustomDua(created.ID, duas.CustomDuaInput{
		TitleBn: "সকালের দুআ", TextAr: created.TextAr, TransliterationBn: created.TransliterationBn, MeaningBn: created.MeaningBn,
	})
	if err != nil || updated.TitleBn != "সকালের দুআ" || updated.RepeatCount != 1 {
		t.Fatalf("update = %+v, %v", updated, err)
	}

	if _, err := rt.Duas.Search("সকালের দুআ", 10, 0); err != nil {
		t.Fatal(err)
	}
	bm, err := rt.Duas.AddBookmark(created.ID)
	if err != nil || bm.TitleBn != "সকালের দুআ" {
		t.Fatalf("bookmark custom dua = %+v, %v", bm, err)
	}
	bms, err := rt.Duas.ListBookmarks()
	if err != nil || len(bms) != 1 || bms[0].DuaID != created.ID {
		t.Fatalf("bookmarks = %+v, %v", bms, err)
	}

	// Pack reinstall must not wipe user-authored duas.
	if err := rt.Content.InstallBundled(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got, err := rt.Duas.GetDua(created.ID); err != nil || got.TitleBn != "সকালের দুআ" {
		t.Fatalf("custom dua after pack reinstall = %+v, %v", got, err)
	}

	if err := rt.Duas.DeleteCustomDua(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Duas.GetDua(created.ID); err == nil {
		t.Fatal("expected custom dua to be deleted")
	}
	if bms, _ := rt.Duas.ListBookmarks(); len(bms) != 0 {
		t.Fatalf("bookmark should be removed with custom dua: %+v", bms)
	}
	if err := rt.Duas.DeleteCustomDua(1); err == nil {
		t.Fatal("pack duas must not be deletable through custom API")
	}
}
