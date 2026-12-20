package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/secrets"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

type testEnv struct {
	svc    *Service
	srv    *fakeLocalServer
	st     *store.Store
	sec    *secrets.Manager
	reg    *tools.Registry
	grd    *guard.Executor
	bus    *events.Bus
	token  string
	writes int
	dels   int
	mu     sync.Mutex
}

type fakeLocalServer struct {
	mu       sync.Mutex
	running  bool
	port     int
	baseURL  string
	startErr error
	starts   int
	stops    int
}

func (f *fakeLocalServer) Running() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.running
}
func (f *fakeLocalServer) BaseURL() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.baseURL
}
func (f *fakeLocalServer) Addr() string { return f.BaseURL() }
func (f *fakeLocalServer) Port() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.port
}
func (f *fakeLocalServer) SetPort(port int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.running {
		f.port = port
	}
}
func (f *fakeLocalServer) Start() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	if f.startErr != nil {
		return f.startErr
	}
	f.running = true
	f.baseURL = "http://127.0.0.1:" + itoa(f.port)
	return nil
}
func (f *fakeLocalServer) Stop(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	f.running = false
	f.baseURL = ""
	return nil
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func newTestEnv(t *testing.T, disabled bool) *testEnv {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "mcp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sec := secrets.New(nil, filepath.Join(dir, "secrets.json"))
	bus := events.NewBus()
	reg := tools.NewRegistry()
	grd := guard.New(st, reg, bus)
	fake := &fakeLocalServer{port: 11437}
	svc := NewService(Deps{
		Store: st, Secrets: sec, Bus: bus, Tools: reg, Audit: grd, Server: fake,
		Version: "0.1.0", Name: "Islamic Guide", Disabled: disabled,
		Now: func() time.Time { return time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC) },
	})
	env := &testEnv{svc: svc, srv: fake, st: st, sec: sec, reg: reg, grd: grd, bus: bus}
	reg.MustRegister(tools.Tool{
		Name: "quran_test_read", Module: "quran", Kind: tools.KindRead, Description: "পড়ুন",
		Schema: tools.Obj(map[string]any{"query": tools.PStr("query")}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return map[string]any{"echo": args["query"]}, nil
		},
	})
	reg.MustRegister(tools.Tool{
		Name: "journal_test_write", Module: "journal", Kind: tools.KindWrite, Description: "লিখুন",
		Schema: tools.Obj(map[string]any{"title": tools.PStr("title")}, "title"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			env.mu.Lock()
			env.writes++
			env.mu.Unlock()
			return map[string]any{"id": 11, "title": args["title"]}, nil
		},
	})
	reg.MustRegister(tools.Tool{
		Name: "journal_test_delete", Module: "journal", Kind: tools.KindDelete, Description: "মুছুন",
		Schema: tools.Obj(map[string]any{"id": tools.PInt("id", tools.Num(1), nil)}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			env.mu.Lock()
			env.dels++
			env.mu.Unlock()
			return map[string]any{"deleted": args["id"]}, nil
		},
	})
	reg.MustRegister(tools.Tool{
		Name: "mcp_demo_echo", Module: externalModule, Kind: tools.KindRead, Description: "external",
		Schema: tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return "external", nil
		},
	})
	tok, err := svc.Token()
	if err != nil {
		t.Fatal(err)
	}
	env.token = tok
	return env
}

func (e *testEnv) rpc(t *testing.T, token, method string, params any) (int, map[string]any, http.Header) {
	t.Helper()
	body := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		body["params"] = params
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.svc.Handler().ServeHTTP(rec, req)
	out := map[string]any{}
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
	}
	return rec.Code, out, rec.Header()
}

func (e *testEnv) rawPost(t *testing.T, token string, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.svc.Handler().ServeHTTP(rec, req)
	return rec
}

