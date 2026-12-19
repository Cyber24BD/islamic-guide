package journal

import (
	"errors"
	"strings"

	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/textnorm"
)

var errEmptyFTSMatch = errors.New("empty journal fts match")

// SearchResult is the paginated result of a journal text search.
type SearchResult struct {
	Items []EntrySummary `json:"items"`
	Total int            `json:"total"`
}

// Search finds entries whose title or body contains the query.
func (s *Service) Search(query string, limit, offset int) (SearchResult, error) {
	res := SearchResult{Items: []EntrySummary{}}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	q := strings.TrimSpace(query)
	norm := textnorm.NormalizeForSearch(q)
	if len([]rune(norm)) < 2 {
		return res, nil
	}
	if s.st.FTSAvailable() && len([]rune(norm)) >= store.FTSMinRunes {
		if items, total, err := s.searchFTS(norm, limit, offset); err == nil {
			res.Items, res.Total = items, total
			return res, nil
		}
	}
	pat := store.LikePattern(norm)
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM journal_entries WHERE title LIKE ? ESCAPE '\' OR body LIKE ? ESCAPE '\'`, pat, pat).Scan(&res.Total); err != nil {
		return res, err
	}
	rows, err := s.st.DB().Query(`SELECT id, title, body, entry_date, updated_at FROM journal_entries
		WHERE title LIKE ? ESCAPE '\' OR body LIKE ? ESCAPE '\'
		ORDER BY entry_date DESC, id DESC LIMIT ? OFFSET ?`, pat, pat, limit, offset)
	if err != nil {
		return res, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var sum EntrySummary
		var body string
		if err := rows.Scan(&sum.ID, &sum.Title, &body, &sum.EntryDate, &sum.UpdatedAt); err != nil {
			return res, err
		}
		sum.Excerpt = excerpt(body)
		res.Items = append(res.Items, sum)
		ids = append(ids, sum.ID)
	}
	if err := rows.Err(); err != nil {
		return res, err
	}
	return res, s.attachTags(res.Items, ids)
}

func (s *Service) searchFTS(norm string, limit, offset int) ([]EntrySummary, int, error) {
	match := store.BuildFTSQuery(norm)
	if match == "" {
		return nil, 0, errEmptyFTSMatch
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM fts_journal WHERE fts_journal MATCH ?`, match).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.st.DB().Query(`SELECT e.id, e.title, e.body, e.entry_date, e.updated_at
		FROM fts_journal JOIN journal_entries e ON e.id = fts_journal.rowid
		WHERE fts_journal MATCH ? ORDER BY rank LIMIT ? OFFSET ?`, match, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []EntrySummary{}
	ids := []int64{}
	for rows.Next() {
		var sum EntrySummary
		var body string
		if err := rows.Scan(&sum.ID, &sum.Title, &body, &sum.EntryDate, &sum.UpdatedAt); err != nil {
			return nil, 0, err
		}
		sum.Excerpt = excerpt(body)
		out = append(out, sum)
		ids = append(ids, sum.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, s.attachTags(out, ids)
}

func (s *Service) attachTags(items []EntrySummary, ids []int64) error {
	tags, err := s.tagsFor(ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Tags = tags[items[i].ID]
		if items[i].Tags == nil {
			items[i].Tags = []Tag{}
		}
	}
	return nil
}
