package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/quran"
)

// QuranService is the Wails-bound facade for the Quran module.
type QuranService struct {
	rt *app.Runtime
}

// NewQuranService creates the Quran facade.
func NewQuranService(rt *app.Runtime) *QuranService { return &QuranService{rt: rt} }

// ListSurahs returns all surahs.
func (s *QuranService) ListSurahs() ([]quran.Surah, error) { return s.rt.Quran.ListSurahs() }

// GetSurah returns one surah with ayahs.
func (s *QuranService) GetSurah(number int, translationID string) (quran.SurahDetail, error) {
	return s.rt.Quran.GetSurah(number, translationID)
}

// GetAyah returns one verse.
func (s *QuranService) GetAyah(surah, ayah int, translationID string) (quran.Ayah, error) {
	return s.rt.Quran.GetAyah(surah, ayah, translationID)
}

// GetSurahInfo returns the advanced introduction/context payload for one surah.
func (s *QuranService) GetSurahInfo(surah int) (quran.SurahInfo, error) {
	return s.rt.Quran.GetSurahInfo(surah)
}

// Search searches the Quran.
func (s *QuranService) Search(query, translationID string, limit, offset int) (quran.SearchResult, error) {
	return s.rt.Quran.Search(query, translationID, limit, offset)
}

// ListTranslations returns installed translations.
func (s *QuranService) ListTranslations() ([]quran.Translation, error) {
	return s.rt.Quran.ListTranslations()
}

// AddBookmark saves a verse bookmark.
func (s *QuranService) AddBookmark(surah, ayah int, note string) (quran.Bookmark, error) {
	return s.rt.Quran.AddBookmark(surah, ayah, note)
}

// DeleteBookmark removes a bookmark.
func (s *QuranService) DeleteBookmark(id int64) error { return s.rt.Quran.DeleteBookmark(id) }

// ListBookmarks lists bookmarks.
func (s *QuranService) ListBookmarks() ([]quran.Bookmark, error) {
	return s.rt.Quran.ListBookmarks()
}

// GetLastRead returns the last-read marker.
func (s *QuranService) GetLastRead() (quran.LastRead, error) { return s.rt.Quran.GetLastRead() }

// SetLastRead updates the last-read marker.
func (s *QuranService) SetLastRead(surah, ayah int) (quran.LastRead, error) {
	return s.rt.Quran.SetLastRead(surah, ayah)
}
