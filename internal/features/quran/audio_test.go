package quran

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

func newAudioTestSvc(t *testing.T) (*Service, *events.Bus) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	m := NewModule(st, bus)
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`INSERT INTO surahs(id, name_ar, name_bn, meaning_bn, revelation, ayah_count)
		VALUES(1, 'الفاتحة', 'ফাতিহা', 'সূচনা', 'meccan', 7), (2, 'البقرة', 'বাকারাহ', 'গরু', 'medinan', 286)`); err != nil {
		t.Fatal(err)
	}
	return m.Service(), bus
}

func TestReciterCatalogAndURLs(t *testing.T) {
	svc, _ := newAudioTestSvc(t)
	list := svc.ListReciters()
	if len(list) < 10 {
		t.Fatalf("expected a curated catalog, got %d", len(list))
	}
	seen := map[string]bool{}
	for _, r := range list {
		if r.ID == "" || r.NameBn == "" || r.NameEn == "" || r.NameAr == "" || r.Style == "" || r.Source == "" {
			t.Fatalf("incomplete reciter: %+v", r)
		}
		if seen[r.ID] {
			t.Fatalf("duplicate reciter id %q", r.ID)
		}
		seen[r.ID] = true
		if r.Style != "murattal" && r.Style != "mujawwad" {
			t.Fatalf("bad style %q for %s", r.Style, r.ID)
		}
		for _, s := range []int{1, 114} {
			u := r.surahURL(s)
			if !strings.HasPrefix(u, "https://") || !strings.HasSuffix(u, ".mp3") {
				t.Fatalf("bad audio URL %q", u)
			}
		}
		if r.template == "" {
			t.Fatalf("missing template for %s", r.ID)
		}
	}
	if _, ok := svc.GetReciter(DefaultReciterID); !ok {
		t.Fatalf("default reciter %q missing", DefaultReciterID)
	}
	if got := mustReciter(t, svc, "alafasy").surahURL(1); got != "https://cdn.islamic.network/quran/audio-surah/128/ar.misharyrashidalafasy/1.mp3" {
		t.Fatalf("alafasy URL = %q", got)
	}
	if got := mustReciter(t, svc, "sudais").surahURL(2); got != "https://cdn.mp3quran.net/audio/abdulrahman-sudais/r1/002.mp3" {
		t.Fatalf("sudais URL = %q", got)
	}
	if got := mustReciter(t, svc, "husary").surahURL(36); got != "https://cdn.mp3quran.net/audio/mahmoud-husary/r1/036.mp3" {
		t.Fatalf("husary URL = %q", got)
	}
}

func mustReciter(t *testing.T, svc *Service, id string) Reciter {
	t.Helper()
	r, ok := svc.GetReciter(id)
	if !ok {
		t.Fatalf("reciter %q not found", id)
	}
	return r
}

func TestGetSurahAudioRemoteAndValidation(t *testing.T) {
	svc, _ := newAudioTestSvc(t)
	a, err := svc.GetSurahAudio("alafasy", 2)
	if err != nil {
		t.Fatal(err)
	}
	if a.Downloaded || a.URL != a.RemoteURL || !strings.HasSuffix(a.RemoteURL, "/2.mp3") {
		t.Fatalf("remote track = %+v", a)
	}
	if a.SurahNameBn != "বাকারাহ" || a.SurahNameAr != "البقرة" {
		t.Fatalf("missing surah metadata: %+v", a)
	}
	for _, tc := range []struct {
		id    string
		surah int
	}{{"nobody", 1}, {"alafasy", 0}, {"alafasy", 115}} {
		if _, err := svc.GetSurahAudio(tc.id, tc.surah); !errors.Is(err, ErrNotFound) {
			t.Fatalf("GetSurahAudio(%q,%d) err = %v, want ErrNotFound", tc.id, tc.surah, err)
		}
	}
	if _, err := svc.DownloadAudio("nobody", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("DownloadAudio invalid reciter err = %v", err)
	}
	if _, err := svc.DownloadAudio("alafasy", 115); !errors.Is(err, ErrNotFound) {
		t.Fatalf("DownloadAudio invalid surah err = %v", err)
	}
}

func fakeAudioServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/bad") {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>blocked</html>"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/missing") {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/small") {
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = w.Write([]byte("tiny"))
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("Content-Length", "4096")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func audioBytes() []byte {
	b := bytes.Repeat([]byte{0x49, 0x44, 0x33, 0x04}, 1024)
	return b
}

func TestDownloadListDeleteLifecycle(t *testing.T) {
	svc, bus := newAudioTestSvc(t)
	srv := fakeAudioServer(t, audioBytes())
	rec := mustReciter(t, svc, "alafasy")

	var payloads []events.AudioProgressPayload
	bus.Subscribe(events.QuranAudioProgress, func(_ string, p any) {
		if pp, ok := p.(events.AudioProgressPayload); ok {
			payloads = append(payloads, pp)
		}
	})
	if err := svc.fetchAudio(context.Background(), rec, 2, srv.URL+"/002.mp3"); err != nil {
		t.Fatal(err)
	}
	if len(payloads) < 2 {
		t.Fatalf("expected start + done progress, got %d", len(payloads))
	}
	last := payloads[len(payloads)-1]
	if !last.Done || last.Error != "" || last.Percent != 100 || last.SurahID != 2 || last.ReciterID != "alafasy" {
		t.Fatalf("final progress = %+v", last)
	}

	a, err := svc.GetSurahAudio("alafasy", 2)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Downloaded || a.URL != AudioMediaPrefix+"alafasy/002.mp3" || a.SizeBytes != int64(len(audioBytes())) {
		t.Fatalf("downloaded track = %+v", a)
	}
	path, err := svc.DownloadedAudioPath("alafasy", 2)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "002.mp3" {
		t.Fatalf("path = %q", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	list, err := svc.ListAudioDownloads()
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	if list[0].SurahID != 2 || list[0].SurahNameBn != "বাকারাহ" || list[0].ReciterID != "alafasy" || list[0].SizeBytes != int64(len(audioBytes())) {
		t.Fatalf("download row = %+v", list[0])
	}

	// Cache is reused: a second download attempt with the real catalog URL is a no-op.
	again, err := svc.DownloadAudio("alafasy", 2)
	if err != nil || !again.Downloaded {
		t.Fatalf("cached DownloadAudio = %+v err=%v", again, err)
	}

	if err := svc.DeleteAudioDownload("alafasy", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file still exists: %v", err)
	}
	list, err = svc.ListAudioDownloads()
	if err != nil || len(list) != 0 {
		t.Fatalf("list after delete = %+v err=%v", list, err)
	}
	a, _ = svc.GetSurahAudio("alafasy", 2)
	if a.Downloaded || a.URL != a.RemoteURL {
		t.Fatalf("track after delete = %+v", a)
	}
}

func TestFetchAudioRejectsBadResponses(t *testing.T) {
	svc, _ := newAudioTestSvc(t)
	srv := fakeAudioServer(t, audioBytes())
	rec := mustReciter(t, svc, "alafasy")
	for _, suffix := range []string{"/missing.mp3", "/bad.mp3", "/small.mp3"} {
		if err := svc.fetchAudio(context.Background(), rec, 1, srv.URL+suffix); err == nil {
			t.Fatalf("fetch %s should fail", suffix)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(svc.audioDir(), "alafasy"))
	if len(entries) != 0 {
		t.Fatalf("partial files left behind: %v", entries)
	}
}

func TestServeAudioLocalFileAndRanges(t *testing.T) {
	svc, _ := newAudioTestSvc(t)
	srv := fakeAudioServer(t, audioBytes())
	if err := svc.fetchAudio(context.Background(), mustReciter(t, svc, "alafasy"), 2, srv.URL+"/002.mp3"); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, AudioMediaPrefix+"alafasy/002.mp3", nil)
	req.Header.Set("Range", "bytes=0-9")
	if !svc.ServeAudio(rec, req) {
		t.Fatal("ServeAudio should handle media prefix")
	}
	res := rec.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d, want 206", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "audio/mpeg" {
		t.Fatalf("content type = %q", ct)
	}
	buf, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, audioBytes()[:10]) {
		t.Fatalf("range body mismatch: %x", buf)
	}

	// Not handled: normal frontend asset path.
	rec2 := httptest.NewRecorder()
	if svc.ServeAudio(rec2, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)) {
		t.Fatal("ServeAudio must ignore non-media paths")
	}

	// Invalid or missing media paths become 404.
	for _, path := range []string{
		AudioMediaPrefix + "alafasy/001.mp3",
		AudioMediaPrefix + "nobody/002.mp3",
		AudioMediaPrefix + "alafasy/999.mp3",
		AudioMediaPrefix + "alafasy/2.mp3",
		AudioMediaPrefix + "../alafasy/002.mp3",
	} {
		w := httptest.NewRecorder()
		if !svc.ServeAudio(w, httptest.NewRequest(http.MethodGet, path, nil)) {
			t.Fatalf("expected handled for %s", path)
		}
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, w.Code)
		}
	}

	// DownloadedAudioPath rejects traversal/invalid ids.
	if _, err := svc.DownloadedAudioPath("../alafasy", 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("traversal err = %v", err)
	}
}
