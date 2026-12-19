// Package worship owns the daily ibadah checklist, qaza ledger and habit tracker.
package worship

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// Service implements worship tracker operations.
type Service struct {
	st  *store.Store
	bus *events.Bus
	now func() time.Time
}

// NewService creates the worship service.
func NewService(st *store.Store, bus *events.Bus) *Service {
	return &Service{st: st, bus: bus, now: time.Now}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

func (s *Service) changed(action string, id int64) {
	if s.bus != nil {
		var ids []int64
		if id > 0 {
			ids = []int64{id}
		}
		s.bus.Emit("islamic-guide:changed", events.ChangedPayload{Module: "worship", Action: action, IDs: ids})
	}
}

func (s *Service) today() string { return s.now().Format("2006-01-02") }

func validDate(date string) bool {
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

// normalizeDate returns the given date or today when empty; validates format.
func (s *Service) normalizeDate(date string) (string, error) {
	date = strings.TrimSpace(date)
	if date == "" {
		return s.today(), nil
	}
	if !validDate(date) {
		return "", fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	return date, nil
}

// ListItems returns all active checklist definitions in display order.
func (s *Service) ListItems() ([]Item, error) {
	rows, err := s.st.DB().Query(`SELECT id, key, title_bn, kind, category, sort_order FROM worship_items WHERE active=1 ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Item, 0, 16)
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Key, &it.TitleBn, &it.Kind, &it.Category, &it.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Service) itemExists(id int64) (bool, error) {
	var n int
	err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM worship_items WHERE id=? AND active=1`, id).Scan(&n)
	return n > 0, err
}

// GetDay returns the checklist with statuses for a date (empty = today).
func (s *Service) GetDay(date string) (DayView, error) {
	d, err := s.normalizeDate(date)
	if err != nil {
		return DayView{}, err
	}
	items, err := s.ListItems()
	if err != nil {
		return DayView{}, err
	}
	statuses := map[int64]string{}
	rows, err := s.st.DB().Query(`SELECT item_id, status FROM worship_day_status WHERE date=?`, d)
	if err != nil {
		return DayView{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var st string
		if err := rows.Scan(&id, &st); err != nil {
			return DayView{}, err
		}
		statuses[id] = st
	}
	if err := rows.Err(); err != nil {
		return DayView{}, err
	}
	view := DayView{Date: d, Items: make([]DayItem, 0, len(items))}
	for _, it := range items {
		row := DayItem{Item: it, Status: statuses[it.ID]}
		view.Items = append(view.Items, row)
		view.TotalCount++
		if it.Kind == "farz" {
			view.FarzTotal++
		}
		if row.Status == "done" {
			view.DoneCount++
			if it.Kind == "farz" {
				view.FarzDone++
			}
		}
	}
	if view.TotalCount > 0 {
		view.Percent = round1(float64(view.DoneCount) * 100 / float64(view.TotalCount))
	}
	return view, nil
}

// MarkItem sets a checklist item status for a date: done, missed, or clear.
func (s *Service) MarkItem(date string, itemID int64, status string) (DayView, error) {
	d, err := s.normalizeDate(date)
	if err != nil {
		return DayView{}, err
	}
	ok, err := s.itemExists(itemID)
	if err != nil {
		return DayView{}, err
	}
	if !ok {
		return DayView{}, ErrNotFound
	}
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case "done", "missed":
		if _, err := s.st.DB().Exec(`INSERT INTO worship_day_status(date, item_id, status, updated_at) VALUES(?,?,?,?)
			ON CONFLICT(date, item_id) DO UPDATE SET status=excluded.status, updated_at=excluded.updated_at`,
			d, itemID, status, s.stamp()); err != nil {
			return DayView{}, err
		}
	case "", "clear", "none", "pending":
		if _, err := s.st.DB().Exec(`DELETE FROM worship_day_status WHERE date=? AND item_id=?`, d, itemID); err != nil {
			return DayView{}, err
		}
	default:
		return DayView{}, fmt.Errorf("%w: status must be done, missed or clear", ErrValidation)
	}
	s.changed("marked", itemID)
	return s.GetDay(d)
}

func validateQaza(prayer, kind string, count int) error {
	prayer = strings.ToLower(strings.TrimSpace(prayer))
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "farz"
	}
	valid := false
	for _, p := range prayerList {
		if p == prayer {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("%w: prayer must be fajr, dhuhr, asr, maghrib or isha", ErrValidation)
	}
	if kind != "farz" && kind != "sunnah" && kind != "witr" {
		return fmt.Errorf("%w: kind must be farz, sunnah or witr", ErrValidation)
	}
	if count < 1 || count > 100000 {
		return fmt.Errorf("%w: count must be between 1 and 100000", ErrValidation)
	}
	return nil
}

// AddQaza records qaza prayers owed.
func (s *Service) AddQaza(prayer, kind string, count int, note string) (QazaEntry, error) {
	prayer, kind = strings.ToLower(strings.TrimSpace(prayer)), strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "farz"
	}
	if err := validateQaza(prayer, kind, count); err != nil {
		return QazaEntry{}, err
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return QazaEntry{}, fmt.Errorf("%w: note is too long", ErrValidation)
	}
	now := s.stamp()
	res, err := s.st.DB().Exec(`INSERT INTO qaza_entries(prayer, kind, count, note, created_at, updated_at) VALUES(?,?,?,?,?,?)`,
		prayer, kind, count, note, now, now)
	if err != nil {
		return QazaEntry{}, err
	}
	id, _ := res.LastInsertId()
	s.changed("qaza_added", id)
	return s.getQaza(id)
}

// UpdateQaza changes the count and note of an existing qaza entry.
func (s *Service) UpdateQaza(id int64, count int, note string) (QazaEntry, error) {
	cur, err := s.getQaza(id)
	if err != nil {
		return QazaEntry{}, err
	}
	if err := validateQaza(cur.Prayer, cur.Kind, count); err != nil {
		return QazaEntry{}, err
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return QazaEntry{}, fmt.Errorf("%w: note is too long", ErrValidation)
	}
	if _, err := s.st.DB().Exec(`UPDATE qaza_entries SET count=?, note=?, updated_at=? WHERE id=?`, count, note, s.stamp(), id); err != nil {
		return QazaEntry{}, err
	}
	s.changed("qaza_updated", id)
	return s.getQaza(id)
}

// DeleteQaza removes a qaza entry.
func (s *Service) DeleteQaza(id int64) error {
	res, err := s.st.DB().Exec(`DELETE FROM qaza_entries WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	s.changed("qaza_deleted", id)
	return nil
}

func (s *Service) getQaza(id int64) (QazaEntry, error) {
	var e QazaEntry
	err := s.st.DB().QueryRow(`SELECT id, prayer, kind, count, note, created_at, updated_at FROM qaza_entries WHERE id=?`, id).
		Scan(&e.ID, &e.Prayer, &e.Kind, &e.Count, &e.Note, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return QazaEntry{}, ErrNotFound
	}
	return e, err
}

// MarkQazaMadeUp records that some owed prayers were made up on a date.
func (s *Service) MarkQazaMadeUp(date, prayer, kind string, count int) (QazaMakeup, error) {
	d, err := s.normalizeDate(date)
	if err != nil {
		return QazaMakeup{}, err
	}
	prayer = strings.ToLower(strings.TrimSpace(prayer))
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "farz"
	}
	if err := validateQaza(prayer, kind, count); err != nil {
		return QazaMakeup{}, err
	}
	now := s.stamp()
	res, err := s.st.DB().Exec(`INSERT INTO qaza_makeups(date, prayer, kind, count, created_at) VALUES(?,?,?,?,?)`,
		d, prayer, kind, count, now)
	if err != nil {
		return QazaMakeup{}, err
	}
	id, _ := res.LastInsertId()
	s.changed("qaza_madeup", id)
	return QazaMakeup{ID: id, Date: d, Prayer: prayer, Kind: kind, Count: count, CreatedAt: now}, nil
}

func qazaLabel(prayer, kind string) string {
	if kind == "witr" {
		return "বিতর"
	}
	name := prayerNameBn[prayer]
	if kind == "sunnah" {
		return name + " সুন্নত"
	}
	return name
}

// GetQazaSummary computes remaining and completed qaza counts from the ledger.
func (s *Service) GetQazaSummary() (QazaSummary, error) {
	sum := QazaSummary{Rows: []QazaRow{}, Entries: []QazaEntry{}, Makeups: []QazaMakeup{}}
	type key struct{ prayer, kind string }
	totals := map[key]int{}
	madeUps := map[key]int{}
	entries, err := s.listQazaEntries()
	if err != nil {
		return sum, err
	}
	sum.Entries = entries
	for _, e := range entries {
		totals[key{e.Prayer, e.Kind}] += e.Count
	}
	rows, err := s.st.DB().Query(`SELECT id, date, prayer, kind, count, created_at FROM qaza_makeups ORDER BY id DESC`)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	for rows.Next() {
		var m QazaMakeup
		if err := rows.Scan(&m.ID, &m.Date, &m.Prayer, &m.Kind, &m.Count, &m.CreatedAt); err != nil {
			return sum, err
		}
		sum.Makeups = append(sum.Makeups, m)
		madeUps[key{m.Prayer, m.Kind}] += m.Count
	}
	if err := rows.Err(); err != nil {
		return sum, err
	}
	var order []key
	for _, p := range prayerList {
		for _, k := range []string{"farz", "sunnah", "witr"} {
			if k == "witr" && p != "isha" {
				continue
			}
			order = append(order, key{p, k})
		}
	}
	for _, k := range order {
		total, made := totals[k], madeUps[k]
		if total == 0 && made == 0 {
			continue
		}
		remaining := total - made
		if remaining < 0 {
			remaining = 0
		}
		sum.Rows = append(sum.Rows, QazaRow{
			Prayer: k.prayer, PrayerBn: qazaLabel(k.prayer, k.kind), Kind: k.kind,
			Total: total, MadeUp: made, Remaining: remaining,
		})
		sum.TotalRemaining += remaining
	}
	return sum, nil
}

func (s *Service) listQazaEntries() ([]QazaEntry, error) {
	rows, err := s.st.DB().Query(`SELECT id, prayer, kind, count, note, created_at, updated_at FROM qaza_entries ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QazaEntry{}
	for rows.Next() {
		var e QazaEntry
		if err := rows.Scan(&e.ID, &e.Prayer, &e.Kind, &e.Count, &e.Note, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Summary aggregates checklist, qaza and habit progress for a date.
func (s *Service) Summary(date string) (Summary, error) {
	day, err := s.GetDay(date)
	if err != nil {
		return Summary{}, err
	}
	qz, err := s.GetQazaSummary()
	if err != nil {
		return Summary{}, err
	}
	habits, err := s.ListHabits(false)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{
		Date: day.Date, FarzDone: day.FarzDone, FarzTotal: day.FarzTotal,
		DoneCount: day.DoneCount, TotalCount: day.TotalCount, Percent: day.Percent,
		QazaRemaining: qz.TotalRemaining, Habits: make([]HabitProgress, 0, len(habits)),
	}
	for _, h := range habits {
		progress, err := s.habitProgress(h, day.Date)
		if err != nil {
			return sum, err
		}
		sum.Habits = append(sum.Habits, progress)
		sum.HabitsTotal++
		if progress.Done {
			sum.HabitsDone++
		}
	}
	return sum, nil
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