func TestAuthTokenRotationAndErrors(t *testing.T) {
	env := newTestEnv(t, false)
	if len(env.token) != 43 {
		t.Fatalf("token length = %d (%q)", len(env.token), env.token)
	}
	st := env.svc.Status()
	if !st.Available || st.Running || !st.HasToken || st.TokenPrefix == "" || st.Port != 11437 || st.ReadOnly {
		t.Fatalf("status = %+v", st)
	}
	// The plaintext token is never stored in the database.
	var dbToken string
	if err := env.st.DB().QueryRow(`SELECT token_ref || '|' || prefix FROM local_tokens`).Scan(&dbToken); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(dbToken, env.token) {
		t.Fatalf("token leaked into local_tokens: %q", dbToken)
	}
	// Missing / wrong / wrong scheme credentials are rejected with 401.
	for _, hdr := range []string{"", "Bearer", "Bearer wrong-token", "Basic " + env.token, "Bearer " + env.token + "x"} {
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		if hdr != "" {
			req.Header.Set("Authorization", hdr)
		}
		rec := httptest.NewRecorder()
		env.svc.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("header %q -> status %d", hdr, rec.Code)
		}
	}
	// Disallowed browser origins are rejected, loopback origins are allowed.
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Authorization", "Bearer "+env.token)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	env.svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("evil origin status = %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Authorization", "Bearer "+env.token)
	req.Header.Set("Origin", "http://127.0.0.1:9247")
	rec = httptest.NewRecorder()
	env.svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("local origin status = %d", rec.Code)
	}
	// GET is not allowed.
	req = httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+env.token)
	rec = httptest.NewRecorder()
	env.svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d", rec.Code)
	}
	// Malformed JSON, batch and invalid requests produce JSON-RPC errors.
	if rec := env.rawPost(t, env.token, `{bad`); !strings.Contains(rec.Body.String(), "-32700") {
		t.Fatalf("parse error body = %s", rec.Body.String())
	}
	if rec := env.rawPost(t, env.token, `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`); !strings.Contains(rec.Body.String(), "-32600") {
		t.Fatalf("batch body = %s", rec.Body.String())
	}
	if rec := env.rawPost(t, env.token, `{"jsonrpc":"1.0","id":1,"method":"ping"}`); !strings.Contains(rec.Body.String(), "-32600") {
		t.Fatalf("invalid request body = %s", rec.Body.String())
	}
	// Notifications get 202 with empty body.
	rec = env.rawPost(t, env.token, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if rec.Code != http.StatusAccepted || rec.Body.Len() != 0 {
		t.Fatalf("notification status=%d body=%q", rec.Code, rec.Body.String())
	}

	// Rotation invalidates the previous token immediately.
	rotated, err := env.svc.RotateToken()
	if err != nil || rotated == env.token || len(rotated) != 43 {
		t.Fatalf("rotated = %q err=%v", rotated, err)
	}
	if code, _, _ := env.rpc(t, env.token, "ping", nil); code != http.StatusUnauthorized {
		t.Fatalf("old token status = %d", code)
	}
	if code, out, _ := env.rpc(t, rotated, "ping", nil); code != http.StatusOK || out["error"] != nil {
		t.Fatalf("new token ping = %d %+v", code, out)
	}
	info, err := env.svc.TokenInfo()
	if err != nil || !info.Enabled || info.LastUsedAt == "" || info.Prefix == "" {
		t.Fatalf("token info = %+v err=%v", info, err)
	}
	var count int
	if err := env.st.DB().QueryRow(`SELECT COUNT(*) FROM local_tokens`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("token rows = %d err=%v", count, err)
	}

	// Rate limit returns 429 after the limit is exhausted.
	limited := newTestEnv(t, false)
	limited.svc.SetRateLimit(3)
	for i := 0; i < 3; i++ {
		if code, _, _ := limited.rpc(t, limited.token, "ping", nil); code != http.StatusOK {
			t.Fatalf("request %d status = %d", i, code)
		}
	}
	if code, _, _ := limited.rpc(t, limited.token, "ping", nil); code != http.StatusTooManyRequests {
		t.Fatalf("rate limited status = %d", code)
	}
}

