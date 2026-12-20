// Package quran owns Quran text, translations, search, bookmarks and reading progress.
package quran

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// ErrNotFound is returned when a surah, ayah, bookmark, reciter or download does not exist.
var ErrNotFound = errors.New("quran: not found")

// Service implements Quran reading, listening, search and bookmark operations.
type Service struct {
	st  *store.Store
	bus *events.Bus

	audioClient *http.Client
	audioMu     sync.Mutex
	nowFn       func() time.Time
}

// NewService creates the Quran service.
func NewService(st *store.Store, bus *events.Bus) *Service {
	return &Service{
		st:          st,
		bus:         bus,
		audioClient: &http.Client{Timeout: audioHTTPTimeout},
	}
}

// Store exposes the database for tests and wiring.
func (s *Service) Store() *store.Store { return s.st }

// SetClock overrides the service clock (used by tracker tests).
func (s *Service) SetClock(fn func() time.Time) { s.nowFn = fn }

func (s *Service) clock() time.Time {
	if s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
}

// ListSurahs returns all 114 surahs in order.
func (s *Service) ListSurahs() ([]Surah, error) {
	rows, err := s.st.DB().Query(`SELECT id, name_ar, name_bn, meaning_bn, revelation, ayah_count FROM surahs ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Surah{}
	for rows.Next() {
		var x Surah
		if err := rows.Scan(&x.ID, &x.NameAr, &x.NameBn, &x.MeaningBn, &x.Revelation, &x.AyahCount); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// ListTranslations returns installed translations, default first.
func (s *Service) ListTranslations() ([]Translation, error) {
	rows, err := s.st.DB().Query(`SELECT translation_id, name_bn, author, language, source, license, is_default
		FROM quran_translation_meta ORDER BY is_default DESC, translation_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Translation{}
	for rows.Next() {
		var t Translation
		var def int
		if err := rows.Scan(&t.ID, &t.NameBn, &t.Author, &t.Language, &t.Source, &t.License, &def); err != nil {
			return nil, err
		}
		t.IsDefault = def == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

// DefaultTranslationID returns the default installed translation id, or the first installed one.
func (s *Service) DefaultTranslationID() string {
	var id string
	err := s.st.DB().QueryRow(`SELECT translation_id FROM quran_translation_meta ORDER BY is_default DESC, translation_id LIMIT 1`).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}

func (s *Service) resolveTranslation(id string) string {
	if id != "" {
		var n int
		_ = s.st.DB().QueryRow(`SELECT COUNT(*) FROM quran_translation_meta WHERE translation_id=?`, id).Scan(&n)
		if n > 0 {
			return id
		}
	}
	return s.DefaultTranslationID()
}

// GetSurah returns one surah with all ayahs and the chosen translation.
func (s *Service) GetSurah(number int, translationID string) (SurahDetail, error) {
	var d SurahDetail
	if number < 1 || number > 114 {
		return d, ErrNotFound
	}
	err := s.st.DB().QueryRow(`SELECT id, name_ar, name_bn, meaning_bn, revelation, ayah_count FROM surahs WHERE id=?`, number).
		Scan(&d.ID, &d.NameAr, &d.NameBn, &d.MeaningBn, &d.Revelation, &d.AyahCount)
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	if err != nil {
		return d, err
	}
	d.TranslationID = s.resolveTranslation(translationID)
	d.Ayahs, err = s.ayahRange(number, d.TranslationID)
	if err != nil {
		return d, err
	}
	return d, nil
}

func (s *Service) ayahRange(surah int, translationID string) ([]Ayah, error) {
	rows, err := s.st.DB().Query(`SELECT a.surah_id, a.ayah, a.text_ar, COALESCE(t.text_bn, '')
		FROM ayahs a LEFT JOIN quran_translations t
		  ON t.translation_id = ? AND t.surah_id = a.surah_id AND t.ayah = a.ayah
		WHERE a.surah_id = ? ORDER BY a.ayah`, translationID, surah)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Ayah{}
	for rows.Next() {
		var a Ayah
		if err := rows.Scan(&a.SurahID, &a.Ayah, &a.TextAr, &a.TextBn); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetAyah returns one verse with its translation.
func (s *Service) GetAyah(surah, ayah int, translationID string) (Ayah, error) {
	var a Ayah
	if surah < 1 || surah > 114 || ayah < 1 {
		return a, ErrNotFound
	}
	tid := s.resolveTranslation(translationID)
	err := s.st.DB().QueryRow(`SELECT a.surah_id, a.ayah, a.text_ar, COALESCE(t.text_bn, '')
		FROM ayahs a LEFT JOIN quran_translations t
		  ON t.translation_id = ? AND t.surah_id = a.surah_id AND t.ayah = a.ayah
		WHERE a.surah_id = ? AND a.ayah = ?`, tid, surah, ayah).
		Scan(&a.SurahID, &a.Ayah, &a.TextAr, &a.TextBn)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

// GetLastRead returns the stored last-read verse (Exists=false when unset).
func (s *Service) GetLastRead() (LastRead, error) {
	var lr LastRead
	err := s.st.DB().QueryRow(`SELECT r.surah_id, r.ayah, r.updated_at, COALESCE(s.name_bn, ''), COALESCE(a.text_ar, ''), COALESCE(t.text_bn, '')
		FROM quran_last_read r
		LEFT JOIN surahs s ON s.id = r.surah_id
		LEFT JOIN ayahs a ON a.surah_id = r.surah_id AND a.ayah = r.ayah
		LEFT JOIN quran_translations t ON t.translation_id = ? AND t.surah_id = r.surah_id AND t.ayah = r.ayah
		WHERE r.id = 1`, s.DefaultTranslationID()).
		Scan(&lr.SurahID, &lr.Ayah, &lr.UpdatedAt, &lr.SurahNameBn, &lr.TextAr, &lr.TextBn)
	if errors.Is(err, sql.ErrNoRows) {
		return lr, nil
	}
	if err != nil {
		return lr, err
	}
	lr.Exists = true
	return lr, nil
}

// SetLastRead records the last-read verse.
func (s *Service) SetLastRead(surah, ayah int) (LastRead, error) {
	if surah < 1 || surah > 114 || ayah < 1 {
		return LastRead{}, fmt.Errorf("invalid verse reference")
	}
	if _, err := s.GetAyah(surah, ayah, ""); err != nil {
		return LastRead{}, err
	}
	now := nowUTC()
	if _, err := s.st.DB().Exec(`INSERT INTO quran_last_read(id, surah_id, ayah, updated_at) VALUES(1,?,?,?)
		ON CONFLICT(id) DO UPDATE SET surah_id=excluded.surah_id, ayah=excluded.ayah, updated_at=excluded.updated_at`, surah, ayah, now); err != nil {
		return LastRead{}, err
	}
	if s.bus != nil {
		s.bus.Changed("quran", "last_read")
	}
	return s.GetLastRead()
}
