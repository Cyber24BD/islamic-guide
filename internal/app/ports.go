package app

import (
	"fmt"
	"strings"
	"time"

	"islamic-guide/internal/features/calendar"
	"islamic-guide/internal/features/daily"
	"islamic-guide/internal/features/duas"
	"islamic-guide/internal/features/hadith"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/features/prayer"
	"islamic-guide/internal/features/quran"
	"islamic-guide/internal/features/tasbih"
	"islamic-guide/internal/features/worship"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/textnorm"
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

type prayerPort struct {
	svc *prayer.Service
	now func() time.Time
}

func prayerPortTimes(dt prayer.DayTimes) map[string]string {
	return map[string]string{
		"imsak": dt.Imsak, "fajr": dt.Fajr, "sunrise": dt.Sunrise, "dhuhr": dt.Dhuhr,
		"asr": dt.Asr, "sunset": dt.Sunset, "maghrib": dt.Maghrib, "isha": dt.Isha,
		"midnight": dt.Midnight, "firstThird": dt.FirstThird, "lastThird": dt.LastThird,
	}
}

func (p prayerPort) Day(date string) (ports.PrayerTimes, error) {
	dt, err := p.svc.GetTimes(date)
	if err != nil {
		return ports.PrayerTimes{}, err
	}
	out := ports.PrayerTimes{Date: dt.Date, Times: prayerPortTimes(dt)}
	if x, err := p.svc.GetSettings(); err == nil {
		out.Timezone = x.Timezone
		out.CityBn = x.NameBn
	}
	return out, nil
}

func (p prayerPort) Today() (ports.PrayerTimes, error) {
	dt, err := p.svc.GetTimes("")
	if err != nil {
		return ports.PrayerTimes{}, err
	}
	out := ports.PrayerTimes{Date: dt.Date, Times: prayerPortTimes(dt)}
	if x, err := p.svc.GetSettings(); err == nil {
		out.Timezone = x.Timezone
		out.CityBn = x.NameBn
	}
	now := time.Now()
	if p.now != nil {
		now = p.now()
	}
	if np, err := p.svc.GetNextPrayer(now); err == nil {
		out.Next = &ports.NextPrayer{Prayer: np.Prayer, NameBn: np.NameBn, Time: np.Time, RemainingSeconds: np.RemainingSeconds, Tomorrow: np.Tomorrow}
	}
	if q, err := p.svc.GetQibla(); err == nil {
		out.Qibla = q.Bearing
		out.CityBn = q.LocationName
	}
	return out, nil
}

type tasbihPort struct{ svc *tasbih.Service }

func (p tasbihPort) Overview() (ports.TasbihOverview, error) {
	sm, err := p.svc.Summary()
	if err != nil {
		return ports.TasbihOverview{}, err
	}
	out := ports.TasbihOverview{TodayCount: sm.TodayCount, TotalCount: sm.TotalCount}
	if sm.Active != nil {
		out.Active = &ports.TasbihSession{
			PresetID: sm.Active.PresetID, DhikrName: sm.Active.DhikrName,
			Count: sm.Active.Count, Target: sm.Active.Target,
		}
	}
	return out, nil
}

type worshipPort struct{ svc *worship.Service }

func (p worshipPort) Summary(date string) (ports.WorshipSummary, error) {
	sm, err := p.svc.Summary(date)
	if err != nil {
		return ports.WorshipSummary{}, err
	}
	return ports.WorshipSummary{
		FarzDone: sm.FarzDone, FarzTotal: sm.FarzTotal, QazaRemaining: sm.QazaRemaining,
		HabitsDone: sm.HabitsDone, HabitsTotal: sm.HabitsTotal,
	}, nil
}

type dailyPort struct{ svc *daily.Service }

func (p dailyPort) Card(date string) (ports.DailyCard, error) {
	c, err := p.svc.GetByDate(date)
	if err != nil {
		return ports.DailyCard{}, err
	}
	a, h := c.Ayah, c.Hadith
	return ports.DailyCard{
		Date: c.Date,
		Ayah: ports.Ayah{Surah: a.Surah, Ayah: a.Ayah, SurahName: a.SurahName, TextAr: a.TextAr, TextBn: a.TextBn, Reference: a.Reference},
		Hadith: ports.Hadith{
			CollectionID: h.CollectionID, Collection: h.Collection, Number: h.Number,
			Reference: h.Reference, TextAr: h.TextAr, TextBn: h.TextBn, Grade: h.Grade,
		},
		AyahRead: a.Read, HadithRead: h.Read, AyahSaved: a.Saved, HadithSaved: h.Saved,
	}, nil
}

func textMatches(query string, fields ...string) bool {
	nq := textnorm.NormalizeForSearch(query)
	if nq == "" {
		return false
	}
	for _, f := range fields {
		if strings.Contains(textnorm.NormalizeForSearch(f), nq) {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

type quranSearchPort struct{ svc *quran.Service }

func (p quranSearchPort) GlobalSearch(query string, limit int) (ports.SearchGroup, error) {
	g := ports.SearchGroup{Kind: "quran", Label: "কুরআন", Hits: []ports.SearchHit{}}
	res, err := p.svc.Search(query, "", limit, 0)
	if err != nil {
		return g, err
	}
	g.Total = res.Total
	for _, h := range res.Hits {
		if len(g.Hits) >= limit {
			break
		}
		g.Hits = append(g.Hits, ports.SearchHit{
			Kind: "quran", Title: fmt.Sprintf("%s · %d:%d", h.SurahNameBn, h.SurahID, h.Ayah),
			Snippet: firstNonEmpty(h.Snippet, h.TextBn), Ref: fmt.Sprintf("%d:%d", h.SurahID, h.Ayah),
			Route: "quran.reader", Params: map[string]any{"surah": h.SurahID, "ayah": h.Ayah},
		})
	}
	if bms, err := p.svc.ListBookmarks(); err == nil {
		for _, b := range bms {
			if len(g.Hits) >= limit {
				break
			}
			if !textMatches(query, b.SurahNameBn, b.TextBn, b.Note) {
				continue
			}
			g.Hits = append(g.Hits, ports.SearchHit{
				Kind: "quran", Title: fmt.Sprintf("বুকমার্ক · %s %d:%d", b.SurahNameBn, b.SurahID, b.Ayah),
				Snippet: firstNonEmpty(b.Note, b.TextBn), Ref: fmt.Sprintf("%d:%d", b.SurahID, b.Ayah),
				Route: "quran.reader", Params: map[string]any{"surah": b.SurahID, "ayah": b.Ayah},
			})
			g.Total++
		}
	}
	return g, nil
}

type hadithSearchPort struct{ svc *hadith.Service }

func (p hadithSearchPort) GlobalSearch(query string, limit int) (ports.SearchGroup, error) {
	g := ports.SearchGroup{Kind: "hadith", Label: "হাদিস", Hits: []ports.SearchHit{}}
	res, err := p.svc.Search(query, "", limit, 0)
	if err != nil {
		return g, err
	}
	g.Total = res.Total
	for _, h := range res.Hits {
		if len(g.Hits) >= limit {
			break
		}
		title := fmt.Sprintf("%s · %s", h.CollectionName, h.HadithNumber)
		if h.CollectionName == "" {
			title = h.HadithNumber
		}
		g.Hits = append(g.Hits, ports.SearchHit{
			Kind: "hadith", Title: title, Snippet: firstNonEmpty(h.Snippet, h.TextBn), Ref: h.Reference,
			Route: "hadith.reader", Params: map[string]any{"collectionId": h.CollectionID, "number": h.HadithNumber},
		})
	}
	if bms, err := p.svc.ListBookmarks(); err == nil {
		for _, b := range bms {
			if len(g.Hits) >= limit {
				break
			}
			if !textMatches(query, b.CollectionName, b.HadithNumber, b.TextBn, b.Note) {
				continue
			}
			g.Hits = append(g.Hits, ports.SearchHit{
				Kind: "hadith", Title: fmt.Sprintf("বুকমার্ক · %s · %s", b.CollectionName, b.HadithNumber),
				Snippet: firstNonEmpty(b.Note, b.TextBn), Ref: b.Reference,
				Route: "hadith.reader", Params: map[string]any{"collectionId": b.CollectionID, "number": b.HadithNumber},
			})
			g.Total++
		}
	}
	return g, nil
}

type duasSearchPort struct{ svc *duas.Service }

func (p duasSearchPort) GlobalSearch(query string, limit int) (ports.SearchGroup, error) {
	g := ports.SearchGroup{Kind: "duas", Label: "দুআ", Hits: []ports.SearchHit{}}
	res, err := p.svc.Search(query, limit, 0)
	if err != nil {
		return g, err
	}
	g.Total = res.Total
	for _, d := range res.Items {
		if len(g.Hits) >= limit {
			break
		}
		g.Hits = append(g.Hits, ports.SearchHit{
			Kind: "duas", Title: d.TitleBn, Snippet: d.MeaningBn, Ref: d.CategoryTitleBn,
			Route: "duas", Params: map[string]any{"duaId": d.ID, "categoryId": d.CategoryID},
		})
	}
	if bms, err := p.svc.ListBookmarks(); err == nil {
		for _, b := range bms {
			if len(g.Hits) >= limit {
				break
			}
			if !textMatches(query, b.TitleBn, b.MeaningBn) {
				continue
			}
			g.Hits = append(g.Hits, ports.SearchHit{
				Kind: "duas", Title: "বুকমার্ক · " + b.TitleBn, Snippet: b.MeaningBn, Ref: "দুআ",
				Route: "duas", Params: map[string]any{"duaId": b.DuaID},
			})
			g.Total++
		}
	}
	return g, nil
}

type journalSearchPort struct{ svc *journal.Service }

func (p journalSearchPort) GlobalSearch(query string, limit int) (ports.SearchGroup, error) {
	g := ports.SearchGroup{Kind: "journal", Label: "জার্নাল", Hits: []ports.SearchHit{}}
	res, err := p.svc.Search(query, limit, 0)
	if err != nil {
		return g, err
	}
	g.Total = res.Total
	for _, e := range res.Items {
		if len(g.Hits) >= limit {
			break
		}
		g.Hits = append(g.Hits, ports.SearchHit{
			Kind: "journal", Title: e.Title, Snippet: e.Excerpt, Ref: e.EntryDate,
			Route: "journal", Params: map[string]any{"entryId": e.ID},
		})
	}
	return g, nil
}
