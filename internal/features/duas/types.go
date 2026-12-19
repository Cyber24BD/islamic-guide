package duas

// Category is a group of duas (e.g. morning & evening remembrance).
type Category struct {
	ID            int    `json:"id"`
	Slug          string `json:"slug"`
	TitleBn       string `json:"titleBn"`
	DescriptionBn string `json:"descriptionBn"`
	SortOrder     int    `json:"sortOrder"`
	Icon          string `json:"icon"`
	DuaCount      int    `json:"duaCount"`
}

// Dua is one supplication with Arabic, Bangla transliteration and meaning.
type Dua struct {
	ID                int    `json:"id"`
	CategoryID        int    `json:"categoryId"`
	CategoryTitleBn   string `json:"categoryTitleBn"`
	TitleBn           string `json:"titleBn"`
	TextAr            string `json:"textAr"`
	TransliterationBn string `json:"transliterationBn"`
	MeaningBn         string `json:"meaningBn"`
	ReferenceBn       string `json:"referenceBn"`
	RepeatCount       int    `json:"repeatCount"`
	IsDaily           bool   `json:"isDaily"`
	DailySlot         string `json:"dailySlot"`
	SortOrder         int    `json:"sortOrder"`
	Bookmarked        bool   `json:"bookmarked"`
}

// DailyItem is a daily adhkar entry with the completion state for a date.
type DailyItem struct {
	Dua
	Completed bool `json:"completed"`
}

// AdhkarProgress summarizes one day's daily adhkar completion.
type AdhkarProgress struct {
	Date  string `json:"date"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// Bookmark is a saved dua.
type Bookmark struct {
	ID        int64  `json:"id"`
	DuaID     int    `json:"duaId"`
	TitleBn   string `json:"titleBn"`
	TextAr    string `json:"textAr"`
	MeaningBn string `json:"meaningBn"`
	CreatedAt string `json:"createdAt"`
}

// SearchResult is a page of dua search hits.
type SearchResult struct {
	Items []Dua `json:"items"`
	Total int   `json:"total"`
}
