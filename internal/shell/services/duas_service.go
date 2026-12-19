package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/duas"
)

// DuasService is the Wails-bound facade for the duas module.
type DuasService struct{ rt *app.Runtime }

// NewDuasService creates the duas facade.
func NewDuasService(rt *app.Runtime) *DuasService { return &DuasService{rt: rt} }

// ListCategories returns all dua categories.
func (s *DuasService) ListCategories() ([]duas.Category, error) {
	return s.rt.Duas.ListCategories()
}

// ListDuas returns duas in a category (0 = all).
func (s *DuasService) ListDuas(categoryID int) ([]duas.Dua, error) {
	return s.rt.Duas.ListDuas(categoryID)
}

// GetDua returns one dua.
func (s *DuasService) GetDua(id int) (duas.Dua, error) { return s.rt.Duas.GetDua(id) }

// Search searches duas.
func (s *DuasService) Search(query string, limit, offset int) (duas.SearchResult, error) {
	return s.rt.Duas.Search(query, limit, offset)
}

// AddBookmark bookmarks a dua.
func (s *DuasService) AddBookmark(duaID int) (duas.Bookmark, error) {
	return s.rt.Duas.AddBookmark(duaID)
}

// DeleteBookmark removes a bookmark.
func (s *DuasService) DeleteBookmark(id int64) error { return s.rt.Duas.DeleteBookmark(id) }

// ListBookmarks lists dua bookmarks.
func (s *DuasService) ListBookmarks() ([]duas.Bookmark, error) {
	return s.rt.Duas.ListBookmarks()
}

// GetDailyAdhkar returns daily adhkar for a date.
func (s *DuasService) GetDailyAdhkar(date string) ([]duas.DailyItem, error) {
	return s.rt.Duas.GetDailyAdhkar(date)
}

// GetAdhkarProgress returns progress for a date.
func (s *DuasService) GetAdhkarProgress(date string) (duas.AdhkarProgress, error) {
	return s.rt.Duas.GetAdhkarProgress(date)
}

// ToggleAdhkarItem toggles one daily item.
func (s *DuasService) ToggleAdhkarItem(date string, duaID int) (bool, error) {
	return s.rt.Duas.ToggleAdhkarItem(date, duaID)
}
