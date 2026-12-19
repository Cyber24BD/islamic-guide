package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"islamic-guide/internal/kernel/packs"
)

type azkarFile []struct {
	ID       int    `json:"id"`
	Category string `json:"category"`
	Array    []struct {
		ID    int    `json:"id"`
		Text  string `json:"text"`
		Count int    `json:"count"`
	} `json:"array"`
}

type duaCategoryRow struct {
	ID            int    `json:"id"`
	Slug          string `json:"slug"`
	TitleBn       string `json:"title_bn"`
	DescriptionBn string `json:"description_bn"`
	SortOrder     int    `json:"sort_order"`
	Icon          string `json:"icon"`
}

type duaRow struct {
	ID                int    `json:"id"`
	CategoryID        int    `json:"category_id"`
	TitleBn           string `json:"title_bn"`
	TextAr            string `json:"text_ar"`
	TransliterationBn string `json:"transliteration_bn"`
	MeaningBn         string `json:"meaning_bn"`
	ReferenceBn       string `json:"reference_bn"`
	RepeatCount       int    `json:"repeat_count"`
	IsDaily           int    `json:"is_daily"`
	DailySlot         string `json:"daily_slot"`
	SortOrder         int    `json:"sort_order"`
}

type curatedDuas struct {
	Categories []struct {
		ID            int    `json:"id"`
		Slug          string `json:"slug"`
		TitleBn       string `json:"title_bn"`
		DescriptionBn string `json:"description_bn"`
		Icon          string `json:"icon"`
	} `json:"categories"`
	Duas []struct {
		Cat          int    `json:"cat"`
		Item         string `json:"item"`
		TitleBn      string `json:"title_bn"`
		TranslitBn   string `json:"transliteration_bn"`
		MeaningBn    string `json:"meaning_bn"`
		Repeat       int    `json:"repeat"`
		DailySlot    string `json:"daily_slot"`
	} `json:"duas"`
}

func (b *builder) buildDuas() (packs.Manifest, map[string][]byte, bool, error) {
	arData, err := b.file("azkar-ar.json")
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	curatedData, err := os.ReadFile(filepath.Join(b.root, "packs", "duas-core", "duas-bn.json"))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	var azkar azkarFile
	if err := json.Unmarshal(arData, &azkar); err != nil {
		return packs.Manifest{}, nil, false, err
	}
	var curated curatedDuas
	if err := json.Unmarshal(curatedData, &curated); err != nil {
		return packs.Manifest{}, nil, false, fmt.Errorf("duas-bn.json: %w", err)
	}
	// Index Arabic texts by "category.item".
	arText := map[string]string{}
	for _, c := range azkar {
		for _, it := range c.Array {
			arText[fmt.Sprintf("%d.%d", c.ID, it.ID)] = cleanArabic(it.Text)
		}
	}
	cats := make([]duaCategoryRow, 0, len(curated.Categories))
	for i, c := range curated.Categories {
		cats = append(cats, duaCategoryRow{ID: c.ID, Slug: c.Slug, TitleBn: c.TitleBn, DescriptionBn: c.DescriptionBn, SortOrder: i + 1, Icon: c.Icon})
	}
	rows := make([]duaRow, 0, len(curated.Duas))
	for i, d := range curated.Duas {
		text, ok := arText[d.Item]
		if !ok || text == "" {
			return packs.Manifest{}, nil, false, fmt.Errorf("dua %s: Arabic source missing for item %s", d.TitleBn, d.Item)
		}
		repeat := d.Repeat
		if repeat <= 0 {
			repeat = 1
		}
		isDaily := 0
		if d.DailySlot != "" {
			isDaily = 1
		}
		rows = append(rows, duaRow{
			ID: i + 1, CategoryID: d.Cat, TitleBn: d.TitleBn, TextAr: text,
			TransliterationBn: d.TranslitBn, MeaningBn: d.MeaningBn,
			ReferenceBn: "হিসনুল মুসলিম", RepeatCount: repeat, IsDaily: isDaily, DailySlot: d.DailySlot, SortOrder: i + 1,
		})
	}
	fs1, d1, err := dataFile("dua_categories", "categories.json", "json", cats, len(cats))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	fs2, d2, err := dataFile("duas", "duas.json", "json", rows, len(rows))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	m := packs.Manifest{
		ID: "duas-core", Version: "1.0.0", Kind: packs.KindDuas, Language: "ar+bn",
		Title: "দুআ ও যিকির", Description: "দৈনন্দিন জীবনের নির্বাচিত দুআ ও যিকির (বাংলা অর্থ ও উচ্চারণসহ)", MinAppVersion: appVersion, RowCount: len(rows),
		Source:  "YousefAsalya/Islamic-Pro-azkar-API@d793023 (MIT, Hisn al-Muslim dataset); বাংলা অনুবাদ ও উচ্চারণ এই প্রকল্পের জন্য প্রস্তুত",
		License: "MIT (dataset) + project-original Bangla translation",
		Files:   []packs.FileSpec{fs1, fs2},
	}
	return m, map[string][]byte{"categories.json": d1, "duas.json": d2}, true, nil
}

func cleanArabic(s string) string {
	// Keep the diacritics for display, but drop bidi/zero-width controls and
	// collapse whitespace onto single spaces.
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 0x200B, 0x200C, 0x200D, 0x200E, 0x200F, 0xFEFF, 0x00AD:
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
