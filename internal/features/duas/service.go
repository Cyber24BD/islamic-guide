// Package duas owns supplications, adhkar categories, bookmarks and daily adhkar progress.
package duas

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// ErrNotFound is returned when a dua or bookmark does not exist.
var ErrNotFound = errors.New("duas: not found")

// Service implements duas operations.
type Service struct {
	st  *store.Store
	bus *events.Bus
}

// NewService creates the duas service.
func NewService(st *store.Store, bus *events.Bus) *Service { return &Service{st: st, bus: bus} }

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

// ListCategories returns all dua categories with counts.
func (s *Service) ListCategories() ([]Category, error) {
	rows, err := s.st.DB().Query(`SELECT c.id, c.slug, c.title_bn, c.description_bn, c.sort_order, c.icon,
		(SELECT COUNT(*) FROM duas d WHERE d.category_id = c.id) FROM dua_categories c ORDER BY c.sort_order, c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.TitleBn, &c.DescriptionBn, &c.SortOrder, &c.Icon, &c.DuaCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out = append(out, s.customCategory())
	return out, nil
}

const duaSelect = `SELECT d.id, d.category_id, COALESCE(c.title_bn, ''), d.title_bn, d.text_ar, d.transliteration_bn,
	d.meaning_bn, d.reference_bn, d.repeat_count, d.is_daily, d.daily_slot, d.sort_order,
	EXISTS(SELECT 1 FROM dua_bookmarks b WHERE b.dua_id = d.id)
	FROM duas d LEFT JOIN dua_categories c ON c.id = d.category_id `

func scanDua(sc interface{ Scan(...any) error }) (Dua, error) {
	var d Dua
	var daily, marked int
	err := sc.Scan(&d.ID, &d.CategoryID, &d.CategoryTitleBn, &d.TitleBn, &d.TextAr, &d.TransliterationBn,
		&d.MeaningBn, &d.ReferenceBn, &d.RepeatCount, &daily, &d.DailySlot, &d.SortOrder, &marked)
	d.IsDaily = daily == 1
	d.Bookmarked = marked == 1
	return d, err
}

// ListDuas returns duas in a category (categoryID 0 returns all, CustomCategoryID the custom ones).
func (s *Service) ListDuas(categoryID int) ([]Dua, error) {
	if categoryID == CustomCategoryID {
		return s.listCustomDuas()
	}
	q := duaSelect
	var args []any
	if categoryID > 0 {
		q += `WHERE d.category_id = ? `
		args = append(args, categoryID)
	}
	q += `ORDER BY d.sort_order, d.id`
	rows, err := s.st.DB().Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Dua{}
	for rows.Next() {
		d, err := scanDua(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if categoryID == 0 {
		custom, err := s.listCustomDuas()
		if err != nil {
			return nil, err
		}
		out = append(custom, out...)
	}
	return out, nil
}

// GetDua returns one dua by id.
func (s *Service) GetDua(id int) (Dua, error) {
	if id >= customDuaBaseID {
		return s.getCustomDua(id)
	}
	d, err := scanDua(s.st.DB().QueryRow(duaSelect+`WHERE d.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

// AddBookmark bookmarks a dua.
func (s *Service) AddBookmark(duaID int) (Bookmark, error) {
	if _, err := s.GetDua(duaID); err != nil {
		return Bookmark{}, err
	}
	now := nowUTC()
	if _, err := s.st.DB().Exec(`INSERT INTO dua_bookmarks(dua_id, created_at) VALUES(?,?)
		ON CONFLICT(dua_id) DO NOTHING`, duaID, now); err != nil {
		return Bookmark{}, err
	}
	if s.bus != nil {
		s.bus.Changed("duas", "bookmark_added", int64(duaID))
	}
	var id int64
	if err := s.st.DB().QueryRow(`SELECT id FROM dua_bookmarks WHERE dua_id=?`, duaID).Scan(&id); err != nil {
		return Bookmark{}, err
	}
	return s.bookmarkByID(id)
}

func (s *Service) bookmarkByID(id int64) (Bookmark, error) {
	var b Bookmark
	err := s.st.DB().QueryRow(`SELECT b.id, b.dua_id, COALESCE(d.title_bn, cd.title_bn, ''), COALESCE(d.text_ar, cd.text_ar, ''), COALESCE(d.meaning_bn, cd.meaning_bn, ''), b.created_at
		FROM dua_bookmarks b LEFT JOIN duas d ON d.id = b.dua_id LEFT JOIN custom_duas cd ON cd.id = b.dua_id WHERE b.id = ?`, id).
		Scan(&b.ID, &b.DuaID, &b.TitleBn, &b.TextAr, &b.MeaningBn, &b.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// ListBookmarks lists saved duas, newest first.
func (s *Service) ListBookmarks() ([]Bookmark, error) {
	rows, err := s.st.DB().Query(`SELECT b.id, b.dua_id, COALESCE(d.title_bn, cd.title_bn, ''), COALESCE(d.text_ar, cd.text_ar, ''), COALESCE(d.meaning_bn, cd.meaning_bn, ''), b.created_at
		FROM dua_bookmarks b LEFT JOIN duas d ON d.id = b.dua_id LEFT JOIN custom_duas cd ON cd.id = b.dua_id ORDER BY b.created_at DESC, b.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bookmark{}
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.DuaID, &b.TitleBn, &b.TextAr, &b.MeaningBn, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBookmark removes a bookmark by id.
func (s *Service) DeleteBookmark(id int64) error {
	res, err := s.st.DB().Exec(`DELETE FROM dua_bookmarks WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if s.bus != nil {
		s.bus.Changed("duas", "bookmark_deleted", id)
	}
	return nil
}

func validDate(date string) bool {
	if len(date) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

// GetDailyAdhkar returns all daily duas with completion state for date (YYYY-MM-DD).
func (s *Service) GetDailyAdhkar(date string) ([]DailyItem, error) {
	if !validDate(date) {
		return nil, errors.New("date must be YYYY-MM-DD")
	}
	rows, err := s.st.DB().Query(`SELECT d.id, d.category_id, COALESCE(c.title_bn, ''), d.title_bn, d.text_ar, d.transliteration_bn,
		d.meaning_bn, d.reference_bn, d.repeat_count, d.is_daily, d.daily_slot, d.sort_order,
		EXISTS(SELECT 1 FROM dua_bookmarks b WHERE b.dua_id = d.id),
		COALESCE((SELECT p.completed FROM adhkar_daily_progress p WHERE p.date = ? AND p.dua_id = d.id), 0)
		FROM duas d LEFT JOIN dua_categories c ON c.id = d.category_id
		WHERE d.is_daily = 1
		ORDER BY CASE d.daily_slot WHEN 'wake' THEN 0 WHEN 'morning' THEN 1 WHEN 'evening' THEN 2 WHEN 'sleep' THEN 3 ELSE 4 END, d.sort_order, d.id`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DailyItem{}
	for rows.Next() {
		var it DailyItem
		var daily, marked, done int
		if err := rows.Scan(&it.ID, &it.CategoryID, &it.CategoryTitleBn, &it.TitleBn, &it.TextAr, &it.TransliterationBn,
			&it.MeaningBn, &it.ReferenceBn, &it.RepeatCount, &daily, &it.DailySlot, &it.SortOrder, &marked, &done); err != nil {
			return nil, err
		}
		it.IsDaily = daily == 1
		it.Bookmarked = marked == 1
		it.Completed = done == 1
		out = append(out, it)
	}
	return out, rows.Err()
}

// GetAdhkarProgress returns completion counts for date.
func (s *Service) GetAdhkarProgress(date string) (AdhkarProgress, error) {
	p := AdhkarProgress{Date: date}
	if !validDate(date) {
		return p, errors.New("date must be YYYY-MM-DD")
	}
	_ = s.st.DB().QueryRow(`SELECT COUNT(*) FROM duas WHERE is_daily = 1`).Scan(&p.Total)
	_ = s.st.DB().QueryRow(`SELECT COUNT(*) FROM adhkar_daily_progress p JOIN duas d ON d.id = p.dua_id WHERE p.date = ? AND p.completed = 1 AND d.is_daily = 1`, date).Scan(&p.Done)
	return p, nil
}

// ToggleAdhkarItem flips the completion state of one daily dua for date.
func (s *Service) ToggleAdhkarItem(date string, duaID int) (bool, error) {
	if !validDate(date) {
		return false, errors.New("date must be YYYY-MM-DD")
	}
	var isDaily int
	err := s.st.DB().QueryRow(`SELECT is_daily FROM duas WHERE id=?`, duaID).Scan(&isDaily)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	if isDaily != 1 {
		return false, errors.New("dua is not part of the daily adhkar")
	}
	var current int
	_ = s.st.DB().QueryRow(`SELECT completed FROM adhkar_daily_progress WHERE date=? AND dua_id=?`, date, duaID).Scan(&current)
	next := 1
	if current == 1 {
		next = 0
	}
	_, err = s.st.DB().Exec(`INSERT INTO adhkar_daily_progress(date, dua_id, completed, updated_at) VALUES(?,?,?,?)
		ON CONFLICT(date, dua_id) DO UPDATE SET completed=excluded.completed, updated_at=excluded.updated_at`, date, duaID, next, nowUTC())
	if err != nil {
		return false, err
	}
	if s.bus != nil {
		s.bus.Changed("duas", "adhkar_toggled", int64(duaID))
	}
	return next == 1, nil
}

// normalizeQuery prepares search text.
func normalizeQuery(q string) string {
	return strings.Join(strings.Fields(q), " ")
}
