package quran

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
)

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

// AddBookmark saves or updates a bookmark for a verse.
func (s *Service) AddBookmark(surah, ayah int, note string) (Bookmark, error) {
	if surah < 1 || surah > 114 || ayah < 1 {
		return Bookmark{}, errors.New("invalid verse reference")
	}
	if _, err := s.GetAyah(surah, ayah, ""); err != nil {
		return Bookmark{}, err
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return Bookmark{}, errors.New("bookmark note is too long")
	}
	now := nowUTC()
	if _, err := s.st.DB().Exec(`INSERT INTO quran_bookmarks(surah_id, ayah, note, created_at) VALUES(?,?,?,?)
		ON CONFLICT(surah_id, ayah) DO UPDATE SET note=excluded.note`, surah, ayah, note, now); err != nil {
		return Bookmark{}, err
	}
	var id int64
	if err := s.st.DB().QueryRow(`SELECT id FROM quran_bookmarks WHERE surah_id=? AND ayah=?`, surah, ayah).Scan(&id); err != nil {
		return Bookmark{}, err
	}
	if s.bus != nil {
		s.bus.Changed("quran", "bookmark_added", id)
	}
	return s.getBookmark(id)
}

func (s *Service) getBookmark(id int64) (Bookmark, error) {
	var b Bookmark
	err := s.st.DB().QueryRow(`SELECT b.id, b.surah_id, b.ayah, b.note, b.created_at, COALESCE(s.name_bn, ''), COALESCE(a.text_ar, ''), COALESCE(t.text_bn, '')
		FROM quran_bookmarks b
		LEFT JOIN surahs s ON s.id = b.surah_id
		LEFT JOIN ayahs a ON a.surah_id = b.surah_id AND a.ayah = b.ayah
		LEFT JOIN quran_translations t ON t.translation_id = ? AND t.surah_id = b.surah_id AND t.ayah = b.ayah
		WHERE b.id = ?`, s.DefaultTranslationID(), id).
		Scan(&b.ID, &b.SurahID, &b.Ayah, &b.Note, &b.CreatedAt, &b.SurahNameBn, &b.TextAr, &b.TextBn)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// ListBookmarks returns all Quran bookmarks, newest first.
func (s *Service) ListBookmarks() ([]Bookmark, error) {
	rows, err := s.st.DB().Query(`SELECT b.id, b.surah_id, b.ayah, b.note, b.created_at, COALESCE(s.name_bn, ''), COALESCE(a.text_ar, ''), COALESCE(t.text_bn, '')
		FROM quran_bookmarks b
		LEFT JOIN surahs s ON s.id = b.surah_id
		LEFT JOIN ayahs a ON a.surah_id = b.surah_id AND a.ayah = b.ayah
		LEFT JOIN quran_translations t ON t.translation_id = ? AND t.surah_id = b.surah_id AND t.ayah = b.ayah
		ORDER BY b.created_at DESC, b.id DESC`, s.DefaultTranslationID())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bookmark{}
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.SurahID, &b.Ayah, &b.Note, &b.CreatedAt, &b.SurahNameBn, &b.TextAr, &b.TextBn); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBookmark removes a bookmark by id.
func (s *Service) DeleteBookmark(id int64) error {
	res, err := s.st.DB().Exec(`DELETE FROM quran_bookmarks WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if s.bus != nil {
		s.bus.Changed("quran", "bookmark_deleted", id)
	}
	return nil
}

// TranslationByID returns metadata for one installed translation.
func (s *Service) TranslationByID(id string) (Translation, error) {
	var t Translation
	var def int
	err := s.st.DB().QueryRow(`SELECT translation_id, name_bn, author, language, source, license, is_default FROM quran_translation_meta WHERE translation_id=?`, id).
		Scan(&t.ID, &t.NameBn, &t.Author, &t.Language, &t.Source, &t.License, &def)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	t.IsDefault = def == 1
	return t, err
}

var _ = events.Changed
