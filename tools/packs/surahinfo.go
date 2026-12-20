package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"islamic-guide/internal/kernel/packs"
)

type surahHighlightRow struct {
	Ayah    string `json:"ayah"`
	TitleBn string `json:"titleBn"`
	NoteBn  string `json:"noteBn"`
}

type surahInfoSource struct {
	SurahID         int                 `json:"surah_id"`
	OtherNamesBn    string              `json:"other_names_bn"`
	RevelationOrder int                 `json:"revelation_order"`
	PagesBn         string              `json:"pages_bn"`
	ContextBn       string              `json:"context_bn"`
	ReasonBn        string              `json:"reason_bn"`
	AudienceBn      string              `json:"audience_bn"`
	CentralThemeBn  string              `json:"central_theme_bn"`
	Topics          []string            `json:"topics"`
	Stories         []string            `json:"stories"`
	Highlights      []surahHighlightRow `json:"highlights"`
	Lessons         []string            `json:"lessons"`
	NoteBn          string              `json:"note_bn"`
	SajdahAyah      int                 `json:"sajdah_ayah"`
}

type surahInfoRow struct {
	SurahID         int    `json:"surah_id"`
	OtherNamesBn    string `json:"other_names_bn"`
	RevelationOrder int    `json:"revelation_order"`
	PagesBn         string `json:"pages_bn"`
	ContextBn       string `json:"context_bn"`
	ReasonBn        string `json:"reason_bn"`
	AudienceBn      string `json:"audience_bn"`
	CentralThemeBn  string `json:"central_theme_bn"`
	TopicsJSON      string `json:"topics_json"`
	StoriesJSON     string `json:"stories_json"`
	HighlightsJSON  string `json:"highlights_json"`
	LessonsJSON     string `json:"lessons_json"`
	NoteBn          string `json:"note_bn"`
	SajdahAyah      int    `json:"sajdah_ayah"`
}

// buildQuranSurahInfo merges the modular Bangla surah introduction files under
// packs/quran-surah-info/ into the bundled quran-surah-info pack. All 114
// surahs are required, with no duplicates.
func (b *builder) buildQuranSurahInfo() (packs.Manifest, map[string][]byte, bool, error) {
	dir := filepath.Join(b.root, "packs", "quran-surah-info")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var merged []surahInfoSource
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return packs.Manifest{}, nil, false, err
		}
		var part []surahInfoSource
		if err := json.Unmarshal(raw, &part); err != nil {
			return packs.Manifest{}, nil, false, fmt.Errorf("%s: %w", name, err)
		}
		merged = append(merged, part...)
	}
	if len(merged) != 114 {
		return packs.Manifest{}, nil, false, fmt.Errorf("surah info must cover 114 surahs, got %d", len(merged))
	}
	rows := make([]surahInfoRow, 0, 114)
	seen := map[int]bool{}
	for _, s := range merged {
		if s.SurahID < 1 || s.SurahID > 114 || seen[s.SurahID] {
			return packs.Manifest{}, nil, false, fmt.Errorf("invalid or duplicate surah_id %d", s.SurahID)
		}
		seen[s.SurahID] = true
		if s.ContextBn == "" || s.CentralThemeBn == "" {
			return packs.Manifest{}, nil, false, fmt.Errorf("surah %d: context_bn and central_theme_bn are required", s.SurahID)
		}
		topics, _ := json.Marshal(nonNilStrings(s.Topics))
		stories, _ := json.Marshal(nonNilStrings(s.Stories))
		highlights := s.Highlights
		if highlights == nil {
			highlights = []surahHighlightRow{}
		}
		hl, _ := json.Marshal(highlights)
		lessons, _ := json.Marshal(nonNilStrings(s.Lessons))
		rows = append(rows, surahInfoRow{
			SurahID: s.SurahID, OtherNamesBn: s.OtherNamesBn, RevelationOrder: s.RevelationOrder,
			PagesBn: s.PagesBn, ContextBn: s.ContextBn, ReasonBn: s.ReasonBn, AudienceBn: s.AudienceBn,
			CentralThemeBn: s.CentralThemeBn, TopicsJSON: string(topics), StoriesJSON: string(stories),
			HighlightsJSON: string(hl), LessonsJSON: string(lessons), NoteBn: s.NoteBn, SajdahAyah: s.SajdahAyah,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].SurahID < rows[j].SurahID })
	fs, data, err := dataFile("quran_surah_info", "surah-info.json", "json", rows, len(rows))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	man := packs.Manifest{
		ID: "quran-surah-info", Version: "1.0.0", Kind: packs.KindQuranSurahInfo, Language: "bn",
		Title: "কুরআন সূরার পরিচিতি ও প্রেক্ষাপট", Description: "প্রতিটি সূরার নুযুলের প্রেক্ষাপট, শানে নুযুল, কাদের প্রতি অবতীর্ণ, মূল বিষয়, গুরুত্বপূর্ণ অংশ ও শিক্ষণীয়—বিস্তারিত বাংলা পরিচিতি।",
		MinAppVersion: appVersion, RowCount: len(rows),
		Source:  "Project-curated Bangla summaries; classical tafsir/asbab references; revelation metadata from Quran.com chapter metadata",
		License: "PolyForm Noncommercial 1.0.0 (see LICENSE); project-original Bangla content, factual metadata referenced with attribution",
		Files:   []packs.FileSpec{fs},
	}
	return man, map[string][]byte{"surah-info.json": data}, true, nil
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
