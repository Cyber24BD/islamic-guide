package backup

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCorruptAndTamperedArchivesRejected(t *testing.T) {
	env := newTestEnv(t)
	if err := env.st.LogActivity("journal", 1, "create", "keep me", "user"); err != nil {
		t.Fatal(err)
	}
	item := env.mustBackup(t)

	// Truncated zip.
	raw, err := os.ReadFile(item.Path)
	if err != nil {
		t.Fatal(err)
	}
	truncated := filepath.Join(env.dir, "backups", "islamic-guide-backup-19990101-000000.zip")
	if err := os.WriteFile(truncated, raw[:len(raw)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	if v := env.svc.ValidateBackup(truncated); v.OK || len(v.Problems) == 0 {
		t.Fatalf("truncated zip accepted: %+v", v)
	}
	if _, err := env.svc.RestoreBackup(context.Background(), truncated, RestoreOptions{SkipSafetyBackup: true}); err == nil {
		t.Fatal("restore of truncated zip should fail")
	}

	// Not a zip at all.
	textFile := filepath.Join(env.dir, "backups", "islamic-guide-backup-19990102-000000.zip")
	if err := os.WriteFile(textFile, []byte("this is not a zip archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	if v := env.svc.ValidateBackup(textFile); v.OK {
		t.Fatal("non-zip file accepted")
	}
	if _, err := env.svc.RestoreBackup(context.Background(), textFile, RestoreOptions{SkipSafetyBackup: true}); err == nil {
		t.Fatal("restore of non-zip file should fail")
	}

	// Missing file.
	missing := filepath.Join(env.dir, "backups", "islamic-guide-backup-19990103-000000.zip")
	if v := env.svc.ValidateBackup(missing); v.OK || len(v.Problems) == 0 {
		t.Fatalf("missing file accepted: %+v", v)
	}

	// Tampered database: manifest checksum no longer matches.
	tamperedDB := filepath.Join(env.dir, "backups", "islamic-guide-backup-19990104-000000.zip")
	if err := os.WriteFile(tamperedDB, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	rewriteZipEntry(t, tamperedDB, dbEntryName, []byte("tampered database bytes"))
	if v := env.svc.ValidateBackup(tamperedDB); v.OK || len(v.Problems) == 0 {
		t.Fatalf("checksum-mismatched archive accepted: %+v", v)
	}
	_, err = env.svc.RestoreBackup(context.Background(), tamperedDB, RestoreOptions{SkipSafetyBackup: true})
	if !errors.Is(err, ErrChecksum) {
		t.Fatalf("tampered db restore err = %v, want ErrChecksum", err)
	}

	// Corrupt manifest JSON.
	badManifest := filepath.Join(env.dir, "backups", "islamic-guide-backup-19990105-000000.zip")
	if err := os.WriteFile(badManifest, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	rewriteZipEntry(t, badManifest, manifestEntryName, []byte("{not json"))
	if v := env.svc.ValidateBackup(badManifest); v.OK {
		t.Fatal("invalid manifest JSON accepted")
	}
	if _, err := env.svc.RestoreBackup(context.Background(), badManifest, RestoreOptions{SkipSafetyBackup: true}); err == nil {
		t.Fatal("restore with invalid manifest should fail")
	}

	// The live database was never touched by the failed restores.
	var kept int
	if err := env.st.DB().QueryRow(`SELECT COUNT(*) FROM activity_log WHERE message='keep me'`).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("live database changed after failed restores: kept=%d err=%v", kept, err)
	}
	if v := env.svc.ValidateBackup(item.Path); !v.OK {
		t.Fatalf("original backup should still validate: %+v", v)
	}
}

func TestSchemaNewerAndUnknownFormatRefused(t *testing.T) {
	env := newTestEnv(t)
	item := env.mustBackup(t)
	entries := readZipEntries(t, item.Path)
	var manifest Manifest
	for _, e := range entries {
		if e.Name == manifestEntryName {
			if err := json.Unmarshal(e.Body, &manifest); err != nil {
				t.Fatal(err)
			}
		}
	}

	cases := []struct {
		name   string
		mutate func(m *Manifest)
		target error
	}{
		{"newer schema version", func(m *Manifest) { m.SchemaVersion = 999 }, ErrSchemaNewer},
		{"unknown newer migration", func(m *Manifest) {
			m.Migrations = append(m.Migrations, ManifestMigration{Module: "future", Version: 99})
		}, ErrSchemaNewer},
		{"known module newer migration", func(m *Manifest) {
			m.Migrations = append(m.Migrations, ManifestMigration{Module: "core", Version: 50})
		}, ErrSchemaNewer},
		{"newer format version", func(m *Manifest) { m.FormatVersion = FormatVersion + 1 }, ErrValidation},
		{"wrong format name", func(m *Manifest) { m.Format = "other-backup" }, ErrValidation},
		{"bad checksum length", func(m *Manifest) { m.DBSHA256 = "abc" }, ErrValidation},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mutated := manifest
			tc.mutate(&mutated)
			raw, err := json.Marshal(mutated)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(env.dir, "backups", "islamic-guide-backup-1999020"+string(rune('1'+i))+"-000000.zip")
			src, err := os.ReadFile(item.Path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, src, 0o600); err != nil {
				t.Fatal(err)
			}
			rewriteZipEntry(t, path, manifestEntryName, raw)
			v := env.svc.ValidateBackup(path)
			if v.OK || len(v.Problems) == 0 {
				t.Fatalf("validation should reject %s: %+v", tc.name, v)
			}
			_, err = env.svc.RestoreBackup(context.Background(), path, RestoreOptions{SkipSafetyBackup: true})
			if !errors.Is(err, tc.target) {
				t.Fatalf("restore err = %v, want %v", err, tc.target)
			}
		})
	}
	// A failed schema-newer restore must not create a safety backup.
	items, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	hasPreRestore, hasManual := false, false
	for _, it := range items {
		if it.Trigger == TriggerPreRestore {
			hasPreRestore = true
		}
		if it.FileName == item.FileName && it.Trigger == TriggerManual {
			hasManual = true
		}
	}
	if hasPreRestore || !hasManual {
		t.Fatalf("rejected restores changed backup metadata: %+v", items)
	}
}

func TestArchiveSafetyLimits(t *testing.T) {
	t.Run("zip bomb compression ratio", func(t *testing.T) {
		env := newTestEnv(t)
		item := env.mustBackup(t)
		bomb := make([]byte, 9<<20)
		addZipEntry(t, item.Path, testZipEntry{Name: "attachments/bomb.bin", Body: bomb})
		v := env.svc.ValidateBackup(item.Path)
		if v.OK || len(v.Problems) == 0 {
			t.Fatalf("zip bomb accepted: %+v", v)
		}
		_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
		if !errors.Is(err, ErrUnsafeArchive) {
			t.Fatalf("restore err = %v, want ErrUnsafeArchive", err)
		}
		if _, statErr := os.Stat(filepath.Join(env.dir, "attachments", "bomb.bin")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatal("bomb entry must not be extracted")
		}
	})

	t.Run("entry count limit", func(t *testing.T) {
		env := newTestEnv(t)
		env.svc.limits.maxEntries = 4
		item := env.mustBackup(t)
		addZipEntry(t, item.Path, testZipEntry{Name: "attachments/a.txt", Body: []byte("a")})
		addZipEntry(t, item.Path, testZipEntry{Name: "attachments/b.txt", Body: []byte("b")})
		if v := env.svc.ValidateBackup(item.Path); v.OK {
			t.Fatal("archive exceeding entry count accepted")
		}
		_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
		if !errors.Is(err, ErrUnsafeArchive) && !errors.Is(err, ErrValidation) {
			t.Fatalf("restore err = %v, want unsafe archive", err)
		}
	})

	t.Run("total size limit", func(t *testing.T) {
		env := newTestEnv(t)
		item := env.mustBackup(t)
		env.svc.limits.maxTotalBytes = 100
		if v := env.svc.ValidateBackup(item.Path); v.OK {
			t.Fatal("archive exceeding total size accepted")
		}
		_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
		if !errors.Is(err, ErrUnsafeArchive) {
			t.Fatalf("restore err = %v, want ErrUnsafeArchive", err)
		}
	})

	t.Run("symlink entry", func(t *testing.T) {
		env := newTestEnv(t)
		item := env.mustBackup(t)
		addZipEntry(t, item.Path, testZipEntry{Name: "attachments/link", Body: []byte("target"), Mode: os.ModeSymlink | 0o777})
		if v := env.svc.ValidateBackup(item.Path); v.OK {
			t.Fatal("archive with symlink accepted")
		}
		_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
		if !errors.Is(err, ErrUnsafeArchive) {
			t.Fatalf("restore err = %v, want ErrUnsafeArchive", err)
		}
	})

	t.Run("path traversal", func(t *testing.T) {
		env := newTestEnv(t)
		item := env.mustBackup(t)
		addZipEntry(t, item.Path, testZipEntry{Name: "attachments/../evil.txt", Body: []byte("evil")})
		if v := env.svc.ValidateBackup(item.Path); v.OK {
			t.Fatal("archive with traversal entry accepted")
		}
		_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
		if !errors.Is(err, ErrUnsafeArchive) {
			t.Fatalf("restore err = %v, want ErrUnsafeArchive", err)
		}
		if _, statErr := os.Stat(filepath.Join(env.dir, "evil.txt")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatal("traversal entry escaped staging")
		}
	})

	t.Run("unexpected entry name", func(t *testing.T) {
		env := newTestEnv(t)
		item := env.mustBackup(t)
		addZipEntry(t, item.Path, testZipEntry{Name: "evil.exe", Body: []byte("MZ")})
		if v := env.svc.ValidateBackup(item.Path); v.OK {
			t.Fatal("archive with unexpected entry accepted")
		}
		_, err := env.svc.RestoreBackup(context.Background(), item.Path, RestoreOptions{SkipSafetyBackup: true})
		if !errors.Is(err, ErrUnsafeArchive) {
			t.Fatalf("restore err = %v, want ErrUnsafeArchive", err)
		}
	})

	t.Run("duplicate entry", func(t *testing.T) {
		env := newTestEnv(t)
		item := env.mustBackup(t)
		entries := readZipEntries(t, item.Path)
		for _, e := range entries {
			if e.Name == settingsEntryName {
				entries = append(entries, e)
				break
			}
		}
		writeZipEntries(t, item.Path, entries)
		if v := env.svc.ValidateBackup(item.Path); v.OK {
			t.Fatal("archive with duplicate entry accepted")
		}
	})

	t.Run("missing manifest or database", func(t *testing.T) {
		env := newTestEnv(t)
		if err := os.MkdirAll(filepath.Join(env.dir, "backups"), 0o700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(env.dir, "backups", "islamic-guide-backup-19990301-000000.zip")
		writeZipEntries(t, path, []testZipEntry{{Name: settingsEntryName, Body: []byte("{}")}})
		v := env.svc.ValidateBackup(path)
		if v.OK || len(v.Problems) == 0 || !strings.Contains(v.Problems[0], "manifest") {
			t.Fatalf("archive without manifest/db should be rejected: %+v", v)
		}
	})
}
