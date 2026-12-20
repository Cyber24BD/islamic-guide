package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Store is the single SQLite gateway for the whole backend.
type Store struct {
	path string
	mu   sync.RWMutex
	db   *sql.DB
	fts  bool
}

// Open opens (creating if needed) the SQLite database at path and applies core migrations.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("store: database path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	s := &Store{path: abs}
	if err := s.openLocked(); err != nil {
		return nil, err
	}
	if err := s.QuickCheck(); err != nil {
		_ = s.Close()
		return nil, fmt.Errorf("store: open %s: %w", s.path, err)
	}
	res, err := s.Migrate(coreMigrations())
	if err != nil {
		_ = s.Close()
		return nil, fmt.Errorf("store: core migration: %w", err)
	}
	_ = res
	return s, nil
}

func (s *Store) openLocked() error {
	u := &url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(s.path)}
	q := u.Query()
	q.Set("_busy_timeout", "5000")
	q.Set("_foreign_keys", "on")
	q.Set("_journal_mode", "WAL")
	q.Set("_synchronous", "NORMAL")
	q.Set("_page_size", "4096")
	q.Set("_txlock", "immediate")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return fmt.Errorf("store: open %s: %w", s.path, err)
	}
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA page_size=4096",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return fmt.Errorf("store: %s: %w", pragma, err)
		}
	}
	s.db = db
	s.fts = detectFTS(db)
	return nil
}

func detectFTS(db *sql.DB) bool {
	if _, err := db.Exec(`CREATE VIRTUAL TABLE temp.fts_probe USING fts5(x)`); err != nil {
		return false
	}
	_, _ = db.Exec(`DROP TABLE temp.fts_probe`)
	return true
}

// DB returns the live database handle. Callers must not close it.
func (s *Store) DB() *sql.DB {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db
}

// Path returns the absolute database file path.
func (s *Store) Path() string { return s.path }

// DataDir returns the directory containing the database.
func (s *Store) DataDir() string { return filepath.Dir(s.path) }

// FTSAvailable reports whether SQLite was compiled with FTS5.
func (s *Store) FTSAvailable() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.fts
}

// Close checkpoints WAL, optimizes, and closes the database. Safe to call twice.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	checkErr := quickCheck(s.db)
	_, _ = s.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	_, _ = s.db.Exec("PRAGMA optimize")
	err := s.db.Close()
	s.db = nil
	return errors.Join(checkErr, err)
}

// Reopen reopens the database at the same path (used after restore swaps the file).
func (s *Store) Reopen() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return errors.New("store: already open")
	}
	return s.openLocked()
}

// WithTx runs fn inside a transaction on the single writer connection.
func (s *Store) WithTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	db := s.DB()
	if db == nil {
		return errors.New("store: database is closed")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func coreMigrations() []Migration {
	data, err := migrationFS.ReadFile("migrations/0001_core.sql")
	if err != nil {
		panic("store: missing embedded core migration: " + err.Error())
	}
	return []Migration{{Module: "core", Version: 1, Name: "0001_core", SQL: string(data)}}
}

// Migrate applies pending migrations in order and verifies applied migrations are unchanged.
func (s *Store) Migrate(migrations []Migration) (MigrationResult, error) {
	var res MigrationResult
	if _, err := s.DB().Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		module TEXT NOT NULL,
		version INTEGER NOT NULL,
		name TEXT NOT NULL DEFAULT '',
		checksum TEXT NOT NULL DEFAULT '',
		applied_at TEXT NOT NULL,
		PRIMARY KEY (module, version)
	)`); err != nil {
		return res, err
	}
	ordered := append([]Migration(nil), migrations...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Module == ordered[j].Module {
			return ordered[i].Version < ordered[j].Version
		}
		return ordered[i].Module < ordered[j].Module
	})
	for _, m := range ordered {
		if m.Module == "" || m.Version <= 0 {
			return res, fmt.Errorf("store: invalid migration %q v%d", m.Module, m.Version)
		}
		sum := sha256.Sum256([]byte(m.SQL))
		checksum := hex.EncodeToString(sum[:])
		var existingName, existingSum string
		err := s.DB().QueryRow(`SELECT name, checksum FROM schema_migrations WHERE module=? AND version=?`, m.Module, m.Version).Scan(&existingName, &existingSum)
		if err == nil {
			if existingSum != "" && existingSum != checksum {
				return res, fmt.Errorf("store: applied migration %s v%d was modified (append-only rule)", m.Module, m.Version)
			}
			res.Skipped++
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return res, err
		}
		err = s.WithTx(context.Background(), func(tx *sql.Tx) error {
			if _, err := tx.Exec(m.SQL); err != nil {
				return fmt.Errorf("%s v%d: %w", m.Module, m.Version, err)
			}
			_, err := tx.Exec(`INSERT INTO schema_migrations(module, version, name, checksum, applied_at) VALUES(?,?,?,?,?)`,
				m.Module, m.Version, m.Name, checksum, nowUTC())
			return err
		})
		if err != nil {
			return res, err
		}
		res.Applied = append(res.Applied, fmt.Sprintf("%s:%d", m.Module, m.Version))
	}
	return res, nil
}

// AppliedMaxVersion returns the highest applied migration version across modules (0 for none).
func (s *Store) AppliedMaxVersion() int {
	var v sql.NullInt64
	_ = s.DB().QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	return int(v.Int64)
}

// SchemaVersion returns the number of distinct applied migration versions (for status display).
func (s *Store) SchemaVersion() int {
	var v sql.NullInt64
	_ = s.DB().QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&v)
	return int(v.Int64)
}

// IntegrityCheck runs PRAGMA integrity_check and returns an error when the DB is not "ok".
func (s *Store) IntegrityCheck() error {
	return integrityCheck(s.DB(), "integrity_check")
}

// QuickCheck runs PRAGMA quick_check (a faster structural check) and returns an error when the DB is not "ok".
func (s *Store) QuickCheck() error {
	return quickCheck(s.DB())
}

func quickCheck(db *sql.DB) error {
	return integrityCheck(db, "quick_check")
}

func integrityCheck(db *sql.DB, pragma string) error {
	var res string
	if err := db.QueryRow(`PRAGMA ` + pragma).Scan(&res); err != nil {
		return err
	}
	if res != "ok" {
		return fmt.Errorf("store: %s failed: %s", pragma, res)
	}
	return nil
}

// EnsureFTS creates an FTS5 table when available; it is a no-op on plain builds.
// cols is a code-controlled column definition string, never user input.
func (s *Store) EnsureFTS(table, cols string) error {
	if !s.FTSAvailable() {
		return nil
	}
	if !identifierRe.MatchString(table) {
		return fmt.Errorf("store: invalid fts table name %q", table)
	}
	_, err := s.DB().Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS ` + table + ` USING fts5(` + cols + `, tokenize='unicode61 remove_diacritics 2')`)
	return err
}

// FS returns a read-only view of the embedded core migrations (used by diagnostics).
func FS() fs.FS { return migrationFS }
