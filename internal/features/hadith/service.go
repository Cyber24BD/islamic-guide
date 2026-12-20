// Package hadith owns hadith collections, books, narrations, search and bookmarks.
package hadith

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// ErrNotFound is returned when a record does not exist.
var ErrNotFound = errors.New("hadith: not found")

// Service implements hadith operations.
type Service struct {
	st  *store.Store
	bus *events.Bus
}

// NewService creates the hadith service.
func NewService(st *store.Store, bus *events.Bus) *Service { return &Service{st: st, bus: bus} }

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

// ListCollections returns installed hadith collections.
func (s *Service) ListCollections() ([]Collection, error) {
	rows, err := s.st.DB().Query(`SELECT id, name_bn, name_ar, author_bn, description_bn, hadith_count, book_count FROM hadith_collections ORDER BY
		CASE id WHEN 'bukhari' THEN 0 WHEN 'muslim' THEN 1 WHEN 'abudawud' THEN 2 WHEN 'tirmidhi' THEN 3
			WHEN 'nasai' THEN 4 WHEN 'ibnmajah' THEN 5 WHEN 'malik' THEN 6 WHEN 'nawawi' THEN 7 ELSE 9 END, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Collection{}
	for rows.Next() {
		var c Collection
		if err := rows.Scan(&c.ID, &c.NameBn, &c.NameAr, &c.AuthorBn, &c.DescriptionBn, &c.HadithCount, &c.BookCount); err != nil {
			return nil, err
		}
		c.Bundled = c.ID == "bukhari"
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListBooks returns the books of a collection with hadith counts.
func (s *Service) ListBooks(collectionID string) ([]Book, error) {
	rows, err := s.st.DB().Query(`SELECT b.collection_id, b.book_number, b.name_bn, b.name_en,
		(SELECT COUNT(*) FROM hadiths h WHERE h.collection_id = b.collection_id AND h.book_number = b.book_number) AS cnt
		FROM hadith_books b WHERE b.collection_id = ? ORDER BY b.book_number`, collectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Book{}
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.CollectionID, &b.BookNumber, &b.NameBn, &b.NameEn, &b.HadithCount); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// ListHadiths returns a page of hadiths for a collection, optionally restricted to one book.
func (s *Service) ListHadiths(collectionID string, bookNumber, page, pageSize int) (Page, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	where := `h.collection_id = ?`
	args := []any{collectionID}
	if bookNumber > 0 {
		where += ` AND h.book_number = ?`
		args = append(args, bookNumber)
	}
	var total int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths h WHERE `+where, args...).Scan(&total); err != nil {
		return Page{}, err
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.st.DB().Query(`SELECT h.collection_id, COALESCE(c.name_bn, ''), h.hadith_number, h.arabic_number, h.book_number,
		COALESCE(b.name_bn, ''), h.text_ar, h.text_bn, h.grade, h.reference
		FROM hadiths h
		LEFT JOIN hadith_collections c ON c.id = h.collection_id
		LEFT JOIN hadith_books b ON b.collection_id = h.collection_id AND b.book_number = h.book_number
		WHERE `+where+`
		ORDER BY h.book_number, CAST(h.hadith_number AS REAL), h.hadith_number
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	items := []Hadith{}
	for rows.Next() {
		var h Hadith
		if err := rows.Scan(&h.CollectionID, &h.CollectionName, &h.HadithNumber, &h.ArabicNumber, &h.BookNumber,
			&h.BookNameBn, &h.TextAr, &h.TextBn, &h.Grade, &h.Reference); err != nil {
			return Page{}, err
		}
		items = append(items, h)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	return Page{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetHadith returns one narration by collection id and hadith number.
func (s *Service) GetHadith(collectionID, number string) (Hadith, error) {
	var h Hadith
	number = strings.TrimSpace(number)
	err := s.st.DB().QueryRow(`SELECT h.collection_id, COALESCE(c.name_bn, ''), h.hadith_number, h.arabic_number, h.book_number,
		COALESCE(b.name_bn, ''), h.text_ar, h.text_bn, h.grade, h.reference
		FROM hadiths h
		LEFT JOIN hadith_collections c ON c.id = h.collection_id
		LEFT JOIN hadith_books b ON b.collection_id = h.collection_id AND b.book_number = h.book_number
		WHERE h.collection_id = ? AND h.hadith_number = ?`, collectionID, number).
		Scan(&h.CollectionID, &h.CollectionName, &h.HadithNumber, &h.ArabicNumber, &h.BookNumber,
			&h.BookNameBn, &h.TextAr, &h.TextBn, &h.Grade, &h.Reference)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	return h, err
}

// AddBookmark saves or updates a hadith bookmark.
func (s *Service) AddBookmark(collectionID, number, note string) (Bookmark, error) {
	if _, err := s.GetHadith(collectionID, number); err != nil {
		return Bookmark{}, err
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return Bookmark{}, errors.New("bookmark note is too long")
	}
	now := nowUTC()
	if _, err := s.st.DB().Exec(`INSERT INTO hadith_bookmarks(collection_id, hadith_number, note, created_at) VALUES(?,?,?,?)
		ON CONFLICT(collection_id, hadith_number) DO UPDATE SET note=excluded.note`, collectionID, number, note, now); err != nil {
		return Bookmark{}, err
	}
	var id int64
	if err := s.st.DB().QueryRow(`SELECT id FROM hadith_bookmarks WHERE collection_id=? AND hadith_number=?`, collectionID, number).Scan(&id); err != nil {
		return Bookmark{}, err
	}
	if s.bus != nil {
		s.bus.Changed("hadith", "bookmark_added", id)
	}
	return s.getBookmark(id)
}

func (s *Service) getBookmark(id int64) (Bookmark, error) {
	rows, err := s.queryBookmarks(`WHERE b.id = ?`, id)
	if err != nil {
		return Bookmark{}, err
	}
	if len(rows) == 0 {
		return Bookmark{}, ErrNotFound
	}
	return rows[0], nil
}

// ListBookmarks returns all hadith bookmarks, newest first.
func (s *Service) ListBookmarks() ([]Bookmark, error) {
	return s.queryBookmarks(`ORDER BY b.created_at DESC, b.id DESC`)
}

func (s *Service) queryBookmarks(clause string, args ...any) ([]Bookmark, error) {
	rows, err := s.st.DB().Query(`SELECT b.id, b.collection_id, COALESCE(c.name_bn, ''), b.hadith_number, COALESCE(h.book_number, 0),
		COALESCE(bk.name_bn, ''), COALESCE(h.text_ar, ''), COALESCE(h.text_bn, ''), COALESCE(h.reference, ''), b.note, b.created_at
		FROM hadith_bookmarks b
		LEFT JOIN hadith_collections c ON c.id = b.collection_id
		LEFT JOIN hadiths h ON h.collection_id = b.collection_id AND h.hadith_number = b.hadith_number
		LEFT JOIN hadith_books bk ON bk.collection_id = h.collection_id AND bk.book_number = h.book_number
		`+clause, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bookmark{}
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.CollectionID, &b.CollectionName, &b.HadithNumber, &b.BookNumber,
			&b.BookNameBn, &b.TextAr, &b.TextBn, &b.Reference, &b.Note, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBookmark removes a bookmark by id.
func (s *Service) DeleteBookmark(id int64) error {
	res, err := s.st.DB().Exec(`DELETE FROM hadith_bookmarks WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if s.bus != nil {
		s.bus.Changed("hadith", "bookmark_deleted", id)
	}
	return nil
}
