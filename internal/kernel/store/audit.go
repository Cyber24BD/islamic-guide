package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// Audit helpers -------------------------------------------------------------

// InsertAudit inserts an audit row and returns its ID.
func (s *Store) InsertAudit(a AuditRow) (int64, error) {
	if a.CreatedAt == "" {
		a.CreatedAt = nowUTC()
	}
	res, err := s.DB().Exec(`INSERT INTO audit_log(actor, session_id, tool_name, module, kind, entity_id, args_json, before_json, after_json, status, error, created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.Actor, a.SessionID, a.ToolName, a.Module, a.Kind, a.EntityID, nullString(a.ArgsJSON, "{}"),
		a.BeforeJSON, a.AfterJSON, a.Status, a.Error, a.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateAuditStatus updates status, after snapshot, error and entity ID.
func (s *Store) UpdateAuditStatus(id int64, status, afterJSON, errMsg string, entityID int64) error {
	var after *string
	if afterJSON != "" {
		after = &afterJSON
	}
	_, err := s.DB().Exec(`UPDATE audit_log SET status=?, after_json=COALESCE(?, after_json), error=?, entity_id=CASE WHEN ?>0 THEN ? ELSE entity_id END WHERE id=?`,
		status, after, errMsg, entityID, entityID, id)
	return err
}

// MarkAuditUndone marks an applied audit row as undone.
func (s *Store) MarkAuditUndone(id int64) error {
	_, err := s.DB().Exec(`UPDATE audit_log SET status='undone', undone_at=? WHERE id=? AND status='applied'`, nowUTC(), id)
	return err
}

// GetAudit returns one audit row.
func (s *Store) GetAudit(id int64) (*AuditRow, error) {
	row := s.DB().QueryRow(`SELECT id, actor, session_id, tool_name, module, kind, entity_id, args_json, before_json, after_json, status, error, created_at, undone_at FROM audit_log WHERE id=?`, id)
	return scanAudit(row)
}

// ListAudit returns the newest audit rows first.
func (s *Store) ListAudit(limit, offset int) ([]AuditRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.DB().Query(`SELECT id, actor, session_id, tool_name, module, kind, entity_id, args_json, before_json, after_json, status, error, created_at, undone_at
		FROM audit_log ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditRow{}
	for rows.Next() {
		a, err := scanAudit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

type scanner interface{ Scan(dest ...any) error }

func scanAudit(sc scanner) (*AuditRow, error) {
	var a AuditRow
	var before, after, undone sql.NullString
	err := sc.Scan(&a.ID, &a.Actor, &a.SessionID, &a.ToolName, &a.Module, &a.Kind, &a.EntityID, &a.ArgsJSON,
		&before, &after, &a.Status, &a.Error, &a.CreatedAt, &undone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if before.Valid {
		v := before.String
		a.BeforeJSON = &v
	}
	if after.Valid {
		v := after.String
		a.AfterJSON = &v
	}
	if undone.Valid {
		v := undone.String
		a.UndoneAt = &v
	}
	return &a, nil
}

// Activity helpers ----------------------------------------------------------

// LogActivity appends an activity_log row.
func (s *Store) LogActivity(module string, entityID int64, kind, message, actor string) error {
	if actor == "" {
		actor = "user"
	}
	_, err := s.DB().Exec(`INSERT INTO activity_log(entity_module, entity_id, kind, message, actor, created_at) VALUES(?,?,?,?,?,?)`,
		module, entityID, kind, message, actor, nowUTC())
	return err
}

// Attachments ---------------------------------------------------------------

// SaveAttachment stores data under <dataDir>/attachments/<module>/ and records metadata.
func (s *Store) SaveAttachment(module string, ownerID int64, fileName, mime string, data []byte) (Attachment, error) {
	if !identifierRe.MatchString(module) {
		return Attachment{}, fmt.Errorf("invalid attachment module %q", module)
	}
	safe := sanitizeFileName(fileName)
	if safe == "" {
		return Attachment{}, errors.New("attachment file name is required")
	}
	sum := sha256.Sum256(data)
	rel := filepath.ToSlash(filepath.Join(module, fmt.Sprintf("%d-%s", ownerID, safe)))
	full := filepath.Join(s.DataDir(), "attachments", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return Attachment{}, err
	}
	if err := os.WriteFile(full, data, 0o600); err != nil {
		return Attachment{}, err
	}
	now := nowUTC()
	res, err := s.DB().Exec(`INSERT INTO attachments(owner_module, owner_id, file_name, mime, size, sha256, storage_path, created_at) VALUES(?,?,?,?,?,?,?,?)`,
		module, ownerID, safe, mime, len(data), hex.EncodeToString(sum[:]), rel, now)
	if err != nil {
		return Attachment{}, err
	}
	id, _ := res.LastInsertId()
	return Attachment{ID: id, Module: module, OwnerID: ownerID, FileName: safe, Mime: mime, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:]), Path: rel, CreatedAt: now}, nil
}

// ListAttachments lists attachment metadata for an owner.
func (s *Store) ListAttachments(module string, ownerID int64) ([]Attachment, error) {
	rows, err := s.DB().Query(`SELECT id, owner_module, owner_id, file_name, mime, size, sha256, storage_path, created_at FROM attachments WHERE owner_module=? AND owner_id=? ORDER BY id`, module, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attachment{}
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.Module, &a.OwnerID, &a.FileName, &a.Mime, &a.Size, &a.SHA256, &a.Path, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func sanitizeFileName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), ".")
	if len(out) > 120 {
		out = out[len(out)-120:]
	}
	return out
}

func nullString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
