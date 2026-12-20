package quran

// Surah is one chapter of the Quran with Bangla metadata.
type Surah struct {
	ID         int    `json:"id"`
	NameAr     string `json:"nameAr"`
	NameBn     string `json:"nameBn"`
	MeaningBn  string `json:"meaningBn"`
	Revelation string `json:"revelation"`
	AyahCount  int    `json:"ayahCount"`
}

// Translation is one installed or known Quran translation.
type Translation struct {
	ID        string `json:"id"`
	NameBn    string `json:"nameBn"`
	Author    string `json:"author"`
	Language  string `json:"language"`
	Source    string `json:"source"`
	License   string `json:"license"`
	IsDefault bool   `json:"isDefault"`
}

// Ayah is one verse with its optional Bangla translation.
type Ayah struct {
	SurahID int    `json:"surahId"`
	Ayah    int    `json:"ayah"`
	TextAr  string `json:"textAr"`
	TextBn  string `json:"textBn"`
}

// SurahDetail is a surah with its ordered ayahs.
type SurahDetail struct {
	Surah
	TranslationID string `json:"translationId"`
	Ayahs         []Ayah `json:"ayahs"`
}

// SearchHit is one Quran search result.
type SearchHit struct {
	SurahID       int    `json:"surahId"`
	Ayah          int    `json:"ayah"`
	SurahNameBn   string `json:"surahNameBn"`
	TextAr        string `json:"textAr"`
	TextBn        string `json:"textBn"`
	Snippet       string `json:"snippet"`
	TranslationID string `json:"translationId"`
	Matched       string `json:"matched"` // "arabic" or "translation"
}

// SearchResult is a page of search hits plus the total match count.
type SearchResult struct {
	Hits  []SearchHit `json:"hits"`
	Total int         `json:"total"`
}

// Bookmark is a saved Quran verse.
type Bookmark struct {
	ID          int64  `json:"id"`
	SurahID     int    `json:"surahId"`
	Ayah        int    `json:"ayah"`
	SurahNameBn string `json:"surahNameBn"`
	TextAr      string `json:"textAr"`
	TextBn      string `json:"textBn"`
	Note        string `json:"note"`
	CreatedAt   string `json:"createdAt"`
}

// LastRead is the last-read verse marker.
type LastRead struct {
	SurahID     int    `json:"surahId"`
	Ayah        int    `json:"ayah"`
	SurahNameBn string `json:"surahNameBn"`
	TextAr      string `json:"textAr"`
	TextBn      string `json:"textBn"`
	UpdatedAt   string `json:"updatedAt"`
	Exists      bool   `json:"exists"`
}

// SurahAudio is the playable audio source for one surah with the current reciter.
type SurahAudio struct {
	ReciterID   string `json:"reciterId"`
	SurahID     int    `json:"surahId"`
	SurahNameBn string `json:"surahNameBn"`
	SurahNameAr string `json:"surahNameAr"`
	URL         string `json:"url"` // local media URL when cached, else remote stream
	RemoteURL   string `json:"remoteUrl"`
	Downloaded  bool   `json:"downloaded"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// AudioDownload is one cached surah recitation for offline listening.
type AudioDownload struct {
	ReciterID    string `json:"reciterId"`
	SurahID      int    `json:"surahId"`
	SurahNameBn  string `json:"surahNameBn"`
	SizeBytes    int64  `json:"sizeBytes"`
	DownloadedAt string `json:"downloadedAt"`
}

// SurahHighlight is one important ayah or passage of a surah.
type SurahHighlight struct {
	Ayah    string `json:"ayah"`
	TitleBn string `json:"titleBn"`
	NoteBn  string `json:"noteBn"`
}

// SurahInfo is the advanced introduction/context payload for one surah.
type SurahInfo struct {
	SurahID         int              `json:"surahId"`
	NameBn          string           `json:"nameBn"`
	NameAr          string           `json:"nameAr"`
	MeaningBn       string           `json:"meaningBn"`
	Revelation      string           `json:"revelation"` // "meccan" or "medinan"
	AyahCount       int              `json:"ayahCount"`
	OtherNamesBn    string           `json:"otherNamesBn"`
	RevelationOrder int              `json:"revelationOrder"`
	PagesBn         string           `json:"pagesBn"`
	ContextBn       string           `json:"contextBn"`
	ReasonBn        string           `json:"reasonBn"`
	AudienceBn      string           `json:"audienceBn"`
	CentralThemeBn  string           `json:"centralThemeBn"`
	Topics          []string         `json:"topics"`
	Stories         []string         `json:"stories"`
	Highlights      []SurahHighlight `json:"highlights"`
	Lessons         []string         `json:"lessons"`
	NoteBn          string           `json:"noteBn"`
	SajdahAyah      int              `json:"sajdahAyah"`
}
