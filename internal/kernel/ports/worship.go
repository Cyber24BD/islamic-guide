package ports

// WorshipSummary is the compact worship overview used by Home.
type WorshipSummary struct {
	FarzDone      int `json:"farzDone"`
	FarzTotal     int `json:"farzTotal"`
	QazaRemaining int `json:"qazaRemaining"`
	HabitsDone    int `json:"habitsDone"`
	HabitsTotal   int `json:"habitsTotal"`
}

// Worship exposes the summary for aggregate screens.
type Worship interface {
	Summary(date string) (WorshipSummary, error)
}
