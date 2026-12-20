package services

import "islamic-guide/internal/features/quran"

// Audio methods for QuranService live here so the main adapter stays small.

// ListReciters returns the curated Quran recitation voices.
func (s *QuranService) ListReciters() []quran.Reciter { return s.rt.Quran.ListReciters() }

// GetSurahAudio returns the playable source for one surah (local cache or remote stream).
func (s *QuranService) GetSurahAudio(reciterID string, surah int) (quran.SurahAudio, error) {
	return s.rt.Quran.GetSurahAudio(reciterID, surah)
}

// ListAudioDownloads lists surah recitations cached for offline listening.
func (s *QuranService) ListAudioDownloads() ([]quran.AudioDownload, error) {
	return s.rt.Quran.ListAudioDownloads()
}

// DownloadAudio downloads and caches one surah recitation for offline listening.
func (s *QuranService) DownloadAudio(reciterID string, surah int) (quran.SurahAudio, error) {
	return s.rt.Quran.DownloadAudio(reciterID, surah)
}

// DeleteAudioDownload removes one cached surah recitation.
func (s *QuranService) DeleteAudioDownload(reciterID string, surah int) error {
	return s.rt.Quran.DeleteAudioDownload(reciterID, surah)
}
