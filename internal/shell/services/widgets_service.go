package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/widgets"
)

// WidgetsService is the Wails-bound facade for the widgets module.
type WidgetsService struct{ rt *app.Runtime }

// NewWidgetsService creates the widgets facade.
func NewWidgetsService(rt *app.Runtime) *WidgetsService { return &WidgetsService{rt: rt} }

// ListKinds lists the widget kinds available for adding.
func (s *WidgetsService) ListKinds() []widgets.KindInfo { return s.rt.Widgets.ListKinds() }

// ListInstances lists configured widget instances.
func (s *WidgetsService) ListInstances() ([]widgets.Instance, error) {
	return s.rt.Widgets.ListInstances()
}

// GetInstance returns one widget instance by id.
func (s *WidgetsService) GetInstance(id string) (widgets.Instance, error) {
	return s.rt.Widgets.GetInstance(id)
}

// Add creates a widget instance and writes its first snapshot.
func (s *WidgetsService) Add(in widgets.AddInput) (widgets.Instance, error) {
	return s.rt.Widgets.Add(in)
}

// Configure updates a widget instance and rebuilds its snapshot.
func (s *WidgetsService) Configure(id string, in widgets.ConfigureInput) (widgets.Instance, error) {
	return s.rt.Widgets.Configure(id, in)
}

// Remove deletes a widget instance and its snapshot file.
func (s *WidgetsService) Remove(id string) error { return s.rt.Widgets.Remove(id) }

// GetSnapshot returns the stored snapshot for an instance, rebuilding if missing.
func (s *WidgetsService) GetSnapshot(id string) (widgets.Snapshot, error) {
	return s.rt.Widgets.GetSnapshot(id)
}

// Refresh rebuilds one instance snapshot immediately.
func (s *WidgetsService) Refresh(id string) (widgets.Snapshot, error) {
	return s.rt.Widgets.Refresh(id)
}

// RefreshAll rebuilds every enabled instance snapshot.
func (s *WidgetsService) RefreshAll() error { return s.rt.Widgets.RefreshAll() }
