package app_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/ai"
	"islamic-guide/internal/ai/chat"
	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/mcp"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func startServerRuntime(t *testing.T) *app.Runtime {
	t.Helper()
	rt, err := app.Start(app.Config{DataDir: t.TempDir(), Port: freePort(t)})
	if err != nil {
		t.Fatalf("start runtime: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return rt
}

func mcpPost(t *testing.T, url, token string, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, url+"/mcp", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	_ = json.Unmarshal(respBody, &out)
	return resp.StatusCode, out
}

func TestMCPLocalServerAuthReadOnlyAndAudit(t *testing.T) {
	rt := startServerRuntime(t)
	if rt.MCP.Status().Available != true || rt.MCP.Status().Running {
		t.Fatalf("initial status = %+v", rt.MCP.Status())
	}
	if rt.Secrets.Has("local_mcp_token") == false {
		t.Fatal("bearer token must be stored in the secrets manager")
	}
	statusCh := make(chan events.ServerStatusPayload, 4)
	rt.Bus.Subscribe(events.ServerStatus, func(name string, payload any) {
		select {
		case statusCh <- payload.(events.ServerStatusPayload):
		default:
		}
	})
	st, err := rt.MCP.StartServer()
	if err != nil || !st.Running || st.URL == "" || st.Port != rt.Server.Port() {
		t.Fatalf("start = %+v err=%v", st, err)
	}
	select {
	case p := <-statusCh:
		if !p.Running || p.URL == "" {
			t.Fatalf("status event = %+v", p)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server:status not emitted")
	}
	base := st.URL
	resp, err := http.Get(base + "/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	token, err := rt.MCP.Token()
	if err != nil || len(token) != 43 {
		t.Fatalf("token = %q err=%v", token, err)
	}
	// Missing auth is rejected.
	status, _ := mcpPost(t, base, "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if status != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d", status)
	}
	// initialize + tools/list expose built-in feature tools.
	status, out := mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": mcp.ProtocolVersion}})
	if status != 200 || out["result"] == nil {
		t.Fatalf("initialize = %d %+v", status, out)
	}
	status, out = mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	if status != 200 {
		t.Fatalf("tools/list status = %d", status)
	}
	result, _ := out["result"].(map[string]any)
	list, _ := result["tools"].([]any)
	found := map[string]map[string]any{}
	for _, raw := range list {
		m := raw.(map[string]any)
		found[m["name"].(string)] = m
	}
	for _, name := range []string{"quran_get_ayah", "quran_search", "prayer_times_for_date", "journal_create", "journal_delete"} {
		if found[name] == nil {
			t.Errorf("tools/list missing %s (%d tools)", name, len(found))
		}
	}
	if found["quran_get_ayah"]["annotations"].(map[string]any)["readOnlyHint"] != true {
		t.Fatalf("readOnlyHint missing on read tool: %+v", found["quran_get_ayah"])
	}
	if found["journal_create"]["annotations"].(map[string]any)["readOnlyHint"] != false {
		t.Fatalf("readOnlyHint wrong on write tool: %+v", found["journal_create"])
	}

	// tools/call read tool returns the grounded envelope.
	status, out = mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": map[string]any{"name": "quran_get_ayah", "arguments": map[string]any{"surah": 2, "ayah": 255}}})
	res, _ := out["result"].(map[string]any)
	if status != 200 || res == nil || res["isError"] == true {
		t.Fatalf("read call = %d %+v", status, out)
	}
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"ok":true`) || !strings.Contains(text, "2:255") {
		t.Fatalf("read call text = %q", text)
	}

	// Write through MCP: audited as actor=mcp, no approval prompt.
	status, out = mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": map[string]any{"name": "journal_create", "arguments": map[string]any{"title": "MCP জার্নাল", "body": "লেখা", "entryDate": "2026-12-20"}}})
	res, _ = out["result"].(map[string]any)
	if status != 200 || res == nil || res["isError"] == true {
		t.Fatalf("write call = %d %+v", status, out)
	}
	page, err := rt.Journal.List(journal.Filter{Page: 1, PageSize: 10})
	if err != nil || len(page.Items) != 1 || page.Items[0].Title != "MCP জার্নাল" {
		t.Fatalf("journal after mcp create = %+v err=%v", page, err)
	}
	rows, err := rt.AI.ListAudit(10, 0)
	if err != nil || len(rows) != 1 {
		t.Fatalf("audit rows = %+v err=%v", rows, err)
	}
	if row := rows[0]; row.Actor != guard.ActorMCP || row.Kind != "write" || row.Module != "journal" || row.Status != guard.StatusApplied || row.EntityID != page.Items[0].ID {
		t.Fatalf("audit row = %+v", row)
	}

	// Read-only mode filters tools/list and blocks writes/deletes.
	if st, err := rt.MCP.SetReadOnly(true); err != nil || !st.ReadOnly {
		t.Fatalf("read only = %+v err=%v", st, err)
	}
	_, out = mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 5, "method": "tools/list"})
	list = out["result"].(map[string]any)["tools"].([]any)
	for _, raw := range list {
		m := raw.(map[string]any)
		if m["annotations"].(map[string]any)["readOnlyHint"] != true {
			t.Fatalf("read-only list exposed write tool: %+v", m)
		}
	}
	_, out = mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 6, "method": "tools/call", "params": map[string]any{"name": "journal_delete", "arguments": map[string]any{"id": page.Items[0].ID}}})
	res, _ = out["result"].(map[string]any)
	if res == nil || res["isError"] != true {
		t.Fatalf("read-only delete result = %+v", out)
	}
	if _, err := rt.Journal.Get(page.Items[0].ID); err != nil {
		t.Fatalf("journal entry must survive blocked delete: %v", err)
	}
	if _, err := rt.MCP.SetReadOnly(false); err != nil {
		t.Fatal(err)
	}

	// Rotation invalidates the old token immediately.
	newToken, err := rt.MCP.RotateToken()
	if err != nil || newToken == token {
		t.Fatalf("rotate err=%v", err)
	}
	if status, _ := mcpPost(t, base, token, map[string]any{"jsonrpc": "2.0", "id": 7, "method": "ping"}); status != http.StatusUnauthorized {
		t.Fatalf("old token status = %d", status)
	}
	if status, _ := mcpPost(t, base, newToken, map[string]any{"jsonrpc": "2.0", "id": 7, "method": "ping"}); status != http.StatusOK {
		t.Fatalf("new token status = %d", status)
	}
	// Call log records both directions/inbound calls.
	logs, err := rt.MCP.ListCallLog(50)
	if err != nil || len(logs) < 3 {
		t.Fatalf("call log = %+v err=%v", logs, err)
	}
	inboundOK, inboundBlocked := false, false
	for _, l := range logs {
		if l.Direction == "in" && l.Status == "ok" && l.ToolName == "journal_create" {
			inboundOK = true
		}
		if l.Direction == "in" && l.Status == "blocked" && l.ToolName == "journal_delete" {
			inboundBlocked = true
		}
	}
	if !inboundOK || !inboundBlocked {
		t.Fatalf("call log missing entries: %+v", logs)
	}

	// Port setting persists and restarts on the new port.
	newPort := freePort(t)
	st, err = rt.MCP.SetPort(newPort)
	if err != nil || !st.Running || st.Port != newPort || rt.Server.Port() != newPort {
		t.Fatalf("set port = %+v err=%v", st, err)
	}
	if got := rt.Store.GetSettingDefault("mcp_port", ""); got != jsonInt(newPort) {
		t.Fatalf("persisted port = %q", got)
	}
	st = rt.MCP.StopServer()
	if st.Running {
		t.Fatalf("stop status = %+v", st)
	}
	if _, err := rt.MCP.StartServer(); err != nil {
		t.Fatalf("restart after stop: %v", err)
	}
}

func jsonInt(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestMCPDisabledRuntimeAndValidation(t *testing.T) {
	rt := startTestRuntime(t) // DisableServer: true in tests
	st := rt.MCP.Status()
	if st.Available || st.Running || st.URL != "" {
		t.Fatalf("disabled status = %+v", st)
	}
	if _, err := rt.MCP.StartServer(); !errors.Is(err, mcp.ErrUnavailable) {
		t.Fatalf("disabled start err = %v", err)
	}
	// /mcp is not mounted when the server is disabled.
	mux := rt.Server.Mux()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("disabled /mcp status = %d", rec.Code)
	}
	if _, err := rt.MCP.CreateServer(mcp.ServerInput{Name: "x", Transport: "bogus"}); !errors.Is(err, mcp.ErrValidation) {
		t.Fatalf("validation err = %v", err)
	}
	if _, err := rt.MCP.GetServer(12345); !errors.Is(err, mcp.ErrNotFound) {
		t.Fatalf("missing server err = %v", err)
	}
}

// fakeExternalMCP is a minimal external MCP HTTP server used to verify that
// synced tools are registered for the AI chat loop.
func fakeExternalMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	write := func(result any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}
	switch req.Method {
	case "initialize":
		write(map[string]any{"protocolVersion": mcp.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "demo", "version": "1"}})
	case "tools/list":
		write(map[string]any{"tools": []any{map[string]any{"name": "echo", "description": "Echo", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}}, "annotations": map[string]any{"readOnlyHint": true}}}})
	case "tools/call":
		write(map[string]any{"content": []any{map[string]any{"type": "text", "text": "echo: hi"}}})
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "not found"}})
	}
}

func TestMCPExternalToolAppearsInAIChat(t *testing.T) {
	rt := startTestRuntime(t)
	ext := httptest.NewServer(http.HandlerFunc(fakeExternalMCP))
	defer ext.Close()
	srv, err := rt.MCP.CreateServer(mcp.ServerInput{Name: "Demo", Transport: "http", URL: ext.URL, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	res, err := rt.MCP.SyncServer(srv.ID)
	if err != nil || !res.OK || res.ToolCount != 1 {
		t.Fatalf("sync = %+v err=%v", res, err)
	}
	if _, err := rt.Tools.Get("mcp_demo_echo"); err != nil {
		t.Fatalf("external tool not registered in runtime registry: %v", err)
	}

	mock := &mockLLM{responses: []string{
		sseTool("call_ext", "mcp_demo_echo", map[string]any{"text": "hi"}),
		sseText("বাহ্যিক টুলের উত্তর: echo: hi"),
	}}
	srvLLM := httptest.NewServer(http.HandlerFunc(mock.handler))
	defer srvLLM.Close()
	prov, err := rt.AI.CreateProvider(ai.ProviderInput{Name: "Mock", BaseURL: srvLLM.URL + "/v1", APIKey: "sk-mock", DefaultModel: "test-model", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := rt.AI.CreateSession(chat.SessionInput{ProviderID: prov.ID, Model: "test-model"})
	if err != nil {
		t.Fatal(err)
	}
	doneCh := make(chan events.AIDonePayload, 1)
	rt.Bus.Subscribe(events.AIDone, func(name string, payload any) {
		select {
		case doneCh <- payload.(events.AIDonePayload):
		default:
		}
	})
	if err := rt.AI.Send(sess.ID, "বাহ্যিক টুল ব্যবহার করুন", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case done := <-doneCh:
		if done.Status != chat.StatusDone || !strings.Contains(done.Content, "echo: hi") {
			t.Fatalf("done = %+v", done)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("AI run did not finish")
	}
	rt.AI.Wait(sess.ID)
	first := mock.request(0)
	if first == nil {
		t.Fatal("missing provider request")
	}
	toolDefs, _ := first["tools"].([]any)
	foundDef := false
	for _, raw := range toolDefs {
		def, _ := raw.(map[string]any)
		fn, _ := def["function"].(map[string]any)
		if fn["name"] == "mcp_demo_echo" {
			foundDef = true
		}
	}
	if !foundDef {
		t.Fatalf("provider tools missing mcp_demo_echo (%d tools)", len(toolDefs))
	}
	second := mock.request(1)
	if second == nil {
		t.Fatal("missing second provider request")
	}
	msgs, _ := second["messages"].([]any)
	last, _ := msgs[len(msgs)-1].(map[string]any)
	content, _ := last["content"].(string)
	if last["role"] != "tool" || !strings.Contains(content, "echo: hi") {
		t.Fatalf("tool message to model = %+v", last)
	}
	// Outbound call was logged.
	logs, _ := rt.MCP.ListCallLog(10)
	foundLog := false
	for _, l := range logs {
		if l.Direction == "out" && l.ServerName == "Demo" && l.ToolName == "echo" && l.Status == "ok" {
			foundLog = true
		}
	}
	if !foundLog {
		t.Fatalf("outbound call log missing: %+v", logs)
	}
}
