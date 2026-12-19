package chat

import (
	"strings"
	"testing"

	"islamic-guide/internal/kernel/events"
)

func TestExtractCitations(t *testing.T) {
	got := ExtractCitations("quran_get_ayah", map[string]any{
		"surahId": 2, "ayah": 255, "surahNameBn": "আল-বাকারা", "textAr": "الله", "textBn": "আয়াতুল কুরসি", "reference": "সূরা আল-বাকারা ২:২৫৫",
	})
	if len(got) != 1 || got[0].Kind != "quran" || got[0].Reference != "2:255" || got[0].Route != "quran.reader" {
		t.Fatalf("ayah citations = %+v", got)
	}
	if got[0].Params["surah"] != 2 || got[0].Params["ayah"] != 255 || !strings.Contains(got[0].Title, "আল-বাকারা") {
		t.Fatalf("ayah citation detail = %+v", got[0])
	}

	surah := ExtractCitations("quran_get_surah", map[string]any{
		"id": 1, "nameBn": "আল-ফাতিহা",
		"ayahs": []any{
			map[string]any{"surahId": 1, "ayah": 1, "textBn": "পরম করুণাময়ের নামে"},
			map[string]any{"surahId": 1, "ayah": 2, "textBn": "সকল প্রশংসা আল্লাহর"},
			map[string]any{"surahId": 1, "ayah": 1, "textBn": "ডুপ্লিকেট"},
		},
	})
	if len(surah) != 2 || surah[0].Reference != "1:1" || surah[1].Reference != "1:2" {
		t.Fatalf("surah citations = %+v", surah)
	}

	search := ExtractCitations("quran_search", map[string]any{
		"hits":  []any{map[string]any{"surahId": 2, "ayah": 255, "surahNameBn": "আল-বাকারা", "snippet": "..."}},
		"total": 1,
	})
	if len(search) != 1 || search[0].Reference != "2:255" {
		t.Fatalf("search citations = %+v", search)
	}

	hadith := ExtractCitations("hadith_get", map[string]any{
		"collectionId": "bukhari", "collectionName": "সহিহ বুখারি", "hadithNumber": "1", "reference": "সহিহ বুখারি ১", "textBn": "নিয়ত...",
	})
	if len(hadith) != 1 || hadith[0].Kind != "hadith" || hadith[0].Reference != "সহিহ বুখারি ১" || hadith[0].Route != "hadith.reader" {
		t.Fatalf("hadith citations = %+v", hadith)
	}
	if hadith[0].Params["collectionId"] != "bukhari" || hadith[0].Params["number"] != "1" {
		t.Fatalf("hadith params = %+v", hadith[0].Params)
	}
	hits := ExtractCitations("hadith_search", map[string]any{"hits": []any{
		map[string]any{"collectionId": "bukhari", "collectionName": "সহিহ বুখারি", "hadithNumber": "1", "reference": "সহিহ বুখারি ১"},
		map[string]any{"collectionId": "bukhari", "collectionName": "সহিহ বুখারি", "hadithNumber": "2"},
	}})
	if len(hits) != 2 || hits[1].Reference != "সহিহ বুখারি 2" {
		t.Fatalf("hadith search citations = %+v", hits)
	}

	duas := ExtractCitations("duas_get", map[string]any{"id": 5, "titleBn": "ঘুম থেকে ওঠার দুআ", "meaningBn": "যে আল্লাহ..."})
	if len(duas) != 1 || duas[0].Kind != "dua" || duas[0].Route != "duas" || duas[0].Params["duaId"] != 5 {
		t.Fatalf("dua citations = %+v", duas)
	}
	duaSearch := ExtractCitations("duas_search", map[string]any{"items": []any{
		map[string]any{"id": 5, "titleBn": "ঘুম থেকে ওঠার দুআ"},
		map[string]any{"id": 6, "titleBn": "ঘুমানোর দুআ"},
	}})
	if len(duaSearch) != 2 {
		t.Fatalf("dua search citations = %+v", duaSearch)
	}

	daily := ExtractCitations("daily_get_today", map[string]any{
		"ayah":   map[string]any{"surahId": 2, "ayah": 255},
		"hadith": map[string]any{"collectionId": "bukhari", "hadithNumber": "1"},
	})
	if len(daily) != 2 || daily[0].Kind != "quran" || daily[1].Kind != "hadith" {
		t.Fatalf("daily citations = %+v", daily)
	}

	if got := ExtractCitations("prayer_times_for_date", map[string]any{"date": "2026-12-20"}); got != nil {
		t.Fatalf("non-source citations = %+v", got)
	}
	if got := ExtractCitations("quran_get_ayah", map[string]any{"surahId": 0}); got != nil {
		t.Fatalf("invalid quran citations = %+v", got)
	}
	merged := MergeCitations([]events.AICitation{{Kind: "quran", Reference: "2:255"}}, []events.AICitation{{Kind: "quran", Reference: "2:255"}, {Kind: "hadith", Reference: "সহিহ বুখারি ১"}})
	if len(merged) != 2 {
		t.Fatalf("merged citations = %+v", merged)
	}
}
