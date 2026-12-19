package worship

import "errors"

// ErrNotFound is returned when an item, qaza entry or habit does not exist.
var ErrNotFound = errors.New("worship: not found")

// ErrValidation is returned for invalid input.
var ErrValidation = errors.New("worship: validation error")

// Item is one seeded or user-visible checklist definition.
type Item struct {
	ID        int64  `json:"id"`
	Key       string `json:"key"`
	TitleBn   string `json:"titleBn"`
	Kind      string `json:"kind"`
	Category  string `json:"category"`
	SortOrder int    `json:"sortOrder"`
}

// DayItem is one checklist row with its status on a date.
type DayItem struct {
	Item
	Status string `json:"status"`
}

// DayView is the checklist and progress for a single date.
type DayView struct {
	Date       string    `json:"date"`
	Items      []DayItem `json:"items"`
	FarzDone   int       `json:"farzDone"`
	FarzTotal  int       `json:"farzTotal"`
	DoneCount  int       `json:"doneCount"`
	TotalCount int       `json:"totalCount"`
	Percent    float64   `json:"percent"`
}

// QazaEntry is one recorded qaza obligation group.
type QazaEntry struct {
	ID        int64  `json:"id"`
	Prayer    string `json:"prayer"`
	Kind      string `json:"kind"`
	Count     int    `json:"count"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// QazaMakeup is one record of prayers made up.
type QazaMakeup struct {
	ID        int64  `json:"id"`
	Date      string `json:"date"`
	Prayer    string `json:"prayer"`
	Kind      string `json:"kind"`
	Count     int    `json:"count"`
	CreatedAt string `json:"createdAt"`
}

// QazaRow is remaining/completed accounting for one prayer/kind pair.
type QazaRow struct {
	Prayer    string `json:"prayer"`
	PrayerBn  string `json:"prayerBn"`
	Kind      string `json:"kind"`
	Total     int    `json:"total"`
	MadeUp    int    `json:"madeUp"`
	Remaining int    `json:"remaining"`
}

// QazaSummary is the full qaza ledger view.
type QazaSummary struct {
	Rows           []QazaRow    `json:"rows"`
	Entries        []QazaEntry  `json:"entries"`
	Makeups        []QazaMakeup `json:"makeups"`
	TotalRemaining int          `json:"totalRemaining"`
}

// Habit is a user-defined habit definition.
type Habit struct {
	ID          int64  `json:"id"`
	NameBn      string `json:"nameBn"`
	Icon        string `json:"icon"`
	TargetType  string `json:"targetType"`
	TargetValue int    `json:"targetValue"`
	Schedule    string `json:"schedule"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	ArchivedAt  string `json:"archivedAt"`
}

// HabitLog is one day's logged value for a habit.
type HabitLog struct {
	ID        int64  `json:"id"`
	HabitID   int64  `json:"habitId"`
	Date      string `json:"date"`
	Value     int    `json:"value"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
}

// HabitHistory is the log list plus computed streaks for a habit.
type HabitHistory struct {
	Habit      Habit      `json:"habit"`
	Logs       []HabitLog `json:"logs"`
	Streak     int        `json:"streak"`
	BestStreak int        `json:"bestStreak"`
	DoneDays   int        `json:"doneDays"`
}

// HabitProgress is one habit row in the daily summary.
type HabitProgress struct {
	Habit   Habit   `json:"habit"`
	Value   int     `json:"value"`
	Done    bool    `json:"done"`
	Streak  int     `json:"streak"`
	Percent float64 `json:"percent"`
}

// Summary aggregates the worship dashboard for one date.
type Summary struct {
	Date          string          `json:"date"`
	FarzDone      int             `json:"farzDone"`
	FarzTotal     int             `json:"farzTotal"`
	DoneCount     int             `json:"doneCount"`
	TotalCount    int             `json:"totalCount"`
	Percent       float64         `json:"percent"`
	QazaRemaining int             `json:"qazaRemaining"`
	Habits        []HabitProgress `json:"habits"`
	HabitsDone    int             `json:"habitsDone"`
	HabitsTotal   int             `json:"habitsTotal"`
}

var prayerList = []string{"fajr", "dhuhr", "asr", "maghrib", "isha"}

var prayerNameBn = map[string]string{
	"fajr": "ফজর", "dhuhr": "যোহর", "asr": "আসর", "maghrib": "মাগরিব", "isha": "এশা",
}
