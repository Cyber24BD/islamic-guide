// Package textnorm normalizes Arabic and Bangla text for search and matching.
package textnorm

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// StripArabic removes harakat, Quranic annotation marks, tatweel and normalizes
// alef/yeh/teh-marbuta variants so Arabic search keys match regardless of diacritics.
func StripArabic(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range norm.NFC.String(s) {
		switch {
		case r == 0x0640: // tatweel
			continue
		case r >= 0x064B && r <= 0x065F: // harakat
			continue
		case r == 0x0670: // superscript alef
			continue
		case r >= 0x06D6 && r <= 0x06ED: // Quranic annotation signs
			continue
		case r >= 0x08D3 && r <= 0x08FF: // extended Arabic marks
			continue
		case r == 0x200C || r == 0x200D || r == 0x200E || r == 0x200F: // zero-width / direction marks
			continue
		case r == 0xFEFF:
			continue
		}
		switch r {
		case 0x0622, 0x0623, 0x0625, 0x0671: // آ أ إ ٱ -> ا
			r = 0x0627
		case 0x0649, 0x0626: // ى ئ -> ي
			r = 0x064A
		case 0x0629: // ة -> ه
			r = 0x0647
		case 0x0624: // ؤ -> و
			r = 0x0648
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// StripBangla normalizes Bangla text with NFC and removes zero-width joiners and
// the "khanda ta" / nukta variants that break substring matching.
func StripBangla(s string) string {
	s = norm.NFC.String(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 0x200C, 0x200D, 0xFEFF:
			continue
		case 0x09CE: // ৎ -> ত
			r = 0x09A4
		case 0x09DC: // ড়
			b.WriteString("ড়")
			continue
		case 0x09DD: // ঢ়
			b.WriteString("ঢ়")
			continue
		case 0x09DF: // য়
			b.WriteString("য়")
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// NormalizeBanglaForCompare lowercases nothing (Bangla has no case) and strips
// punctuation and spaces for forgiving comparisons.
func NormalizeBanglaForCompare(s string) string {
	s = StripBangla(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeForSearch picks the right normalization for the script mix of input.
func NormalizeForSearch(s string) string {
	if containsArabic(s) {
		return StripArabic(s)
	}
	return StripBangla(s)
}

func containsArabic(s string) bool {
	for _, r := range s {
		if r >= 0x0600 && r <= 0x06FF {
			return true
		}
	}
	return false
}

// ToBanglaDigits converts Western digits 0-9 to Bangla digits ০-৯.
func ToBanglaDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r + ('০' - '0')
		}
		return r
	}, s)
}

// ToWesternDigits converts Bangla digits ০-৯ to Western digits and leaves other input.
func ToWesternDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '০' && r <= '৯' {
			return r - ('০' - '0')
		}
		return r
	}, s)
}
