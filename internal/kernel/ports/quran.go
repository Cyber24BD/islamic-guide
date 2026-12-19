// Package ports holds cross-feature interfaces and neutral DTOs. Features depend
// only on this package; internal/app provides adapters that wrap feature services.
package ports

// Ayah is a verse with its Bangla translation, used by aggregate features.
type Ayah struct {
	Surah     int    `json:"surah"`
	Ayah      int    `json:"ayah"`
	SurahName string `json:"surahNameBn"`
	TextAr    string `json:"textAr"`
	TextBn    string `json:"textBn"`
	Reference string `json:"reference"`
}

// Quran exposes the read-only Quran operations needed by other features.
type Quran interface {
	Ayah(surah, ayah int) (Ayah, error)
	LastRead() (Ayah, bool, error)
}
