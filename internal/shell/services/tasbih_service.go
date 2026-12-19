package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/tasbih"
)

// TasbihService is the Wails-bound facade for the tasbih module.
type TasbihService struct{ rt *app.Runtime }

// NewTasbihService creates the tasbih facade.
func NewTasbihService(rt *app.Runtime) *TasbihService { return &TasbihService{rt: rt} }

// ListPresets lists dhikr presets.
func (s *TasbihService) ListPresets() ([]tasbih.Preset, error) { return s.rt.Tasbih.ListPresets() }

// CreatePreset creates a custom preset.
func (s *TasbihService) CreatePreset(nameBn string, target int) (tasbih.Preset, error) {
	return s.rt.Tasbih.CreatePreset(nameBn, target)
}

// DeletePreset deletes a custom preset.
func (s *TasbihService) DeletePreset(id int64) error { return s.rt.Tasbih.DeletePreset(id) }

// StartSession starts a new counting session.
func (s *TasbihService) StartSession(presetID int64, target int) (tasbih.Session, error) {
	return s.rt.Tasbih.StartSession(presetID, target)
}

// ActiveSession returns the active session, if any.
func (s *TasbihService) ActiveSession() (*tasbih.Session, error) { return s.rt.Tasbih.ActiveSession() }

// GetSession returns one session.
func (s *TasbihService) GetSession(id int64) (tasbih.Session, error) {
	return s.rt.Tasbih.GetSession(id)
}

// Count increments a session by one tap (0 = active session).
func (s *TasbihService) Count(sessionID int64) (tasbih.Session, error) {
	return s.rt.Tasbih.Count(sessionID)
}

// ResetSession resets a session count to zero.
func (s *TasbihService) ResetSession(id int64) (tasbih.Session, error) {
	return s.rt.Tasbih.ResetSession(id)
}

// EndSession ends a session early.
func (s *TasbihService) EndSession(id int64) (tasbih.Session, error) {
	return s.rt.Tasbih.EndSession(id)
}

// History lists finished sessions.
func (s *TasbihService) History(limit int) ([]tasbih.Session, error) {
	return s.rt.Tasbih.History(limit)
}

// Summary returns tasbih totals.
func (s *TasbihService) Summary() (tasbih.Summary, error) { return s.rt.Tasbih.Summary() }
