package search

import "islamic-guide/internal/kernel/ports"

// Result is the grouped output of a global search.
type Result struct {
	Query   string              `json:"query"`
	Limit   int                 `json:"limit"`
	Groups  []ports.SearchGroup `json:"groups"`
	Total   int                 `json:"total"`
	Partial bool                `json:"partial"`
}
