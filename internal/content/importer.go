package content

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"islamic-guide/internal/kernel/packs"
	"islamic-guide/internal/kernel/store"
)

var fixedTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

var identRe = func(s string) bool {
	if s == "" || len(s) > 60 {
		return false
	}
	for i, r := range s {
		if r >= 'a' && r <= 'z' {
			continue
		}
		if i > 0 && ((r >= '0' && r <= '9') || r == '_') {
			continue
		}
		return false
	}
	return true
}

// Importer writes validated pack rows into allowlisted tables.
type Importer struct {
	store *store.Store
}

// NewImporter creates an importer over the store.
func NewImporter(st *store.Store) *Importer { return &Importer{store: st} }

// Import validates and imports a pack inside one transaction.
func (im *Importer) Import(ctx context.Context, m packs.Manifest, open packs.Source) (packs.ImportResult, error) {
	var res packs.ImportResult
	if err := packs.ValidateManifest(m); err != nil {
		return res, err
	}
	def, _ := packs.Kind(m.Kind)
	specs := map[string]packs.TableSpec{}
	for _, t := range def.Tables {
		specs[t.Table] = t
	}
	// Parse + verify every file before touching the database.
	type parsed struct {
		spec packs.TableSpec
		rows []map[string]any
	}
	var batches []parsed
	for _, f := range m.Files {
		data, err := open(f.File)
		if err != nil {
			return res, err
		}
		if err := VerifyFile(f, data); err != nil {
			return res, err
		}
		rows, err := parseRows(data, f)
		if err != nil {
			return res, fmt.Errorf("%s: %w", f.File, err)
		}
		if f.Rows > 0 && len(rows) != f.Rows {
			return res, fmt.Errorf("%s: manifest declares %d rows, file has %d", f.File, f.Rows, len(rows))
		}
		batches = append(batches, parsed{spec: specs[f.Table], rows: rows})
	}
	err := im.store.WithTx(ctx, func(tx *sql.Tx) error {
		for _, b := range batches {
			sp := b.spec
			if sp.Mode == "replace" {
				// Replace only the rows owned by this pack when a data scope is
				// declared and the table carries the scope column; unscoped tables
				// are wholly owned by the single pack kind that writes them.
				scoped := false
				if m.DataScope != nil {
					for _, c := range sp.Columns {
						if c == m.DataScope.Column && identRe(c) {
							scoped = true
							break
						}
					}
				}
				if scoped {
					if _, err := tx.Exec(`DELETE FROM `+sp.Table+` WHERE `+m.DataScope.Column+`=?`, m.DataScope.Value); err != nil {
						return fmt.Errorf("clear %s: %w", sp.Table, err)
					}
				} else if _, err := tx.Exec(`DELETE FROM ` + sp.Table); err != nil {
					return fmt.Errorf("clear %s: %w", sp.Table, err)
				}
			}
			cols := make([]string, len(sp.Columns))
			ph := make([]string, len(sp.Columns))
			for i, c := range sp.Columns {
				if !identRe(c) || !identRe(sp.Table) {
					return errors.New("invalid table spec")
				}
				cols[i] = `"` + c + `"`
				ph[i] = "?"
			}
			query := `INSERT OR REPLACE INTO ` + sp.Table + ` (` + strings.Join(cols, ",") + `) VALUES (` + strings.Join(ph, ",") + `)`
			stmt, err := tx.Prepare(query)
			if err != nil {
				return fmt.Errorf("prepare %s: %w", sp.Table, err)
			}
			for i, row := range b.rows {
				vals := make([]any, len(sp.Columns))
				for ci, c := range sp.Columns {
					v, ok := row[c]
					if !ok {
						return fmt.Errorf("%s row %d: missing column %q", sp.Table, i+1, c)
					}
					vals[ci] = normalizeValue(v)
				}
				for _, req := range sp.Required {
					if strings.TrimSpace(fmt.Sprint(row[req])) == "" {
						return fmt.Errorf("%s row %d: %s is required", sp.Table, i+1, req)
					}
				}
				if _, err := stmt.Exec(vals...); err != nil {
					_ = stmt.Close()
					return fmt.Errorf("%s row %d: %w", sp.Table, i+1, err)
				}
			}
			if err := stmt.Close(); err != nil {
				return err
			}
			res.Rows += len(b.rows)
			res.Tables = append(res.Tables, sp.Table)
		}
		return nil
	})
	if err != nil {
		return packs.ImportResult{}, err
	}
	return res, nil
}

// Remove deletes all rows owned by the pack's data scope.
func (im *Importer) Remove(ctx context.Context, packID string, kind string) error {
	def, ok := packs.Kind(kind)
	if !ok {
		return errors.New("unknown pack kind")
	}
	// Pack rows carry the scope value inside scoped tables; without a scope record we
	// cannot safely remove shared-table rows, so removal is only done through RemoveScoped.
	_ = def
	return errors.New("pack removal requires data scope")
}

// RemoveScoped deletes rows owned by a pack (identified by dataScope) and returns rows removed.
func (im *Importer) RemoveScoped(ctx context.Context, kind string, scope *packs.DataScope) (int64, error) {
	def, ok := packs.Kind(kind)
	if !ok {
		return 0, errors.New("unknown pack kind")
	}
	if scope == nil || (scope.Column != "translation_id" && scope.Column != "collection_id" && scope.Column != "tafsir_id") {
		return 0, errors.New("invalid data scope")
	}
	var total int64
	err := im.store.WithTx(ctx, func(tx *sql.Tx) error {
		for _, t := range def.Tables {
			has := false
			for _, c := range t.Columns {
				if c == scope.Column {
					has = true
					break
				}
			}
			if !has {
				if t.Table == "hadith_collections" && scope.Column == "collection_id" {
					r, err := tx.Exec(`DELETE FROM hadith_collections WHERE id=?`, scope.Value)
					if err != nil {
						return err
					}
					n, _ := r.RowsAffected()
					total += n
				}
				continue
			}
			r, err := tx.Exec(`DELETE FROM `+t.Table+` WHERE `+scope.Column+`=?`, scope.Value)
			if err != nil {
				return err
			}
			n, _ := r.RowsAffected()
			total += n
		}
		return nil
	})
	return total, err
}

func parseRows(data []byte, f packs.FileSpec) ([]map[string]any, error) {
	format := f.Format
	if format == "" {
		format = "json"
	}
	switch format {
	case "json":
		var rows []map[string]any
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.UseNumber()
		if err := dec.Decode(&rows); err != nil {
			return nil, fmt.Errorf("invalid JSON rows: %w", err)
		}
		if rows == nil {
			rows = []map[string]any{}
		}
		return rows, nil
	case "jsonl":
		var rows []map[string]any
		for i, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var row map[string]any
			dec := json.NewDecoder(strings.NewReader(line))
			dec.UseNumber()
			if err := dec.Decode(&row); err != nil {
				return nil, fmt.Errorf("line %d: invalid JSON: %w", i+1, err)
			}
			rows = append(rows, row)
		}
		return rows, nil
	default:
		return nil, fmt.Errorf("unsupported format %q", format)
	}
}

func normalizeValue(v any) any {
	switch x := v.(type) {
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		if f, err := x.Float64(); err == nil {
			return f
		}
		return x.String()
	case bool:
		if x {
			return 1
		}
		return 0
	case nil:
		return ""
	default:
		return v
	}
}

// FileChecksum computes the SHA-256 hex of data (used by the pack builder and tests).
func FileChecksum(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}
