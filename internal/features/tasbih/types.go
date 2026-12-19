package tasbih

import "errors"

// ErrNotFound is returned when a preset or session does not exist.
var ErrNotFound = errors.New("tasbih: not found")

// ErrBuiltin is returned when trying to delete a built-in preset.
var ErrBuiltin = errors.New("tasbih: built-in presets cannot be deleted")

// Preset is a dhikr definition with its default repeat target.
type Preset struct {
	ID        int64  `json:"id"`
	NameBn    string `json:"nameBn"`
	Target    int    `json:"target"`
	IsCustom  bool   `json:"isCustom"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt string `json:"createdAt"`
}

// Session is one persisted counting session.
type Session struct {
	ID        int64  `json:"id"`
	PresetID  int64  `json:"presetId"`
	DhikrName string `json:"dhikrName"`
	Count     int    `json:"count"`
	Target    int    `json:"target"`
	StartedAt string `json:"startedAt"`
	UpdatedAt string `json:"updatedAt"`
	EndedAt   string `json:"endedAt"`
	Completed bool   `json:"completed"`
	Active    bool   `json:"active"`
}

// DhikrTotal is one row in the summary breakdown.
type DhikrTotal struct {
	DhikrName string `json:"dhikrName"`
	Total     int    `json:"total"`
	Sessions  int    `json:"sessions"`
}

// Summary aggregates tasbih usage.
type Summary struct {
	TotalCount    int          `json:"totalCount"`
	TotalSessions int          `json:"totalSessions"`
	TodayCount    int          `json:"todayCount"`
	Active        *Session     `json:"active,omitempty"`
	ByDhikr       []DhikrTotal `json:"byDhikr"`
}
