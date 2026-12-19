// Package journal owns reflection entries with tags and Bangla full-text search.
package journal

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// Service implements journal operations.
type Service struct {
	st  *store.Store
	bus *events.Bus
	now func() time.Time
}

// NewService creates the journal service.
func NewService(st *store.Store, bus *events.Bus) *Service {
	return &Service{st: st, bus: bus, now: time.Now}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

func (s *Service) today() string { return s.now().Format("2006-01-02") }

func (s *Service) changed(action string, id int64) {
	if s.bus != nil {
		s.bus.Changed("journal", action, id)
	}
}

func validDate(d string) bool {
	_, err := time.Parse("2006-01-02", d)
	return err == nil
}

func validateInput(in EntryInput) (EntryInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimRight(strings.TrimLeft(in.Body, "\r\n"), " \t\r\n")
	in.EntryDate = strings.TrimSpace(in.EntryDate)
	n := len([]rune(in.Title))
	if n < 1 || n > 200 {
		return in, fmt.Errorf("%w: title must be 1-200 characters", ErrValidation)
	}
	if len([]rune(in.Body)) > 100000 {
		return in, fmt.Errorf("%w: body is too long", ErrValidation)
	}
	if in.EntryDate == "" {
		// Caller replaces empty date with today before validation; see Create/Update.
		return in, fmt.Errorf("%w: date is required", ErrValidation)
	}
	if !validDate(in.EntryDate) {
		return in, fmt.Errorf("%w: entryDate must be YYYY-MM-DD", ErrValidation)
	}
	if len(in.Tags) > 12 {
		return in, fmt.Errorf("%w: at most 12 tags allowed", ErrValidation)
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(in.Tags))
	for _, t := range in.Tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if len([]rune(t)) > 40 {
			return in, fmt.Errorf("%w: tag is too long", ErrValidation)
		}
		key := strings.ToLower(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		clean = append(clean, t)
	}
	in.Tags = clean
	return in, nil
}

func (s *Service) ensureTag(tx *sql.Tx, name string) (int64, error) {
	name = strings.TrimSpace(name)
	var id int64
	err := tx.QueryRow(`SELECT id FROM journal_tags WHERE lower(name)=lower(?)`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	res, err := tx.Exec(`INSERT INTO journal_tags(name) VALUES(?)`, name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Service) setEntryTags(tx *sql.Tx, entryID int64, tags []string) error {
	if _, err := tx.Exec(`DELETE FROM journal_entry_tags WHERE entry_id=?`, entryID); err != nil {
		return err
	}
	for _, t := range tags {
		tagID, err := s.ensureTag(tx, t)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO journal_entry_tags(entry_id, tag_id) VALUES(?,?)`, entryID, tagID); err != nil {
			return err
		}
	}
	// Prune unused tags.
	_, err := tx.Exec(`DELETE FROM journal_tags WHERE id NOT IN (SELECT DISTINCT tag_id FROM journal_entry_tags)`)
	return err
}

// Create adds a new journal entry.
func (s *Service) Create(in EntryInput) (Entry, error) {
	if strings.TrimSpace(in.EntryDate) == "" {
		in.EntryDate = s.today()
	}
	clean, err := validateInput(in)
	if err != nil {
		return Entry{}, err
	}
	now := s.stamp()
	tx, err := s.st.DB().Begin()
	if err != nil {
		return Entry{}, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(`INSERT INTO journal_entries(title, body, entry_date, created_at, updated_at) VALUES(?,?,?,?,?)`,
		clean.Title, clean.Body, clean.EntryDate, now, now)
	if err != nil {
		return Entry{}, err
	}
	id, _ := res.LastInsertId()
	if err := s.setEntryTags(tx, id, clean.Tags); err != nil {
		return Entry{}, err
	}
	if err := tx.Commit(); err != nil {
		return Entry{}, err
	}
	s.changed("created", id)
	return s.Get(id)
}

// Update edits an existing entry.
func (s *Service) Update(id int64, in EntryInput) (Entry, error) {
	cur, err := s.Get(id)
	if err != nil {
		return Entry{}, err
	}
	if strings.TrimSpace(in.EntryDate) == "" {
		in.EntryDate = cur.EntryDate
	}
	clean, err := validateInput(in)
	if err != nil {
		return Entry{}, err
	}
	now := s.stamp()
	tx, err := s.st.DB().Begin()
	if err != nil {
		return Entry{}, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(`UPDATE journal_entries SET title=?, body=?, entry_date=?, updated_at=? WHERE id=?`,
		clean.Title, clean.Body, clean.EntryDate, now, id)
	if err != nil {
		return Entry{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Entry{}, ErrNotFound
	}
	if err := s.setEntryTags(tx, id, clean.Tags); err != nil {
		return Entry{}, err
	}
	if err := tx.Commit(); err != nil {
		return Entry{}, err
	}
	s.changed("updated", id)
	return s.Get(id)
}

// Delete removes an entry and prunes unused tags.
func (s *Service) Delete(id int64) error {
	tx, err := s.st.DB().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(`DELETE FROM journal_entries WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(`DELETE FROM journal_tags WHERE id NOT IN (SELECT DISTINCT tag_id FROM journal_entry_tags)`); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.changed("deleted", id)
	return nil
}

// Get loads one entry with its tags.
func (s *Service) Get(id int64) (Entry, error) {
	var e Entry
	err := s.st.DB().QueryRow(`SELECT id, title, body, entry_date, created_at, updated_at FROM journal_entries WHERE id=?`, id).
		Scan(&e.ID, &e.Title, &e.Body, &e.EntryDate, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Entry{}, ErrNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	tags, err := s.tagsFor([]int64{e.ID})
	if err != nil {
		return Entry{}, err
	}
	e.Tags = tags[e.ID]
	if e.Tags == nil {
		e.Tags = []Tag{}
	}
	return e, nil
}

// ListTags returns all tags with usage counts.
func (s *Service) ListTags() ([]Tag, error) {
	rows, err := s.st.DB().Query(`SELECT t.id, t.name, t.color, COUNT(et.entry_id) FROM journal_tags t
		LEFT JOIN journal_entry_tags et ON et.tag_id = t.id GROUP BY t.id ORDER BY lower(t.name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.Count); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Service) tagsFor(ids []int64) (map[int64][]Tag, error) {
	out := map[int64][]Tag{}
	if len(ids) == 0 {
		return out, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.st.DB().Query(`SELECT et.entry_id, t.id, t.name, t.color FROM journal_entry_tags et
		JOIN journal_tags t ON t.id = et.tag_id WHERE et.entry_id IN (`+placeholders+`) ORDER BY lower(t.name)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var entryID int64
		var t Tag
		if err := rows.Scan(&entryID, &t.ID, &t.Name, &t.Color); err != nil {
			return nil, err
		}
		out[entryID] = append(out[entryID], t)
	}
	return out, rows.Err()
}

func excerpt(body string) string {
	r := []rune(strings.TrimSpace(body))
	if len(r) > 180 {
		return string(r[:180]) + "…"
	}
	return string(r)
}

// List returns entries newest first, filtered by tag and/or date range.
func (s *Service) List(f Filter) (Page, error) {
	page := Page{Items: []EntrySummary{}, Page: f.Page, PageSize: f.PageSize}
	if page.Page < 1 {
		page.Page = 1
	}
	if page.PageSize < 1 || page.PageSize > 100 {
		page.PageSize = 20
	}
	where := ` WHERE 1=1`
	args := []any{}
	if t := strings.TrimSpace(f.Tag); t != "" {
		where += ` AND e.id IN (SELECT et.entry_id FROM journal_entry_tags et JOIN journal_tags tg ON tg.id = et.tag_id WHERE lower(tg.name)=lower(?))`
		args = append(args, t)
	}
	for _, d := range []string{f.From, f.To} {
		if d != "" && !validDate(d) {
			return page, fmt.Errorf("%w: dates must be YYYY-MM-DD", ErrValidation)
		}
	}
	if f.From != "" {
		where += ` AND e.entry_date >= ?`
		args = append(args, f.From)
	}
	if f.To != "" {
		where += ` AND e.entry_date <= ?`
		args = append(args, f.To)
	}
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM journal_entries e`+where, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	rows, err := s.st.DB().Query(`SELECT e.id, e.title, e.body, e.entry_date, e.updated_at FROM journal_entries e`+where+
		` ORDER BY e.entry_date DESC, e.id DESC LIMIT ? OFFSET ?`, append(args, page.PageSize, (page.Page-1)*page.PageSize)...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var sum EntrySummary
		var body string
		if err := rows.Scan(&sum.ID, &sum.Title, &body, &sum.EntryDate, &sum.UpdatedAt); err != nil {
			return page, err
		}
		sum.Excerpt = excerpt(body)
		page.Items = append(page.Items, sum)
		ids = append(ids, sum.ID)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	tags, err := s.tagsFor(ids)
	if err != nil {
		return page, err
	}
	for i := range page.Items {
		page.Items[i].Tags = tags[page.Items[i].ID]
		if page.Items[i].Tags == nil {
			page.Items[i].Tags = []Tag{}
		}
	}
	return page, nil
}
