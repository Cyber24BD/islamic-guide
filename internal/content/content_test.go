package content_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"islamic-guide/internal/content"
	"islamic-guide/internal/features/duas"
	"islamic-guide/internal/features/hadith"
	"islamic-guide/internal/features/quran"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/packs"
	"islamic-guide/internal/kernel/store"
)

func newContentEnv(t *testing.T) (*store.Store, *content.Registry) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	migrations := append([]store.Migration{}, quran.NewModule(st, nil).Migrations()...)
	migrations = append(migrations, hadith.NewModule(st, nil).Migrations()...)
	migrations = append(migrations, duas.NewModule(st, nil).Migrations()...)
	if _, err := st.Migrate(migrations); err != nil {
		t.Fatal(err)
	}
	return st, content.NewRegistry(st, "0.1.0", nil)
}

func zipWithEntries(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestArchiveSafetyLimits(t *testing.T) {
	cases := map[string][]byte{
		"missing manifest": zipWithEntries(t, map[string][]byte{"data.json": []byte("[]")}),
		"traversal":        zipWithEntries(t, map[string][]byte{"../evil.json": []byte("[]"), "manifest.json": []byte("{}")}),
		"absolute":         zipWithEntries(t, map[string][]byte{"/evil.json": []byte("[]"), "manifest.json": []byte("{}")}),
		"backslash":        zipWithEntries(t, map[string][]byte{"a\\b.json": []byte("[]"), "manifest.json": []byte("{}")}),
	}
	for name, raw := range cases {
		if _, err := content.OpenArchive(raw); !errors.Is(err, content.ErrUnsafeArchive) {
			t.Errorf("%s: expected ErrUnsafeArchive, got %v", name, err)
		}
	}
	// Too many entries.
	many := map[string][]byte{"manifest.json": []byte("{}")}
	for i := 0; i < content.MaxEntries+1; i++ {
		many[string(rune('a'+i%26))+string(rune('a'+i/26))] = []byte("x")
	}
	if _, err := content.OpenArchive(zipWithEntries(t, many)); !errors.Is(err, content.ErrUnsafeArchive) {
		t.Errorf("too many entries: got %v", err)
	}
	// Not a zip at all.
	if _, err := content.OpenArchive([]byte("not a zip")); !errors.Is(err, content.ErrUnsafeArchive) {
		t.Errorf("garbage: got %v", err)
	}
}

func tinyTafsirPack(t *testing.T, id, minVersion string, texts []string, breakChecksum bool) []byte {
	t.Helper()
	rows := make([]map[string]any, 0, len(texts))
	for i, txt := range texts {
		rows = append(rows, map[string]any{"tafsir_id": id, "surah_id": 1, "ayah": i + 1, "text_bn": txt})
	}
	data, _ := json.Marshal(rows)
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	if breakChecksum {
		sha = string(bytes.Repeat([]byte("0"), 64))
	}
	m := packs.Manifest{
		ID: id, Version: "1.0.0", Kind: packs.KindQuranTafsir, Language: "bn", Title: "Test Tafsir",
		Source: "test", License: "test", MinAppVersion: minVersion, RowCount: len(rows),
		Files:     []packs.FileSpec{{Table: "quran_tafsir", File: "tafsir.json", SHA256: sha, Rows: len(rows), Format: "json"}},
		DataScope: &packs.DataScope{Column: "tafsir_id", Value: id},
	}
	raw, err := content.BuildArchive(m, map[string][]byte{"tafsir.json": data})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestInstallChecksumVersionGateAndIdempotency(t *testing.T) {
	st, reg := newContentEnv(t)
	ctx := context.Background()
	if err := reg.InstallBundled(ctx); err != nil {
		t.Fatal(err)
	}
	var before int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM ayahs`).Scan(&before)
	if before != 6236 {
		t.Fatalf("ayahs after bundled = %d", before)
	}
	// Second install is a no-op fast path.
	if err := reg.InstallBundled(ctx); err != nil {
		t.Fatal(err)
	}
	var after int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM ayahs`).Scan(&after)
	if after != before {
		t.Fatalf("ayahs changed after reinstall: %d -> %d", before, after)
	}
	var packCount int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM content_packs`).Scan(&packCount)
	if packCount != 4 {
		t.Fatalf("content_packs = %d, want 4", packCount)
	}
	// Checksum failure rejects before writing.
	if _, err := reg.InstallArchive(ctx, tinyTafsirPack(t, "tafsir-bad", "", []string{"a", "b"}, true), false); err == nil {
		t.Fatal("expected checksum failure")
	}
	var n int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM quran_tafsir`).Scan(&n)
	if n != 0 {
		t.Fatalf("bad pack wrote %d rows", n)
	}
	// Version gate rejects newer minAppVersion.
	if _, err := reg.InstallArchive(ctx, tinyTafsirPack(t, "tafsir-future", "9.0.0", []string{"a"}, false), false); err == nil {
		t.Fatal("expected version gate error")
	}
	// Valid pack installs, scoped replace works per pack, re-install idempotent.
	good := tinyTafsirPack(t, "tafsir-ok", "0.1.0", []string{"one", "two"}, false)
	if _, err := reg.InstallArchive(ctx, good, false); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.InstallArchive(ctx, good, false); err != nil {
		t.Fatal(err)
	}
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM quran_tafsir WHERE tafsir_id='tafsir-ok'`).Scan(&n)
	if n != 2 {
		t.Fatalf("tafsir rows = %d, want 2", n)
	}
	// A second tafsir pack with the same table does not wipe the first (scoped replace).
	other := tinyTafsirPack(t, "tafsir-other", "", []string{"three"}, false)
	if _, err := reg.InstallArchive(ctx, other, false); err != nil {
		t.Fatal(err)
	}
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM quran_tafsir`).Scan(&n)
	if n != 3 {
		t.Fatalf("total tafsir rows = %d, want 3", n)
	}
}

