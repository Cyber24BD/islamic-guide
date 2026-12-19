package chat

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

type fakeStep struct {
	deltas  []string
	content string
	calls   []providers.ToolCall
	err     error
	entered chan struct{}
	wait    chan struct{}
}

type fakeCompleter struct {
	mu    sync.Mutex
	steps []fakeStep
	reqs  []providers.ChatRequest
	idx   int
}

func (f *fakeCompleter) ChatStream(ctx context.Context, req providers.ChatRequest, onDelta func(string)) (providers.ChatResponse, error) {
	f.mu.Lock()
	f.reqs = append(f.reqs, req)
	if f.idx >= len(f.steps) {
		f.mu.Unlock()
		return providers.ChatResponse{}, &providers.Error{Code: providers.CodeServer, Message: "no scripted step"}
	}
	step := f.steps[f.idx]
	f.idx++
	f.mu.Unlock()
	if step.entered != nil {
		close(step.entered)
	}
	if step.wait != nil {
		select {
		case <-step.wait:
		case <-ctx.Done():
			return providers.ChatResponse{}, &providers.Error{Code: providers.CodeCancelled, Cause: ctx.Err()}
		}
	}
	if ctx.Err() != nil {
		return providers.ChatResponse{}, &providers.Error{Code: providers.CodeCancelled, Cause: ctx.Err()}
	}
	for _, d := range step.deltas {
		onDelta(d)
	}
	if step.err != nil {
		return providers.ChatResponse{}, step.err
	}
	content := step.content
	if content == "" && len(step.deltas) > 0 {
		content = strings.Join(step.deltas, "")
	}
	finish := "stop"
	if len(step.calls) > 0 {
		finish = "tool_calls"
	}
	return providers.ChatResponse{Content: content, ToolCalls: step.calls, FinishReason: finish}, nil
}

func (f *fakeCompleter) requests() []providers.ChatRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]providers.ChatRequest(nil), f.reqs...)
}

type testEnv struct {
	eng   *Engine
	st    *store.Store
	reg   *tools.Registry
	grd   *guard.Executor
	bus   *events.Bus
	fc    *fakeCompleter
	mu    sync.Mutex
	evts  []captured
	audit map[string][]store.AuditRow
}

type captured struct {
	name    string
	payload any
}

func newTestEnv(t *testing.T, maxSteps int) *testEnv {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	bus := events.NewBus()
	reg := tools.NewRegistry()
	grd := guard.New(st, reg, bus)
	fc := &fakeCompleter{}
	eng := NewEngine(Deps{
		Store: st, Bus: bus, Tools: reg, Guard: grd, Approvals: NewApprovalManager(),
		SystemPrompt: func(sc string) string { return "system prompt: " + sc },
		ResolveProvider: func(id int64) (ProviderInfo, error) {
			if id == 99 {
				return ProviderInfo{ID: id, Enabled: false}, nil
			}
			return ProviderInfo{ID: id, Name: "test", Enabled: true, DefaultModel: "auto"}, nil
		},
		NewClient: func(info ProviderInfo) (Completer, error) { return fc, nil },
		MaxSteps:  maxSteps,
	})
	env := &testEnv{eng: eng, st: st, reg: reg, grd: grd, bus: bus, fc: fc}
	bus.Subscribe("*", func(name string, payload any) {
		if !strings.HasPrefix(name, "ai:") {
			return
		}
		env.mu.Lock()
		env.evts = append(env.evts, captured{name: name, payload: payload})
		env.mu.Unlock()
	})
	return env
}

func (e *testEnv) eventsNamed(name string) []any {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []any{}
	for _, ev := range e.evts {
		if ev.name == name {
			out = append(out, ev.payload)
		}
	}
	return out
}

