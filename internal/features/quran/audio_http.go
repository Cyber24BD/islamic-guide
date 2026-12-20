package quran

import (
	"net/http"
	"strconv"
	"strings"
)

// ServeAudio serves cached surah audio on the app's own asset origin. It
// returns false when the request is not for the media prefix so the shell can
// continue with normal frontend asset handling. Range requests (seeking) are
// handled by http.ServeFile.
func (s *Service) ServeAudio(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, AudioMediaPrefix) {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return true
	}
	rest := strings.TrimPrefix(r.URL.Path, AudioMediaPrefix)
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || !strings.HasSuffix(parts[1], ".mp3") {
		http.NotFound(w, r)
		return true
	}
	surah, err := strconv.Atoi(strings.TrimSuffix(parts[1], ".mp3"))
	if err != nil || parts[1] != audioFileName(surah) {
		http.NotFound(w, r)
		return true
	}
	path, err := s.DownloadedAudioPath(parts[0], surah)
	if err != nil {
		http.NotFound(w, r)
		return true
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, path)
	return true
}

func audioFileName(surah int) string {
	if surah < 1 || surah > 114 {
		return ""
	}
	// 001.mp3 … 114.mp3
	s := strconv.Itoa(surah)
	for len(s) < 3 {
		s = "0" + s
	}
	return s + ".mp3"
}
