package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

type fakePacks struct {
	mu        sync.Mutex
	installed []ManifestPack
	ensureAdd []ManifestPack
}

func (f *fakePacks) InstalledPacks(ctx context.Context) ([]ManifestPack, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ManifestPack(nil), f.installed...), nil
}

func (f *fakePacks) EnsureBundled(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.installed = append(f.installed, f.ensureAdd...)
	f.ensureAdd = nil
	return nil
}

func (f *fakePacks) set(packs ...ManifestPack) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.installed = append([]ManifestPack(nil), packs...)
}

type testEnv struct {
	dir    string
	dbPath string
	st     *store.Store
	bus    *events.Bus
	packs  *fakePacks
	svc    *Service

	mu       sync.Mutex
	now      time.Time
	progress []events.BackupProgressPayload
	changed  []events.ChangedPayload
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "islamic-guide.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	packs := &fakePacks{installed: []ManifestPack{{ID: "quran-text", Version: "1.0.0", Checksum: "abc123"}}}
	env := &testEnv{
		dir: dir, dbPath: dbPath, st: st, bus: bus, packs: packs,
		now: time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local),
	}
	bus.Subscribe(events.BackupProgress, func(name string, payload any) {
		if p, ok := payload.(events.BackupProgressPayload); ok {
			env.mu.Lock()
			env.progress = append(env.progress, p)
			env.mu.Unlock()
		}
	})
	bus.Subscribe(events.Changed, func(name string, payload any) {
		if p, ok := payload.(events.ChangedPayload); ok {
			env.mu.Lock()
			env.changed = append(env.changed, p)
			env.mu.Unlock()
		}
	})
	env.svc = NewService(Deps{
		Paths: Paths{
			DataDir:           dir,
			DBPath:            dbPath,
			AttachDir:         filepath.Join(dir, "attachments"),
			DefaultBackupsDir: filepath.Join(dir, "backups"),
		},
		Store:      st,
		Bus:        bus,
		Packs:      packs,
		AppVersion: "0.1.0-test",
		Migrations: nil,
		Now: func() time.Time {
			env.mu.Lock()
			defer env.mu.Unlock()
			return env.now
		},
	})
	return env
}

func (e *testEnv) setNow(t time.Time) {
	e.mu.Lock()
	e.now = t
	e.mu.Unlock()
}

func (e *testEnv) progressSnapshot() []events.BackupProgressPayload {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]events.BackupProgressPayload(nil), e.progress...)
}

func (e *testEnv) changedSnapshot() []events.ChangedPayload {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]events.ChangedPayload(nil), e.changed...)
}

func (e *testEnv) mustBackup(t *testing.T) Item {
	t.Helper()
	item, err := e.svc.CreateBackup(context.Background(), TriggerManual)
	if err != nil {
		t.Fatalf("create backup: %v", err)
	}
	return item
}

type testZipEntry struct {
	Name string
	Body []byte
	Mode os.FileMode
}

func readZipEntries(t *testing.T, path string) []testZipEntry {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open zip %s: %v", path, err)
	}
	defer zr.Close()
	var out []testZipEntry
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open entry %s: %v", f.Name, err)
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read entry %s: %v", f.Name, err)
		}
		out = append(out, testZipEntry{Name: f.Name, Body: body, Mode: f.Mode()})
	}
	return out
}

func writeZipEntries(t *testing.T, path string, entries []testZipEntry) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		fh := &zip.FileHeader{Name: e.Name, Method: zip.Deflate}
		mode := e.Mode
		if mode == 0 {
			mode = 0o644
		}
		fh.SetMode(mode)
		w, err := zw.CreateHeader(fh)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", e.Name, err)
		}
		if _, err := w.Write(e.Body); err != nil {
			t.Fatalf("write zip entry %s: %v", e.Name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write zip %s: %v", path, err)
	}
}

func rewriteZipEntry(t *testing.T, path, name string, body []byte) {
	t.Helper()
	entries := readZipEntries(t, path)
	found := false
	for i := range entries {
		if entries[i].Name == name {
			entries[i].Body = body
			found = true
		}
	}
	if !found {
		t.Fatalf("zip entry %s not found", name)
	}
	writeZipEntries(t, path, entries)
}

func addZipEntry(t *testing.T, path string, entry testZipEntry) {
	t.Helper()
	entries := readZipEntries(t, path)
	entries = append(entries, entry)
	writeZipEntries(t, path, entries)
}

func zipEntryMap(t *testing.T, path string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, e := range readZipEntries(t, path) {
		out[e.Name] = e.Body
	}
	return out
}

