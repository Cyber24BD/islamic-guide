package ports

// DailyCard is today's ayah + hadith selection with read/saved state.
type DailyCard struct {
	Date        string `json:"date"`
	Ayah        Ayah   `json:"ayah"`
	Hadith      Hadith `json:"hadith"`
	AyahRead    bool   `json:"ayahRead"`
	HadithRead  bool   `json:"hadithRead"`
	AyahSaved   bool   `json:"ayahSaved"`
	HadithSaved bool   `json:"hadithSaved"`
}

// Daily exposes today's card for Home and widgets.
type Daily interface {
	Card(date string) (DailyCard, error)
}
