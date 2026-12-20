// Package services holds the Wails-bound service facades. Each facade takes plain
// DTOs, delegates to the runtime, and returns (result, error). No SQL lives here.
package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/platform"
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

// OpenDataFolder opens the runtime data directory in the OS file manager.
func (s *AppService) OpenDataFolder() error {
	return platform.OpenFolder(s.rt.DataDir())
}

// PlatformInfo reports capabilities the UI needs for platform-specific layout.
func (s *AppService) PlatformInfo() (map[string]any, error) {
	return map[string]any{
		"os":              s.rt.Status().OS,
		"serverSupported": s.rt.Status().ServerSupported,
		"openFolder":      platform.OpenFolderSupported(),
	}, nil
}
