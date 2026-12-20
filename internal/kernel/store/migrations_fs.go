package store

import (
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

// MigrationsFromFS loads module migrations from dir inside fsys. Files must be
// named NNNN_name.sql; the leading number is the append-only version.
func MigrationsFromFS(module string, fsys fs.FS, dir string) []Migration {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		panic("store: read migrations for " + module + ": " + err.Error())
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([]Migration, 0, len(names))
	for i, name := range names {
		data, err := fs.ReadFile(fsys, dir+"/"+name)
		if err != nil {
			panic("store: read migration " + name + ": " + err.Error())
		}
		version := i + 1
		if n := leadingInt(name); n > 0 {
			version = n
		}
		out = append(out, Migration{Module: module, Version: version, Name: strings.TrimSuffix(name, ".sql"), SQL: string(data)})
	}
	return out
}

func leadingInt(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// EnsureFTSExternal creates an external-content FTS5 table with insert/delete/update
// sync triggers when FTS5 is compiled in. It is a no-op on plain builds.
func (s *Store) EnsureFTSExternal(fts, content, contentRowID, cols string) error {
	if !s.FTSAvailable() {
		return nil
	}
	if !identifierRe.MatchString(fts) || !identifierRe.MatchString(content) || !identifierRe.MatchString(contentRowID) {
		return fmt.Errorf("store: invalid fts definition")
	}
	colList := strings.Split(cols, ",")
	quoted := make([]string, 0, len(colList))
	newVals := make([]string, 0, len(colList))
	oldVals := make([]string, 0, len(colList))
	for _, c := range colList {
		c = strings.TrimSpace(c)
		if !identifierRe.MatchString(c) {
			return fmt.Errorf("store: invalid fts column %q", c)
		}
		quoted = append(quoted, `"`+c+`"`)
		newVals = append(newVals, `new."`+c+`"`)
		oldVals = append(oldVals, `old."`+c+`"`)
	}
	colSQL := strings.Join(quoted, ", ")
	newSQL := strings.Join(newVals, ", ")
	oldSQL := strings.Join(oldVals, ", ")
	var existed int
	_ = s.DB().QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, fts).Scan(&existed)
	stmts := []string{
		`CREATE VIRTUAL TABLE IF NOT EXISTS ` + fts + ` USING fts5(` + colSQL + `, content='` + content + `', content_rowid='` + contentRowID + `', tokenize='trigram')`,
		`CREATE TRIGGER IF NOT EXISTS ` + fts + `_ai AFTER INSERT ON ` + content + ` BEGIN
			INSERT INTO ` + fts + `(rowid, ` + colSQL + `) VALUES (new.` + contentRowID + `, ` + newSQL + `);
		END`,
		`CREATE TRIGGER IF NOT EXISTS ` + fts + `_ad AFTER DELETE ON ` + content + ` BEGIN
			INSERT INTO ` + fts + `(` + fts + `, rowid, ` + colSQL + `) VALUES ('delete', old.` + contentRowID + `, ` + oldSQL + `);
		END`,
		`CREATE TRIGGER IF NOT EXISTS ` + fts + `_au AFTER UPDATE ON ` + content + ` BEGIN
			INSERT INTO ` + fts + `(` + fts + `, rowid, ` + colSQL + `) VALUES ('delete', old.` + contentRowID + `, ` + oldSQL + `);
			INSERT INTO ` + fts + `(rowid, ` + colSQL + `) VALUES (new.` + contentRowID + `, ` + newSQL + `);
		END`,
	}
	for _, q := range stmts {
		if _, err := s.DB().Exec(q); err != nil {
			return fmt.Errorf("store: ensure fts %s: %w", fts, err)
		}
	}
	if existed == 0 {
		// Rows may already exist in the content table (bulk pack import happens
		// before modules start); build the index from the content table.
		if err := s.RebuildFTS(fts); err != nil {
			return fmt.Errorf("store: rebuild fts %s: %w", fts, err)
		}
	}
	return nil
}

// RebuildFTS rebuilds one FTS5 index from its content table.
func (s *Store) RebuildFTS(fts string) error {
	if !s.FTSAvailable() {
		return nil
	}
	if !identifierRe.MatchString(fts) {
		return fmt.Errorf("store: invalid fts table %q", fts)
	}
	_, err := s.DB().Exec(`INSERT INTO ` + fts + `(` + fts + `) VALUES('rebuild')`)
	return err
}

// SyncFTS rebuilds an FTS index when it is empty or out of step with its content table.
func (s *Store) SyncFTS(fts, content string) error {
	if !s.FTSAvailable() {
		return nil
	}
	if !identifierRe.MatchString(fts) || !identifierRe.MatchString(content) {
		return fmt.Errorf("store: invalid fts sync")
	}
	// External-content FTS tables return content-table rows on COUNT(*), so
	// count the index shadow table (docsize) instead to detect an empty/stale index.
	var ftsCount, contentCount int
	if err := s.DB().QueryRow(`SELECT COUNT(*) FROM ` + fts + `_docsize`).Scan(&ftsCount); err != nil {
		ftsCount = -1
	}
	if err := s.DB().QueryRow(`SELECT COUNT(*) FROM ` + content).Scan(&contentCount); err != nil {
		return err
	}
	if ftsCount != contentCount {
		return s.RebuildFTS(fts)
	}
	return nil
}

// RebuildAllFTS rebuilds every FTS5 virtual table in the database. Called after
// pack installs/removals so bulk writes (including REPLACE) stay consistent.
func (s *Store) RebuildAllFTS() error {
	if !s.FTSAvailable() {
		return nil
	}
	// Only virtual tables themselves can be rebuilt; FTS5 shadow tables
	// (fts_*_data, _idx, _content, _docsize, _config) also appear as regular
	// tables in sqlite_master and must be excluded.
	rows, err := s.DB().Query(`SELECT name FROM sqlite_master WHERE type='table' AND name LIKE 'fts_%' AND upper(sql) LIKE 'CREATE VIRTUAL TABLE%'`)
	if err != nil {
		return err
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			_ = rows.Close()
			return err
		}
		if identifierRe.MatchString(n) {
			names = append(names, n)
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, n := range names {
		if _, err := s.DB().Exec(`INSERT INTO ` + n + `(` + n + `) VALUES('rebuild')`); err != nil {
			return err
		}
	}
	return nil
}

// NumericVersion parses an integer version from a migration name (helper for tests).
func NumericVersion(name string) int {
	n, _ := strconv.Atoi(name)
	return n
}
