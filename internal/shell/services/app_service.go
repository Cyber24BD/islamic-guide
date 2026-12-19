// Package services holds the Wails-bound service facades. Each facade takes plain
// DTOs, delegates to the runtime, and returns (result, error). No SQL lives here.
package services

import (
	"islamic-guide/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// AppService exposes runtime status and app-level settings.
type AppService struct {
	rt *app.Runtime
}

// NewAppService creates the app service facade.
func NewAppService(rt *app.Runtime) *AppService { return &AppService{rt: rt} }

// GetStatus returns the runtime status snapshot.
func (s *AppService) GetStatus() (app.Status, error) {
	return s.rt.Status(), nil
}

// GetSettings returns every stored setting as a string map.
func (s *AppService) GetSettings() (map[string]string, error) {
	return s.rt.Store.AllSettings()
}

// SetSetting validates and stores one setting.
func (s *AppService) SetSetting(key, value string) error {
	if err := s.rt.Store.SetSetting(key, value); err != nil {
		return err
	}
	s.rt.Bus.Changed("settings", "updated")
	return nil
}

// wailsApp is captured for event emission and window actions.
var wailsApp *application.App

// SetApp records the Wails application instance (called once from shell.Run).
func SetApp(a *application.App) { wailsApp = a }

// All returns the Wails service registrations. Extended per feature milestone.
func All(rt *app.Runtime) []application.Service {
	return []application.Service{
		application.NewService(NewAppService(rt)),
	}
}
