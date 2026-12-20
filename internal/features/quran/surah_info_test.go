package quran

import (
	"errors"
	"path/filepath"
	"testing"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

func TestGetSurahInfoDecodesPayload(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	m := NewModule(st, events.NewBus())
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`INSERT INTO surahs(id, name_ar, name_bn, meaning_bn, revelation, ayah_count)
		VALUES(1, 'الفاتحة', 'ফাতিহা', 'সূচনা', 'meccan', 7)`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`INSERT INTO quran_surah_info(surah_id, other_names_bn, revelation_order, pages_bn,
		context_bn, reason_bn, audience_bn, central_theme_bn, topics_json, stories_json, highlights_json, lessons_json,
		note_bn, sajdah_ayah) VALUES(1, 'উম্মুল কুরআন', 5, '১', 'প্রেক্ষাপট', 'কারণ', 'কাদের প্রতি', 'মূল বিষয়',
		'["তাওহিদ","হিদায়াত"]', '["আদম"]', '[{"ayah":"1-4","titleBn":"প্রশংসা","noteBn":"নোট"}]', '["শিক্ষা"]', 'নোট', 0)`); err != nil {
		t.Fatal(err)
	}
	svc := m.Service()
	info, err := svc.GetSurahInfo(1)
	if err != nil {
		t.Fatal(err)
	}
	if info.SurahID != 1 || info.NameBn != "ফাতিহা" || info.NameAr != "الفاتحة" || info.AyahCount != 7 ||
		info.RevelationOrder != 5 || info.OtherNamesBn != "উম্মুল কুরআন" || len(info.Topics) != 2 ||
		len(info.Stories) != 1 || len(info.Highlights) != 1 || info.Highlights[0].Ayah != "1-4" ||
		len(info.Lessons) != 1 || info.NoteBn != "নোট" {
		t.Fatalf("surah info = %+v", info)
	}
	if _, err := svc.GetSurahInfo(0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("surah 0 err = %v", err)
	}
	if _, err := svc.GetSurahInfo(2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing info err = %v", err)
	}
}
