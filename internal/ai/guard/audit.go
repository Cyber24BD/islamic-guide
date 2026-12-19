// Package guard wraps mutating tool invocations with audit snapshots and undo.
// Every AI- and MCP-invoked write/delete is recorded in audit_log with a before
// snapshot and an after snapshot; applied rows can be undone through Undo.
package guard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

// Audit actors, kinds and statuses stored in audit_log.
const (
	ActorAI   = "ai"
	ActorMCP  = "mcp"
	ActorUser = "user"

	StatusPending  = "pending"
	StatusApplied  = "applied"
	StatusRejected = "rejected"
	StatusFailed   = "failed"
	StatusUndone   = "undone"

	KindUndo = "undo"
)

var (
	// ErrNotUndoable is returned when the audit row is not in applied state.
	ErrNotUndoable = errors.New("guard: only applied actions can be undone")
	// ErrNoUndo is returned when no undo handler is registered for a tool.
	ErrNoUndo = errors.New("guard: undo is not available for this action")
)

// Spec describes the audit and undo behaviour of one mutating tool.
type Spec struct {
	// Title is a short Bangla action label shown on approval cards.
	Title string
	// Summary returns a Bangla one-line description of the pending change.
	Summary func(args map[string]any) string
	// Before captures the pre-mutation snapshot (nil for creates).
	Before func(ctx context.Context, args map[string]any) (any, error)
	// EntityID extracts the affected entity id from args and result.
	EntityID func(args map[string]any, result any) int64
	// Undo reverses an applied mutation described by the audit row.
	Undo func(ctx context.Context, row *store.AuditRow) error
}

// Executor records audit rows and dispatches undo operations.
type Executor struct {
	st   *store.Store
	reg  *tools.Registry
	bus  *events.Bus
	mu   sync.RWMutex
	spec map[string]Spec
	now  func() time.Time
}

// New creates an audit executor over the store and tool registry.
func New(st *store.Store, reg *tools.Registry, bus *events.Bus) *Executor {
	return &Executor{st: st, reg: reg, bus: bus, spec: map[string]Spec{}, now: time.Now}
}

// SetClock overrides the clock for tests.
func (e *Executor) SetClock(fn func() time.Time) {
	if fn != nil {
		e.now = fn
	}
}

// Register attaches a spec to a tool name.
func (e *Executor) Register(toolName string, spec Spec) {
	e.mu.Lock()
	e.spec[toolName] = spec
	e.mu.Unlock()
}

func (e *Executor) lookup(toolName string) (Spec, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	s, ok := e.spec[toolName]
	return s, ok
}

// Describe returns the Bangla title and summary for a tool call.
func (e *Executor) Describe(toolName string, args map[string]any) (title, summary string) {
	if s, ok := e.lookup(toolName); ok {
		title = s.Title
		if s.Summary != nil {
			summary = s.Summary(args)
		}
	}
	if title == "" {
		title = toolName
	}
	if summary == "" && e.reg != nil {
		if t, err := e.reg.Get(toolName); err == nil {
			summary = t.Description
		}
	}
	return title, summary
}

func jsonText(v any) string {
	if v == nil {
		return ""
	}
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(data)
}

// Snapshot captures the before snapshot for a tool call, if the spec defines one.
func (e *Executor) Snapshot(ctx context.Context, toolName string, args map[string]any) (any, error) {
	spec, ok := e.lookup(toolName)
	if !ok || spec.Before == nil {
		return nil, nil
	}
	if args == nil {
		args = map[string]any{}
	}
	return spec.Before(ctx, args)
}

// Reject records a rejected approval as an audit row and returns its id.
func (e *Executor) Reject(ctx context.Context, actor string, sessionID int64, toolName string, args map[string]any) (int64, error) {
	if e.st == nil {
		return 0, errors.New("guard: store is not configured")
	}
	if args == nil {
		args = map[string]any{}
	}
	kind, module := e.toolMeta(toolName)
	var beforeJSON *string
	if snap, err := e.Snapshot(ctx, toolName, args); err == nil && snap != nil {
		if b := jsonText(snap); b != "" {
			beforeJSON = &b
		}
	}
	row := store.AuditRow{
		Actor: actor, SessionID: sessionID, ToolName: toolName, Module: module, Kind: kind,
		ArgsJSON: jsonText(args), BeforeJSON: beforeJSON, Status: StatusRejected,
		CreatedAt: e.now().UTC().Format(time.RFC3339Nano),
	}
	id, err := e.st.InsertAudit(row)
	if err != nil {
		return 0, err
	}
	if e.bus != nil {
		e.bus.Changed("audit", "rejected", id)
	}
	return id, nil
}