func TestBackupRestoreRoundTrip(t *testing.T) {
	env := newTestEnv(t)
	if err := env.st.SetSetting("theme", "dark"); err != nil {
		t.Fatal(err)
	}
	if err := env.st.SetSetting("profile_name", "আব্দুল্লাহ"); err != nil {
		t.Fatal(err)
	}
	if err := env.st.SetSetting("test_secret_token", "should-not-leak"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := env.st.LogActivity("journal", int64(i+1), "create", "before backup", "user"); err != nil {
			t.Fatal(err)
		}
	}
	att, err := env.st.SaveAttachment("journal", 1, "note.txt", "text/plain", []byte("hello attachment"))
	if err != nil {
		t.Fatal(err)
	}
	attPath := filepath.Join(env.dir, "attachments", filepath.FromSlash(att.Path))

	item := env.mustBackup(t)
	if item.RunID <= 0 || item.Path == "" || item.FileName == "" || item.SizeBytes <= 0 {
		t.Fatalf("unexpected backup item: %+v", item)
	}
	if item.Trigger != TriggerManual || item.Status != StatusOK {
		t.Fatalf("unexpected trigger/status: %+v", item)
	}
	info, err := os.Stat(item.Path)
	if err != nil || info.Size() != item.SizeBytes {
		t.Fatalf("backup file stat: %v size=%d want=%d", err, info.Size(), item.SizeBytes)
	}

	// Inspect archive contents: manifest, settings without secrets, attachments.
	entries := zipEntryMap(t, item.Path)
	if _, ok := entries[dbEntryName]; !ok {
		t.Fatal("archive is missing the database entry")
	}
	if strings.Contains(string(entries[settingsEntryName]), "test_secret_token") {
		t.Fatal("settings.json contains a secret-like key")
	}
	if !strings.Contains(string(entries[settingsEntryName]), `"theme": "dark"`) {
		t.Fatal("settings.json does not include the theme setting")
	}
	attEntry := attachEntryPrefix + filepath.ToSlash(att.Path)
	if string(entries[attEntry]) != "hello attachment" {
		t.Fatalf("attachment entry %q missing or wrong: %q", attEntry, entries[attEntry])
	}

	validation := env.svc.ValidateBackup(item.Path)
	if !validation.OK || validation.Manifest == nil || len(validation.Problems) > 0 {
		t.Fatalf("validation failed: %+v", validation)
	}
	m := validation.Manifest
	if m.Format != FormatName || m.FormatVersion != FormatVersion || m.AppVersion != "0.1.0-test" {
		t.Fatalf("unexpected manifest header: %+v", m)
	}
	if m.SchemaVersion < 1 || len(m.DBSHA256) != 64 || m.DBSize <= 0 {
		t.Fatalf("unexpected manifest db info: %+v", m)
	}
	if len(m.Packs) != 1 || m.Packs[0].ID != "quran-text" {
		t.Fatalf("manifest packs = %+v", m.Packs)
	}
	if m.RowCounts["activity_log"] != 3 || m.RowCounts["attachments"] != 1 {
		t.Fatalf("manifest row counts = %+v", m.RowCounts)
	}
	if validation.Attachments != 1 || validation.Entries < 4 {
		t.Fatalf("unexpected validation counts: %+v", validation)
	}

	status, err := env.svc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.Backups != 1 || status.TotalBytes != item.SizeBytes || status.LastRun == nil || status.LastRun.ID != item.RunID {
		t.Fatalf("unexpected status: %+v", status)
	}
	if status.LastBackupAt == "" || status.Running {
		t.Fatalf("unexpected status timestamps: %+v", status)
	}

	// Mutate everything that a backup covers.
	env.setNow(env.now.Add(5 * time.Minute))
	if err := env.st.LogActivity("journal", 99, "create", "after backup", "user"); err != nil {
		t.Fatal(err)
	}
	if err := env.st.SetSetting("theme", "light"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(attPath, []byte("mutated"), 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{})
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if res.SafetyBackup == nil || res.SafetyBackup.Trigger != TriggerPreRestore || res.SafetyBackup.Status != StatusOK {
		t.Fatalf("safety backup = %+v", res.SafetyBackup)
	}
	if res.AppliedSettings == 0 || res.RestoredAt == "" || res.RestoredFrom != item.Path {
		t.Fatalf("unexpected restore result: %+v", res)
	}
	if got := env.st.GetSettingDefault("theme", ""); got != "dark" {
		t.Fatalf("theme after restore = %q, want dark", got)
	}
	var beforeCount, afterCount int
	_ = env.st.DB().QueryRow(`SELECT COUNT(*) FROM activity_log WHERE message='before backup'`).Scan(&beforeCount)
	_ = env.st.DB().QueryRow(`SELECT COUNT(*) FROM activity_log WHERE message='after backup'`).Scan(&afterCount)
	if beforeCount != 3 || afterCount != 0 {
		t.Fatalf("activity rows after restore: before=%d after=%d", beforeCount, afterCount)
	}
	restored, err := os.ReadFile(attPath)
	if err != nil || string(restored) != "hello attachment" {
		t.Fatalf("attachment after restore = %q, err=%v", restored, err)
	}
	if err := env.st.IntegrityCheck(); err != nil {
		t.Fatalf("integrity after restore: %v", err)
	}

	// The runtime stays usable after restore.
	if err := env.st.LogActivity("journal", 5, "create", "after restore", "user"); err != nil {
		t.Fatalf("write after restore: %v", err)
	}

	// Safety backup and original both appear in the list.
	items, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("backups after restore = %d, want 2 (%+v)", len(items), items)
	}
	triggers := map[string]bool{}
	for _, it := range items {
		triggers[it.Trigger] = true
	}
	if !triggers[TriggerPreRestore] || !triggers[TriggerManual] {
		t.Fatalf("expected manual + pre_restore backups, got %+v", triggers)
	}

	// Progress and change events were emitted.
	stages := map[string]bool{}
	for _, p := range env.progressSnapshot() {
		stages[p.Stage] = true
	}
	for _, want := range []string{"snapshot", "manifest", "zip", "done", "validate", "extract", "quiesce", "swap", "settings", "packs"} {
		if !stages[want] {
			t.Fatalf("missing progress stage %q (have %v)", want, stages)
		}
	}
	actions := map[string]bool{}
	for _, c := range env.changedSnapshot() {
		actions[c.Module+":"+c.Action] = true
	}
	if !actions["backup:created"] || !actions["backup:restored"] || !actions["settings:restored"] || !actions["content:restored"] {
		t.Fatalf("missing changed events: %v", actions)
	}
}

