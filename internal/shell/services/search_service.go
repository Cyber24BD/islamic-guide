package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/search"
)

// SearchService is the Wails-bound facade for global search.
type SearchService struct{ rt *app.Runtime }

// NewSearchService creates the global search facade.
func NewSearchService(rt *app.Runtime) *SearchService { return &SearchService{rt: rt} }

// Global searches Quran, hadith, duas and journal in parallel.
func (s *SearchService) Global(query string, limit int) (search.Result, error) {
	return s.rt.Search.Global(query, limit)
}
