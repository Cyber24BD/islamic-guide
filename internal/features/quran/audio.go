package quran

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
)

const (
	// AudioMediaPrefix is the same-origin URL prefix for cached surah audio.
	AudioMediaPrefix = "/media/quran-audio/"

	// MaxAudioBytes caps one cached surah download (long surahs can be >100 MB).
	MaxAudioBytes = 200 << 20

	audioHTTPTimeout   = 20 * time.Minute
	audioProgressEvery = 180 * time.Millisecond
	audioMinFileBytes  = 1024
	audioUserAgent     = "IslamicGuide/1.0 (quran-audio)"
)

func (s *Service) audioDir() string {
	return filepath.Join(s.st.DataDir(), "content", "audio", "quran")
}

// audioFilePath returns the cache path for a reciter/surah pair after validating
// both against the catalog and surah range (never trusts user-supplied paths).
func (s *Service) audioFilePath(reciterID string, surah int) (string, error) {
	rec, ok := findReciter(reciterID)
	if !ok || surah < 1 || surah > 114 {
		return "", ErrNotFound
	}
	return filepath.Join(s.audioDir(), rec.ID, fmt.Sprintf("%03d.mp3", surah)), nil
}

func audioMediaURL(reciterID string, surah int) string {
	return AudioMediaPrefix + reciterID + "/" + fmt.Sprintf("%03d.mp3", surah)
}

func (s *Service) surahNames(surah int) (string, string) {
	var bn, ar string
	_ = s.st.DB().QueryRow(`SELECT COALESCE(name_bn, ''), COALESCE(name_ar, '') FROM surahs WHERE id=?`, surah).Scan(&bn, &ar)
	return bn, ar
}

func (s *Service) downloadRowExists(reciterID string, surah int) bool {
	var n int
	_ = s.st.DB().QueryRow(`SELECT COUNT(*) FROM quran_audio_downloads WHERE reciter_id=? AND surah_id=?`, reciterID, surah).Scan(&n)
	return n > 0
}

// GetSurahAudio returns the playable audio source for one surah: the cached
// local file when downloaded, otherwise the remote CDN stream.
func (s *Service) GetSurahAudio(reciterID string, surah int) (SurahAudio, error) {
	rec, ok := findReciter(reciterID)
	if !ok || surah < 1 || surah > 114 {
		return SurahAudio{}, ErrNotFound
	}
	bn, ar := s.surahNames(surah)
	out := SurahAudio{
		ReciterID: rec.ID, SurahID: surah, SurahNameBn: bn, SurahNameAr: ar,
		RemoteURL: rec.surahURL(surah),
	}
	path, _ := s.audioFilePath(rec.ID, surah)
	if fi, err := os.Stat(path); err == nil && !fi.IsDir() && fi.Size() > 0 && s.downloadRowExists(rec.ID, surah) {
		out.URL = audioMediaURL(rec.ID, surah)
		out.Downloaded = true
		out.SizeBytes = fi.Size()
	} else {
		out.URL = out.RemoteURL
	}
	return out, nil
}

// DownloadAudio caches one surah recitation for offline listening.
func (s *Service) DownloadAudio(reciterID string, surah int) (SurahAudio, error) {
	rec, ok := findReciter(reciterID)
	if !ok || surah < 1 || surah > 114 {
		return SurahAudio{}, ErrNotFound
	}
	s.audioMu.Lock()
	defer s.audioMu.Unlock()
	if cur, err := s.GetSurahAudio(rec.ID, surah); err == nil && cur.Downloaded {
		return cur, nil
	}
	if err := s.fetchAudio(context.Background(), rec, surah, rec.surahURL(surah)); err != nil {
		return SurahAudio{}, err
	}
	return s.GetSurahAudio(rec.ID, surah)
}

