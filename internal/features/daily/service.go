// Package daily picks a deterministic ayah and hadith per date and tracks read/saved state.
package daily

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
)

// Service implements daily selection, read state and reminders.
type Service struct {
	st     *store.Store
	bus    *events.Bus
	quran  ports.Quran
	hadith ports.HadithReader
	now    func() time.Time
	mu     sync.Mutex
	fired  map[string]bool
}

// NewService creates the daily service. Readers may be nil in unit tests that only test settings.
func NewService(st *store.Store, bus *events.Bus, quran ports.Quran, hadith ports.HadithReader) *Service {
	return &Service{st: st, bus: bus, quran: quran, hadith: hadith, now: time.Now, fired: map[string]bool{}}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) changed(action string, id int64) {
	if s.bus != nil {
		var ids []int64
		if id > 0 {
			ids = []int64{id}
		}
		s.bus.Emit("islamic-guide:changed", events.ChangedPayload{Module: "daily", Action: action, IDs: ids})
	}
}

func (s *Service) location() *time.Location {
	tz := s.st.GetSettingDefault("timezone", "Asia/Dhaka")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

func (s *Service) today() string {
	loc := s.location()
	return s.now().In(loc).Format("2006-01-02")
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

func validDate(date string) bool {
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

func validKind(kind string) bool { return kind == "ayah" || kind == "hadith" }

type readState struct {
	refID    string
	savedRef string
	readAt   string
	saved    bool
}

func (s *Service) readStates(date string) (map[string]readState, map[string]bool, error) {
	out := map[string]readState{}
	completed := map[string]bool{}
	rows, err := s.st.DB().Query(`SELECT kind, ref_id, saved_ref, read_at, saved FROM daily_reads WHERE date=?`, date)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var st readState
		var saved int
		if err := rows.Scan(&kind, &st.refID, &st.savedRef, &st.readAt, &saved); err != nil {
			return nil, nil, err
		}
		st.saved = saved == 1
		if st.readAt != "" {
			completed[kind] = true
		}
		out[kind] = st
	}
	return out, completed, rows.Err()
}

func applyAyahState(dst *AyahCard, st readState, ref string) {
	dst.Read = st.readAt != "" && (st.refID == "" || st.refID == ref)
	dst.Saved = st.saved && (st.savedRef == ref || (st.savedRef == "" && st.refID == ""))
}

func applyHadithState(dst *HadithCard, st readState, ref string) {
	dst.Read = st.readAt != "" && (st.refID == "" || st.refID == ref)
	dst.Saved = st.saved && (st.savedRef == ref || (st.savedRef == "" && st.refID == ""))
}

// GetByDate returns the daily card for a date (empty = today in the configured timezone).
func (s *Service) GetByDate(date string) (Card, error) {
	if strings.TrimSpace(date) == "" {
		date = s.today()
	}
	if !validDate(date) {
		return Card{}, fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	stored := s.storedItems(date)
	a, aRef, err := s.selectAyah(date, stored["ayah"])
	if err != nil {
		return Card{}, err
	}
	h, hRef, err := s.selectHadith(date, stored["hadith"])
	if err != nil {
		return Card{}, err
	}
	now := s.stamp()
	if _, err := s.st.DB().Exec(`INSERT INTO daily_items(date, kind, ref_id, created_at) VALUES(?,?,?,?)
		ON CONFLICT(date, kind) DO UPDATE SET ref_id=excluded.ref_id`, date, "ayah", aRef, now); err != nil {
		return Card{}, err
	}
	if _, err := s.st.DB().Exec(`INSERT INTO daily_items(date, kind, ref_id, created_at) VALUES(?,?,?,?)
		ON CONFLICT(date, kind) DO UPDATE SET ref_id=excluded.ref_id`, date, "hadith", hRef, now); err != nil {
		return Card{}, err
	}
	states, completed, err := s.readStates(date)
	if err != nil {
		return Card{}, err
	}
	card := Card{
		Date:   date,
		Ayah:   AyahCard{Surah: a.Surah, Ayah: a.Ayah, SurahName: a.SurahName, TextAr: a.TextAr, TextBn: a.TextBn, Reference: a.Reference},
		Hadith: HadithCard{CollectionID: h.CollectionID, Collection: h.Collection, Number: h.Number, Reference: h.Reference, TextAr: h.TextAr, TextBn: h.TextBn, Grade: h.Grade},
	}
	if st, ok := states["ayah"]; ok {
		applyAyahState(&card.Ayah, st, aRef)
	}
	if st, ok := states["hadith"]; ok {
		applyHadithState(&card.Hadith, st, hRef)
	}
	card.BothRead = completed["ayah"] && completed["hadith"]
	return card, nil
}

// Card returns the card for a date (used by aggregate ports).
func (s *Service) Card(date string) (Card, error) { return s.GetByDate(date) }

// GetToday returns today's card.
func (s *Service) GetToday() (Card, error) { return s.GetByDate("") }

func currentRef(kind string, card Card) string {
	if kind == "ayah" {
		return fmt.Sprintf("%d:%d", card.Ayah.Surah, card.Ayah.Ayah)
	}
	return card.Hadith.CollectionID + ":" + card.Hadith.Number
}

// MarkRead marks the current ayah or hadith as read and advances to the next one.
func (s *Service) MarkRead(date, kind string) (Card, error) {
	if !validKind(kind) {
		return Card{}, fmt.Errorf("%w: kind must be ayah or hadith", ErrValidation)
	}
	if strings.TrimSpace(date) == "" {
		date = s.today()
	}
	card, err := s.GetByDate(date)
	if err != nil {
		return Card{}, err
	}
	ref := s.itemRef(date, kind)
	if ref == "" {
		ref = currentRef(kind, card)
	}
	saved := false
	if kind == "ayah" {
		saved = card.Ayah.Saved
	} else {
		saved = card.Hadith.Saved
	}
	savedFlag := 0
	savedRef := ""
	if saved {
		savedFlag = 1
		savedRef = ref
	}
	now := s.stamp()
	if _, err := s.st.DB().Exec(`INSERT INTO daily_reads(date, kind, ref_id, read_at, saved, saved_ref, updated_at) VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(date, kind) DO UPDATE SET ref_id=excluded.ref_id, read_at=excluded.read_at, saved=excluded.saved, saved_ref=excluded.saved_ref, updated_at=excluded.updated_at`,
		date, kind, ref, now, savedFlag, savedRef, now); err != nil {
		return Card{}, err
	}
	if err := s.advanceItem(date, kind); err != nil {
		return Card{}, err
	}
	s.changed("read", 0)
	return s.GetByDate(date)
}

// Next replaces the current ayah or hadith for a date with the next one.
func (s *Service) Next(date, kind string) (Card, error) {
	if !validKind(kind) {
		return Card{}, fmt.Errorf("%w: kind must be ayah or hadith", ErrValidation)
	}
	if strings.TrimSpace(date) == "" {
		date = s.today()
	}
	if _, err := s.GetByDate(date); err != nil {
		return Card{}, err
	}
	if err := s.advanceItem(date, kind); err != nil {
		return Card{}, err
	}
	s.changed("next", 0)
	return s.GetByDate(date)
}

// ToggleSaved flips the saved flag for a date's current ayah or hadith.
func (s *Service) ToggleSaved(date, kind string) (Card, error) {
	if !validKind(kind) {
		return Card{}, fmt.Errorf("%w: kind must be ayah or hadith", ErrValidation)
	}
	if strings.TrimSpace(date) == "" {
		date = s.today()
	}
	card, err := s.GetByDate(date)
	if err != nil {
		return Card{}, err
	}
	ref := s.itemRef(date, kind)
	if ref == "" {
		ref = currentRef(kind, card)
	}
	now := s.stamp()
	if _, err := s.st.DB().Exec(`INSERT INTO daily_reads(date, kind, ref_id, read_at, saved, saved_ref, updated_at) VALUES(?,?,'','',1,?,?)
		ON CONFLICT(date, kind) DO UPDATE SET
			saved = CASE WHEN daily_reads.saved_ref = excluded.saved_ref AND daily_reads.saved = 1 THEN 0 ELSE 1 END,
			saved_ref = CASE WHEN daily_reads.saved_ref = excluded.saved_ref AND daily_reads.saved = 1 THEN '' ELSE excluded.saved_ref END,
			updated_at = excluded.updated_at`,
		date, kind, ref, now); err != nil {
		return Card{}, err
	}
	s.changed("saved", 0)
	return s.GetByDate(date)
}

// History lists read/saved records for dates in [from, to] (newest first).
func (s *Service) History(from, to string) ([]HistoryItem, error) {
	for _, d := range []string{from, to} {
		if d != "" && !validDate(d) {
			return nil, fmt.Errorf("%w: dates must be YYYY-MM-DD", ErrValidation)
		}
	}
	q := `SELECT i.date, i.kind, COALESCE(NULLIF(r.ref_id,''), i.ref_id), COALESCE(r.read_at,''), COALESCE(r.saved,0)
		FROM daily_items i LEFT JOIN daily_reads r ON r.date=i.date AND r.kind=i.kind WHERE 1=1`
	args := []any{}
	if from != "" {
		q += ` AND i.date >= ?`
		args = append(args, from)
	}
	if to != "" {
		q += ` AND i.date <= ?`
		args = append(args, to)
	}
	q += ` ORDER BY i.date DESC, i.kind`
	rows, err := s.st.DB().Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HistoryItem{}
	for rows.Next() {
		var it HistoryItem
		var saved int
		if err := rows.Scan(&it.Date, &it.Kind, &it.RefID, &it.ReadAt, &saved); err != nil {
			return nil, err
		}
		it.Saved = saved == 1
		out = append(out, it)
	}
	return out, rows.Err()
}

// GetReminderSettings returns the daily reminder configuration.
func (s *Service) GetReminderSettings() ReminderSettings {
	enabled := s.st.GetSettingDefault("daily_reminder_enabled", "1") == "1"
	tm := s.st.GetSettingDefault("daily_reminder_time", "08:00")
	return ReminderSettings{Enabled: enabled, Time: tm}
}

// SetReminderSettings saves the daily reminder configuration.
func (s *Service) SetReminderSettings(r ReminderSettings) (ReminderSettings, error) {
	tm := strings.TrimSpace(r.Time)
	if tm == "" {
		tm = "08:00"
	}
	if _, err := time.Parse("15:04", tm); err != nil {
		return ReminderSettings{}, fmt.Errorf("%w: time must be HH:MM", ErrValidation)
	}
	en := "0"
	if r.Enabled {
		en = "1"
	}
	if err := s.st.SetSettings(map[string]string{"daily_reminder_enabled": en, "daily_reminder_time": tm}); err != nil {
		return ReminderSettings{}, err
	}
	s.changed("reminder_settings", 0)
	return s.GetReminderSettings(), nil
}

// EmitDue emits the daily reminder when the configured local time arrives (once per day).
func (s *Service) EmitDue(now time.Time) bool {
	r := s.GetReminderSettings()
	if !r.Enabled {
		return false
	}
	local := now.In(s.location())
	if local.Format("15:04") != r.Time {
		return false
	}
	date := local.Format("2006-01-02")
	key := date + "|" + r.Time
	s.mu.Lock()
	if s.fired[key] {
		s.mu.Unlock()
		return false
	}
	s.fired[key] = true
	s.mu.Unlock()
	if s.bus != nil {
		s.bus.Emit(events.ReminderFired, events.ReminderPayload{
			Module: "daily", EntityID: 0, Title: "আজকের আয়াত ও হাদিস",
			Body: "আজকের নির্বাচিত আয়াত ও হাদিস পড়ে নিন", DueDate: date, DueTime: r.Time,
		})
	}
	return true
}
