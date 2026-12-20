package widgets

import "islamic-guide/internal/kernel/ports"

// Deps are the read-only ports and filesystem settings the widgets feature needs.
type Deps struct {
	// Dir is the snapshot directory (<dataDir>/widgets).
	Dir string
	// Refresh nudges native widget hosts (Android AppWidgetProviders) after a rebuild.
	Refresh func(kind string)

	Quran    ports.Quran
	Prayer   ports.PrayerSchedule
	Daily    ports.Daily
	Calendar ports.Calendar
	Worship  ports.Worship
	Tasbih   ports.Tasbih
}
