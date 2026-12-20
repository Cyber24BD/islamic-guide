package services

import "islamic-guide/internal/features/quran"

// Tracker methods for QuranService live here so the main adapter stays small.

// GetTrackerDashboard returns the Quran khatm tracker overview for a year/month.
func (s *QuranService) GetTrackerDashboard(year, month int) (quran.TrackerOverview, error) {
	return s.rt.Quran.GetTrackerDashboard(year, month)
}

// UpdateTrackerSettings saves the monthly khatm goals and target duration.
func (s *QuranService) UpdateTrackerSettings(in quran.TrackerSettings) (quran.TrackerSettings, error) {
	return s.rt.Quran.UpdateTrackerSettings(in)
}

// MarkSurahFinished marks one surah finished for reading or listening.
func (s *QuranService) MarkSurahFinished(mode string, surah int) (quran.MarkSurahResult, error) {
	return s.rt.Quran.MarkSurahFinished(mode, surah)
}
