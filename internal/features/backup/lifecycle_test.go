package backup

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRetentionPrunesOldBackups(t *testing.T) {
	env := newTestEnv(t)
	if _, err := env.svc.SetRetention(2); err != nil {
		t.Fatal(err)
	}
	first := env.mustBackup(t)
	env.setNow(env.now.Add(time.Minute))
	second := env.mustBackup(t)
	env.setNow(env.now.Add(time.Minute))
	third := env.mustBackup(t)

	items, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("retention 2 kept %d backups: %+v", len(items), items)
	}
	if items[0].FileName != third.FileName || items[1].FileName != second.FileName {
		t.Fatalf("unexpected kept backups: %+v", items)
	}
	if _, err := os.Stat(first.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("oldest backup should be pruned: %v", err)
	}
	var okRuns int
	if err := env.st.DB().QueryRow(`SELECT COUNT(*) FROM backup_runs WHERE status='ok' AND path<>''`).Scan(&okRuns); err != nil {
		t.Fatal(err)
	}
	if okRuns != 2 {
		t.Fatalf("backup_runs rows after prune = %d, want 2", okRuns)
	}

	// Lowering retention prunes immediately.
	if _, err := env.svc.SetRetention(1); err != nil {
		t.Fatal(err)
	}
	items, err = env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].FileName != third.FileName {
		t.Fatalf("retention 1 kept %+v", items)
	}
	if _, err := env.svc.SetRetention(0); !errors.Is(err, ErrValidation) {
		t.Fatalf("retention 0 err = %v", err)
	}
	if _, err := env.svc.SetRetention(101); !errors.Is(err, ErrValidation) {
		t.Fatalf("retention 101 err = %v", err)
	}
}

func TestAutoBackupScheduleAndStaleCheck(t *testing.T) {
	env := newTestEnv(t)
	if ok, err := env.svc.CheckAutoBackup(context.Background()); err != nil || ok {
		t.Fatalf("auto disabled should not run: ok=%v err=%v", ok, err)
	}
	cfg, err := env.svc.SetAuto(true, "02:00")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AutoEnabled || cfg.AutoTime != "02:00" {
		t.Fatalf("unexpected auto config: %+v", cfg)
	}
	status, err := env.svc.Status()
	if err != nil || status.NextAutoAt == "" {
		t.Fatalf("nextAutoAt missing: %+v err=%v", status, err)
	}

	// No backups yet: the first check acts as the startup stale check.
	ok, err := env.svc.CheckAutoBackup(context.Background())
	if err != nil || !ok {
		t.Fatalf("stale check should create a backup: ok=%v err=%v", ok, err)
	}
	items, err := env.svc.ListBackups()
	if err != nil || len(items) != 1 {
		t.Fatalf("backups after auto run: %+v err=%v", items, err)
	}
	if items[0].Trigger != TriggerScheduled {
		t.Fatalf("trigger = %q, want %q", items[0].Trigger, TriggerScheduled)
	}
	if ok, err := env.svc.CheckAutoBackup(context.Background()); err != nil || ok {
		t.Fatalf("second check same day should be no-op: ok=%v err=%v", ok, err)
	}

	// 01:30 next day: today's 02:00 has not arrived; the previous day's 10:00
	// backup is newer than the most recent scheduled time (yesterday 02:00).
	env.setNow(time.Date(2026, 12, 21, 1, 30, 0, 0, time.Local))
	if ok, err := env.svc.CheckAutoBackup(context.Background()); err != nil || ok {
		t.Fatalf("not due before scheduled time: ok=%v err=%v", ok, err)
	}
	// 02:01 next day: due.
	env.setNow(time.Date(2026, 12, 21, 2, 1, 0, 0, time.Local))
	if ok, err := env.svc.CheckAutoBackup(context.Background()); err != nil || !ok {
		t.Fatalf("due after scheduled time: ok=%v err=%v", ok, err)
	}
	items, err = env.svc.ListBackups()
	if err != nil || len(items) != 2 {
		t.Fatalf("backups after second auto run: %+v err=%v", items, err)
	}
	if items[0].Trigger != TriggerScheduled {
		t.Fatalf("newest trigger = %q", items[0].Trigger)
	}
	// Same day later: not due again.
	env.setNow(time.Date(2026, 12, 21, 9, 0, 0, 0, time.Local))
	if ok, err := env.svc.CheckAutoBackup(context.Background()); err != nil || ok {
		t.Fatalf("should not run twice in one day: ok=%v err=%v", ok, err)
	}

	// Disabled: never due.
	if _, err := env.svc.SetAuto(false, "02:00"); err != nil {
		t.Fatal(err)
	}
	env.setNow(time.Date(2026, 12, 25, 12, 0, 0, 0, time.Local))
	if ok, err := env.svc.CheckAutoBackup(context.Background()); err != nil || ok {
		t.Fatalf("disabled auto backup ran: ok=%v err=%v", ok, err)
	}

	// Validation of time/settings.
	if _, err := env.svc.SetAuto(true, "25:00"); !errors.Is(err, ErrValidation) {
		t.Fatalf("invalid time err = %v", err)
	}
	if _, err := env.svc.SetAuto(true, "2:00"); !errors.Is(err, ErrValidation) {
		t.Fatalf("short time err = %v", err)
	}
}

