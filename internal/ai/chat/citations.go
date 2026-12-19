package chat

import (
	"encoding/json"
	"fmt"
	"strings"

	"islamic-guide/internal/kernel/events"
)

// maxCitationsPerTool caps how many citations a single tool result contributes.
const maxCitationsPerTool = 12

// ExtractCitations pulls grounded source references out of structured tool
// results for Quran verses, hadith and duas. Unknown tools return nil.
func ExtractCitations(toolName string, result any) []events.AICitation {
	if result == nil {
		return nil
	}
	data, err := json.Marshal(result)
	if err != nil {
		return nil
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil
	}
	var out []events.AICitation
	switch {
	case strings.HasPrefix(toolName, "quran_"):
		out = quranCitations(v)
	case strings.HasPrefix(toolName, "hadith_"):
		out = hadithCitations(v)
	case strings.HasPrefix(toolName, "duas_"):
		out = duaCitations(v)
	case toolName == "daily_get_today" || toolName == "daily_get_card":
		if m, ok := v.(map[string]any); ok {
			out = append(out, quranCitations(m["ayah"])...)
			out = append(out, hadithCitations(m["hadith"])...)
		}
	}
	if len(out) > maxCitationsPerTool {
		out = out[:maxCitationsPerTool]
	}
	return DedupeCitations(out)
}

func quranCitations(v any) []events.AICitation {
	var out []events.AICitation
	switch node := v.(type) {
	case []any:
		for _, item := range node {
			out = append(out, quranCitations(item)...)
		}
	case map[string]any:
		if hits, ok := node["hits"].([]any); ok {
			for _, h := range hits {
				out = append(out, quranCitations(h)...)
			}
			return out
		}
		if ayahs, ok := node["ayahs"].([]any); ok {
			surah := intOf(node, "id", "surahId", "surah")
			name := strOf(node, "nameBn", "surahNameBn")
			for _, a := range ayahs {
				if m, ok := a.(map[string]any); ok {
					s := surah
					if s == 0 {
						s = intOf(m, "surahId", "surah")
					}
					out = append(out, quranCitation(s, intOf(m, "ayah"), name, strOf(m, "textAr"), firstNonEmpty(strOf(m, "textBn"), strOf(m, "snippet"))))
				}
			}
			return out
		}
		surah := intOf(node, "surahId", "surah")
		ayah := intOf(node, "ayah")
		name := strOf(node, "surahNameBn", "surahName")
		if surah > 0 && ayah > 0 {
			if c := quranCitation(surah, ayah, name, strOf(node, "textAr"), firstNonEmpty(strOf(node, "textBn"), strOf(node, "snippet"))); c.Reference != "" {
				out = append(out, c)
			}
		}
	}
	return out
}

func quranCitation(surah, ayah int, name, textAr, textBn string) events.AICitation {
	if surah <= 0 || ayah <= 0 {
		return events.AICitation{}
	}
	ref := fmt.Sprintf("%d:%d", surah, ayah)
	title := "কুরআন"
	if name != "" {
		title = "সূরা " + name + " · আয়াত " + fmt.Sprint(ayah)
	}
	_ = textAr
	return events.AICitation{
		Kind: "quran", Title: title, Reference: ref, Snippet: truncateRunes(textBn, 240),
		Route: "quran.reader", Params: map[string]any{"surah": surah, "ayah": ayah},
	}
}

func hadithCitations(v any) []events.AICitation {
	var out []events.AICitation
	switch node := v.(type) {
	case []any:
		for _, item := range node {
			out = append(out, hadithCitations(item)...)
		}
	case map[string]any:
		if hits, ok := node["hits"].([]any); ok {
			for _, h := range hits {
				out = append(out, hadithCitations(h)...)
			}
			return out
		}
		if items, ok := node["items"].([]any); ok && strOf(node, "collectionId") == "" {
			for _, h := range items {
				out = append(out, hadithCitations(h)...)
			}
			return out
		}
		col := strOf(node, "collectionId")
		num := firstNonEmpty(strOf(node, "hadithNumber"), strOf(node, "number"))
		if col == "" || num == "" {
			return out
		}
		name := strOf(node, "collectionName")
		ref := strOf(node, "reference")
		if ref == "" {
			ref = strings.TrimSpace(name + " " + num)
		}
		title := ref
		if name != "" {
			title = name + " · হাদিস " + num
		}
		out = append(out, events.AICitation{
			Kind: "hadith", Title: title, Reference: ref,
			Snippet: truncateRunes(firstNonEmpty(strOf(node, "textBn"), strOf(node, "snippet")), 240),
			Route:   "hadith.reader", Params: map[string]any{"collectionId": col, "number": num},
		})
	}
	return out
}

func duaCitations(v any) []events.AICitation {
	var out []events.AICitation
	switch node := v.(type) {
	case []any:
		for _, item := range node {
			out = append(out, duaCitations(item)...)
		}
	case map[string]any:
		for _, key := range []string{"items"} {
			if list, ok := node[key].([]any); ok {
				for _, item := range list {
					out = append(out, duaCitations(item)...)
				}
				return out
			}
		}
		id := intOf(node, "id", "duaId")
		title := firstNonEmpty(strOf(node, "titleBn"), strOf(node, "title"))
		if id <= 0 || title == "" {
			// Skip categories and bookmarks without dua ids.
			return out
		}
		ref := firstNonEmpty(strOf(node, "referenceBn"), fmt.Sprintf("দুআ %d", id))
		out = append(out, events.AICitation{
			Kind: "dua", Title: title, Reference: ref,
			Snippet: truncateRunes(strOf(node, "meaningBn"), 240),
			Route:   "duas", Params: map[string]any{"duaId": id},
		})
	}
	return out
}

// DedupeCitations removes duplicate citations (same kind and reference) while
// preserving order.
func DedupeCitations(in []events.AICitation) []events.AICitation {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]events.AICitation, 0, len(in))
	for _, c := range in {
		if c.Kind == "" || c.Reference == "" {
			continue
		}
		key := c.Kind + "|" + c.Reference
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

// MergeCitations appends fresh citations to an existing list, deduplicated.
func MergeCitations(existing, fresh []events.AICitation) []events.AICitation {
	if len(fresh) == 0 {
		return existing
	}
	all := make([]events.AICitation, 0, len(existing)+len(fresh))
	all = append(all, existing...)
	all = append(all, fresh...)
	return DedupeCitations(all)
}

func strOf(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func intOf(m map[string]any, keys ...string) int {
	for _, k := range keys {
		switch n := m[k].(type) {
		case float64:
			return int(n)
		case int:
			return n
		case int64:
			return int(n)
		case string:
			var v int
			if _, err := fmt.Sscanf(n, "%d", &v); err == nil {
				return v
			}
		}
	}
	return 0
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
