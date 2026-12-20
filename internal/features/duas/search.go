package duas

import (
	"errors"

	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/textnorm"
)

var errEmptyFTSMatch = errors.New("empty fts match")

// Search finds pack and custom duas by title, Bangla meaning, transliteration or Arabic text.
func (s *Service) Search(query string, limit, offset int) (SearchResult, error) {
	res := SearchResult{Items: []Dua{}}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	norm := textnorm.StripBangla(normalizeQuery(query))
	if len([]rune(norm)) < 2 {
		return res, nil
	}
	custom, err := s.searchCustomLike(norm)
	if err != nil {
		return res, err
	}
	fetch := offset + limit
	if fetch > 200 {
		fetch = 200
	}
	packItems, packTotal, err := s.searchPack(norm, fetch, 0)
	if err != nil {
		return res, err
	}
	all := append(custom, packItems...)
	res.Total = len(custom) + packTotal
	if offset < len(all) {
		end := offset + limit
		if end > len(all) {
			end = len(all)
		}
		res.Items = all[offset:end]
	}
	return res, nil
}

func (s *Service) searchPack(norm string, limit, offset int) ([]Dua, int, error) {
	if s.st.FTSAvailable() && len([]rune(norm)) >= store.FTSMinRunes {
		if items, total, err := s.searchFTS(norm, limit, offset); err == nil {
			return items, total, nil
		}
	}
	pat := store.LikePattern(norm)
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM duas WHERE title_bn LIKE ? ESCAPE '\' OR meaning_bn LIKE ? ESCAPE '\' OR transliteration_bn LIKE ? ESCAPE '\'`, pat, pat, pat).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.st.DB().Query(duaSelect+`WHERE d.title_bn LIKE ? ESCAPE '\' OR d.meaning_bn LIKE ? ESCAPE '\' OR d.transliteration_bn LIKE ? ESCAPE '\'
		ORDER BY d.sort_order, d.id LIMIT ? OFFSET ?`, pat, pat, pat, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Dua{}
	for rows.Next() {
		d, err := scanDua(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}

func (s *Service) searchFTS(norm string, limit, offset int) ([]Dua, int, error) {
	match := store.BuildFTSQuery(norm)
	if match == "" {
		return nil, 0, errEmptyFTSMatch
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM fts_duas WHERE fts_duas MATCH ?`, match).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.st.DB().Query(`SELECT d.id, d.category_id, COALESCE(c.title_bn, ''), d.title_bn, d.text_ar, d.transliteration_bn,
		d.meaning_bn, d.reference_bn, d.repeat_count, d.is_daily, d.daily_slot, d.sort_order,
		EXISTS(SELECT 1 FROM dua_bookmarks b WHERE b.dua_id = d.id)
		FROM fts_duas
		JOIN duas d ON d.rowid = fts_duas.rowid
		LEFT JOIN dua_categories c ON c.id = d.category_id
		WHERE fts_duas MATCH ? ORDER BY rank LIMIT ? OFFSET ?`, match, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Dua{}
	for rows.Next() {
		d, err := scanDua(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}
