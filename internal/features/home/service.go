// Package home is the aggregate Home dashboard feature. It owns no tables and
// reads every card through kernel/ports interfaces provided by the app layer.
package home

import (
	"fmt"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
)

// Deps are the cross-feature ports Home aggregates.
type Deps struct {
	Quran    ports.Quran
	Prayer   ports.Prayer
	Worship  ports.Worship
	Calendar ports.Calendar
	Daily    ports.Daily
}

// Service aggregates Home screen data.
type Service struct {
	st   *store.Store
	bus  *events.Bus
	deps Deps
	now  func() time.Time
}

// NewService creates the Home service.
func NewService(st *store.Store, bus *events.Bus, deps Deps) *Service {
	return &Service{st: st, bus: bus, deps: deps, now: time.Now}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) location() *time.Location {
	tz := "Asia/Dhaka"
	if s.st != nil {
		tz = s.st.GetSettingDefault("timezone", tz)
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

func (s *Service) profileName() string {
	if s.st == nil {
		return ""
	}
	return strings.TrimSpace(s.st.GetSettingDefault("profile_name", ""))
}

func partOfDay(hour int) (key, label string) {
	switch {
	case hour >= 4 && hour < 12:
		return "morning", "সকাল"
	case hour >= 12 && hour < 16:
		return "noon", "দুপুর"
	case hour >= 16 && hour < 18:
		return "afternoon", "বিকাল"
	case hour >= 18 && hour < 20:
		return "evening", "সন্ধ্যা"
	default:
		return "night", "রাত"
	}
}

// Greeting returns the Bangla greeting for the current time of day.
func (s *Service) Greeting() Greeting {
	local := s.now().In(s.location())
	key, label := partOfDay(local.Hour())
	name := s.profileName()
	text := "শুভ " + label
	if name != "" {
		text += ", " + name
	}
	return Greeting{TextBn: text, Name: name, PartOfDay: key}
}

// Dashboard builds the complete Home payload. Individual card failures are
// reported in Warnings instead of failing the whole screen.
func (s *Service) Dashboard() (Dashboard, error) {
	loc := s.location()
	local := s.now().In(loc)
	date := local.Format("2006-01-02")
	out := Dashboard{Date: date, Timezone: loc.String(), Greeting: s.Greeting()}

	if s.deps.Calendar != nil {
		if h, err := s.deps.Calendar.HijriFor(date); err == nil {
			out.Hijri = &h
		} else {
			out.Warnings = append(out.Warnings, "hijri: "+err.Error())
		}
	}
	if s.deps.Prayer != nil {
		if p, err := s.deps.Prayer.Today(); err == nil {
			out.Prayer = &p
		} else {
			out.Warnings = append(out.Warnings, "prayer: "+err.Error())
		}
	}
	if s.deps.Daily != nil {
		if c, err := s.deps.Daily.Card(date); err == nil {
			out.Daily = &c
		} else {
			out.Warnings = append(out.Warnings, "daily: "+err.Error())
		}
	}
	if s.deps.Quran != nil {
		if a, ok, err := s.deps.Quran.LastRead(); err == nil {
			if ok {
				out.LastRead = &a
			}
		} else {
			out.Warnings = append(out.Warnings, "quran: "+err.Error())
		}
	}
	if s.deps.Worship != nil {
		if w, err := s.deps.Worship.Summary(date); err == nil {
			out.Worship = &w
		} else {
			out.Warnings = append(out.Warnings, "worship: "+err.Error())
		}
	}
	return out, nil
}

// SummaryText is a short Bangla description used by tools and diagnostics.
func (d Dashboard) SummaryText() string {
	parts := []string{d.Greeting.TextBn}
	if d.Hijri != nil {
		parts = append(parts, d.Hijri.Formatted)
	}
	if d.Prayer != nil && d.Prayer.Next != nil {
		parts = append(parts, fmt.Sprintf("পরবর্তী নামাজ: %s %s", d.Prayer.Next.NameBn, d.Prayer.Next.Time))
	}
	return strings.Join(parts, " · ")
}
