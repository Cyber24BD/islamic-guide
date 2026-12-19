package textnorm

import "strings"

// translitPairs maps Arabic letters to a Bangla transliteration hint used for
// bilingual search suggestions (not a scholarly transliteration scheme).
var translitPairs = []struct{ ar, bn string }{
	{"ب", "ব"}, {"ت", "ত"}, {"ث", "স"}, {"ج", "জ"}, {"ح", "হ"}, {"خ", "খ"},
	{"د", "দ"}, {"ذ", "য"}, {"ر", "র"}, {"ز", "য"}, {"س", "স"}, {"ش", "শ"},
	{"ص", "স"}, {"ض", "দ"}, {"ط", "ত"}, {"ظ", "য"}, {"ع", "আ"}, {"غ", "গ"},
	{"ف", "ফ"}, {"ق", "ক"}, {"ك", "ক"}, {"ل", "ল"}, {"م", "ম"},
	{"ن", "ন"}, {"ه", "হ"}, {"و", "ও"}, {"ي", "ই"}, {"ا", "আ"}, {"ة", "আ"},
	{"ء", ""}, {"أ", "আ"}, {"إ", "ই"}, {"آ", "আ"}, {"ى", "ই"}, {"ئ", "ই"},
	{"ؤ", "উ"}, {"٠", "০"}, {"١", "১"}, {"٢", "২"}, {"٣", "৩"}, {"٤", "৪"},
	{"٥", "৫"}, {"٦", "৬"}, {"٧", "৭"}, {"٨", "৮"}, {"٩", "৯"},
}

// Transliterate approximates an Arabic word in Bangla letters for search hints.
// It is intentionally simple and deterministic.
func Transliterate(arabic string) string {
	clean := StripArabic(arabic)
	var b strings.Builder
	for _, r := range clean {
		ch := string(r)
		replaced := false
		for _, p := range translitPairs {
			if p.ar == ch {
				b.WriteString(p.bn)
				replaced = true
				break
			}
		}
		if !replaced {
			b.WriteRune(r)
		}
	}
	return b.String()
}
