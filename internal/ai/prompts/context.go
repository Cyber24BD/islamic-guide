package prompts

import (
	"time"

	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
)

// Builder assembles prompt context from the store, clock and calendar port.
type Builder struct {
	st       *store.Store
	calendar ports.Calendar
	now      func() time.Time
}

// NewBuilder creates a prompt context builder.
func NewBuilder(st *store.Store, cal ports.Calendar, now func() time.Time) *Builder {
	if now == nil {
		now = time.Now
	}
	return &Builder{st: st, calendar: cal, now: now}
}

// SetClock overrides the clock for tests.
func (b *Builder) SetClock(fn func() time.Time) {
	if fn != nil {
		b.now = fn
	}
}

// System builds the full Bangla system prompt for a screen context string.
func (b *Builder) System(screenContext string) string {
	tz := "Asia/Dhaka"
	userName := ""
	if b.st != nil {
		tz = b.st.GetSettingDefault("timezone", tz)
		userName = b.st.GetSettingDefault("profile_name", "")
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
		tz = "UTC"
	}
	local := b.now().In(loc)
	date := local.Format("2006-01-02")
	hijri := ""
	if b.calendar != nil {
		if h, err := b.calendar.HijriFor(date); err == nil {
			hijri = h.Formatted
		}
	}
	return BuildSystem(Context{
		Date: date, Time: local.Format("15:04"), Timezone: tz, HijriDate: hijri,
		UserName: userName, ScreenContext: screenContext,
	})
}
