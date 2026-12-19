package journal

import "errors"

// ErrNotFound marks a missing journal entry or tag.
var ErrNotFound = errors.New("journal: not found")

// ErrValidation marks invalid input.
var ErrValidation = errors.New("journal: validation error")

// Tag is a journal label.
type Tag struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Count int    `json:"count"`
}

// Entry is a full journal entry with tags.
type Entry struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	EntryDate string `json:"entryDate"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Tags      []Tag  `json:"tags"`
}

// EntryInput is the payload for creating or updating an entry.
type EntryInput struct {
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	EntryDate string   `json:"entryDate"`
	Tags      []string `json:"tags"`
}

// EntrySummary is a compact list row.
type EntrySummary struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Excerpt   string `json:"excerpt"`
	EntryDate string `json:"entryDate"`
	UpdatedAt string `json:"updatedAt"`
	Tags      []Tag  `json:"tags"`
}

// Filter narrows List results.
type Filter struct {
	Tag      string `json:"tag"`
	From     string `json:"from"`
	To       string `json:"to"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

// Page is a paginated list of entry summaries.
type Page struct {
	Items    []EntrySummary `json:"items"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
}
