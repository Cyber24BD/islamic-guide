package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/kernel/tools"
)

type fakeRemoteMCP struct {
	mu      sync.Mutex
	base    string
	tools   []map[string]any
	calls   []string
	headers []string
}

func newFakeRemoteMCP(base string) *fakeRemoteMCP {
	return &fakeRemoteMCP{
		base: base,
		tools: []map[string]any{
			{"name": "echo", "description": "Echo text", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}}, "annotations": map[string]any{"readOnlyHint": true}},
			{"name": "add_note", "description": "Add note", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}}, "required": []any{"title"}}, "annotations": map[string]any{"readOnlyHint": false}},
			{"name": "delete_note", "description": "Delete note", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "integer"}}}, "annotations": map[string]any{"readOnlyHint": false}},
			{"name": "big", "description": "Big output", "inputSchema": map[string]any{"type": "object"}, "annotations": map[string]any{"readOnlyHint": true}},
			{"name": "fail", "description": "Failing tool", "inputSchema": map[string]any{"type": "object"}, "annotations": map[string]any{"readOnlyHint": true}},
		},
	}
}

func (f *fakeRemoteMCP) handler(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Api-Key") != "secret-hdr" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	f.mu.Lock()
	f.headers = append(f.headers, r.Header.Get("X-Api-Key"))
	f.mu.Unlock()
	write := func(v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	switch req.Method {
	case "initialize":
		write(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"protocolVersion": ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "fake", "version": "1.0"}}})
	case "tools/list":
		f.mu.Lock()
		tl := append([]map[string]any(nil), f.tools...)
		f.mu.Unlock()
		write(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"tools": tl}})
	case "tools/call":
		var p toolCallParams
		_ = json.Unmarshal(req.Params, &p)
		f.mu.Lock()
		f.calls = append(f.calls, p.Name)
		f.mu.Unlock()
		text := ""
		isErr := false
		switch p.Name {
		case "echo":
			text = "echo: " + fmt.Sprint(p.Arguments["text"])
		case "add_note":
			if fmt.Sprint(p.Arguments["title"]) == "" {
				isErr = true
				text = "title required"
			} else {
				text = "note added: " + fmt.Sprint(p.Arguments["title"])
			}
		case "delete_note":
			text = "deleted: " + fmt.Sprint(p.Arguments["id"])
		case "big":
			text = strings.Repeat("ক", 60000)
		case "fail":
			isErr = true
			text = "boom"
		default:
			write(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32602, "message": "unknown tool"}})
			return
		}
		write(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": toolCallResult{Content: []toolTextContent{{Type: "text", Text: text}}, IsError: isErr}})
	default:
		write(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "method not found"}})
	}
}

