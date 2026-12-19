package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"islamic-guide/internal/kernel/packs"
	"islamic-guide/internal/kernel/textnorm"
)

type quranSource struct {
	Quran []struct {
		Chapter int    `json:"chapter"`
		Verse   int    `json:"verse"`
		Text    string `json:"text"`
	} `json:"quran"`
}

type surahSource struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	Transliteration string `json:"transliteration"`
	Translation     string `json:"translation"`
	Type            string `json:"type"`
	TotalVerses     int    `json:"total_verses"`
}

type surahRow struct {
	ID         int    `json:"id"`
	NameAr     string `json:"name_ar"`
	NameBn     string `json:"name_bn"`
	MeaningBn  string `json:"meaning_bn"`
	Revelation string `json:"revelation"`
	AyahCount  int    `json:"ayah_count"`
}

type ayahRow struct {
	SurahID int    `json:"surah_id"`
	Ayah    int    `json:"ayah"`
	TextAr  string `json:"text_ar"`
	TextNorm string `json:"text_ar_norm"`
}

type translationRow struct {
	TranslationID string `json:"translation_id"`
	SurahID       int    `json:"surah_id"`
	Ayah          int    `json:"ayah"`
	TextBn        string `json:"text_bn"`
	TextNorm      string `json:"text_norm"`
}

type translationMetaRow struct {
	TranslationID string `json:"translation_id"`
	NameBn        string `json:"name_bn"`
	Author        string `json:"author"`
	Language      string `json:"language"`
	Source        string `json:"source"`
	License       string `json:"license"`
	IsDefault     int    `json:"is_default"`
}

func (b *builder) buildQuranText() (packs.Manifest, map[string][]byte, bool, error) {
	arData, err := b.file("quran-ar.json")
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	surahData, err := b.file("surahs-bn.json")
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	var ar quranSource
	if err := json.Unmarshal(arData, &ar); err != nil {
		return packs.Manifest{}, nil, false, err
	}
	if len(ar.Quran) != 6236 {
		return packs.Manifest{}, nil, false, fmt.Errorf("expected 6236 ayahs, got %d", len(ar.Quran))
	}
	var src []surahSource
	if err := json.Unmarshal(surahData, &src); err != nil {
		return packs.Manifest{}, nil, false, err
	}
	if len(src) != 114 {
		return packs.Manifest{}, nil, false, fmt.Errorf("expected 114 surahs, got %d", len(src))
	}
	surahs := make([]surahRow, 0, 114)
	for _, s := range src {
		rev := "মাক্কি"
		if s.Type == "medinan" {
			rev = "মাদানি"
		}
		surahs = append(surahs, surahRow{ID: s.ID, NameAr: s.Name, NameBn: s.Transliteration, MeaningBn: s.Translation, Revelation: rev, AyahCount: s.TotalVerses})
	}
	ayahs := make([]ayahRow, 0, len(ar.Quran))
	for _, a := range ar.Quran {
		ayahs = append(ayahs, ayahRow{SurahID: a.Chapter, Ayah: a.Verse, TextAr: strings.TrimSpace(a.Text), TextNorm: textnorm.StripArabic(a.Text)})
	}
	fs1, d1, err := dataFile("surahs", "surahs.json", "json", surahs, len(surahs))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	fs2, d2, err := dataFile("ayahs", "ayahs.json", "json", ayahs, len(ayahs))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	m := packs.Manifest{
		ID: "quran-text", Version: "1.0.0", Kind: packs.KindQuranText, Language: "ar", Title: "কুরআনুল কারিম (উসমানি হাফস)",
		Description: "আরবি কুরআন পাঠ ও ১১৪টি সূরার পরিচিতি", MinAppVersion: appVersion, RowCount: len(surahs) + len(ayahs),
		Source:  "fawazahmed0/quran-api@93e6f64 (ara-quranuthmanihaf, King Fahd Complex / Tanzil); surah metadata quran-json@3.1.2 (MIT)",
		License: "Unlicense (data repo); Quran text verbatim per Tanzil / King Fahd Complex terms",
		Files:   []packs.FileSpec{fs1, fs2},
	}
	return m, map[string][]byte{"surahs.json": d1, "ayahs.json": d2}, true, nil
}

func (b *builder) buildTranslation(sourceFile, translationID, nameBn, author string, isDefault int) (packs.Manifest, map[string][]byte, bool, error) {
	bnData, err := b.file(sourceFile)
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	var bn quranSource
	if err := json.Unmarshal(bnData, &bn); err != nil {
		return packs.Manifest{}, nil, false, err
	}
	if len(bn.Quran) != 6236 {
		return packs.Manifest{}, nil, false, fmt.Errorf("expected 6236 ayahs, got %d", len(bn.Quran))
	}
	rows := make([]translationRow, 0, len(bn.Quran))
	for _, a := range bn.Quran {
		rows = append(rows, translationRow{TranslationID: translationID, SurahID: a.Chapter, Ayah: a.Verse, TextBn: strings.TrimSpace(a.Text), TextNorm: textnorm.StripBangla(a.Text)})
	}
	meta := []translationMetaRow{{
		TranslationID: translationID, NameBn: nameBn, Author: author, Language: "bn",
		Source: "tanzil.net / fawazahmed0/quran-api@93e6f64", License: "Unlicense (data repo); অনুবাদ অপরিবর্তিত অবস্থায় উৎসসহ পুনর্বিতরণ", IsDefault: isDefault,
	}}
	fs1, d1, err := dataFile("quran_translations", "translations.json", "json", rows, len(rows))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	fs2, d2, err := dataFile("quran_translation_meta", "meta.json", "json", meta, len(meta))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	bundled := isDefault == 1
	m := packs.Manifest{
		ID: translationIDPackID(translationID), Version: "1.0.0", Kind: packs.KindQuranTranslation, Language: "bn",
		Title: nameBn + " বঙ্গানুবাদ", Description: "মূল আরবির পাশে বাংলা অনুবাদ", MinAppVersion: appVersion, RowCount: len(rows),
		Source: "fawazahmed0/quran-api@93e6f64 (" + strings.TrimSuffix(sourceFile, ".json") + ", tanzil.net)",
		License: "Unlicense (data repo); অনুবাদ অপরিবর্তিত অবস্থায় উৎস ও লেখকের নামসহ পুনর্বিতরণ করা হয়েছে",
		Files: []packs.FileSpec{fs1, fs2}, DataScope: &packs.DataScope{Column: "translation_id", Value: translationID},
	}
	return m, map[string][]byte{"translations.json": d1, "meta.json": d2}, bundled, nil
}

func translationIDPackID(translationID string) string {
	switch translationID {
	case "bn-muhiuddinkhan":
		return "quran-translation-bn-default"
	case "bn-zohurulhoque":
		return "quran-translation-bn-zohurul"
	}
	return "quran-translation-" + translationID
}

func (b *builder) buildQuranTranslationDefault() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildTranslation("quran-bn.json", "bn-muhiuddinkhan", "মুহিউদ্দীন খান", "Muhiuddin Khan", 1)
}

func (b *builder) buildQuranTranslationZohurul() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildTranslation("quran-bn-zohurul.json", "bn-zohurulhoque", "জহুরুল হক", "Zohurul Hoque", 0)
}
