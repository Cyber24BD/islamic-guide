package textnorm

import "testing"

func TestStripArabicRemovesHarakat(t *testing.T) {
	in := "بِسْمِ اللَّهِ الرَّحْمَٰنِ الرَّحِيمِ"
	got := StripArabic(in)
	if got != "بسم الله الرحمن الرحيم" {
		t.Fatalf("StripArabic = %q", got)
	}
}

func TestStripArabicVariants(t *testing.T) {
	cases := map[string]string{
		"إِنَّا":     "انا",
		"آمَنُوا":    "امنوا",
		"عَلَىٰ":     "علي",
		"الصَّلَاةُ":  "الصلاه",
		"بِسْمِ ــ":  "بسم",
		"مُحَمَّدٌ":   "محمد",
	}
	for in, want := range cases {
		if got := StripArabic(in); got != want {
			t.Errorf("StripArabic(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStripBangla(t *testing.T) {
	if got := StripBangla("  বাংলা\u200c  ভাষা "); got != "বাংলা ভাষা" {
		t.Fatalf("StripBangla = %q", got)
	}
	if NormalizeBanglaForCompare("আল-কুরআন, ২০২৬!") != "আলকুরআন২০২৬" {
		t.Fatalf("compare normalization mismatch: %q", NormalizeBanglaForCompare("আল-কুরআন, ২০২৬!"))
	}
}

func TestDigits(t *testing.T) {
	if ToBanglaDigits("2026-12-20") != "২০২৬-১২-২০" {
		t.Fatal("ToBanglaDigits failed")
	}
	if ToWesternDigits("২০২৬") != "2026" {
		t.Fatal("ToWesternDigits failed")
	}
}

func TestTransliterate(t *testing.T) {
	if got := Transliterate("الله"); got != "আললহ" && got != "আল্লাহ" {
		t.Fatalf("unexpected transliteration %q", got)
	}
	if Transliterate("محمد") == "" {
		t.Fatal("expected non-empty transliteration")
	}
}
