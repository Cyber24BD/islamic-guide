package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"islamic-guide/internal/kernel/tools"
)

// ActorMCP is the audit actor recorded for MCP-originated tool calls.
const ActorMCP = "mcp"

const (
	maxRPCBodyBytes = 1 << 20
	externalModule  = "mcp"
)

// Handler returns the bearer-protected /mcp HTTP handler.
func (s *Service) Handler() http.Handler {
	return http.HandlerFunc(s.serveHTTP)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Service) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if !originAllowed(r.Header.Get("Origin")) {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "origin not allowed"})
		return
	}
	tokenID := s.verifyAuth(r.Header.Get("Authorization"))
	if tokenID == 0 {
		w.Header().Set("WWW-Authenticate", `Bearer realm="islamic-guide"`)
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}
	if !s.limiter.allow(s.now()) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "rate limit exceeded"})
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRPCBodyBytes))
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "request body too large"})
		return
	}
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "[") {
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: codeInvalidRequest, Message: "batch requests are not supported"}})
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: codeParseError, Message: "parse error"}})
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: idOrNull(req.ID), Error: &rpcError{Code: codeInvalidRequest, Message: "invalid request"}})
		return
	}
	// Notifications carry no id and expect no JSON-RPC response body.
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	resp := rpcResponse{JSONRPC: "2.0", ID: idOrNull(req.ID)}
	result, rpcErr := s.dispatch(r.Context(), req.Method, req.Params)
	if rpcErr != nil {
		resp.Error = rpcErr
	} else {
		resp.Result = result
	}
	writeJSON(w, http.StatusOK, resp)
}

func idOrNull(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}

func originAllowed(origin string) bool {
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func (s *Service) dispatch(ctx context.Context, method string, raw json.RawMessage) (any, *rpcError) {
	switch method {
	case "initialize":
		return map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": s.name, "version": s.version},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": s.listTools()}, nil
	case "tools/call":
		return s.callTool(ctx, raw)
	default:
		if strings.HasPrefix(method, "notifications/") {
			return map[string]any{}, nil
		}
		return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + method}
	}
}

type rpcToolInfo struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

func (s *Service) listTools() []rpcToolInfo {
	readOnly := s.readOnly()
	out := []rpcToolInfo{}
	for _, t := range s.reg.List() {
		if t.Module == externalModule {
			continue
		}
		if readOnly && t.Kind != tools.KindRead {
			continue
		}
		out = append(out, rpcToolInfo{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.Schema,
			Annotations: map[string]any{"readOnlyHint": t.Kind == tools.KindRead},
		})
	}
	return out
}

type toolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type toolTextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolCallResult struct {
	Content []toolTextContent `json:"content"`
	IsError bool              `json:"isError,omitempty"`
}

func toolTextResult(env tools.Envelope) toolCallResult {
	data, err := json.Marshal(env)
	if err != nil {
		data = []byte(`{"ok":false,"error":"cannot encode result"}`)
	}
	return toolCallResult{Content: []toolTextContent{{Type: "text", Text: string(data)}}, IsError: !env.OK}
}

func (s *Service) callTool(ctx context.Context, raw json.RawMessage) (any, *rpcError) {
	var p toolCallParams
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid params"}
		}
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "tool name is required"}
	}
	if p.Arguments == nil {
		p.Arguments = map[string]any{}
	}
	start := time.Now()
	t, err := s.reg.Get(p.Name)
	if err != nil || t.Module == externalModule {
		s.logCallNamed("in", s.name, p.Name, "error", time.Since(start), "unknown tool")
		return nil, &rpcError{Code: codeInvalidParams, Message: "unknown tool: " + p.Name}
	}
	if s.readOnly() && t.Kind != tools.KindRead {
		s.logCallNamed("in", s.name, p.Name, "blocked", time.Since(start), "read-only mode")
		env := tools.Envelope{OK: false, Error: "read-only mode is enabled; write and delete tools are blocked"}
		return toolTextResult(env), nil
	}
	var env tools.Envelope
	if t.Kind == tools.KindRead {
		env = s.reg.Call(ctx, p.Name, p.Arguments)
	} else if s.audit != nil {
		env, _ = s.audit.Run(ctx, ActorMCP, 0, p.Name, p.Arguments)
	} else {
		env = tools.Envelope{OK: false, Error: "audit runner is not configured"}
	}
	status := "ok"
	errText := ""
	if !env.OK {
		status = "error"
		errText = env.Error
	}
	s.logCallNamed("in", s.name, p.Name, status, time.Since(start), errText)
	return toolTextResult(env), nil
}
