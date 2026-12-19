package ports

// Hadith is a narration with its Bangla translation.
type Hadith struct {
	CollectionID string `json:"collectionId"`
	Collection   string `json:"collectionName"`
	Number       string `json:"hadithNumber"`
	Reference    string `json:"reference"`
	TextAr       string `json:"textAr"`
	TextBn       string `json:"textBn"`
	Grade        string `json:"grade"`
}

// HadithReader exposes read-only hadith lookups.
type HadithReader interface {
	Hadith(collectionID, number string) (Hadith, error)
}
