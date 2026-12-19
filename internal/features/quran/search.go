package quran

import (
	"context"
	"database/sql"
	"strings"

	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/textnorm"
)

type rawHit struct {
	hit   SearchHit
	score float64
}

// Search finds verses by Arabic text (diacritic-insensitive) or Bangla translation text.
func (s *Service) Search(query, translationID string, limit, offset int) (SearchResult, error) {
	res := SearchResult{Hits: []SearchHit{}}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	norm := textnorm.NormalizeForSearch(query)
	if len([]rune(norm)) < 2 {
		return res, nil
	}
	if len([]rune(norm)) > 120 {
		norm = string([]rune(norm)[:120])
	}
	tid := s.resolveTranslation(translationID)
	useFTS := s.st.FTSAvailable() && len([]rune(norm)) >= store.FTSMinRunes
	fetch := offset + limit
	var arHits, bnHits []SearchHit
	var totalAr, totalBn int
	var err error
	if useFTS {
		arHits, totalAr, err = s.searchArabicFTS(norm, tid, fetch)
	} else {
		arHits, totalAr, err = s.searchArabicLike(norm, tid, fetch)
	}
	if err != nil {
		return res, err
	}
	if tid != "" {
		if useFTS {
			bnHits, totalBn, err = s.searchBanglaFTS(norm, tid, fetch)
		} else {
			bnHits, totalBn, err = s.searchBanglaLike(norm, tid, fetch)
		}
		if err != nil {
			return res, err
		}
	}
	seen := map[int]bool{}
	merged := make([]SearchHit, 0, len(arHits)+len(bnHits))
	for _, h := range append(arHits, bnHits...) {
		key := h.SurahID*1000 + h.Ayah
		if seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, h)
	}
	res.Total = totalAr + totalBn
	if res.Total < len(merged) {
		res.Total = len(merged)
	}
	if offset < len(merged) {
		end := offset + limit
		if end > len(merged) {
			end = len(merged)
		}
		res.Hits = merged[offset:end]
	}
	return res, nil
}

func (s *Service) searchArabicFTS(norm, tid string, n int) ([]SearchHit, int, error) {
	match := store.BuildFTSQuery(norm)
	if match == "" {
		return s.searchArabicLike(norm, tid, n)
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM fts_ayahs WHERE fts_ayahs MATCH ?`, match).Scan(&total); err != nil {
		return s.searchArabicLike(norm, tid, n)
	}
	rows, err := s.st.DB().Query(`SELECT a.surah_id, a.ayah, a.text_ar, COALESCE(t.text_bn, ''), COALESCE(s.name_bn, '')
		FROM fts_ayahs
		JOIN ayahs a ON a.rowid = fts_ayahs.rowid
		LEFT JOIN surahs s ON s.id = a.surah_id
		LEFT JOIN quran_translations t ON t.translation_id = ? AND t.surah_id = a.surah_id AND t.ayah = a.ayah
		WHERE fts_ayahs MATCH ?
		ORDER BY rank LIMIT ?`, tid, match, n)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hits, err := scanHits(rows, "arabic", tid)
	return hits, total, err
}

func (s *Service) searchBanglaFTS(norm, tid string, n int) ([]SearchHit, int, error) {
	match := store.BuildFTSQuery(norm)
	if match == "" {
		return s.searchBanglaLike(norm, tid, n)
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM fts_quran_translations WHERE fts_quran_translations MATCH ? AND translation_id = ?`, match, tid).Scan(&total); err != nil {
		return s.searchBanglaLike(norm, tid, n)
	}
	rows, err := s.st.DB().Query(`SELECT t.surah_id, t.ayah, COALESCE(a.text_ar, ''), t.text_bn, COALESCE(s.name_bn, '')
		FROM fts_quran_translations
		JOIN quran_translations t ON t.rowid = fts_quran_translations.rowid
		LEFT JOIN ayahs a ON a.surah_id = t.surah_id AND a.ayah = t.ayah
		LEFT JOIN surahs s ON s.id = t.surah_id
		WHERE fts_quran_translations MATCH ? AND t.translation_id = ?
		ORDER BY rank LIMIT ?`, match, tid, n)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hits, err := scanHits(rows, "translation", tid)
	return hits, total, err
}

func (s *Service) searchArabicLike(norm, tid string, n int) ([]SearchHit, int, error) {
	pat := store.LikePattern(norm)
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM ayahs WHERE text_ar_norm LIKE ? ESCAPE '\'`, pat).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.st.DB().Query(`SELECT a.surah_id, a.ayah, a.text_ar, COALESCE(t.text_bn, ''), COALESCE(s.name_bn, '')
		FROM ayahs a
		LEFT JOIN surahs s ON s.id = a.surah_id
		LEFT JOIN quran_translations t ON t.translation_id = ? AND t.surah_id = a.surah_id AND t.ayah = a.ayah
		WHERE a.text_ar_norm LIKE ? ESCAPE '\'
		ORDER BY a.surah_id, a.ayah LIMIT ?`, tid, pat, n)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hits, err := scanHits(rows, "arabic", tid)
	return hits, total, err
}

func (s *Service) searchBanglaLike(norm, tid string, n int) ([]SearchHit, int, error) {
	pat := store.LikePattern(norm)
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM quran_translations WHERE translation_id = ? AND text_norm LIKE ? ESCAPE '\'`, tid, pat).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.st.DB().Query(`SELECT t.surah_id, t.ayah, COALESCE(a.text_ar, ''), t.text_bn, COALESCE(s.name_bn, '')
		FROM quran_translations t
		LEFT JOIN ayahs a ON a.surah_id = t.surah_id AND a.ayah = t.ayah
		LEFT JOIN surahs s ON s.id = t.surah_id
		WHERE t.translation_id = ? AND t.text_norm LIKE ? ESCAPE '\'
		ORDER BY t.surah_id, t.ayah LIMIT ?`, tid, pat, n)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hits, err := scanHits(rows, "translation", tid)
	return hits, total, err
}

func scanHits(rows *sql.Rows, matched, tid string) ([]SearchHit, error) {
	out := []SearchHit{}
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.SurahID, &h.Ayah, &h.TextAr, &h.TextBn, &h.SurahNameBn); err != nil {
			return nil, err
		}
		h.TranslationID = tid
		h.Matched = matched
		if h.TextBn != "" {
			h.Snippet = truncateRunes(h.TextBn, 150)
		} else {
			h.Snippet = truncateRunes(h.TextAr, 80)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func truncateRunes(s string, max int) string {
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// SearchCtx is a cancellation-friendly wrapper used by tools and tests.
func (s *Service) SearchCtx(ctx context.Context, query, translationID string, limit, offset int) (SearchResult, error) {
	if err := ctx.Err(); err != nil {
		return SearchResult{}, err
	}
	return s.Search(query, translationID, limit, offset)
}
