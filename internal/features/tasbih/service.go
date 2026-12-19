// Package tasbih owns dhikr presets, persisted counting sessions and summaries.
package tasbih

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// Service implements tasbih operations.
type Service struct {
	st  *store.Store
	bus *events.Bus
	now func() time.Time
}

// NewService creates the tasbih service.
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
		s.bus.Emit("islamic-guide:changed", events.ChangedPayload{Module: "tasbih", Action: action, IDs: ids})
	}
}

// ListPresets returns built-in presets followed by user-created ones.
func (s *Service) ListPresets() ([]Preset, error) {
	rows, err := s.st.DB().Query(`SELECT id, name_bn, target, is_custom, sort_order, created_at FROM tasbih_presets ORDER BY is_custom, sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Preset, 0, 8)
	for rows.Next() {
		var p Preset
		var custom int
		if err := rows.Scan(&p.ID, &p.NameBn, &p.Target, &custom, &p.SortOrder, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.IsCustom = custom == 1
		out = append(out, p)
	}
	return out, rows.Err()
}

// CreatePreset adds a user-defined dhikr preset.
func (s *Service) CreatePreset(nameBn string, target int) (Preset, error) {
	nameBn = strings.TrimSpace(nameBn)
	n := len([]rune(nameBn))
	if n < 1 || n > 80 {
		return Preset{}, errors.New("tasbih: name must be 1-80 characters")
	}
	if target < 1 || target > 10000 {
		return Preset{}, errors.New("tasbih: target must be between 1 and 10000")
	}
	res, err := s.st.DB().Exec(`INSERT INTO tasbih_presets(name_bn, target, is_custom, sort_order, created_at) VALUES(?,?,1,100,?)`,
		nameBn, target, s.stamp())
	if err != nil {
		return Preset{}, err
	}
	id, _ := res.LastInsertId()
	s.changed("created", id)
	return s.getPreset(id)
}

func (s *Service) getPreset(id int64) (Preset, error) {
	var p Preset
	var custom int
	err := s.st.DB().QueryRow(`SELECT id, name_bn, target, is_custom, sort_order, created_at FROM tasbih_presets WHERE id=?`, id).
		Scan(&p.ID, &p.NameBn, &p.Target, &custom, &p.SortOrder, &p.CreatedAt)
	if errors.Is(err, errNoRows) {
		return Preset{}, ErrNotFound
	}
	if err != nil {
		return Preset{}, err
	}
	p.IsCustom = custom == 1
	return p, nil
}

// DeletePreset removes a custom preset. Built-in presets cannot be deleted.
func (s *Service) DeletePreset(id int64) error {
	p, err := s.getPreset(id)
	if err != nil {
		return err
	}
	if !p.IsCustom {
		return ErrBuiltin
	}
	if _, err := s.st.DB().Exec(`DELETE FROM tasbih_presets WHERE id=?`, id); err != nil {
		return err
	}
	s.changed("deleted", id)
	return nil
}

// StartSession begins counting a preset, ending any previous active session.
func (s *Service) StartSession(presetID int64, target int) (Session, error) {
	p, err := s.getPreset(presetID)
	if err != nil {
		return Session{}, err
	}
	if target <= 0 {
		target = p.Target
	}
	if target > 10000 {
		return Session{}, errors.New("tasbih: target must be at most 10000")
	}
	now := s.stamp()
	_, _ = s.st.DB().Exec(`UPDATE tasbih_sessions SET ended_at=?, updated_at=? WHERE ended_at=''`, now, now)
	res, err := s.st.DB().Exec(`INSERT INTO tasbih_sessions(preset_id, dhikr_name, count, target, started_at, updated_at) VALUES(?,?,0,?,?,?)`,
		p.ID, p.NameBn, target, now, now)
	if err != nil {
		return Session{}, err
	}
	id, _ := res.LastInsertId()
	s.changed("started", id)
	return s.GetSession(id)
}

// ActiveSession returns the latest unfinished session, if any.
func (s *Service) ActiveSession() (*Session, error) {
	var id int64
	err := s.st.DB().QueryRow(`SELECT id FROM tasbih_sessions WHERE ended_at='' ORDER BY id DESC LIMIT 1`).Scan(&id)
	if errors.Is(err, errNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sess, err := s.GetSession(id)
	if err != nil {
		return nil, err
	}
	return &sess, nil
}

// GetSession loads a session by id.
func (s *Service) GetSession(id int64) (Session, error) {
	var x Session
	err := s.st.DB().QueryRow(`SELECT id, preset_id, dhikr_name, count, target, started_at, updated_at, ended_at FROM tasbih_sessions WHERE id=?`, id).
		Scan(&x.ID, &x.PresetID, &x.DhikrName, &x.Count, &x.Target, &x.StartedAt, &x.UpdatedAt, &x.EndedAt)
	if errors.Is(err, errNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	x.Completed = x.Count >= x.Target
	x.Active = x.EndedAt == ""
	return x, nil
}

// Count increments the session counter by one (or delta) and persists immediately.
func (s *Service) Count(sessionID int64) (Session, error) {
	return s.CountBy(sessionID, 1)
}

// CountBy increments the session counter by delta and persists immediately.
func (s *Service) CountBy(sessionID int64, delta int) (Session, error) {
	if delta < 1 || delta > 1000 {
		return Session{}, errors.New("tasbih: delta must be 1-1000")
	}
	if sessionID <= 0 {
		active, err := s.ActiveSession()
		if err != nil {
			return Session{}, err
		}
		if active == nil {
			sess, err := s.StartSession(1, 0)
			if err != nil {
				return Session{}, err
			}
			sessionID = sess.ID
		} else {
			sessionID = active.ID
		}
	}
	sess, err := s.GetSession(sessionID)
	if err != nil {
		return Session{}, err
	}
	if sess.Count >= sess.Target {
		return Session{}, errors.New("tasbih: session already completed")
	}
	count := sess.Count + delta
	if count > sess.Target {
		count = sess.Target
	}
	now := s.stamp()
	ended := sess.EndedAt
	if count >= sess.Target {
		ended = now
	}
	if _, err := s.st.DB().Exec(`UPDATE tasbih_sessions SET count=?, updated_at=?, ended_at=? WHERE id=?`, count, now, ended, sessionID); err != nil {
		return Session{}, err
	}
	s.changed("counted", sessionID)
	return s.GetSession(sessionID)
}

// EndSession finishes a session early.
func (s *Service) EndSession(id int64) (Session, error) {
	if _, err := s.GetSession(id); err != nil {
		return Session{}, err
	}
	now := s.stamp()
	if _, err := s.st.DB().Exec(`UPDATE tasbih_sessions SET ended_at=?, updated_at=? WHERE id=? AND ended_at=''`, now, now, id); err != nil {
		return Session{}, err
	}
	s.changed("ended", id)
	return s.GetSession(id)
}

// ResetSession sets a session count back to zero and reopens it.
func (s *Service) ResetSession(id int64) (Session, error) {
	if _, err := s.GetSession(id); err != nil {
		return Session{}, err
	}
	if _, err := s.st.DB().Exec(`UPDATE tasbih_sessions SET count=0, ended_at='', updated_at=? WHERE id=?`, s.stamp(), id); err != nil {
		return Session{}, err
	}
	s.changed("reset", id)
	return s.GetSession(id)
}

// History returns finished sessions, newest first.
func (s *Service) History(limit int) ([]Session, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.st.DB().Query(`SELECT id, preset_id, dhikr_name, count, target, started_at, updated_at, ended_at
		FROM tasbih_sessions WHERE ended_at != '' ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Session, 0, limit)
	for rows.Next() {
		var x Session
		if err := rows.Scan(&x.ID, &x.PresetID, &x.DhikrName, &x.Count, &x.Target, &x.StartedAt, &x.UpdatedAt, &x.EndedAt); err != nil {
			return nil, err
		}
		x.Completed = x.Count >= x.Target
		out = append(out, x)
	}
	return out, rows.Err()
}

