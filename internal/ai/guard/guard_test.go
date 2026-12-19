package guard

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

type guardEnv struct {
	exe   *Executor
	st    *store.Store
	reg   *tools.Registry
	bus   *events.Bus
	undid []int64
}

func newGuardEnv(t *testing.T) *guardEnv {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "guard.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	reg := tools.NewRegistry()
	exe := New(st, reg, bus)
	exe.SetClock(func() time.Time { return time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC) })
	g := &guardEnv{exe: exe, st: st, reg: reg, bus: bus}
	reg.MustRegister(tools.Tool{
		Name: "demo_create", Module: "demo", Kind: tools.KindWrite, Description: "নমুনা তৈরি",
		Schema: tools.Obj(map[string]any{"title": tools.PStr("title")}, "title"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return map[string]any{"id": 42, "title": args["title"]}, nil
		},
	})
	reg.MustRegister(tools.Tool{
		Name: "demo_fail", Module: "demo", Kind: tools.KindWrite, Description: "নমুনা ব্যর্থ",
		Schema: tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return nil, errors.New("handler exploded")
		},
	})
	reg.MustRegister(tools.Tool{
		Name: "demo_delete", Module: "demo", Kind: tools.KindDelete, Description: "নমুনা মুছুন",
		Schema: tools.Obj(map[string]any{"id": tools.PInt("id", tools.Num(1), nil)}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return map[string]any{"deleted": args["id"]}, nil
		},
	})
	exe.Register("demo_create", Spec{
		Title:   "নমুনা তৈরি",
		Summary: func(args map[string]any) string { return "নতুন: " + StringArg(args, "title") },
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			g.undid = append(g.undid, row.EntityID)
			return nil
		},
	})
	exe.Register("demo_delete", Spec{
		Title: "নমুনা মুছে ফেলা",
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			return map[string]any{"id": ArgsID(args, "id"), "title": "পুরনো"}, nil
		},
	})
	return g
}

func TestRunRecordsAppliedAuditWithSnapshots(t *testing.T) {
	g := newGuardEnv(t)
	env, id := g.exe.Run(context.Background(), ActorAI, 7, "demo_create", map[string]any{"title": "পরীক্ষা"})
	if !env.OK || id == 0 {
		t.Fatalf("env=%+v id=%d", env, id)
	}
	row, err := g.st.GetAudit(id)
	if err != nil {
		t.Fatal(err)
	}
	if row.Actor != ActorAI || row.SessionID != 7 || row.ToolName != "demo_create" || row.Module != "demo" || row.Kind != "write" {
		t.Fatalf("row = %+v", row)
	}
	if row.Status != StatusApplied || row.EntityID != 42 || row.BeforeJSON != nil || row.AfterJSON == nil {
		t.Fatalf("row state = %+v", row)
	}
	if !strings.Contains(*row.AfterJSON, "পরীক্ষা") || row.Error != "" {
		t.Fatalf("row after = %q error=%q", *row.AfterJSON, row.Error)
	}
	if row.CreatedAt != "2026-12-20T05:00:00Z" {
		t.Fatalf("created at = %q", row.CreatedAt)
	}
	if !strings.Contains(row.ArgsJSON, `"title":"পরীক্ষা"`) {
		t.Fatalf("args json = %q", row.ArgsJSON)
	}

	// Delete tool: before snapshot is captured and entity id comes from args.
	env, id = g.exe.Run(context.Background(), ActorMCP, 0, "demo_delete", map[string]any{"id": 9})
	if !env.OK || id == 0 {
		t.Fatalf("delete env=%+v id=%d", env, id)
	}
	row, _ = g.st.GetAudit(id)
	if row.Kind != "delete" || row.EntityID != 9 || row.BeforeJSON == nil || !strings.Contains(*row.BeforeJSON, "পুরনো") {
		t.Fatalf("delete row = %+v", row)
	}
}

