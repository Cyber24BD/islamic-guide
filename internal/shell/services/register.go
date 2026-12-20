package services

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"islamic-guide/internal/app"
)

// wailsApp is captured for event emission and window actions.
var wailsApp *application.App

// SetApp records the Wails application instance (called once from shell.Run).
func SetApp(a *application.App) { wailsApp = a }

// All returns the Wails service registrations. Extended per feature milestone.
func All(rt *app.Runtime) []application.Service {
	return []application.Service{
		application.NewService(NewAppService(rt)),
		application.NewService(NewQuranService(rt)),
		application.NewService(NewHadithService(rt)),
		application.NewService(NewDuasService(rt)),
		application.NewService(NewPrayerService(rt)),
		application.NewService(NewTasbihService(rt)),
		application.NewService(NewWorshipService(rt)),
		application.NewService(NewDailyService(rt)),
		application.NewService(NewJournalService(rt)),
		application.NewService(NewCalendarService(rt)),
		application.NewService(NewHomeService(rt)),
		application.NewService(NewSearchService(rt)),
		application.NewService(NewWidgetsService(rt)),
		application.NewService(NewAIService(rt)),
		application.NewService(NewMCPService(rt)),
		application.NewService(NewBackupService(rt)),
		application.NewService(NewContentService(rt)),
	}
}