func (e *Executor) toolMeta(toolName string) (kind, module string) {
	kind, module = string(tools.KindWrite), ""
	if e.reg != nil {
		if t, err := e.reg.Get(toolName); err == nil {
			kind, module = string(t.Kind), t.Module
		}
	}
	return kind, module
}

// Run validates args, captures the before snapshot, records a pending audit row,
// invokes the tool handler and settles the row as applied or failed. It returns
// the tool envelope and the audit row id.
func (e *Executor) Run(ctx context.Context, actor string, sessionID int64, toolName string, args map[string]any) (tools.Envelope, int64) {
	if e.reg == nil {
		return tools.Envelope{OK: false, Error: "tool registry is not configured"}, 0
	}
	t, err := e.reg.Get(toolName)
	if err != nil {
		return tools.Envelope{OK: false, Error: "unknown tool: " + toolName}, 0
	}
	if args == nil {
		args = map[string]any{}
	}
	if err := tools.Validate(t.Schema, args); err != nil {
		return tools.Envelope{OK: false, Error: "invalid arguments: " + err.Error()}, 0
	}
	if e.st == nil {
		return tools.Envelope{OK: false, Error: "audit store is not configured"}, 0
	}
	snap, snapErr := e.Snapshot(ctx, toolName, args)
	if snapErr != nil {
		id, _ := e.st.InsertAudit(store.AuditRow{
			Actor: actor, SessionID: sessionID, ToolName: toolName, Module: t.Module, Kind: string(t.Kind),
			ArgsJSON: jsonText(args), Status: StatusFailed, Error: "snapshot failed: " + snapErr.Error(),
			CreatedAt: e.now().UTC().Format(time.RFC3339Nano),
		})
		return tools.Envelope{OK: false, Error: "cannot capture snapshot: " + snapErr.Error()}, id
	}
	var beforeJSON *string
	if snap != nil {
		if b := jsonText(snap); b != "" {
			beforeJSON = &b
		}
	}
	id, err := e.st.InsertAudit(store.AuditRow{
		Actor: actor, SessionID: sessionID, ToolName: toolName, Module: t.Module, Kind: string(t.Kind),
		ArgsJSON: jsonText(args), BeforeJSON: beforeJSON, Status: StatusPending,
		CreatedAt: e.now().UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return tools.Envelope{OK: false, Error: "cannot record audit: " + err.Error()}, 0
	}
	result, runErr := t.Handler(ctx, args)
	if runErr != nil {
		_ = e.st.UpdateAuditStatus(id, StatusFailed, "", runErr.Error(), 0)
		if e.bus != nil {
			e.bus.Changed("audit", "failed", id)
		}
		return tools.Envelope{OK: false, Error: runErr.Error()}, id
	}
	afterJSON := jsonText(result)
	entityID := ExtractEntityID(args, result)
	if spec, ok := e.lookup(toolName); ok && spec.EntityID != nil {
		entityID = spec.EntityID(args, result)
	}
	if err := e.st.UpdateAuditStatus(id, StatusApplied, afterJSON, "", entityID); err != nil {
		return tools.Envelope{OK: false, Error: "cannot finalize audit: " + err.Error()}, id
	}
	if e.bus != nil {
		e.bus.Changed("audit", "applied", id)
	}
	return tools.Envelope{OK: true, Data: result}, id
}

// ExtractEntityID finds the affected record id in a tool result or arguments.
func ExtractEntityID(args map[string]any, result any) int64 {
	if m, ok := toMap(result); ok {
		for _, k := range []string{"id", "deleted"} {
			if v, ok := intFromAny(m[k]); ok {
				return v
			}
		}
	}
	if id, ok := intFromAny(args["id"]); ok {
		return id
	}
	return 0
}

func toMap(v any) (map[string]any, bool) {
	if v == nil {
		return nil, false
	}
	if m, ok := v.(map[string]any); ok {
		return m, true
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, false
	}
	return m, true
}

func intFromAny(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
	}
	return 0, false
}

// ArgsID reads a positive integer id from tool arguments.
func ArgsID(args map[string]any, key string) int64 {
	if v, ok := intFromAny(args[key]); ok {
		return v
	}
	return 0
}

// StringArg reads a string argument.
func StringArg(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return strings.TrimSpace(v)
}

// FormatSummary is a small helper for spec summary builders.
func FormatSummary(format string, parts ...any) string {
	return fmt.Sprintf(format, parts...)
}