func TestEmbeddedHadithCollectionsAndBanglaBooks(t *testing.T) {
	st, reg := newContentEnv(t)
	ctx := context.Background()
	for _, id := range []string{"hadith-abudawud", "hadith-tirmidhi", "hadith-nasai", "hadith-ibnmajah", "hadith-malik"} {
		if _, err := reg.InstallEmbedded(ctx, id); err != nil {
			t.Fatalf("install %s: %v", id, err)
		}
	}
	var n int
	wantRows := map[string]int{"abudawud": 5274, "tirmidhi": 3998, "nasai": 5765, "ibnmajah": 4343, "malik": 1858}
	for id, want := range wantRows {
		_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths WHERE collection_id=?`, id).Scan(&n)
		if n != want {
			t.Fatalf("%s rows = %d, want %d", id, n, want)
		}
		_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadith_books WHERE collection_id=? AND name_bn = ''`, id).Scan(&n)
		if n != 0 {
			t.Fatalf("%s has %d empty book names", id, n)
		}
		_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadith_books WHERE collection_id=? AND name_bn = name_en`, id).Scan(&n)
		if n != 0 {
			t.Fatalf("%s has %d untranslated book names", id, n)
		}
	}
	var bookBn string
	if err := st.DB().QueryRow(`SELECT name_bn FROM hadith_books WHERE collection_id='abudawud' AND book_number=1`).Scan(&bookBn); err != nil {
		t.Fatal(err)
	}
	if bookBn != "পবিত্রতা (কিতাবুত তাহারাহ)" {
		t.Fatalf("abudawud book 1 name = %q", bookBn)
	}
	var bn, grade string
	if err := st.DB().QueryRow(`SELECT text_bn, grade FROM hadiths WHERE collection_id='malik' AND hadith_number='1'`).Scan(&bn, &grade); err != nil {
		t.Fatal(err)
	}
	if bn == "" || grade == "" {
		t.Fatalf("malik hadith 1 empty: bn=%q grade=%q", bn, grade)
	}
	var collections int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadith_collections`).Scan(&collections)
	if collections != 5 {
		t.Fatalf("installed collections = %d, want 5", collections)
	}
}

func TestOptionalPackInstallEmitsStagedProgress(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	migrations := append([]store.Migration{}, quran.NewModule(st, nil).Migrations()...)
	migrations = append(migrations, hadith.NewModule(st, nil).Migrations()...)
	migrations = append(migrations, duas.NewModule(st, nil).Migrations()...)
	if _, err := st.Migrate(migrations); err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus()
	reg := content.NewRegistry(st, "0.1.0", bus)
	var got []events.ProgressPayload
	bus.Subscribe(events.ContentProgress, func(_ string, p any) {
		if pp, ok := p.(events.ProgressPayload); ok {
			got = append(got, pp)
		}
	})
	if _, err := reg.InstallEmbedded(context.Background(), "hadith-nawawi"); err != nil {
		t.Fatal(err)
	}
	if len(got) < 3 {
		t.Fatalf("progress events = %d, want staged events", len(got))
	}
	first, last := got[0], got[len(got)-1]
	if first.Operation != "install" || first.Message != "hadith-nawawi" || first.Percent >= 100 || first.Done {
		t.Fatalf("first progress = %+v", first)
	}
	if !last.Done || last.Percent != 100 || last.Error != "" || last.Message != "hadith-nawawi" {
		t.Fatalf("final progress = %+v", last)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Percent < got[i-1].Percent {
			t.Fatalf("progress regressed: %+v -> %+v", got[i-1], got[i])
		}
	}
}

