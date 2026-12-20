package quran

import (
	"database/sql"
	"encoding/json"
	"errors"
)

// GetSurahInfo returns the detailed introduction/context payload for a surah.
func (s *Service) GetSurahInfo(surah int) (SurahInfo, error) {
	if surah < 1 || surah > 114 {
		return SurahInfo{}, ErrNotFound
	}
	var out SurahInfo
	var topicsRaw, storiesRaw, highlightsRaw, lessonsRaw string
	err := s.st.DB().QueryRow(`SELECT i.surah_id, COALESCE(s.name_bn, ''), COALESCE(s.name_ar, ''), COALESCE(s.meaning_bn, ''),
			COALESCE(s.revelation, ''), COALESCE(s.ayah_count, 0),
			i.other_names_bn, i.revelation_order, i.pages_bn, i.context_bn, i.reason_bn, i.audience_bn,
			i.central_theme_bn, i.topics_json, i.stories_json, i.highlights_json, i.lessons_json, i.note_bn, i.sajdah_ayah
		FROM quran_surah_info i
		LEFT JOIN surahs s ON s.id = i.surah_id
		WHERE i.surah_id = ?`, surah).
		Scan(&out.SurahID, &out.NameBn, &out.NameAr, &out.MeaningBn, &out.Revelation, &out.AyahCount,
			&out.OtherNamesBn, &out.RevelationOrder, &out.PagesBn, &out.ContextBn, &out.ReasonBn, &out.AudienceBn,
			&out.CentralThemeBn, &topicsRaw, &storiesRaw, &highlightsRaw, &lessonsRaw, &out.NoteBn, &out.SajdahAyah)
	if errors.Is(err, sql.ErrNoRows) {
		return SurahInfo{}, ErrNotFound
	}
	if err != nil {
		return SurahInfo{}, err
	}
	out.Topics = decodeStringList(topicsRaw)
	out.Stories = decodeStringList(storiesRaw)
	out.Lessons = decodeStringList(lessonsRaw)
	out.Highlights = decodeHighlights(highlightsRaw)
	return out, nil
}

func decodeStringList(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func decodeHighlights(raw string) []SurahHighlight {
	if raw == "" {
		return []SurahHighlight{}
	}
	var out []SurahHighlight
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []SurahHighlight{}
	}
	return out
}
