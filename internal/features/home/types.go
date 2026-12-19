package home

import "islamic-guide/internal/kernel/ports"

// Greeting is the home header greeting for the current part of day.
type Greeting struct {
	TextBn    string `json:"textBn"`
	Name      string `json:"name"`
	PartOfDay string `json:"partOfDay"`
}

// Dashboard aggregates every Home screen card through kernel ports.
type Dashboard struct {
	Date     string                `json:"date"`
	Timezone string                `json:"timezone"`
	Greeting Greeting              `json:"greeting"`
	Hijri    *ports.HijriDate      `json:"hijri,omitempty"`
	Prayer   *ports.PrayerTimes    `json:"prayer,omitempty"`
	Daily    *ports.DailyCard      `json:"daily,omitempty"`
	LastRead *ports.Ayah           `json:"lastRead,omitempty"`
	Worship  *ports.WorshipSummary `json:"worship,omitempty"`
	Warnings []string              `json:"warnings,omitempty"`
}
