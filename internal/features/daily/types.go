package daily

import "errors"

// ErrValidation marks invalid input.
var ErrValidation = errors.New("daily: validation error")

// ErrNotFound marks a missing date/kind record.
var ErrNotFound = errors.New("daily: not found")

// AyahCard is the daily ayah with read/saved state.
type AyahCard struct {
	Surah     int    `json:"surah"`
	Ayah      int    `json:"ayah"`
	SurahName string `json:"surahNameBn"`
	TextAr    string `json:"textAr"`
	TextBn    string `json:"textBn"`
	Reference string `json:"reference"`
	Read      bool   `json:"read"`
	Saved     bool   `json:"saved"`
}

// HadithCard is the daily hadith with read/saved state.
type HadithCard struct {
	CollectionID string `json:"collectionId"`
	Collection   string `json:"collectionName"`
	Number       string `json:"hadithNumber"`
	Reference    string `json:"reference"`
	TextAr       string `json:"textAr"`
	TextBn       string `json:"textBn"`
	Grade        string `json:"grade"`
	Read         bool   `json:"read"`
	Saved        bool   `json:"saved"`
}

// Card is the daily selection for one date.
type Card struct {
	Date     string     `json:"date"`
	Ayah     AyahCard   `json:"ayah"`
	Hadith   HadithCard `json:"hadith"`
	BothRead bool       `json:"bothRead"`
}

// HistoryItem is one read/saved record in the daily archive.
type HistoryItem struct {
	Date   string `json:"date"`
	Kind   string `json:"kind"`
	RefID  string `json:"refId"`
	ReadAt string `json:"readAt"`
	Saved  bool   `json:"saved"`
}

// ReminderSettings controls the daily notification.
type ReminderSettings struct {
	Enabled bool   `json:"enabled"`
	Time    string `json:"time"`
}