func TestInitializeAndToolsListReadOnly(t *testing.T) {
	env := newTestEnv(t, false)
	code, out, _ := env.rpc(t, env.token, "initialize", map[string]any{
		"protocolVersion": "2025-03-26", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"},
	})
	if code != http.StatusOK || out["error"] != nil {
		t.Fatalf("initialize = %d %+v", code, out)
	}
	result, _ := out["result"].(map[string]any)
	if result["protocolVersion"] != ProtocolVersion {
		t.Fatalf("protocolVersion = %v", result["protocolVersion"])
	}
	caps, _ := result["capabilities"].(map[string]any)
	if _, ok := caps["tools"]; !ok {
		t.Fatalf("capabilities = %+v", caps)
	}
	info, _ := result["serverInfo"].(map[string]any)
	if info["name"] != "Islamic Guide" || info["version"] != "0.1.0" {
		t.Fatalf("serverInfo = %+v", info)
	}
	_, out, _ = env.rpc(t, env.token, "tools/list", nil)
	toolsList := resultTools(t, out)
	if len(toolsList) != 3 {
		t.Fatalf("tools = %+v", toolsList)
	}
	byName := map[string]map[string]any{}
	for _, raw := range toolsList {
		m := raw.(map[string]any)
		byName[m["name"].(string)] = m
	}
	if _, ok := byName["mcp_demo_echo"]; ok {
		t.Fatal("external mcp tools must not be listed by the local server")
	}
	if rd := byName["quran_test_read"]; rd == nil || rd["inputSchema"] == nil {
		t.Fatalf("read tool missing schema: %+v", byName)
	}
	for name, wantRead := range map[string]bool{"quran_test_read": true, "journal_test_write": false, "journal_test_delete": false} {
		ann, _ := byName[name]["annotations"].(map[string]any)
		if ann["readOnlyHint"] != wantRead {
			t.Fatalf("%s annotations = %+v", name, ann)
		}
	}
	// Read-only mode filters writes/deletes out of tools/list and blocks calls.
	if st, err := env.svc.SetReadOnly(true); err != nil || !st.ReadOnly {
		t.Fatalf("set read only = %+v err=%v", st, err)
	}
	_, out, _ = env.rpc(t, env.token, "tools/list", nil)
	toolsList = resultTools(t, out)
	if len(toolsList) != 1 || toolsList[0].(map[string]any)["name"] != "quran_test_read" {
		t.Fatalf("read-only tools = %+v", toolsList)
	}
	_, out, _ = env.rpc(t, env.token, "tools/call", map[string]any{"name": "journal_test_write", "arguments": map[string]any{"title": "x"}})
	res := resultMap(t, out)
	if res["isError"] != true {
		t.Fatalf("read-only write call must error: %+v", res)
	}
	if text := firstText(t, res); !strings.Contains(text, "read-only") {
		t.Fatalf("read-only error text = %q", text)
	}
	env.mu.Lock()
	writes := env.writes
	env.mu.Unlock()
	if writes != 0 {
		t.Fatalf("write handler ran in read-only mode: %d", writes)
	}
	logs, _ := env.svc.ListCallLog(10)
	if len(logs) != 1 || logs[0].Status != "blocked" || logs[0].ToolName != "journal_test_write" || logs[0].Direction != "in" || logs[0].ServerName != "Islamic Guide" {
		t.Fatalf("blocked log = %+v", logs)
	}
	if _, err := env.svc.SetReadOnly(false); err != nil {
		t.Fatal(err)
	}
}

func resultTools(t *testing.T, out map[string]any) []any {
	t.Helper()
	if out["error"] != nil {
		t.Fatalf("unexpected rpc error: %+v", out["error"])
	}
	res, _ := out["result"].(map[string]any)
	list, _ := res["tools"].([]any)
	return list
}

func resultMap(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	if out["error"] != nil {
		t.Fatalf("unexpected rpc error: %+v", out["error"])
	}
	res, _ := out["result"].(map[string]any)
	return res
}

func firstText(t *testing.T, res map[string]any) string {
	t.Helper()
	content, _ := res["content"].([]any)
	if len(content) == 0 {
		t.Fatalf("result has no content: %+v", res)
	}
	first, _ := content[0].(map[string]any)
	text, _ := first["text"].(string)
	return text
}