func TestRunFailures(t *testing.T) {
	g := newGuardEnv(t)
	// Handler error marks the row failed.
	env, id := g.exe.Run(context.Background(), ActorAI, 0, "demo_fail", map[string]any{})
	if env.OK || !strings.Contains(env.Error, "handler exploded") || id == 0 {
		t.Fatalf("env=%+v id=%d", env, id)
	}
	row, _ := g.st.GetAudit(id)
	if row.Status != StatusFailed || !strings.Contains(row.Error, "handler exploded") || row.AfterJSON != nil {
		t.Fatalf("failed row = %+v", row)
	}
	// Snapshot error records a failed row too.
	g.exe.Register("demo_fail", Spec{
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			return nil, errors.New("no snapshot")
		},
	})
	env, id = g.exe.Run(context.Background(), ActorAI, 0, "demo_fail", map[string]any{})
	if env.OK || !strings.Contains(env.Error, "cannot capture snapshot") || id == 0 {
		t.Fatalf("snapshot err env=%+v id=%d", env, id)
	}
	row, _ = g.st.GetAudit(id)
	if row.Status != StatusFailed || !strings.Contains(row.Error, "snapshot failed") {
		t.Fatalf("snapshot failed row = %+v", row)
	}
	// Unknown tool and invalid args do not create rows.
	if env, id = g.exe.Run(context.Background(), ActorAI, 0, "missing_tool", nil); env.OK || id != 0 || !strings.Contains(env.Error, "unknown tool") {
		t.Fatalf("unknown tool env=%+v id=%d", env, id)
	}
	if env, id = g.exe.Run(context.Background(), ActorAI, 0, "demo_create", map[string]any{}); env.OK || id != 0 || !strings.Contains(env.Error, "invalid arguments") {
		t.Fatalf("invalid args env=%+v id=%d", env, id)
	}
	rows, _ := g.exe.List(10, 0)
	if len(rows) != 2 {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestRejectAndDescribe(t *testing.T) {
	g := newGuardEnv(t)
	title, summary := g.exe.Describe("demo_create", map[string]any{"title": "  ছোট  "})
	if title != "নমুনা তৈরি" || summary != "নতুন: ছোট" {
		t.Fatalf("describe = %q / %q", title, summary)
	}
	title, summary = g.exe.Describe("demo_fail", nil)
	if title != "demo_fail" || summary != "নমুনা ব্যর্থ" {
		t.Fatalf("fallback describe = %q / %q", title, summary)
	}
	// Describe falls back to the tool description when no summary builder exists.
	g.exe.Register("demo_fail", Spec{Title: "শিরোনাম"})
	if title, summary = g.exe.Describe("demo_fail", nil); title != "শিরোনাম" || summary != "নমুনা ব্যর্থ" {
		t.Fatalf("describe fallback = %q / %q", title, summary)
	}
	id, err := g.exe.Reject(context.Background(), ActorAI, 3, "demo_delete", map[string]any{"id": 5})
	if err != nil || id == 0 {
		t.Fatalf("reject id=%d err=%v", id, err)
	}
	row, _ := g.st.GetAudit(id)
	if row.Status != StatusRejected || row.Kind != "delete" || row.Module != "demo" || row.EntityID != 0 || row.BeforeJSON == nil {
		t.Fatalf("rejected row = %+v", row)
	}
	if _, err := g.exe.Reject(context.Background(), ActorAI, 0, "missing", nil); err != nil {
		t.Fatalf("reject unknown: %v", err)
	}
}

func TestUndoOnlyAppliedAndLogsUndoRow(t *testing.T) {
	g := newGuardEnv(t)
	_, appliedID := g.exe.Run(context.Background(), ActorAI, 5, "demo_create", map[string]any{"title": "এক"})
	if err := g.exe.Undo(context.Background(), appliedID); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if len(g.undid) != 1 || g.undid[0] != 42 {
		t.Fatalf("undo handler calls = %v", g.undid)
	}
	row, _ := g.st.GetAudit(appliedID)
	if row.Status != StatusUndone || row.UndoneAt == nil {
		t.Fatalf("row after undo = %+v", row)
	}
	all, _ := g.exe.List(10, 0)
	if len(all) != 2 {
		t.Fatalf("audit rows = %+v", all)
	}
	undoRow := all[0]
	if undoRow.Actor != ActorUser || undoRow.Kind != KindUndo || undoRow.ToolName != "demo_create" || undoRow.Status != StatusApplied || undoRow.EntityID != 42 {
		t.Fatalf("undo row = %+v", undoRow)
	}
	if undoRow.ArgsJSON != `{"undoOf":`+itoa(appliedID)+`}` {
		t.Fatalf("undo args = %q", undoRow.ArgsJSON)
	}
	if undoRow.BeforeJSON == nil || undoRow.AfterJSON != nil {
		t.Fatalf("undo snapshots before=%v after=%v", undoRow.BeforeJSON, undoRow.AfterJSON)
	}
	// Second undo of the same row is refused.
	if err := g.exe.Undo(context.Background(), appliedID); !errors.Is(err, ErrNotUndoable) {
		t.Fatalf("second undo err = %v", err)
	}
	if len(g.undid) != 1 {
		t.Fatalf("undo handler called again: %v", g.undid)
	}
	// Applied row without undo spec returns ErrNoUndo.
	_, delID := g.exe.Run(context.Background(), ActorAI, 0, "demo_delete", map[string]any{"id": 3})
	if err := g.exe.Undo(context.Background(), delID); !errors.Is(err, ErrNoUndo) {
		t.Fatalf("no undo err = %v", err)
	}
	row, _ = g.st.GetAudit(delID)
	if row.Status != StatusApplied {
		t.Fatalf("row should stay applied: %+v", row)
	}
	// Failed row is not undoable and missing row errors.
	_, failID := g.exe.Run(context.Background(), ActorAI, 0, "demo_fail", map[string]any{})
	if err := g.exe.Undo(context.Background(), failID); !errors.Is(err, ErrNotUndoable) {
		t.Fatalf("failed undo err = %v", err)
	}
	if err := g.exe.Undo(context.Background(), 99999); err == nil {
		t.Fatal("missing row undo should error")
	}
	// Undo handler failures leave the row applied and surface an error.
	g.exe.Register("demo_fail", Spec{Undo: func(ctx context.Context, row *store.AuditRow) error {
		return errors.New("undo broke")
	}})
	_, applyFailID := g.exe.Run(context.Background(), ActorAI, 0, "demo_create", map[string]any{"title": "দুই"})
	g.exe.Register("demo_create", Spec{Undo: func(ctx context.Context, row *store.AuditRow) error {
		return errors.New("undo broke")
	}})
	if err := g.exe.Undo(context.Background(), applyFailID); err == nil || !strings.Contains(err.Error(), "undo broke") {
		t.Fatalf("undo handler error = %v", err)
	}
	row, _ = g.st.GetAudit(applyFailID)
	if row.Status != StatusApplied {
		t.Fatalf("row should stay applied after undo failure: %+v", row)
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestExtractEntityIDAndHelpers(t *testing.T) {
	if id := ExtractEntityID(nil, map[string]any{"id": float64(11)}); id != 11 {
		t.Fatalf("map id = %d", id)
	}
	if id := ExtractEntityID(nil, map[string]any{"deleted": 12}); id != 12 {
		t.Fatalf("deleted = %d", id)
	}
	if id := ExtractEntityID(map[string]any{"id": 13}, nil); id != 13 {
		t.Fatalf("args id = %d", id)
	}
	type result struct {
		ID int64 `json:"id"`
	}
	if id := ExtractEntityID(nil, result{ID: 14}); id != 14 {
		t.Fatalf("struct id = %d", id)
	}
	if id := ExtractEntityID(nil, nil); id != 0 {
		t.Fatalf("nil id = %d", id)
	}
	if got := ArgsID(map[string]any{"id": 5}, "id"); got != 5 {
		t.Fatalf("ArgsID = %d", got)
	}
	if got := StringArg(map[string]any{"title": "  x "}, "title"); got != "x" {
		t.Fatalf("StringArg = %q", got)
	}
	if got := FormatSummary("%s=%d", "a", 2); got != "a=2" {
		t.Fatalf("FormatSummary = %q", got)
	}
	m := DecodeMap(`{"s":"টেক্সট","n":3,"b":true,"arr":[1,2]}`)
	if DecodeString(m, "s") != "টেক্সট" || DecodeInt(m, "n") != 3 || !DecodeBool(m, "b") || len(DecodeSlice(m, "arr")) != 2 {
		t.Fatalf("decode = %+v", m)
	}
	if DecodeMap("{bad")["x"] != nil || DecodeString(nil, "s") != "" || DecodeInt(nil, "n") != 0 || DecodeBool(nil, "b") || DecodeSlice(nil, "a") != nil {
		t.Fatal("zero-value decoding failed")
	}
	if jsonText(nil) != "" || jsonText(func() {}) != "" {
		t.Fatal("jsonText on nil/unmarshalable should be empty")
	}
	if jsonText(map[string]any{"a": 1}) != `{"a":1}` {
		t.Fatal("jsonText map failed")
	}
}