func TestRemoveOptionalPackAndVacuum(t *testing.T) {
	st, reg := newContentEnv(t)
	ctx := context.Background()
	if err := reg.InstallBundled(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.InstallEmbedded(ctx, "hadith-muslim"); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.InstallEmbedded(ctx, "quran-translation-bn-zohurul"); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths WHERE collection_id='muslim'`).Scan(&n)
	if n == 0 {
		t.Fatal("muslim hadiths not imported")
	}
	// Scalars removed from a surviving collection must stay untouched.
	var bukhari int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths WHERE collection_id='bukhari'`).Scan(&bukhari)
	removed, err := reg.RemoveWithCompact(ctx, "hadith-muslim")
	if err != nil || removed == 0 {
		t.Fatalf("remove muslim: removed=%d err=%v", removed, err)
	}
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths WHERE collection_id='muslim'`).Scan(&n)
	if n != 0 {
		t.Fatalf("muslim rows remain: %d", n)
	}
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadiths WHERE collection_id='bukhari'`).Scan(&n)
	if n != bukhari {
		t.Fatalf("bukhari rows changed: %d -> %d", bukhari, n)
	}
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM hadith_collections WHERE id='muslim'`).Scan(&n)
	if n != 0 {
		t.Fatalf("muslim collection row remains")
	}
	if free := reg.FreePages(); free != 0 {
		t.Fatalf("freelist after compact = %d, want 0", free)
	}
	// Translation removal only removes that translation.
	if err := reg.Remove(ctx, "quran-translation-bn-zohurul"); err != nil {
		t.Fatal(err)
	}
	var trs int
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM quran_translation_meta`).Scan(&trs)
	if trs != 1 {
		t.Fatalf("translations after remove = %d, want 1", trs)
	}
	_ = st.DB().QueryRow(`SELECT COUNT(*) FROM quran_translations`).Scan(&n)
	if n != 6236 {
		t.Fatalf("translation rows after remove = %d, want 6236", n)
	}
	if err := reg.Remove(ctx, "hadith-bukhari"); err == nil {
		t.Fatal("bundled pack must not be removable")
	}
}

func TestDownloaderHTTPSAndChecksum(t *testing.T) {
	payload := []byte("pack-archive-bytes")
	sum := sha256.Sum256(payload)
	sha := hex.EncodeToString(sum[:])
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/404" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	d := content.NewDownloader(dir, nil)
	d.Client = srv.Client()
	ctx := context.Background()
	if _, err := d.Fetch(ctx, "http://example.com/pack.zip", sha); err == nil {
		t.Fatal("plain http must be rejected")
	}
	if _, err := d.Fetch(ctx, srv.URL+"/pack.zip", string(bytes.Repeat([]byte("a"), 64))); !errors.Is(err, content.ErrChecksumMismatch) {
		t.Fatalf("wrong checksum: got %v", err)
	}
	if _, err := d.Fetch(ctx, srv.URL+"/404", sha); err == nil {
		t.Fatal("expected status error")
	}
	d.MaxSize = int64(len(payload) - 1)
	if _, err := d.Fetch(ctx, srv.URL+"/pack.zip", sha); err == nil {
		t.Fatal("expected size limit error")
	}
	d.MaxSize = 1024
	got, err := d.Fetch(ctx, srv.URL+"/pack.zip", sha)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("payload mismatch")
	}
	if _, err := os.Stat(filepath.Join(dir, "content", sha+".zip")); err != nil {
		t.Fatalf("staged file missing: %v", err)
	}
}

func TestDownloaderInterruptedStreamStagesNothing(t *testing.T) {
	payload := []byte("pack-archive-bytes")
	sum := sha256.Sum256(payload)
	sha := hex.EncodeToString(sum[:])
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)*100))
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	d := content.NewDownloader(dir, nil)
	d.Client = srv.Client()
	if _, err := d.Fetch(context.Background(), srv.URL+"/pack.zip", sha); err == nil {
		t.Fatal("expected an interrupted download to fail")
	}
	for _, name := range []string{sha + ".zip", sha + ".zip.part"} {
		if _, err := os.Stat(filepath.Join(dir, "content", name)); err == nil {
			t.Fatalf("interrupted download left %s behind", name)
		}
	}
}