// failingAfterHost wraps defaultHost and fails AfterRestore once to verify the
// old database is put back when the restored one cannot be opened.
type failingAfterHost struct {
	svc      *Service
	failOnce bool
}

func (h *failingAfterHost) BeforeRestore(ctx context.Context) error {
	return defaultHost{svc: h.svc}.BeforeRestore(ctx)
}

func (h *failingAfterHost) AfterRestore(ctx context.Context) error {
	if h.failOnce {
		h.failOnce = false
		return errors.New("simulated reopen failure")
	}
	return defaultHost{svc: h.svc}.AfterRestore(ctx)
}

func (h *failingAfterHost) Resume(ctx context.Context) error { return nil }

func TestRestoreRollsBackWhenReopenFails(t *testing.T) {
	env := newTestEnv(t)
	if err := env.st.LogActivity("journal", 1, "create", "original", "user"); err != nil {
		t.Fatal(err)
	}
	item := env.mustBackup(t)
	if err := env.st.LogActivity("journal", 2, "create", "mutated", "user"); err != nil {
		t.Fatal(err)
	}
	env.svc.host = &failingAfterHost{svc: env.svc, failOnce: true}
	_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
	if err == nil || !strings.Contains(err.Error(), "simulated reopen failure") {
		t.Fatalf("expected reopen failure, got %v", err)
	}
	var mutated int
	if err := env.st.DB().QueryRow(`SELECT COUNT(*) FROM activity_log WHERE message='mutated'`).Scan(&mutated); err != nil {
		t.Fatalf("store not usable after rollback: %v", err)
	}
	if mutated != 1 {
		t.Fatalf("old database was not restored: mutated=%d", mutated)
	}
	if _, err := os.Stat(env.dbPath + ".restore-old"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rollback left restore-old behind: %v", err)
	}
}

func TestListBackupsSortsNewestFirstAndDelete(t *testing.T) {
	env := newTestEnv(t)
	first := env.mustBackup(t)
	env.setNow(env.now.Add(time.Minute))
	second := env.mustBackup(t)
	items, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].FileName != second.FileName || items[1].FileName != first.FileName {
		t.Fatalf("unexpected order: %+v", items)
	}
	names := []string{items[0].FileName, items[1].FileName}
	sort.Strings(names)
	if names[0] >= names[1] {
		t.Fatalf("expected distinct backup names: %v", names)
	}
	if err := env.svc.DeleteBackup(first.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted backup still exists: %v", err)
	}
	if err := env.svc.DeleteBackup(first.Path); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err = %v, want ErrNotFound", err)
	}
	outside := filepath.Join(env.dir, "outside-"+first.FileName)
	if err := os.WriteFile(outside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.DeleteBackup(outside); !errors.Is(err, ErrValidation) {
		t.Fatalf("outside delete err = %v, want ErrValidation", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("outside file should remain: %v", err)
	}
}