func (e *testEnv) waitDone(t *testing.T, sessionID int64) events.AIDonePayload {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, p := range e.eventsNamed(events.AIDone) {
			if d, ok := p.(events.AIDonePayload); ok && d.SessionID == sessionID {
				return d
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for ai:done (events=%d)", len(e.evts))
	return events.AIDonePayload{}
}

func (e *testEnv) registerReadTool() {
	e.reg.MustRegister(tools.Tool{
		Name: "quran_search", Module: "quran", Kind: tools.KindRead,
		Description: "Search Quran",
		Schema:      tools.Obj(map[string]any{"query": tools.PStr("query")}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return map[string]any{"hits": []any{map[string]any{
				"surahId": 2, "ayah": 255, "surahNameBn": "আল-বাকারা", "textBn": "আয়াতুল কুরসি", "snippet": "আয়াতুল কুরসি",
			}}, "total": 1}, nil
		},
	})
}

func (e *testEnv) registerWriteTools() *int {
	calls := 0
	e.reg.MustRegister(tools.Tool{
		Name: "journal_create", Module: "journal", Kind: tools.KindWrite,
		Description: "Create journal entry",
		Schema: tools.Obj(map[string]any{
			"title": tools.PStr("title"),
		}, "title"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			calls++
			return map[string]any{"id": 7, "title": args["title"]}, nil
		},
	})
	e.grd.Register("journal_create", guard.Spec{
		Title:   "জার্নাল এন্ট্রি তৈরি",
		Summary: func(args map[string]any) string { return "নতুন: " + guard.StringArg(args, "title") },
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			calls = -1
			return nil
		},
	})
	e.reg.MustRegister(tools.Tool{
		Name: "journal_delete", Module: "journal", Kind: tools.KindDelete,
		Description: "Delete journal entry",
		Schema:      tools.Obj(map[string]any{"id": tools.PInt("id", tools.Num(1), nil)}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			calls++
			return map[string]any{"deleted": args["id"]}, nil
		},
	})
	e.grd.Register("journal_delete", guard.Spec{Title: "জার্নাল এন্ট্রি মুছে ফেলা"})
	return &calls
}

func toolCall(id, name, args string) providers.ToolCall {
	return providers.ToolCall{ID: id, Type: "function", Function: providers.ToolFunction{Name: name, Arguments: args}}
}

func TestSessionCRUD(t *testing.T) {
	env := newTestEnv(t, 0)
	s, err := env.eng.CreateSession(SessionInput{Title: "প্রথম আলাপ", ProviderID: 1, Model: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if s.ID == 0 || s.Title != "প্রথম আলাপ" {
		t.Fatalf("session = %+v", s)
	}
	if _, err := env.eng.CreateSession(SessionInput{Title: strings.Repeat("ক", 121)}); !errors.Is(err, ErrValidation) {
		t.Fatalf("long title err = %v", err)
	}
	if err := env.eng.RenameSession(s.ID, "নতুন নাম"); err != nil {
		t.Fatal(err)
	}
	if err := env.eng.RenameSession(s.ID, "  "); !errors.Is(err, ErrValidation) {
		t.Fatalf("empty rename err = %v", err)
	}
	if err := env.eng.RenameSession(9999, "x"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("missing rename err = %v", err)
	}
	updated, err := env.eng.SetSessionOptions(s.ID, 2, "gpt-x", true)
	if err != nil || updated.ProviderID != 2 || updated.Model != "gpt-x" || !updated.AutoApprove {
		t.Fatalf("updated = %+v err=%v", updated, err)
	}
	updated, err = env.eng.SetSessionAutoApprove(s.ID, false)
	if err != nil || updated.AutoApprove {
		t.Fatalf("auto approve update = %+v err=%v", updated, err)
	}
	if err := env.eng.SetSessionTitleIfEmpty(s.ID, "should not overwrite"); err != nil {
		t.Fatal(err)
	}
	other, _ := env.eng.CreateSession(SessionInput{ProviderID: 1})
	_ = env.eng.SetSessionTitleIfEmpty(other.ID, "প্রথম প্রশ্ন\nদ্বিতীয় লাইন")
	list, err := env.eng.ListSessions(10)
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	found := false
	for _, it := range list {
		if it.ID == other.ID {
			found = it.Title == "প্রথম প্রশ্ন"
		}
		if it.ID == s.ID && it.Title != "নতুন নাম" {
			t.Fatalf("title overwritten: %q", it.Title)
		}
	}
	if !found {
		t.Fatalf("auto title missing: %+v", list)
	}
	if _, err := env.eng.AppendMessage(Message{SessionID: s.ID, Role: RoleUser, Content: "সালাম"}); err != nil {
		t.Fatal(err)
	}
	detail, err := env.eng.SessionDetail(s.ID)
	if err != nil || len(detail.Messages) != 1 || detail.MessageCount != 1 {
		t.Fatalf("detail = %+v err=%v", detail, err)
	}
	if err := env.eng.DeleteSession(s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.eng.GetSession(s.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("after delete err = %v", err)
	}
}

func TestApprovalManager(t *testing.T) {
	m := NewApprovalManager()
	id1, ch1 := m.Request(events.AIApprovalPayload{SessionID: 1, ToolName: "a"})
	id2, _ := m.Request(events.AIApprovalPayload{SessionID: 2, ToolName: "b"})
	if id1 == id2 || m.Count() != 2 || len(m.Pending(1)) != 1 || len(m.Pending(0)) != 2 {
		t.Fatalf("pending state wrong: count=%d", m.Count())
	}
	if !m.Resolve(id1, true) || m.Resolve(id1, false) {
		t.Fatal("resolve should succeed once")
	}
	if v := <-ch1; !v {
		t.Fatal("expected approved")
	}
	m.CancelSession(2)
	if m.Count() != 0 {
		t.Fatal("cancel should clear session approvals")
	}
	if len(m.Pending(2)) != 0 {
		t.Fatal("cancelled approval still listed")
	}
	// A cancelled approval resolves as rejected.
	id3, ch3 := m.Request(events.AIApprovalPayload{SessionID: 3, ToolName: "c"})
	_ = id3
	m.CancelSession(0)
	if v := <-ch3; v {
		t.Fatal("cancelled decision should be false")
	}
	// Forget drops without delivering.
	id4, ch4 := m.Request(events.AIApprovalPayload{SessionID: 4})
	m.Forget(id4)
	select {
	case <-ch4:
		t.Fatal("forgotten approval must not receive a decision")
	default:
	}
	// JSON encoding of tool call arguments is valid for persisted assistant messages.
	raw, _ := json.Marshal(toolCall("x", "quran_search", `{"query":"রহমান"}`))
	if !strings.Contains(string(raw), "quran_search") {
		t.Fatalf("tool call json = %s", raw)
	}
}
