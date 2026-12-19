package daily

import (
	"fmt"
	"strconv"
	"strings"
)

// Curated reference pools: only references live here, never scripture text
// (R6 — bulk scripture stays in content packs).

var ayahRefs = []string{
	"2:255", "2:286", "2:152", "2:186", "3:8", "3:139", "3:159", "7:55",
	"8:46", "9:51", "13:28", "14:7", "16:90", "17:80", "18:10", "20:114",
	"24:35", "25:74", "33:41", "39:53", "40:60", "47:7", "57:4", "59:22",
	"64:11", "65:3", "73:8", "76:9", "87:14", "91:9", "92:5", "93:5",
	"94:5", "94:6", "94:7", "1:5", "112:1", "112:2", "113:1", "114:1",
}

var hadithRefs = []string{
	"bukhari:1", "bukhari:8", "bukhari:11", "bukhari:13", "bukhari:16", "bukhari:26",
	"bukhari:35", "bukhari:36", "bukhari:39", "bukhari:45", "bukhari:52", "bukhari:53",
	"bukhari:54", "bukhari:71", "bukhari:79", "bukhari:86", "bukhari:105", "bukhari:108",
	"bukhari:127", "bukhari:131", "bukhari:135", "bukhari:138", "bukhari:141", "bukhari:144",
	"bukhari:145", "bukhari:146", "bukhari:5027", "bukhari:5028", "bukhari:6018", "bukhari:6029",
	"bukhari:6064", "bukhari:6114", "bukhari:6136", "bukhari:6474", "bukhari:6502", "bukhari:6951",
	"bukhari:7152", "bukhari:7405",
}

// AyahPoolSize and HadithPoolSize expose pool lengths for tests and docs.
const (
	AyahPoolSize   = 40
	HadithPoolSize = 38
)

// dayNumber returns whole days since 2000-01-01 for a YYYY-MM-DD date.
func dayNumber(date string) (int, error) {
	parts := strings.Split(date, "-")
	if len(parts) != 3 {
		return 0, fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	y, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	d, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	return daysFromCivil(y, m, d) - daysFromCivil(2000, 1, 1), nil
}

// daysFromCivil converts a Gregorian date to days since 1970-01-01 (Howard Hinnant's algorithm).
func daysFromCivil(y, m, d int) int {
	if m <= 2 {
		y--
	}
	era := y / 400
	if y < 0 {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	mp := (m + 9) % 12
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func pickIndex(date string, poolLen, salt int) (int, error) {
	n, err := dayNumber(date)
	if err != nil {
		return 0, err
	}
	n += salt
	idx := n % poolLen
	if idx < 0 {
		idx += poolLen
	}
	return idx, nil
}

func parseAyahRef(ref string) (surah, ayah int, ok bool) {
	parts := strings.Split(ref, ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	s, err1 := strconv.Atoi(parts[0])
	a, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || s < 1 || a < 1 {
		return 0, 0, false
	}
	return s, a, true
}

func parseHadithRef(ref string) (collection, number string, ok bool) {
	parts := strings.SplitN(ref, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}