// Summary aggregates totals for the session history and today's count.
func (s *Service) Summary() (Summary, error) {
	var sum Summary
	sum.ByDhikr = []DhikrTotal{}
	if err := s.st.DB().QueryRow(`SELECT COALESCE(SUM(count),0), COUNT(*) FROM tasbih_sessions`).Scan(&sum.TotalCount, &sum.TotalSessions); err != nil {
		return sum, err
	}
	now := s.now()
	localStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC().Format(time.RFC3339)
	if err := s.st.DB().QueryRow(`SELECT COALESCE(SUM(count),0) FROM tasbih_sessions WHERE started_at >= ?`, localStart).Scan(&sum.TodayCount); err != nil {
		return sum, err
	}
	active, err := s.ActiveSession()
	if err != nil {
		return sum, err
	}
	sum.Active = active
	rows, err := s.st.DB().Query(`SELECT dhikr_name, SUM(count), COUNT(*) FROM tasbih_sessions GROUP BY dhikr_name ORDER BY SUM(count) DESC LIMIT 20`)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	for rows.Next() {
		var d DhikrTotal
		if err := rows.Scan(&d.DhikrName, &d.Total, &d.Sessions); err != nil {
			return sum, err
		}
		sum.ByDhikr = append(sum.ByDhikr, d)
	}
	return sum, rows.Err()
}

// errNoRows aliases sql.ErrNoRows without importing database/sql in every file.
var errNoRows = sql.ErrNoRows