func TestToolsCallUsesAuditAndLogs(t *testing.T) {
	env := newTestEnv(t, false)
	_, out, _ := env.rpc(t, env.token, "tools/call", map[string]any{"name": "quran_test_read", "arguments": map[string]any{"query": "রহমান"}})
	res := resultMap(t, out)
	if res["isError"] == true {
		t.Fatalf("read call failed: %+v", res)
	}
	text := firstText(t, res)
	if !strings.Contains(text, `"ok":true`) || !strings.Contains(text, "রহমান") {
		t.Fatalf("read result text = %q", text)
	}
	// Invalid arguments are reported as a tool error envelope.
	_, out, _ = env.rpc(t, env.token, "tools/call", map[string]any{"name": "quran_test_read", "arguments": map[string]any{"bogus": 1}})
	res = resultMap(t, out)
	if res["isError"] != true || !strings.Contains(firstText(t, res), "invalid arguments") {
		t.Fatalf("invalid args result = %+v", res)
	}
	// Write runs through the audit executor as actor=mcp without approvals.
	_, out, _ = env.rpc(t, env.token, "tools/call", map[string]any{"name": "journal_test_write", "arguments": map[string]any{"title": "লেখা"}})
	res = resultMap(t, out)
	if res["isError"] == true || !strings.Contains(firstText(t, res), `"id":11`) {
		t.Fatalf("write result = %+v", res)
	}
	rows, err := env.grd.List(10, 0)
	if err != nil || len(rows) != 1 {
		t.Fatalf("audit rows = %+v err=%v", rows, err)
	}
	row := rows[0]
	if row.Actor != ActorMCP || row.Kind != "write" || row.Module != "journal" || row.Status != guard.StatusApplied || row.EntityID != 11 || row.SessionID != 0 {
		t.Fatalf("audit row = %+v", row)
	}
	// Delete runs through the audit executor too and records the entity id.
	_, out, _ = env.rpc(t, env.token, "tools/call", map[string]any{"name": "journal_test_delete", "arguments": map[string]any{"id": 4}})
	res = resultMap(t, out)
	if res["isError"] == true {
		t.Fatalf("delete result = %+v", res)
	}
	rows, _ = env.grd.List(10, 0)
	if len(rows) != 2 || rows[0].Kind != "delete" || rows[0].Actor != ActorMCP || rows[0].EntityID != 4 {
		t.Fatalf("audit rows after delete = %+v", rows)
	}
	// Unknown tool → JSON-RPC -32602; unknown method → -32601.
	_, out, _ = env.rpc(t, env.token, "tools/call", map[string]any{"name": "nope", "arguments": map[string]any{}})
	if out["error"] == nil || !strings.Contains(out["error"].(map[string]any)["message"].(string), "unknown tool") {
		t.Fatalf("unknown tool = %+v", out)
	}
	_, out, _ = env.rpc(t, env.token, "prompts/list", nil)
	if out["error"] == nil || !strings.Contains(out["error"].(map[string]any)["message"].(string), "method not found") {
		t.Fatalf("unknown method = %+v", out)
	}
	logs, _ := env.svc.ListCallLog(20)
	if len(logs) != 5 {
		t.Fatalf("call log rows = %+v", logs)
	}
	wantStatus := []string{"error", "ok", "ok", "error", "ok"}
	for i, want := range wantStatus {
		if logs[i].Status != want {
			t.Fatalf("call log %d status = %q, want %q (%+v)", i, logs[i].Status, want, logs)
		}
	}
	if logs[0].ToolName != "nope" || logs[0].Error == "" || logs[0].ServerName != "Islamic Guide" {
		t.Fatalf("unknown tool log = %+v", logs[0])
	}
	env.mu.Lock()
	defer env.mu.Unlock()
	if env.writes != 1 || env.dels != 1 {
		t.Fatalf("handler counts writes=%d deletes=%d", env.writes, env.dels)
	}
}
