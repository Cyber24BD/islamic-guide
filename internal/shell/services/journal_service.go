package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/journal"
)

// JournalService is the Wails-bound facade for the journal module.
type JournalService struct{ rt *app.Runtime }

// NewJournalService creates the journal facade.
func NewJournalService(rt *app.Runtime) *JournalService { return &JournalService{rt: rt} }

// List lists journal entries with filters and paging.
func (s *JournalService) List(f journal.Filter) (journal.Page, error) { return s.rt.Journal.List(f) }

// Get returns one journal entry.
func (s *JournalService) Get(id int64) (journal.Entry, error) { return s.rt.Journal.Get(id) }

// Create creates a journal entry.
func (s *JournalService) Create(in journal.EntryInput) (journal.Entry, error) {
	return s.rt.Journal.Create(in)
}

// Update updates a journal entry.
func (s *JournalService) Update(id int64, in journal.EntryInput) (journal.Entry, error) {
	return s.rt.Journal.Update(id, in)
}

// Delete deletes a journal entry.
func (s *JournalService) Delete(id int64) error { return s.rt.Journal.Delete(id) }

// Search searches journal entries.
func (s *JournalService) Search(query string, limit, offset int) (journal.SearchResult, error) {
	return s.rt.Journal.Search(query, limit, offset)
}

// ListTags lists journal tags with usage counts.
func (s *JournalService) ListTags() ([]journal.Tag, error) { return s.rt.Journal.ListTags() }