func TestExternalHTTPServerSyncToolsAndRegistry(t *testing.T) {
	env := newTestEnv(t, false)
	fake := newFakeRemoteMCP("")
	remote := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer remote.Close()

	// Validation errors.
	badInputs := []ServerInput{
		{Name: "", Transport: "http", URL: remote.URL},
		{Name: strings.Repeat("ক", 81), Transport: "http", URL: remote.URL},
		{Name: "x", Transport: "grpc"},
		{Name: "x", Transport: "stdio"},
		{Name: "x", Transport: "http", URL: "ftp://x"},
		{Name: "x", Transport: "http"},
		{Name: "x", Transport: "stdio", Command: "x", Env: map[string]string{"A\nB": "1"}},
	}
	for i, in := range badInputs {
		if _, err := env.svc.CreateServer(in); !errors.Is(err, ErrValidation) {
			t.Errorf("case %d: err = %v", i, err)
		}
	}
	if _, err := env.svc.GetServer(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing server err = %v", err)
	}

	created, err := env.svc.CreateServer(ServerInput{
		Name: "Test Server", Transport: "http", URL: remote.URL + "/", Headers: map[string]string{"X-Api-Key": "secret-hdr"}, Enabled: true,
	})
	if err != nil || created.ID == 0 || created.URL != remote.URL || len(created.Tools) != 0 {
		t.Fatalf("created = %+v err=%v", created, err)
	}
	// A wrong header makes the connection fail gracefully.
	bad, _ := env.svc.CreateServer(ServerInput{Name: "Bad", Transport: "http", URL: remote.URL, Headers: map[string]string{"X-Api-Key": "nope"}, Enabled: true})
	badRes, err := env.svc.SyncServer(bad.ID)
	if err != nil || badRes.OK || !strings.Contains(badRes.Message, "সংযোগ ব্যর্থ") || badRes.ToolCount != 0 {
		t.Fatalf("bad sync = %+v err=%v", badRes, err)
	}
	if err := env.svc.DeleteServer(bad.ID); err != nil {
		t.Fatal(err)
	}

	res, err := env.svc.SyncServer(created.ID)
	if err != nil || !res.OK || res.ToolCount != 5 || res.Message == "" || res.CheckedAt == "" {
		t.Fatalf("sync = %+v err=%v", res, err)
	}
	byName := map[string]ServerTool{}
	for _, tool := range res.Tools {
		byName[tool.ToolName] = tool
	}
	if echo := byName["echo"]; !echo.Enabled || !echo.ReadOnly || echo.Description != "Echo text" || echo.RegisteredName != "mcp_test_server_echo" || echo.Schema == nil {
		t.Fatalf("echo tool = %+v", echo)
	}
	if add := byName["add_note"]; add.ReadOnly || add.RegisteredName != "mcp_test_server_add_note" {
		t.Fatalf("add_note tool = %+v", add)
	}
	// Strict schema sanitization added additionalProperties:false.
	if ap, _ := byName["echo"].Schema["additionalProperties"].(bool); ap {
		t.Fatalf("schema not strict: %+v", byName["echo"].Schema)
	}

	regEcho, err := env.reg.Get("mcp_test_server_echo")
	if err != nil || regEcho.Kind != tools.KindRead || regEcho.Module != externalModule {
		t.Fatalf("registered echo = %+v err=%v", regEcho, err)
	}
	regAdd, err := env.reg.Get("mcp_test_server_add_note")
	if err != nil || regAdd.Kind != tools.KindWrite {
		t.Fatalf("registered add = %+v err=%v", regAdd, err)
	}
	// Non-read-only tools map to KindWrite; deletes are not inferred from hints.
	regDel, err := env.reg.Get("mcp_test_server_delete_note")
	if err != nil || regDel.Kind != tools.KindWrite {
		t.Fatalf("registered delete = %+v err=%v", regDel, err)
	}

	ctx := context.Background()
	if envOut := env.reg.Call(ctx, "mcp_test_server_echo", map[string]any{"text": "সালাম"}); !envOut.OK || envOut.Data != "echo: সালাম" {
		t.Fatalf("echo call = %+v", envOut)
	}
	// Failing external tool returns an error envelope.
	if envOut := env.reg.Call(ctx, "mcp_test_server_fail", map[string]any{}); envOut.OK || !strings.Contains(envOut.Error, "boom") {
		t.Fatalf("fail call = %+v", envOut)
	}
	// Large output is truncated to 50k characters with a Bangla note.
	envOut := env.reg.Call(ctx, "mcp_test_server_big", map[string]any{})
	big, _ := envOut.Data.(string)
	if !envOut.OK || len([]rune(big)) <= 50000 || !strings.Contains(big, "সংক্ষিপ্ত করা হয়েছে") || len([]rune(big)) > 50100 {
		t.Fatalf("big call len=%d ok=%v", len([]rune(big)), envOut.OK)
	}
	// Write via the guard records audit with actor=mcp and module=mcp.
	guarded, auditID := env.grd.Run(ctx, guard.ActorMCP, 0, "mcp_test_server_add_note", map[string]any{"title": "নোট"})
	if !guarded.OK || auditID == 0 || guarded.Data != "note added: নোট" {
		t.Fatalf("guarded add = %+v audit=%d", guarded, auditID)
	}
	row, err := env.grd.Get(auditID)
	if err != nil || row.Actor != guard.ActorMCP || row.Kind != "write" || row.Module != externalModule || row.Status != guard.StatusApplied {
		t.Fatalf("audit row = %+v err=%v", row, err)
	}
	logs, _ := env.svc.ListCallLog(20)
	outCount := 0
	for _, l := range logs {
		if l.Direction == "out" && l.ServerName == "Test Server" {
			outCount++
		}
	}
	if outCount < 4 {
		t.Fatalf("outbound call logs = %+v", logs)
	}

	// Disabling one tool removes it from the registry without touching others.
	if err := env.svc.SetToolEnabled(created.ID, "echo", false); err != nil {
		t.Fatal(err)
	}
	if _, err := env.reg.Get("mcp_test_server_echo"); err == nil {
		t.Fatal("disabled tool must be unregistered")
	}
	if _, err := env.reg.Get("mcp_test_server_add_note"); err != nil {
		t.Fatalf("other tools must stay registered: %v", err)
	}
	if err := env.svc.SetToolEnabled(created.ID, "nope", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown tool toggle err = %v", err)
	}

	// Re-sync: existing toggle kept, new tools enabled, removed tools dropped.
	fake.mu.Lock()
	fake.tools = []map[string]any{
		{"name": "echo", "description": "Echo text", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}, "annotations": map[string]any{"readOnlyHint": true}},
		{"name": "add_note", "description": "Add note", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}}}, "annotations": map[string]any{"readOnlyHint": false}},
		{"name": "extra", "description": "Extra tool", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}, "annotations": map[string]any{"readOnlyHint": true}},
	}
	fake.mu.Unlock()
	res, err = env.svc.SyncServer(created.ID)
	if err != nil || !res.OK || res.ToolCount != 3 {
		t.Fatalf("resync = %+v err=%v", res, err)
	}
	got := map[string]ServerTool{}
	for _, tool := range res.Tools {
		got[tool.ToolName] = tool
	}
	if got["echo"].Enabled || !got["add_note"].Enabled || !got["extra"].Enabled {
		t.Fatalf("resync toggles = %+v", got)
	}
	if _, ok := got["delete_note"]; ok {
		t.Fatalf("removed tool still stored: %+v", got)
	}
	if _, err := env.reg.Get("mcp_test_server_delete_note"); err == nil {
		t.Fatal("removed tool must be unregistered")
	}
	if _, err := env.reg.Get("mcp_test_server_echo"); err == nil {
		t.Fatal("toggle must survive resync")
	}
	if _, err := env.reg.Get("mcp_test_server_extra"); err != nil {
		t.Fatalf("new tool not registered: %v", err)
	}

	// Disabling the server unregisters its tools; deleting removes everything.
	if _, err := env.svc.UpdateServer(created.ID, ServerInput{Name: "Test Server", Transport: "http", URL: remote.URL, Headers: map[string]string{"X-Api-Key": "secret-hdr"}, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.reg.Get("mcp_test_server_extra"); err == nil {
		t.Fatal("disabled server tools must be unregistered")
	}
	if _, err := env.svc.UpdateServer(999, ServerInput{Name: "x", Transport: "http", URL: remote.URL}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing err = %v", err)
	}
	if err := env.svc.DeleteServer(created.ID); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.DeleteServer(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
	if list, _ := env.svc.ListServers(); len(list) != 0 {
		t.Fatalf("servers after delete = %+v", list)
	}

	// RegisterExternalTools re-registers cached tools for enabled servers.
	second, _ := env.svc.CreateServer(ServerInput{Name: "Second", Transport: "http", URL: remote.URL, Headers: map[string]string{"X-Api-Key": "secret-hdr"}, Enabled: true})
	if res, _ := env.svc.SyncServer(second.ID); !res.OK {
		t.Fatalf("second sync failed: %+v", res)
	}
	env.reg.Remove("mcp_second_extra")
	env.svc.RegisterExternalTools()
	if _, err := env.reg.Get("mcp_second_extra"); err != nil {
		t.Fatalf("RegisterExternalTools did not restore cached tool: %v", err)
	}
}

func TestToolNameSanitizationAndSchemaFallback(t *testing.T) {
	if got := RegisteredToolName("My Server!", "Echo-Tool.v2"); got != "mcp_my_server_echo_tool_v2" {
		t.Fatalf("name = %q", got)
	}
	long := RegisteredToolName(strings.Repeat("server ", 20), strings.Repeat("tool ", 20))
	if len(long) > 60 || strings.HasSuffix(long, "_") || strings.HasPrefix(long, "_") {
		t.Fatalf("long name = %q (%d)", long, len(long))
	}
	if got := RegisteredToolName("", ""); got != "mcp_server_tool" {
		t.Fatalf("empty name = %q", got)
	}
	schema := sanitizeSchema(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"a":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"b":     map[string]any{"type": "array"},
			"c":     map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "integer"}}, "required": []any{"x", "missing"}},
			"d":     map[string]any{"anyOf": []any{map[string]any{"type": "string"}}},
			"e":     map[string]any{"type": "string", "enum": []any{"x", "y"}, "description": strings.Repeat("ক", 400)},
			"f":     map[string]any{"type": "number", "enum": []any{1, 2}},
			"g":     map[string]any{"type": "boolean", "enum": []any{"not-bool"}},
			"extra": "not-an-object",
		},
		"required": []any{"a", "missing", "a"},
	})
	if err := tools.CheckStrictObjectSchema(schema); err != nil {
		t.Fatalf("sanitized schema not strict: %v (%+v)", err, schema)
	}
	props := schema["properties"].(map[string]any)
	if items := props["b"].(map[string]any)["items"].(map[string]any); items["type"] != "string" {
		t.Fatalf("array default items = %+v", items)
	}
	if props["d"].(map[string]any)["type"] != "string" {
		t.Fatalf("anyOf fallback = %+v", props["d"])
	}
	if _, hasEnum := props["g"].(map[string]any)["enum"]; hasEnum {
		t.Fatalf("invalid boolean enum kept: %+v", props["g"])
	}
	if _, exists := props["extra"]; exists {
		t.Fatalf("invalid property kept: %+v", props["extra"])
	}
	req := schema["required"].([]any)
	if len(req) != 1 || req[0] != "a" {
		t.Fatalf("required = %+v", req)
	}
	if len(truncateResult(strings.Repeat("ক", 60000))) <= 50000 || truncateResult("ছোট") != "ছোট" {
		t.Fatal("truncateResult mismatch")
	}
}

func TestStdioHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_STDIO_HELPER") != "1" {
		return
	}
	fmt.Fprintln(os.Stderr, "helper-started")
	runStdioHelper()
	os.Exit(0)
}

func runStdioHelper() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		if len(req.ID) == 0 {
			continue
		}
		resp := map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID)}
		switch req.Method {
		case "initialize":
			resp["result"] = map[string]any{"protocolVersion": ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "helper", "version": "1"}}
		case "tools/list":
			resp["result"] = map[string]any{"tools": []map[string]any{
				{"name": "ping", "description": "Ping", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}, "annotations": map[string]any{"readOnlyHint": true}},
				{"name": "exit_after", "description": "Exit after reply", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}, "annotations": map[string]any{"readOnlyHint": true}},
			}}
		case "tools/call":
			var p toolCallParams
			_ = json.Unmarshal(req.Params, &p)
			text := "pong"
			if p.Name == "exit_after" {
				text = "bye"
			}
			resp["result"] = toolCallResult{Content: []toolTextContent{{Type: "text", Text: text}}}
			raw, _ := json.Marshal(resp)
			fmt.Fprintln(os.Stdout, string(raw))
			if p.Name == "exit_after" {
				return
			}
			continue
		default:
			resp["error"] = &rpcError{Code: codeMethodNotFound, Message: "method not found"}
		}
		raw, _ := json.Marshal(resp)
		fmt.Fprintln(os.Stdout, string(raw))
	}
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(msg)
}

