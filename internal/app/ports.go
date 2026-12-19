package app

import (
	"fmt"

	"islamic-guide/internal/features/calendar"
	"islamic-guide/internal/features/hadith"
	"islamic-guide/internal/features/quran"
	"islamic-guide/internal/kernel/ports"
)

// Port adapters wrap feature services behind kernel/ports interfaces so
// aggregate features (daily, home, search, widgets) never import features.

type quranPort struct{ svc *quran.Service }

func (p quranPort) Ayah(surah, ayah int) (ports.Ayah, error) {
	a, err := p.svc.GetAyah(surah, ayah, "")
	if err != nil {
		return ports.Ayah{}, err
	}
	name := ""
	if surahs, err := p.svc.ListSurahs(); err == nil {
		for _, s := range surahs {
			if s.ID == surah {
				name = s.NameBn
				break
			}
		}
	}
	return ports.Ayah{Surah: a.SurahID, Ayah: a.Ayah, SurahName: name, TextAr: a.TextAr, TextBn: a.TextBn, Reference: fmt.Sprintf("%d:%d", a.SurahID, a.Ayah)}, nil
}

func (p quranPort) LastRead() (ports.Ayah, bool, error) {
	lr, err := p.svc.GetLastRead()
	if err != nil {
		return ports.Ayah{}, false, err
	}
	if !lr.Exists {
		return ports.Ayah{}, false, nil
	}
	return ports.Ayah{Surah: lr.SurahID, Ayah: lr.Ayah, SurahName: lr.SurahNameBn, TextAr: lr.TextAr, TextBn: lr.TextBn, Reference: fmt.Sprintf("%d:%d", lr.SurahID, lr.Ayah)}, true, nil
}

type hadithPort struct{ svc *hadith.Service }

func (p hadithPort) Hadith(collectionID, number string) (ports.Hadith, error) {
	h, err := p.svc.GetHadith(collectionID, number)
	if err != nil {
		return ports.Hadith{}, err
	}
	return ports.Hadith{
		CollectionID: h.CollectionID, Collection: h.CollectionName, Number: h.HadithNumber,
		Reference: h.Reference, TextAr: h.TextAr, TextBn: h.TextBn, Grade: h.Grade,
	}, nil
}

type calendarPort struct{ svc *calendar.Service }

func (p calendarPort) HijriFor(gregorianDate string) (ports.HijriDate, error) {
	res, err := p.svc.ConvertDate(gregorianDate, "gregorian")
	if err != nil {
		return ports.HijriDate{}, err
	}
	return ports.HijriDate{
		Year: res.Hijri.Year, Month: res.Hijri.Month, Day: res.Hijri.Day,
		MonthBn: res.Hijri.MonthBn, WeekdayBn: res.Hijri.WeekdayBn,
		Formatted: res.Hijri.Formatted, Gregorian: res.Gregorian, BanglaDate: res.Bangla.Formatted,
	}, nil
}
