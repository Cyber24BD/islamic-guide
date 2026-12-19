package calendar

import "errors"

// ErrNotFound marks a missing calendar event.
var ErrNotFound = errors.New("calendar: not found")

// ErrValidation marks invalid input.
var ErrValidation = errors.New("calendar: validation error")

// HijriDate is a Hijri calendar date with Bangla labels.
type HijriDate struct {
	Year       int    `json:"year"`
	Month      int    `json:"month"`
	Day        int    `json:"day"`
	MonthBn    string `json:"monthBn"`
	WeekdayBn  string `json:"weekdayBn"`
	Formatted  string `json:"formatted"`
	Gregorian  string `json:"gregorian"`
	BanglaDate string `json:"banglaDate"`
}

// BanglaInfo is the Bangla calendar (বঙ্গাব্দ) date for a Gregorian day.
type BanglaInfo struct {
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Day       int    `json:"day"`
	MonthBn   string `json:"monthBn"`
	WeekdayBn string `json:"weekdayBn"`
	Formatted string `json:"formatted"`
}

// Observance is a recurring Islamic observance placed in a specific Hijri year.
type Observance struct {
	ID            int64  `json:"id"`
	Key           string `json:"key"`
	TitleBn       string `json:"titleBn"`
	DescriptionBn string `json:"descriptionBn"`
	HijriYear     int    `json:"hijriYear"`
	HijriMonth    int    `json:"hijriMonth"`
	HijriDay      int    `json:"hijriDay"`
	Kind          string `json:"kind"`
	GregorianDate string `json:"gregorianDate"`
	WeekdayBn     string `json:"weekdayBn"`
}

// ConvertResult is the full set of date representations for one day.
type ConvertResult struct {
	Gregorian   string       `json:"gregorian"`
	Hijri       HijriDate    `json:"hijri"`
	Bangla      BanglaInfo   `json:"bangla"`
	WeekdayBn   string       `json:"weekdayBn"`
	Observances []Observance `json:"observances"`
}

// MonthDay is one day inside a Hijri month view.
type MonthDay struct {
	HijriDay      int          `json:"hijriDay"`
	Gregorian     string       `json:"gregorian"`
	Weekday       int          `json:"weekday"` // 0 = Sunday .. 6 = Saturday
	WeekdayBn     string       `json:"weekdayBn"`
	BanglaDay     int          `json:"banglaDay"`
	BanglaMonthBn string       `json:"banglaMonthBn"`
	BanglaDate    string       `json:"banglaDate"`
	IsToday       bool         `json:"isToday"`
	IsFriday      bool         `json:"isFriday"`
	Observances   []Observance `json:"observances"`
	EventCount    int          `json:"eventCount"`
}

// MonthView is a whole Hijri month with Gregorian and Bangla overlays.
type MonthView struct {
	HijriYear  int        `json:"hijriYear"`
	HijriMonth int        `json:"hijriMonth"`
	MonthBn    string     `json:"monthBn"`
	Days       []MonthDay `json:"days"`
	PrevYear   int        `json:"prevYear"`
	PrevMonth  int        `json:"prevMonth"`
	NextYear   int        `json:"nextYear"`
	NextMonth  int        `json:"nextMonth"`
}

// GregorianMonthDay is one day inside a Gregorian month view with Hijri overlay.
type GregorianMonthDay struct {
	Date         string       `json:"date"`
	Day          int          `json:"day"`
	Weekday      int          `json:"weekday"`
	WeekdayBn    string       `json:"weekdayBn"`
	HijriDay     int          `json:"hijriDay"`
	HijriMonth   int          `json:"hijriMonth"`
	HijriMonthBn string       `json:"hijriMonthBn"`
	HijriYear    int          `json:"hijriYear"`
	HijriLabel   string       `json:"hijriLabel"`
	BanglaDate   string       `json:"banglaDate"`
	IsToday      bool         `json:"isToday"`
	IsFriday     bool         `json:"isFriday"`
	Observances  []Observance `json:"observances"`
	EventCount   int          `json:"eventCount"`
}

// GregorianMonthView is a Gregorian month with Hijri and Bangla overlays.
type GregorianMonthView struct {
	Year    int                 `json:"year"`
	Month   int                 `json:"month"`
	MonthBn string              `json:"monthBn"`
	Days    []GregorianMonthDay `json:"days"`
}

// Event is a persisted calendar event. StartDate/EndDate are Gregorian dates.
type Event struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	StartDate       string `json:"startDate"`
	StartTime       string `json:"startTime"`
	EndDate         string `json:"endDate"`
	AllDay          bool   `json:"allDay"`
	Basis           string `json:"basis"`
	HijriYear       int    `json:"hijriYear"`
	HijriMonth      int    `json:"hijriMonth"`
	HijriDay        int    `json:"hijriDay"`
	ReminderMinutes int    `json:"reminderMinutes"`
	Color           string `json:"color"`
	Tag             string `json:"tag"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

// EventInput is the payload for creating or updating an event.
type EventInput struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	StartDate       string `json:"startDate"`
	StartTime       string `json:"startTime"`
	EndDate         string `json:"endDate"`
	AllDay          bool   `json:"allDay"`
	Basis           string `json:"basis"`
	HijriYear       int    `json:"hijriYear"`
	HijriMonth      int    `json:"hijriMonth"`
	HijriDay        int    `json:"hijriDay"`
	ReminderMinutes int    `json:"reminderMinutes"`
	Color           string `json:"color"`
	Tag             string `json:"tag"`
}
