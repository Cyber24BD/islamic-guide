package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/hadith"
)

// HadithService is the Wails-bound facade for the hadith module.
type HadithService struct{ rt *app.Runtime }

// NewHadithService creates the hadith facade.
func NewHadithService(rt *app.Runtime) *HadithService { return &HadithService{rt: rt} }

// ListCollections returns installed hadith collections.
func (s *HadithService) ListCollections() ([]hadith.Collection, error) {
	return s.rt.Hadith.ListCollections()
}

// ListBooks returns books of a collection.
func (s *HadithService) ListBooks(collectionID string) ([]hadith.Book, error) {
	return s.rt.Hadith.ListBooks(collectionID)
}

// ListHadiths returns a page of hadiths.
func (s *HadithService) ListHadiths(collectionID string, bookNumber, page, pageSize int) (hadith.Page, error) {
	return s.rt.Hadith.ListHadiths(collectionID, bookNumber, page, pageSize)
}

// GetHadith returns one hadith.
func (s *HadithService) GetHadith(collectionID, number string) (hadith.Hadith, error) {
	return s.rt.Hadith.GetHadith(collectionID, number)
}

// GetAdjacent returns the previous and next hadith numbers in reading order.
func (s *HadithService) GetAdjacent(collectionID, number string) (hadith.Adjacent, error) {
	return s.rt.Hadith.GetAdjacent(collectionID, number)
}

// Search searches hadiths.
func (s *HadithService) Search(query, collectionID string, limit, offset int) (hadith.SearchResult, error) {
	return s.rt.Hadith.Search(query, collectionID, limit, offset)
}

// AddBookmark saves a hadith bookmark.
func (s *HadithService) AddBookmark(collectionID, number, note string) (hadith.Bookmark, error) {
	return s.rt.Hadith.AddBookmark(collectionID, number, note)
}

// DeleteBookmark removes a bookmark.
func (s *HadithService) DeleteBookmark(id int64) error { return s.rt.Hadith.DeleteBookmark(id) }

// ListBookmarks lists hadith bookmarks.
func (s *HadithService) ListBookmarks() ([]hadith.Bookmark, error) {
	return s.rt.Hadith.ListBookmarks()
}
