package hadith

// Collection is one hadith collection (e.g. Sahih al-Bukhari).
type Collection struct {
	ID            string `json:"id"`
	NameBn        string `json:"nameBn"`
	NameAr        string `json:"nameAr"`
	AuthorBn      string `json:"authorBn"`
	DescriptionBn string `json:"descriptionBn"`
	HadithCount   int    `json:"hadithCount"`
	BookCount     int    `json:"bookCount"`
	Bundled       bool   `json:"bundled"`
}

// Book is one chapter/book inside a collection.
type Book struct {
	CollectionID string `json:"collectionId"`
	BookNumber   int    `json:"bookNumber"`
	NameBn       string `json:"nameBn"`
	NameEn       string `json:"nameEn"`
	HadithCount  int    `json:"hadithCount"`
}

// Hadith is one narration with Arabic and Bangla text.
type Hadith struct {
	CollectionID   string `json:"collectionId"`
	CollectionName string `json:"collectionName"`
	HadithNumber   string `json:"hadithNumber"`
	ArabicNumber   string `json:"arabicNumber"`
	BookNumber     int    `json:"bookNumber"`
	BookNameBn     string `json:"bookNameBn"`
	TextAr         string `json:"textAr"`
	TextBn         string `json:"textBn"`
	Grade          string `json:"grade"`
	Reference      string `json:"reference"`
}

// Page is a page of hadiths.
type Page struct {
	Items    []Hadith `json:"items"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}

// Adjacent holds the previous and next hadith numbers in reading order.
type Adjacent struct {
	Prev string `json:"prev"`
	Next string `json:"next"`
}

// SearchHit is one hadith search result.
type SearchHit struct {
	CollectionID   string `json:"collectionId"`
	CollectionName string `json:"collectionName"`
	HadithNumber   string `json:"hadithNumber"`
	BookNumber     int    `json:"bookNumber"`
	Reference      string `json:"reference"`
	TextAr         string `json:"textAr"`
	TextBn         string `json:"textBn"`
	Snippet        string `json:"snippet"`
	Grade          string `json:"grade"`
}

// SearchResult is a page of search hits plus total count.
type SearchResult struct {
	Hits  []SearchHit `json:"hits"`
	Total int         `json:"total"`
}

// Bookmark is a saved hadith.
type Bookmark struct {
	ID             int64  `json:"id"`
	CollectionID   string `json:"collectionId"`
	CollectionName string `json:"collectionName"`
	HadithNumber   string `json:"hadithNumber"`
	BookNumber     int    `json:"bookNumber"`
	BookNameBn     string `json:"bookNameBn"`
	TextAr         string `json:"textAr"`
	TextBn         string `json:"textBn"`
	Reference      string `json:"reference"`
	Note           string `json:"note"`
	CreatedAt      string `json:"createdAt"`
}
