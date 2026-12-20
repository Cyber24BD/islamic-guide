package daily

import (
	"fmt"
	"strings"

	"islamic-guide/internal/kernel/ports"
)

// readAyahRef loads a valid ayah for a reference like "2:255".
func (s *Service) readAyahRef(ref string) (ports.Ayah, bool) {
	if s.quran == nil {
		return ports.Ayah{}, false
	}
	surah, ayah, ok := parseAyahRef(ref)
	if !ok {
		return ports.Ayah{}, false
	}
	a, err := s.quran.Ayah(surah, ayah)
	if err != nil || strings.TrimSpace(a.TextAr) == "" {
		return ports.Ayah{}, false
	}
	a.Reference = fmt.Sprintf("%d:%d", surah, ayah)
	return a, true
}

// readHadithRef loads a valid hadith for a reference like "bukhari:1".
func (s *Service) readHadithRef(ref string) (ports.Hadith, bool) {
	if s.hadith == nil {
		return ports.Hadith{}, false
	}
	col, num, ok := parseHadithRef(ref)
	if !ok {
		return ports.Hadith{}, false
	}
	h, err := s.hadith.Hadith(col, num)
	if err != nil || (strings.TrimSpace(h.TextBn) == "" && strings.TrimSpace(h.TextAr) == "") {
		return ports.Hadith{}, false
	}
	return h, true
}

// selectAyah picks the preferred cached ayah or falls back to the deterministic date pick.
func (s *Service) selectAyah(date, preferred string) (ports.Ayah, string, error) {
	if s.quran == nil {
		return ports.Ayah{}, "", fmt.Errorf("daily: quran reader unavailable")
	}
	if preferred != "" {
		if a, ok := s.readAyahRef(preferred); ok {
			return a, preferred, nil
		}
	}
	idx, err := pickIndex(date, len(ayahRefs), 0)
	if err != nil {
		return ports.Ayah{}, "", err
	}
	for i := 0; i < len(ayahRefs); i++ {
		ref := ayahRefs[(idx+i)%len(ayahRefs)]
		if a, ok := s.readAyahRef(ref); ok {
			return a, ref, nil
		}
	}
	return ports.Ayah{}, "", fmt.Errorf("daily: no ayah available in content")
}

// selectHadith picks the preferred cached hadith or falls back to the deterministic date pick.
func (s *Service) selectHadith(date, preferred string) (ports.Hadith, string, error) {
	if s.hadith == nil {
		return ports.Hadith{}, "", fmt.Errorf("daily: hadith reader unavailable")
	}
	if preferred != "" {
		if h, ok := s.readHadithRef(preferred); ok {
			return h, preferred, nil
		}
	}
	idx, err := pickIndex(date, len(hadithRefs), 11)
	if err != nil {
		return ports.Hadith{}, "", err
	}
	for i := 0; i < len(hadithRefs); i++ {
		ref := hadithRefs[(idx+i)%len(hadithRefs)]
		if h, ok := s.readHadithRef(ref); ok {
			return h, ref, nil
		}
	}
	return ports.Hadith{}, "", fmt.Errorf("daily: no hadith available in content")
}

func inPool(pool []string, ref string) int {
	for i, r := range pool {
		if r == ref {
			return i
		}
	}
	return -1
}

func (s *Service) nextAyahRef(date, current string) (string, error) {
	if s.quran == nil {
		return "", fmt.Errorf("daily: quran reader unavailable")
	}
	start := inPool(ayahRefs, current)
	if start >= 0 {
		start = (start + 1) % len(ayahRefs)
	} else {
		idx, err := pickIndex(date, len(ayahRefs), 0)
		if err != nil {
			return "", err
		}
		start = idx
	}
	for i := 0; i < len(ayahRefs); i++ {
		ref := ayahRefs[(start+i)%len(ayahRefs)]
		if _, ok := s.readAyahRef(ref); ok {
			return ref, nil
		}
	}
	return "", fmt.Errorf("daily: no ayah available in content")
}

func (s *Service) nextHadithRef(date, current string) (string, error) {
	if s.hadith == nil {
		return "", fmt.Errorf("daily: hadith reader unavailable")
	}
	start := inPool(hadithRefs, current)
	if start >= 0 {
		start = (start + 1) % len(hadithRefs)
	} else {
		idx, err := pickIndex(date, len(hadithRefs), 11)
		if err != nil {
			return "", err
		}
		start = idx
	}
	for i := 0; i < len(hadithRefs); i++ {
		ref := hadithRefs[(start+i)%len(hadithRefs)]
		if _, ok := s.readHadithRef(ref); ok {
			return ref, nil
		}
	}
	return "", fmt.Errorf("daily: no hadith available in content")
}

// storedItems returns cached current refs for date keyed by kind.
func (s *Service) storedItems(date string) map[string]string {
	out := map[string]string{}
	rows, err := s.st.DB().Query(`SELECT kind, ref_id FROM daily_items WHERE date=?`, date)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var kind, ref string
		if rows.Scan(&kind, &ref) == nil && ref != "" {
			out[kind] = ref
		}
	}
	return out
}

// itemRef returns the cached current ref for a date and kind.
func (s *Service) itemRef(date, kind string) string {
	var ref string
	_ = s.st.DB().QueryRow(`SELECT ref_id FROM daily_items WHERE date=? AND kind=?`, date, kind).Scan(&ref)
	return ref
}

// advanceItem replaces the current ayah or hadith for a date with the next one.
func (s *Service) advanceItem(date, kind string) error {
	now := s.stamp()
	var ref string
	var err error
	switch kind {
	case "ayah":
		ref, err = s.nextAyahRef(date, s.itemRef(date, "ayah"))
	case "hadith":
		ref, err = s.nextHadithRef(date, s.itemRef(date, "hadith"))
	default:
		return fmt.Errorf("%w: kind must be ayah or hadith", ErrValidation)
	}
	if err != nil {
		return err
	}
	_, err = s.st.DB().Exec(`INSERT INTO daily_items(date, kind, ref_id, created_at) VALUES(?,?,?,?)
		ON CONFLICT(date, kind) DO UPDATE SET ref_id=excluded.ref_id`, date, kind, ref, now)
	return err
}