func TestTargetFolderSettingsAndCustomFolder(t *testing.T) {
	env := newTestEnv(t)
	custom := filepath.Join(t.TempDir(), "my backups")
	cfg, err := env.svc.SetTargetFolder(custom)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TargetFolder != custom {
		t.Fatalf("target folder = %q, want %q", cfg.TargetFolder, custom)
	}
	if info, err := os.Stat(custom); err != nil || !info.IsDir() {
		t.Fatalf("custom folder was not created: %v", err)
	}
	item := env.mustBackup(t)
	if filepath.Dir(item.Path) != custom {
		t.Fatalf("backup path = %q, want under %q", item.Path, custom)
	}
	if _, err := os.Stat(filepath.Join(env.dir, "backups", item.FileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("default folder should not receive backups when a custom folder is set")
	}

	// Empty folder resets to the default.
	cfg, err = env.svc.SetTargetFolder("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TargetFolder != filepath.Join(env.dir, "backups") {
		t.Fatalf("reset target folder = %q", cfg.TargetFolder)
	}
	item2 := env.mustBackup(t)
	if filepath.Dir(item2.Path) != filepath.Join(env.dir, "backups") {
		t.Fatalf("reset backup path = %q", item2.Path)
	}
	if _, err := env.svc.SetTargetFolder("bad\x00path"); !errors.Is(err, ErrValidation) {
		t.Fatalf("nul path err = %v", err)
	}
	missingPath := filepath.Join(custom, "islamic-guide-backup-20000101-000000.zip")
	if err := env.svc.DeleteBackup(missingPath); !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrValidation) {
		t.Fatalf("delete missing archive err = %v", err)
	}
}

func TestRestorePackDiffAndUntrustedSettings(t *testing.T) {
	env := newTestEnv(t)
	env.packs.set(
		ManifestPack{ID: "quran-text", Version: "1.0.0", Checksum: "aaa"},
		ManifestPack{ID: "optional-pack", Version: "2.0.0", Checksum: "bbb"},
	)
	if err := env.st.SetSetting("backup_folder", filepath.Join(env.dir, "keep-this-folder")); err != nil {
		t.Fatal(err)
	}
	if err := env.st.SetSetting("timezone", "Asia/Dhaka"); err != nil {
		t.Fatal(err)
	}
	item := env.mustBackup(t)
	currentFolder := filepath.Join(env.dir, "current-device-folder")
	if err := env.st.SetSetting("backup_folder", currentFolder); err != nil {
		t.Fatal(err)
	}

	// Simulate a restored backup whose settings.json was edited (settings.json
	// is untrusted metadata and must be filtered/validated again).
	malicious := map[string]string{
		"theme":            "dark",
		"profile_name":     "নাম",
		"bad_secret_token": "leak",
		"timezone":         "Not/AZone",
		"backup_folder":    filepath.Join(env.dir, "attacker-folder"),
		"weird key!":       "x",
	}
	raw, err := json.Marshal(malicious)
	if err != nil {
		t.Fatal(err)
	}
	rewriteZipEntry(t, item.Path, settingsEntryName, raw)

	// Packs after restore: optional-pack is missing, bundled-extra was added.
	env.packs.set(
		ManifestPack{ID: "quran-text", Version: "1.0.0", Checksum: "aaa"},
		ManifestPack{ID: "bundled-extra", Version: "1.0.0", Checksum: "ccc"},
	)
	res, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Packs.Missing) != 1 || res.Packs.Missing[0] != "optional-pack" {
		t.Fatalf("missing packs = %v", res.Packs.Missing)
	}
	if len(res.Packs.Added) != 1 || res.Packs.Added[0] != "bundled-extra" {
		t.Fatalf("added packs = %v", res.Packs.Added)
	}
	// theme was already dark inside the restored DB snapshot; profile_name too.
	if got := env.st.GetSettingDefault("theme", ""); got != "dark" {
		t.Fatalf("theme = %q", got)
	}
	if got := env.st.GetSettingDefault("timezone", ""); got != "Asia/Dhaka" {
		t.Fatalf("invalid timezone should not overwrite: %q", got)
	}
	if got := env.st.GetSettingDefault("backup_folder", ""); got != currentFolder {
		t.Fatalf("backup_folder should preserve this device's folder: %q", got)
	}
	if _, ok, _ := env.st.GetSetting("bad_secret_token"); ok {
		t.Fatal("secret-like key from settings.json was stored")
	}
	if _, ok, _ := env.st.GetSetting("weird key!"); ok {
		t.Fatal("invalid setting key from settings.json was stored")
	}
	if res.AppliedSettings < 2 {
		t.Fatalf("AppliedSettings = %d, want >= 2", res.AppliedSettings)
	}
}

func TestRestoreWithoutAttachmentsAndEmptyTarget(t *testing.T) {
	env := newTestEnv(t)
	status, err := env.svc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.Backups != 0 || status.LastRun != nil || status.TotalBytes != 0 {
		t.Fatalf("fresh status = %+v", status)
	}
	if items, err := env.svc.ListBackups(); err != nil || len(items) != 0 {
		t.Fatalf("fresh list = %+v err=%v", items, err)
	}
	item := env.mustBackup(t)
	if err := os.MkdirAll(filepath.Join(env.dir, "attachments"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.dir, "attachments", "stray.txt"), []byte("stray"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.SafetyBackup != nil {
		t.Fatalf("SkipSafetyBackup still created backup: %+v", res.SafetyBackup)
	}
	if _, err := os.Stat(filepath.Join(env.dir, "attachments", "stray.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("restore should replace attachments folder: %v", err)
	}
	if err := env.st.LogActivity("journal", 1, "test", "works", "user"); err != nil {
		t.Fatalf("store after restore: %v", err)
	}
}
