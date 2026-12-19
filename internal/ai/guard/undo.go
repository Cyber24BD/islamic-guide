package guard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"islamic-guide/internal/kernel/store"
)

// List returns the newest audit rows first.
func (e *Executor) List(limit, offset int) ([]store.AuditRow, error) {
	if e.st == nil {
		return nil, errors.New("guard: store is not configured")
	}
	return e.st.ListAudit(limit, offset)
}

// Get returns one audit row.
func (e *Executor) Get(id int64) (*store.AuditRow, error) {
	if e.st == nil {
		return nil, errors.New("guard: store is not configured")
	}
	return e.st.GetAudit(id)
}

// Undo reverses an applied audit row, marks it undone and logs the undo itself
// as an audit row with actor=user and kind=undo.
func (e *Executor) Undo(ctx context.Context, id int64) error {
	if e.st == nil {
		return errors.New("guard: store is not configured")
	}
	row, err := e.st.GetAudit(id)
	if err != nil {
		return err
	}
	if row.Status != StatusApplied {
		return ErrNotUndoable
	}
	spec, ok := e.lookup(row.ToolName)
	if !ok || spec.Undo == nil {
		return ErrNoUndo
	}
	if err := spec.Undo(ctx, row); err != nil {
		return fmt.Errorf("undo %s: %w", row.ToolName, err)
	}
	if err := e.st.MarkAuditUndone(id); err != nil {
		return err
	}
	argsJSON := fmt.Sprintf(`{"undoOf":%d}`, id)
	undoRow := store.AuditRow{
		Actor: ActorUser, SessionID: row.SessionID, ToolName: row.ToolName, Module: row.Module,
		Kind: KindUndo, EntityID: row.EntityID, ArgsJSON: argsJSON, BeforeJSON: row.AfterJSON,
		AfterJSON: row.BeforeJSON, Status: StatusApplied, CreatedAt: e.now().UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
	}
	undoID, err := e.st.InsertAudit(undoRow)
	if err != nil {
		return err
	}
	if e.bus != nil {
		e.bus.Changed("audit", "undone", id, undoID)
	}
	return nil
}

// DecodeMap decodes a JSON object snapshot into a map.
func DecodeMap(raw string) map[string]any {
	out := map[string]any{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[string]any{}
	}
	return out
}

// DecodeString reads a string field from a snapshot map.
func DecodeString(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

// DecodeInt reads an integer field from a snapshot map.
func DecodeInt(m map[string]any, key string) int64 {
	if v, ok := intFromAny(m[key]); ok {
		return v
	}
	return 0
}

// DecodeBool reads a boolean field from a snapshot map.
func DecodeBool(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}

// DecodeSlice reads an array field from a snapshot map.
func DecodeSlice(m map[string]any, key string) []any {
	v, _ := m[key].([]any)
	return v
}
