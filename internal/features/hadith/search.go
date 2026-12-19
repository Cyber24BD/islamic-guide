package hadith

import (
	"strings"

	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/textnorm"
)

// Search searches hadith Bangla translations (and reference numbers), optionally
// restricted to one collection.
func (s *Service) Search(query, collectionID string, limit, offset int) (SearchResult, error) {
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
	norm := textnorm.StripBangla(query)
	if len([]rune(norm)) < 2 {
		return res, nil
	}
	if len([]rune(norm)) > 100 {
		norm = string([]rune(norm)[:100])
	}
	useFTS := s.st.FTSAvailable() && len([]rune(norm)) >= store.FTSMinRunes
	if useFTS {
		hits, total, err := s.searchFTS(norm, collectionID, limit, offset)
		if err == nil {
			res.Hits, res.Total = hits, total
			return res, nil
		}
	}
	hits, total, err := s.searchLike(norm, collectionID, limit, offset)
	if err != nil {
		return res, err
	}
	res.Hits, res.Total = hits, total
	return res, nil
}

const hitSelect = `SELECT h.collection_id, COALESCE(c.name_bn, ''), h.hadith_number, h.book_number, h.reference, h.text_ar, h.text_bn, h.snippet, h.grade FROM (`

func (s *Service) searchFTS(norm, collectionID string, limit, offset int) ([]SearchHit, int, error) {
	match := store.BuildFTSQuery(norm)
	if match == "" {
		return s.searchLike(norm, collectionID, limit, offset)
	}
	where := `fts_hadiths MATCH ?`
	args := []any{match}
	if collectionID != "" {
		where += ` AND h.collection_id = ?`
		args = append(args, collectionID)
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM fts_hadiths JOIN hadiths h ON h.rowid = fts_hadiths.rowid WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT h.collection_id, COALESCE(c.name_bn, ''), h.hadith_number, h.book_number, h.reference, h.text_ar, h.text_bn,
		snippet(fts_hadiths, 0, '', '', '…', 16) AS snippet, h.grade
		FROM fts_hadiths
		JOIN hadiths h ON h.rowid = fts_hadiths.rowid
		LEFT JOIN hadith_collections c ON c.id = h.collection_id
		WHERE ` + where + ` ORDER BY rank LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.st.DB().Query(q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []SearchHit{}
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.CollectionID, &h.CollectionName, &h.HadithNumber, &h.BookNumber, &h.Reference, &h.TextAr, &h.TextBn, &h.Snippet, &h.Grade); err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

func (s *Service) searchLike(norm, collectionID string, limit, offset int) ([]SearchHit, int, error) {
	pat := store.LikePattern(norm)
	where := `(h.text_bn_norm LIKE ? ESCAPE '\' OR h.reference LIKE ? ESCAPE '\')`
	args := []any{pat, store.LikePattern(norm)}
	if collectionID != "" {
		where += ` AND h.collection_id = ?`
		args = append(args, collectionID)
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths h WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT h.collection_id, COALESCE(c.name_bn, ''), h.hadith_number, h.book_number, h.reference, h.text_ar, h.text_bn, h.grade
		FROM hadiths h LEFT JOIN hadith_collections c ON c.id = h.collection_id
		WHERE ` + where + ` ORDER BY h.collection_id, h.book_number, CAST(h.hadith_number AS REAL) LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.st.DB().Query(q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []SearchHit{}
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.CollectionID, &h.CollectionName, &h.HadithNumber, &h.BookNumber, &h.Reference, &h.TextAr, &h.TextBn, &h.Grade); err != nil {
			return nil, 0, err
		}
		h.Snippet = snippetAround(h.TextBn, queryTerms(norm))
		out = append(out, h)
	}
	return out, total, rows.Err()
}

func queryTerms(norm string) []string {
	fields := strings.Fields(norm)
	if len(fields) > 4 {
		fields = fields[:4]
	}
	return fields
}

func snippetAround(text string, terms []string) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= 150 {
		return text
	}
	pos := 0
	for _, t := range terms {
		if i := strings.Index(text, t); i > 0 {
			// Convert byte offset to rune offset.
			pos = len([]rune(text[:i]))
			break
		}
	}
	start := pos - 40
	if start < 0 {
		start = 0
	}
	end := start + 150
	if end > len(runes) {
		end = len(runes)
		start = end - 150
		if start < 0 {
			start = 0
		}
	}
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}
