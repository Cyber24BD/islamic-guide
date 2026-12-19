package ports

// SearchGroup is one grouped section of global search results.
type SearchGroup struct {
	Kind  string      `json:"kind"`
	Label string      `json:"label"`
	Hits  []SearchHit `json:"hits"`
	Total int         `json:"total"`
}

// SearchHit is one normalized global search result.
type SearchHit struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	Ref     string `json:"ref"`
	// Route and Params describe where to navigate in the UI.
	Route  string         `json:"route"`
	Params map[string]any `json:"params,omitempty"`
}

// Searcher is implemented by features that participate in global search.
type Searcher interface {
	GlobalSearch(query string, limit int) (SearchGroup, error)
}
