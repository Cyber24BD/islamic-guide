// Package widgets owns widget instances, precomputed snapshot files and the
// refresh hooks shared by desktop widget windows and Android home-screen widgets.
package widgets

import (
	"errors"
	"time"
)

var (
	// ErrNotFound is returned when a widget instance does not exist.
	ErrNotFound = errors.New("widgets: not found")
	// ErrValidation is returned for invalid kinds, options, sizes or themes.
	ErrValidation = errors.New("widgets: validation error")
)

const (
	// SnapshotVersion is the schema version written into every snapshot.
	SnapshotVersion = 1
	// WindowDays is how many upcoming local days each snapshot precomputes.
	WindowDays = 8
)

// Sizes lists the supported widget footprints.
var Sizes = []string{"S", "M", "L"}

// Themes lists the supported widget theme choices.
var Themes = []string{"system", "light", "dark"}

// Instance is one configured widget.
type Instance struct {
	ID            string         `json:"id"`
	Kind          string         `json:"kind"`
	Options       map[string]any `json:"options"`
	Size          string         `json:"size"`
	Theme         string         `json:"theme"`
	Position      map[string]any `json:"position,omitempty"`
	Enabled       bool           `json:"enabled"`
	CreatedAt     string         `json:"createdAt"`
	UpdatedAt     string         `json:"updatedAt"`
	LastRefreshAt string         `json:"lastRefreshAt"`
}

// KindInfo describes a widget kind available for adding.
type KindInfo struct {
	ID             string         `json:"id"`
	NameBn         string         `json:"nameBn"`
	DescriptionBn  string         `json:"descriptionBn"`
	DefaultOptions map[string]any `json:"defaultOptions"`
	DefaultSize    string         `json:"defaultSize"`
	Sizes          []string       `json:"sizes"`
}

// AddInput configures a new widget instance.
type AddInput struct {
	Kind     string         `json:"kind"`
	Options  map[string]any `json:"options,omitempty"`
	Size     string         `json:"size,omitempty"`
	Theme    string         `json:"theme,omitempty"`
	Position map[string]any `json:"position,omitempty"`
}

// ConfigureInput patches an existing widget instance. Nil fields are left unchanged.
type ConfigureInput struct {
	Options  map[string]any `json:"options,omitempty"`
	Size     string         `json:"size,omitempty"`
	Theme    string         `json:"theme,omitempty"`
	Position map[string]any `json:"position,omitempty"`
	Enabled  *bool          `json:"enabled,omitempty"`
}

// Snapshot is the single data shape every widget host renders.
type Snapshot struct {
	InstanceID    string         `json:"instanceId"`
	Kind          string         `json:"kind"`
	Version       int            `json:"version"`
	GeneratedAt   string         `json:"generatedAt"`
	Timezone      string         `json:"timezone"`
	NextRefreshAt string         `json:"nextRefreshAt"`
	Options       map[string]any `json:"options,omitempty"`
	Data          any            `json:"data"`
}

// NextRefresh returns the parsed nextRefreshAt, or the zero time if invalid.
func (s Snapshot) NextRefresh() time.Time {
	t, err := time.Parse(time.RFC3339, s.NextRefreshAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Stale reports whether now is at or past the snapshot's nextRefreshAt.
// A snapshot with an unparsable nextRefreshAt is always stale.
func (s Snapshot) Stale(now time.Time) bool {
	t, err := time.Parse(time.RFC3339, s.NextRefreshAt)
	if err != nil {
		return true
	}
	return !now.Before(t)
}
