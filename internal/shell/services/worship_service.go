package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/worship"
)

// WorshipService is the Wails-bound facade for the worship tracker.
type WorshipService struct{ rt *app.Runtime }

// NewWorshipService creates the worship facade.
func NewWorshipService(rt *app.Runtime) *WorshipService { return &WorshipService{rt: rt} }

// ListItems lists worship checklist definitions.
func (s *WorshipService) ListItems() ([]worship.Item, error) { return s.rt.Worship.ListItems() }

// GetDay returns the checklist for a date.
func (s *WorshipService) GetDay(date string) (worship.DayView, error) {
	return s.rt.Worship.GetDay(date)
}

// MarkItem marks a checklist item.
func (s *WorshipService) MarkItem(date string, itemID int64, status string) (worship.DayView, error) {
	return s.rt.Worship.MarkItem(date, itemID, status)
}

// GetQazaSummary returns the qaza ledger summary.
func (s *WorshipService) GetQazaSummary() (worship.QazaSummary, error) {
	return s.rt.Worship.GetQazaSummary()
}

// AddQaza adds a qaza entry.
func (s *WorshipService) AddQaza(prayer, kind string, count int, note string) (worship.QazaEntry, error) {
	return s.rt.Worship.AddQaza(prayer, kind, count, note)
}

// UpdateQaza updates a qaza entry.
func (s *WorshipService) UpdateQaza(id int64, count int, note string) (worship.QazaEntry, error) {
	return s.rt.Worship.UpdateQaza(id, count, note)
}

// DeleteQaza deletes a qaza entry.
func (s *WorshipService) DeleteQaza(id int64) error { return s.rt.Worship.DeleteQaza(id) }

// MarkQazaMadeUp records made-up qaza prayers.
func (s *WorshipService) MarkQazaMadeUp(date, prayer, kind string, count int) (worship.QazaMakeup, error) {
	return s.rt.Worship.MarkQazaMadeUp(date, prayer, kind, count)
}

// ListHabits lists habits.
func (s *WorshipService) ListHabits(includeArchived bool) ([]worship.Habit, error) {
	return s.rt.Worship.ListHabits(includeArchived)
}

// AddHabit creates a habit.
func (s *WorshipService) AddHabit(name, icon, targetType string, targetValue int) (worship.Habit, error) {
	return s.rt.Worship.AddHabit(name, icon, targetType, targetValue)
}

// UpdateHabit updates a habit.
func (s *WorshipService) UpdateHabit(id int64, name, icon, targetType string, targetValue int) (worship.Habit, error) {
	return s.rt.Worship.UpdateHabit(id, name, icon, targetType, targetValue)
}

// ArchiveHabit archives a habit.
func (s *WorshipService) ArchiveHabit(id int64) (worship.Habit, error) {
	return s.rt.Worship.ArchiveHabit(id)
}

// DeleteHabit deletes a habit and its logs.
func (s *WorshipService) DeleteHabit(id int64) error { return s.rt.Worship.DeleteHabit(id) }

// LogHabit logs a habit value for a date.
func (s *WorshipService) LogHabit(habitID int64, date string, value int) (worship.HabitLog, error) {
	return s.rt.Worship.LogHabit(habitID, date, value)
}

// HabitHistory returns habit history with streaks.
func (s *WorshipService) HabitHistory(habitID int64, from, to string) (worship.HabitHistory, error) {
	return s.rt.Worship.HabitHistory(habitID, from, to)
}

// Summary returns the daily worship summary.
func (s *WorshipService) Summary(date string) (worship.Summary, error) {
	return s.rt.Worship.Summary(date)
}
