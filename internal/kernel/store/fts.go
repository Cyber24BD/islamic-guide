package store

import (
	"errors"
	"strings"
	"unicode"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// BuildFTSQuery converts plain user text into a safe FTS5 MATCH expression.
// Each token becomes a quoted prefix term, e.g. `রহমত` -> `"রহমত"*`.
// The input must already be normalized by the caller (textnorm).
func BuildFTSQuery(input string) string {
	tokens := strings.Fields(input)
	if len(tokens) == 0 {
		return ""
	}
	parts := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		clean := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
				return r
			}
			return -1
		}, tok)
		if clean == "" {
			continue
		}
		clean = strings.ReplaceAll(clean, `"`, `""`)
		parts = append(parts, `"`+clean+`"*`)
	}
	if len(parts) > 12 {
		parts = parts[:12]
	}
	return strings.Join(parts, " ")
}

// LikePattern escapes %, _ and \ for use with `LIKE ? ESCAPE '\'`.
func LikePattern(input string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(input) + "%"
}
