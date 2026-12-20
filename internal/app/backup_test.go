package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"islamic-guide/internal/app"
	"islamic-guide/internal/features/backup"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/scheduler"
)

func TestBackupRestoreRoundTripRuntime(t *testing.T) {
	rt := startTestRuntime(t)

	if tool, err := rt.Tools.Get("backup_now"); err != nil || tool.Kind != "write" {
		t.Fatalf("backup_now tool = %+v err=%v", tool, err)
	}
	if tool, err := rt.Tools.Get("backup_list"); err != nil || tool.Kind != "read" {
		t.Fatalf("backup_list tool = %+v err=%v", tool, err)
	}

	first, err := rt.Journal.Create(journal.EntryInput{Title: "First entry", Body: "original body", EntryDate: "2026-12-20"})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Store.SetSetting("theme", "dark"); err != nil {
		t.Fatal(err)
	}
	att, err := rt.Store.SaveAttachment("journal", first.ID, "note.txt", "text/plain", []byte("attachment v1"))
	if err != nil {
		t.Fatal(err)
	}
	attPath := filepath.Join(rt.Paths.Attach, filepath.FromSlash(att.Path))

	var mu sync.Mutex
	var stages []string
	var changes []string
	rt.Bus.Subscribe(events.BackupProgress, func(name string, payload any) {
		if p, ok := payload.(events.BackupProgressPayload); ok {
			mu.Lock()
			stages = append(stages, p.Stage+"@"+strings.TrimSpace(p.Message))
			mu.Unlock()
		}
	})
	rt.Bus.Subscribe(events.Changed, func(name string, payload any) {
		if p, ok := payload.(events.ChangedPayload); ok {
			mu.Lock()
			changes = append(changes, p.Module+":"+p.Action)
			mu.Unlock()
		}
	})

	item, err := rt.Backup.CreateBackup(context.Background(), backup.TriggerManual)
	if err != nil {
		t.Fatalf("create backup: %v", err)
	}
	if item.Path == "" || item.SizeBytes <= 0 || item.Trigger != backup.TriggerManual {
		t.Fatalf("unexpected backup item: %+v", item)
	}
	val := rt.Backup.ValidateBackup(item.Path)
	if !val.OK || val.Manifest == nil {
		t.Fatalf("backup validation failed: %+v", val)
	}
	if val.Manifest.RowCounts["journal_entries"] != 1 || len(val.Manifest.Packs) < 4 {
		t.Fatalf("unexpected manifest: counts=%v packs=%+v", val.Manifest.RowCounts, val.Manifest.Packs)
	}
	packIDs := map[string]bool{}
	for _, p := range val.Manifest.Packs {
		packIDs[p.ID] = true
	}
	for _, want := range []string{"quran-text", "quran-translation-bn-default", "quran-surah-info", "hadith-bukhari", "duas-core"} {
		if !packIDs[want] {
			t.Fatalf("manifest missing pack %s: %+v", want, val.Manifest.Packs)
		}
	}

	// Mutate data after the backup.
	if _, err := rt.Journal.Create(journal.EntryInput{Title: "Second entry", Body: "after backup", EntryDate: "2026-12-20"}); err != nil {
		t.Fatal(err)
	}
	if err := rt.Journal.Delete(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := rt.Store.SetSetting("theme", "light"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(attPath, []byte("mutated attachment"), 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := rt.Backup.RestoreBackup(context.Background(), item.Path, backup.RestoreOptions{})
	if err != nil {
		t.Fatalf("restore backup: %v", err)
	}
	if res.SafetyBackup == nil || res.SafetyBackup.Trigger != backup.TriggerPreRestore {
		t.Fatalf("safety backup missing: %+v", res.SafetyBackup)
	}
	if len(res.Packs.Missing) != 0 || len(res.Packs.Added) != 0 {
		t.Fatalf("unexpected pack diff: %+v", res.Packs)
	}
	if err := rt.Store.IntegrityCheck(); err != nil {
		t.Fatalf("integrity after restore: %v", err)
	}
	if !rt.Scheduler.Running() {
		t.Fatal("scheduler should be running after restore")
	}

	page, err := rt.Journal.List(journal.Filter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("journal list after restore: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Title != "First entry" {
		t.Fatalf("journal after restore = %+v", page)
	}
	got, err := rt.Journal.Get(first.ID)
	if err != nil || got.Body != "original body" {
		t.Fatalf("restored entry = %+v err=%v", got, err)
	}
	if theme := rt.Store.GetSettingDefault("theme", ""); theme != "dark" {
		t.Fatalf("theme after restore = %q, want dark", theme)
	}
	body, err := os.ReadFile(attPath)
	if err != nil || string(body) != "attachment v1" {
		t.Fatalf("attachment after restore = %q err=%v", body, err)
	}

	items, err := rt.Backup.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("backups after restore = %+v", items)
	}
	triggers := map[string]bool{}
	for _, it := range items {
		triggers[it.Trigger] = true
	}
	if !triggers[backup.TriggerManual] || !triggers[backup.TriggerPreRestore] {
		t.Fatalf("triggers after restore = %+v", triggers)
	}

	// The runtime stays fully usable after the restore.
	if _, err := rt.Journal.Create(journal.EntryInput{Title: "After restore", Body: "works", EntryDate: "2026-12-20"}); err != nil {
		t.Fatalf("create after restore: %v", err)
	}
	if _, err := rt.Home.Dashboard(); err != nil {
		t.Fatalf("home dashboard after restore: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	stageSet := map[string]bool{}
	for _, s := range stages {
		stageSet[strings.SplitN(s, "@", 2)[0]] = true
	}
	for _, want := range []string{"snapshot", "manifest", "zip", "done", "validate", "extract", "swap", "settings", "packs"} {
		if !stageSet[want] {
			t.Fatalf("missing progress stage %q (%v)", want, stages)
		}
	}
	changeSet := map[string]bool{}
	for _, c := range changes {
		changeSet[c] = true
	}
	for _, want := range []string{"backup:created", "backup:restored", "settings:restored", "content:restored"} {
		if !changeSet[want] {
			t.Fatalf("missing change event %q (%v)", want, changes)
		}
	}
}

func TestScheduledBackupRunsOnStartupWhenStale(t *testing.T) {
	dir := t.TempDir()
	rt1, err := app.Start(app.Config{DataDir: dir, DisableServer: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt1.Backup.SetAuto(true, "02:00"); err != nil {
		_ = rt1.Close()
		t.Fatal(err)
	}
	if err := rt1.Close(); err != nil {
		t.Fatal(err)
	}

	rt2, err := app.Start(app.Config{DataDir: dir, DisableServer: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rt2.Close() }()

	deadline := time.Now().Add(8 * time.Second)
	var items []backup.Item
	for time.Now().Before(deadline) {
		items, err = rt2.Backup.ListBackups()
		if err == nil && len(items) >= 1 && items[0].Trigger == backup.TriggerScheduled {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(items) == 0 || items[0].Trigger != backup.TriggerScheduled {
		t.Fatalf("startup stale check did not create a scheduled backup: %+v err=%v", items, err)
	}
	var job scheduler.Status
	foundJob := false
	for _, st := range rt2.Scheduler.Statuses() {
		if st.Name == "backup_auto" {
			foundJob = true
			job = st
		}
	}
	if !foundJob {
		t.Fatalf("backup_auto job not registered: %+v", rt2.Scheduler.Statuses())
	}
	// The backup file can become visible just before the job runner records its
	// completion status, so wait for the scheduler counter to settle.
	for time.Now().Before(deadline) && (job.RunCount < 1 || job.LastError != "") {
		time.Sleep(100 * time.Millisecond)
		for _, st := range rt2.Scheduler.Statuses() {
			if st.Name == "backup_auto" {
				job = st
			}
		}
	}
	if job.RunCount < 1 || job.LastError != "" {
		t.Fatalf("backup_auto job status = %+v", job)
	}
	status, err := rt2.Backup.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.Backups != 1 || status.LastRun == nil || status.LastRun.Trigger != backup.TriggerScheduled {
		t.Fatalf("unexpected backup status: %+v", status)
	}
}
