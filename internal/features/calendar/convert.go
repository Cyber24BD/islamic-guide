package calendar

import (
	"fmt"
	"sort"
	"time"
)

// Hijri conversion range mirrors the embedded Umm al-Qura month-start table.
const (
	HijriMinYear = hijriMinYear
	HijriMaxYear = hijriMaxYear
	// MinGregorian/MaxGregorian are the inclusive supported Gregorian dates.
	MinGregorian = "1924-08-01"
	MaxGregorian = "2077-11-16"
)

const rjdEpochShift = 40588 // RJD = days since 1970-01-01 + 40588

func gregorianToRJD(y, m, d int) int {
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	return int(t.Unix()/86400) + rjdEpochShift
}

func rjdToTime(rjd int) time.Time {
	return time.Unix(int64(rjd-rjdEpochShift)*86400, 0).UTC()
}

func rjdToCivil(rjd int) (int, int, int) {
	t := rjdToTime(rjd)
	return t.Year(), int(t.Month()), t.Day()
}

func validCivil(y, m, d int) bool {
	if y < 1 || m < 1 || m > 12 || d < 1 {
		return false
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	return t.Year() == y && int(t.Month()) == m && t.Day() == d
}

func hijriFromRJD(rjd int) (Hijri, error) {
	starts := hijriMonthStarts[:]
	if rjd < starts[0] || rjd >= starts[len(starts)-1] {
		return Hijri{}, fmt.Errorf("%w: date is outside the supported Hijri range 1343-1500 AH", ErrValidation)
	}
	idx := sort.SearchInts(starts, rjd+1) - 1
	months := idx + hijriOffset
	year := months/12 + 1
	month := months%12 + 1
	day := rjd - starts[idx] + 1
	return Hijri{Year: year, Month: month, Day: day}, nil
}

func hijriToRJD(h Hijri) (int, error) {
	if h.Year < hijriMinYear || h.Year > hijriMaxYear {
		return 0, fmt.Errorf("%w: Hijri year must be between %d and %d", ErrValidation, hijriMinYear, hijriMaxYear)
	}
	if h.Month < 1 || h.Month > 12 {
		return 0, fmt.Errorf("%w: Hijri month must be between 1 and 12", ErrValidation)
	}
	idx := (h.Year-1)*12 + (h.Month - 1) - hijriOffset
	length := hijriMonthStarts[idx+1] - hijriMonthStarts[idx]
	if h.Day < 1 || h.Day > length {
		return 0, fmt.Errorf("%w: Hijri day must be between 1 and %d for this month", ErrValidation, length)
	}
	return hijriMonthStarts[idx] + h.Day - 1, nil
}

// Hijri is a plain Hijri (year, month, day) triple.
type Hijri struct {
	Year  int
	Month int
	Day   int
}

// GregorianToHijri converts a Gregorian date to the Umm al-Qura Hijri calendar
// without any adjustment.
func GregorianToHijri(y, m, d int) (Hijri, error) {
	if !validCivil(y, m, d) {
		return Hijri{}, fmt.Errorf("%w: invalid Gregorian date %04d-%02d-%02d", ErrValidation, y, m, d)
	}
	return hijriFromRJD(gregorianToRJD(y, m, d))
}

// HijriToGregorian converts a Umm al-Qura Hijri date to a Gregorian date
// without any adjustment.
func HijriToGregorian(h Hijri) (int, int, int, error) {
	rjd, err := hijriToRJD(h)
	if err != nil {
		return 0, 0, 0, err
	}
	y, m, d := rjdToCivil(rjd)
	return y, m, d, nil
}

// HijriMonthLength returns 29 or 30 for a Hijri month.
func HijriMonthLength(year, month int) (int, error) {
	if year < hijriMinYear || year > hijriMaxYear {
		return 0, fmt.Errorf("%w: Hijri year must be between %d and %d", ErrValidation, hijriMinYear, hijriMaxYear)
	}
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("%w: Hijri month must be between 1 and 12", ErrValidation)
	}
	idx := (year-1)*12 + (month - 1) - hijriOffset
	return hijriMonthStarts[idx+1] - hijriMonthStarts[idx], nil
}

// HijriYearLength returns 354 or 355 for a Hijri year.
func HijriYearLength(year int) (int, error) {
	if year < hijriMinYear || year > hijriMaxYear {
		return 0, fmt.Errorf("%w: Hijri year must be between %d and %d", ErrValidation, hijriMinYear, hijriMaxYear)
	}
	idx := (year-1)*12 - hijriOffset
	return hijriMonthStarts[idx+12] - hijriMonthStarts[idx], nil
}