func TestExternalStdioServerLifecycleRestartAndClose(t *testing.T) {
	env := newTestEnv(t, false)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	created, err := env.svc.CreateServer(ServerInput{
		Name: "Helper", Transport: "stdio", Command: exe,
		Args: []string{"-test.run=^TestStdioHelperProcess$"},
		Env:  map[string]string{"GO_WANT_STDIO_HELPER": "1"}, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := env.svc.SyncServer(created.ID)
	if err != nil || !res.OK || res.ToolCount != 2 {
		t.Fatalf("stdio sync = %+v err=%v", res, err)
	}
	ctx := context.Background()
	out := env.reg.Call(ctx, "mcp_helper_ping", map[string]any{})
	if !out.OK || out.Data != "pong" {
		t.Fatalf("ping = %+v", out)
	}
	// Stderr is captured in the ring buffer for diagnostics.
	client := env.svc.stdioFor(env.mustServer(t, created.ID))
	waitFor(t, 2*time.Second, func() bool { return strings.Contains(client.stderrTail(), "helper-started") }, "stderr tail not captured")
	// A tool that exits the process is handled; the next call restarts once.
	if out := env.reg.Call(ctx, "mcp_helper_exit_after", map[string]any{}); !out.OK || out.Data != "bye" {
		t.Fatalf("exit_after = %+v", out)
	}
	waitFor(t, 3*time.Second, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return !client.alive
	}, "helper process did not exit")
	if out := env.reg.Call(ctx, "mcp_helper_ping", map[string]any{}); !out.OK || out.Data != "pong" {
		t.Fatalf("ping after restart = %+v", out)
	}
	client.mu.Lock()
	restarts := client.restarts
	client.mu.Unlock()
	if restarts != 1 {
		t.Fatalf("restarts = %d", restarts)
	}
	// A second crash exhausts the single restart.
	if out := env.reg.Call(ctx, "mcp_helper_exit_after", map[string]any{}); !out.OK {
		t.Fatalf("second exit_after = %+v", out)
	}
	waitFor(t, 3*time.Second, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return !client.alive
	}, "helper process did not exit second time")
	if out := env.reg.Call(ctx, "mcp_helper_ping", map[string]any{}); out.OK || !strings.Contains(out.Error, "crashed repeatedly") {
		t.Fatalf("ping after second crash = %+v", out)
	}

	// Close stops the kept-alive client and later calls are refused.
	if err := env.svc.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := client.Call(ctx, "ping", nil); !errors.Is(err, errClosed) {
		t.Fatalf("call after close err = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}

func (e *testEnv) mustServer(t *testing.T, id int64) ExternalServer {
	t.Helper()
	srv, err := e.svc.GetServer(id)
	if err != nil {
		t.Fatal(err)
	}
	return srv
}
