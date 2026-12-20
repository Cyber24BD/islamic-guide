package quran

// Quran khatm tracker modes. Reading and listening are counted separately.
const (
	TrackerModeReading   = "reading"
	TrackerModeListening = "listening"
	trackerTotalSurahs   = 114
)

// TrackerSettings holds user-editable goals and khatm duration target.
type TrackerSettings struct {
	ReadingMonthlyGoal   int `json:"readingMonthlyGoal"`   // khatms per month; 0 = no goal
	ListeningMonthlyGoal int `json:"listeningMonthlyGoal"` // khatms per month; 0 = no goal
	KhatmTargetDays      int `json:"khatmTargetDays"`      // target days for one khatm (1..365)
}

// TrackerCycle is the progress of the current khatm cycle for one mode.
type TrackerCycle struct {
	Mode            string  `json:"mode"`
	CycleID         int     `json:"cycleId"`
	StartedAt       string  `json:"startedAt"`
	CompletedSurahs int     `json:"completedSurahs"`
	TotalSurahs     int     `json:"totalSurahs"`
	Percent         float64 `json:"percent"`
	TargetDays      int     `json:"targetDays"`
}

// TrackerCurrent bundles both current khatm cycles.
type TrackerCurrent struct {
	Reading   TrackerCycle `json:"reading"`
	Listening TrackerCycle `json:"listening"`
}

// PeriodStats is a reading/listening completion summary for a month or year.
type PeriodStats struct {
	Year          int `json:"year"`
	Month         int `json:"month"` // 0 = whole year
	Reading       int `json:"reading"`
	Listening     int `json:"listening"`
	Total         int `json:"total"`
	ReadingDays   int `json:"readingDays"`
	ListeningDays int `json:"listeningDays"`
}

// MonthStats is one month column in the selected year's chart.
type MonthStats struct {
	Month         int `json:"month"`
	Reading       int `json:"reading"`
	Listening     int `json:"listening"`
	ReadingDays   int `json:"readingDays"`
	ListeningDays int `json:"listeningDays"`
}

// LifetimeStats aggregates every completion ever recorded.
type LifetimeStats struct {
	Reading       int    `json:"reading"`
	Listening     int    `json:"listening"`
	Total         int    `json:"total"`
	ReadingDays   int    `json:"readingDays"`
	ListeningDays int    `json:"listeningDays"`
	FirstAt       string `json:"firstAt,omitempty"`
	LastAt        string `json:"lastAt,omitempty"`
}

// KhatmCompletion is one completed full-Quran khatm.
type KhatmCompletion struct {
	ID           int64  `json:"id"`
	Mode         string `json:"mode"`
	CycleID      int    `json:"cycleId"`
	StartedAt    string `json:"startedAt"`
	CompletedAt  string `json:"completedAt"`
	DurationDays int    `json:"durationDays"`
}

// TrackerOverview is everything the tracker UI needs in one payload.
type TrackerOverview struct {
	Today         string            `json:"today"`
	Settings      TrackerSettings   `json:"settings"`
	Current       TrackerCurrent    `json:"current"`
	ThisMonth     PeriodStats       `json:"thisMonth"`
	PreviousMonth PeriodStats       `json:"previousMonth"`
	ThisYear      PeriodStats       `json:"thisYear"`
	PreviousYear  PeriodStats       `json:"previousYear"`
	Lifetime      LifetimeStats     `json:"lifetime"`
	SelectedYear  int               `json:"selectedYear"`
	SelectedMonth int               `json:"selectedMonth"`
	SelectedStats PeriodStats       `json:"selectedStats"`
	Months        []MonthStats      `json:"months"`
	Years         []int             `json:"years"`
	Recent        []KhatmCompletion `json:"recent"`
}

// MarkSurahResult is returned after a surah is marked finished in a mode.
type MarkSurahResult struct {
	Mode            string `json:"mode"`
	SurahID         int    `json:"surahId"`
	CycleID         int    `json:"cycleId"`
	CompletedSurahs int    `json:"completedSurahs"`
	KhatmCompleted  bool   `json:"khatmCompleted"`
}