// fetchAudio downloads sourceURL into the cache with size/type checks and
// emits progress events. The URL is always built from the catalog (or a test
// server in unit tests), never accepted from the frontend.
func (s *Service) fetchAudio(ctx context.Context, rec Reciter, surah int, sourceURL string) error {
	emit := func(cur, total int64, done bool, errText string) {
		if s.bus == nil {
			return
		}
		pct := 0.0
		if total > 0 {
			pct = float64(cur) * 100 / float64(total)
		}
		if done && errText == "" {
			pct = 100
		}
		if pct > 100 {
			pct = 100
		}
		s.bus.Emit(events.QuranAudioProgress, events.AudioProgressPayload{
			ReciterID: rec.ID, SurahID: surah, Current: cur, Total: total, Percent: pct, Done: done, Error: errText,
		})
	}
	fail := func(err error, cur, total int64) error {
		emit(cur, total, true, err.Error())
		return err
	}

	emit(0, 0, false, "")
	client := s.audioClient
	if client == nil {
		client = &http.Client{Timeout: audioHTTPTimeout}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return fail(fmt.Errorf("audio download: %w", err), 0, 0)
	}
	req.Header.Set("User-Agent", audioUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return fail(fmt.Errorf("audio download: %w", err), 0, 0)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fail(fmt.Errorf("audio download: server returned %s", resp.Status), 0, 0)
	}
	ct := strings.ToLower(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]))
	if !strings.HasPrefix(ct, "audio/") {
		return fail(fmt.Errorf("audio download: unexpected content type %q", ct), 0, 0)
	}
	total := resp.ContentLength
	if total > MaxAudioBytes {
		return fail(errors.New("audio download: file exceeds size limit"), 0, total)
	}
	path, err := s.audioFilePath(rec.ID, surah)
	if err != nil {
		return fail(err, 0, total)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fail(fmt.Errorf("audio download: %w", err), 0, total)
	}
	tmp := path + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fail(fmt.Errorf("audio download: %w", err), 0, total)
	}
	reader := &audioProgressReader{
		r:     io.LimitReader(resp.Body, MaxAudioBytes+1),
		total: total,
		onProgress: func(cur int64) {
			emit(cur, total, false, "")
		},
	}
	n, copyErr := io.Copy(f, reader)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return fail(fmt.Errorf("audio download: %w", copyErr), n, total)
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return fail(fmt.Errorf("audio download: %w", closeErr), n, total)
	}
	if n > MaxAudioBytes {
		_ = os.Remove(tmp)
		return fail(errors.New("audio download: file exceeds size limit"), n, total)
	}
	if n < audioMinFileBytes {
		_ = os.Remove(tmp)
		return fail(errors.New("audio download: file is unexpectedly small"), n, total)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fail(fmt.Errorf("audio download: %w", err), n, total)
	}
	now := nowUTC()
	if _, err := s.st.DB().Exec(`INSERT INTO quran_audio_downloads(reciter_id, surah_id, source_url, size_bytes, downloaded_at)
		VALUES(?,?,?,?,?)
		ON CONFLICT(reciter_id, surah_id) DO UPDATE SET source_url=excluded.source_url, size_bytes=excluded.size_bytes, downloaded_at=excluded.downloaded_at`,
		rec.ID, surah, sourceURL, n, now); err != nil {
		_ = os.Remove(path)
		return fail(fmt.Errorf("audio download: %w", err), n, total)
	}
	emit(n, total, true, "")
	if s.bus != nil {
		s.bus.Changed("quran", "audio_downloaded")
	}
	return nil
}

type audioProgressReader struct {
	r          io.Reader
	total      int64
	read       int64
	last       time.Time
	onProgress func(cur int64)
}

func (a *audioProgressReader) Read(p []byte) (int, error) {
	n, err := a.r.Read(p)
	a.read += int64(n)
	if a.onProgress != nil && time.Since(a.last) >= audioProgressEvery {
		a.last = time.Now()
		a.onProgress(a.read)
	}
	return n, err
}

// ListAudioDownloads returns cached recitations, dropping rows whose files
// disappeared from disk.
func (s *Service) ListAudioDownloads() ([]AudioDownload, error) {
	rows, err := s.st.DB().Query(`SELECT d.reciter_id, d.surah_id, COALESCE(s.name_bn, ''), d.size_bytes, d.downloaded_at
		FROM quran_audio_downloads d LEFT JOIN surahs s ON s.id = d.surah_id
		ORDER BY d.downloaded_at DESC, d.surah_id ASC`)
	if err != nil {
		return nil, err
	}
	out := []AudioDownload{}
	var stale [][2]any
	for rows.Next() {
		var d AudioDownload
		if err := rows.Scan(&d.ReciterID, &d.SurahID, &d.SurahNameBn, &d.SizeBytes, &d.DownloadedAt); err != nil {
			_ = rows.Close()
			return nil, err
		}
		path, pathErr := s.audioFilePath(d.ReciterID, d.SurahID)
		fi, statErr := os.Stat(path)
		if pathErr != nil || statErr != nil || fi.IsDir() || fi.Size() <= 0 {
			stale = append(stale, [2]any{d.ReciterID, d.SurahID})
			continue
		}
		d.SizeBytes = fi.Size()
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	for _, key := range stale {
		_, _ = s.st.DB().Exec(`DELETE FROM quran_audio_downloads WHERE reciter_id=? AND surah_id=?`, key[0], key[1])
	}
	return out, nil
}

// DeleteAudioDownload removes a cached surah recitation and its metadata row.
func (s *Service) DeleteAudioDownload(reciterID string, surah int) error {
	rec, ok := findReciter(reciterID)
	if !ok || surah < 1 || surah > 114 {
		return ErrNotFound
	}
	s.audioMu.Lock()
	defer s.audioMu.Unlock()
	path, err := s.audioFilePath(rec.ID, surah)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := s.st.DB().Exec(`DELETE FROM quran_audio_downloads WHERE reciter_id=? AND surah_id=?`, rec.ID, surah); err != nil {
		return err
	}
	if s.bus != nil {
		s.bus.Changed("quran", "audio_removed")
	}
	return nil
}

// DownloadedAudioPath returns the cached file path for an existing download.
func (s *Service) DownloadedAudioPath(reciterID string, surah int) (string, error) {
	path, err := s.audioFilePath(reciterID, surah)
	if err != nil {
		return "", err
	}
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() || fi.Size() <= 0 {
		return "", ErrNotFound
	}
	return path, nil
}
