package calendar

import (
	"fmt"
	"time"

	"islamic-guide/internal/kernel/textnorm"
)

var hijriMonthNamesBn = [12]string{
	"মুহাররম", "সফর", "রবিউল আউয়াল", "রবিউস সানি", "জমাদিউল আউয়াল", "জমাদিউস সানি",
	"রজব", "শাবান", "রমজান", "শাওয়াল", "জিলকদ", "জিলহজ্জ",
}

var gregorianMonthNamesBn = [12]string{
	"জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন",
	"জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর",
}

var banglaMonthNames = [12]string{
	"বৈশাখ", "জ্যৈষ্ঠ", "আষাঢ়", "শ্রাবণ", "ভাদ্র", "আশ্বিন",
	"কার্তিক", "অগ্রহায়ণ", "পৌষ", "মাঘ", "ফাল্গুন", "চৈত্র",
}

var weekdayNamesBn = [7]string{
	"রবিবার", "সোমবার", "মঙ্গলবার", "বুধবার", "বৃহস্পতিবার", "শুক্রবার", "শনিবার",
}

// HijriMonthNameBn returns the Bangla name of a Hijri month (1-12).
func HijriMonthNameBn(month int) string {
	if month < 1 || month > 12 {
		return ""
	}
	return hijriMonthNamesBn[month-1]
}

// GregorianMonthNameBn returns the Bangla name of a Gregorian month (1-12).
func GregorianMonthNameBn(month int) string {
	if month < 1 || month > 12 {
		return ""
	}
	return gregorianMonthNamesBn[month-1]
}

// BanglaMonthName returns the Bangla calendar month name (1-12).
func BanglaMonthName(month int) string {
	if month < 1 || month > 12 {
		return ""
	}
	return banglaMonthNames[month-1]
}

// WeekdayBn returns the Bangla weekday name for a time (0 = Sunday).
func WeekdayBn(t time.Time) string { return weekdayNamesBn[int(t.Weekday())] }

// Bangla is a plain Bangla calendar date (বঙ্গাব্দ).
type Bangla struct {
	Year  int
	Month int
	Day   int
}

func isLeapYear(y int) bool {
	return (y%4 == 0 && y%100 != 0) || y%400 == 0
}

// banglaYearLength returns the length of a Bangla year under the 2019 revised
// rules: Boishakh-Bhadro 31 days, Ashwin-Magh 30 days, Falgun 30 or 31, Choitro
// 30 days; Falgun has 31 days when the following Gregorian year (the year in
// which Falgun falls) is a leap year, keeping Boishakh 1 on April 14.
func banglaYearLength(banglaYear int) int {
	startGregorian := banglaYear + 593
	if isLeapYear(startGregorian + 1) {
		return 366
	}
	return 365
}

func banglaMonthLength(banglaYear, month int) int {
	if month <= 5 {
		return 31
	}
	if month == 11 {
		if banglaYearLength(banglaYear) == 366 {
			return 31
		}
		return 30
	}
	return 30
}

// GregorianToBangla converts a Gregorian date to the revised Bangla calendar.
func GregorianToBangla(y, m, d int) (Bangla, error) {
	if !validCivil(y, m, d) {
		return Bangla{}, fmt.Errorf("%w: invalid Gregorian date %04d-%02d-%02d", ErrValidation, y, m, d)
	}
	g := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	startYear := y
	if m < 4 || (m == 4 && d < 14) {
		startYear = y - 1
	}
	start := time.Date(startYear, time.April, 14, 0, 0, 0, 0, time.UTC)
	offset := int(g.Sub(start).Hours() / 24)
	banglaYear := startYear - 593
	month := 1
	for month < 12 {
		l := banglaMonthLength(banglaYear, month)
		if offset < l {
			break
		}
		offset -= l
		month++
	}
	return Bangla{Year: banglaYear, Month: month, Day: offset + 1}, nil
}

// BanglaToGregorian converts a revised Bangla calendar date to Gregorian.
func BanglaToGregorian(year, month, day int) (int, int, int, error) {
	if year < 1300 || year > 1600 {
		return 0, 0, 0, fmt.Errorf("%w: Bangla year is out of range", ErrValidation)
	}
	if month < 1 || month > 12 {
		return 0, 0, 0, fmt.Errorf("%w: Bangla month must be between 1 and 12", ErrValidation)
	}
	if day < 1 || day > banglaMonthLength(year, month) {
		return 0, 0, 0, fmt.Errorf("%w: invalid Bangla day for this month", ErrValidation)
	}
	offset := day - 1
	for m := 1; m < month; m++ {
		offset += banglaMonthLength(year, m)
	}
	start := time.Date(year+593, time.April, 14, 0, 0, 0, 0, time.UTC)
	g := start.AddDate(0, 0, offset)
	return g.Year(), int(g.Month()), g.Day(), nil
}

// FormatHijriBn formats a Hijri date in Bangla, e.g. "২০ রমজান, ১৪৪৭ হিজরি".
func FormatHijriBn(year, month, day int) string {
	s := fmt.Sprintf("%d %s, %d হিজরি", day, HijriMonthNameBn(month), year)
	return textnorm.ToBanglaDigits(s)
}

// FormatBanglaDateBn formats a Bangla date in Bangla digits, e.g. "৫ পৌষ, ১৪৩৩ বঙ্গাব্দ".
func FormatBanglaDateBn(b Bangla) string {
	s := fmt.Sprintf("%d %s, %d বঙ্গাব্দ", b.Day, BanglaMonthName(b.Month), b.Year)
	return textnorm.ToBanglaDigits(s)
}
