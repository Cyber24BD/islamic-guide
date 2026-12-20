// Package mcp implements the loopback MCP server (Streamable HTTP, JSON-RPC 2.0)
// and the MCP client for user-configured stdio/HTTP external servers.
package mcp

import (
	"encoding/json"
	"errors"
	"time"
)

// ProtocolVersion is the MCP protocol revision implemented by the server.
const ProtocolVersion = "2025-03-26"

const (
	// TransportStdio spawns a local process speaking newline-delimited JSON-RPC.
	TransportStdio = "stdio"
	// TransportHTTP talks to a remote JSON-RPC endpoint over HTTP.
	TransportHTTP = "http"
)

var (
	// ErrNotFound marks a missing external server.
	ErrNotFound = errors.New("mcp: server not found")
	// ErrValidation marks invalid server input or settings.
	ErrValidation = errors.New("mcp: validation error")
	// ErrUnavailable is returned when the local server is disabled (Android).
	ErrUnavailable = errors.New("mcp: local server is not available on this platform")
)

// JSON-RPC 2.0 envelopes ------------------------------------------------

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *rpcError) Error() string { return e.Message }

// JSON-RPC error codes.
const (
	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603
)

// Server ---------------------------------------------------------------------

// ServerStatus is the local MCP server state shown in Settings.
type ServerStatus struct {
	Available   bool   `json:"available"`
	Running     bool   `json:"running"`
	Port        int    `json:"port"`
	URL         string `json:"url"`
	Error       string `json:"error,omitempty"`
	ReadOnly    bool   `json:"readOnly"`
	HasToken    bool   `json:"hasToken"`
	TokenPrefix string `json:"tokenPrefix,omitempty"`
	ClientName  string `json:"clientName"`
}

// TokenInfo describes the stored local MCP bearer token (never the secret).
type TokenInfo struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	Enabled    bool   `json:"enabled"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt,omitempty"`
}

// External servers -----------------------------------------------------------

// ExternalServer is the public view of an mcp_servers row with its tools.
type ExternalServer struct {
	ID        int64             `json:"id"`
	Name      string            `json:"name"`
	Transport string            `json:"transport"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
	Cwd       string            `json:"cwd"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
	Enabled   bool              `json:"enabled"`
	CreatedAt string            `json:"createdAt"`
	UpdatedAt string            `json:"updatedAt"`
	Tools     []ServerTool      `json:"tools"`
}

// ServerInput is the create/update payload for an external MCP server.
type ServerInput struct {
	Name      string            `json:"name"`
	Transport string            `json:"transport"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
	Cwd       string            `json:"cwd"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
	Enabled   bool              `json:"enabled"`
}

// ServerTool is one tool advertised by an external MCP server.
type ServerTool struct {
	ServerID       int64          `json:"serverId"`
	ToolName       string         `json:"toolName"`
	RegisteredName string         `json:"registeredName"`
	Description    string         `json:"description"`
	Enabled        bool           `json:"enabled"`
	ReadOnly       bool           `json:"readOnly"`
	Schema         map[string]any `json:"schema"`
}

// SyncResult is the outcome of "test connection" and tool sync.
type SyncResult struct {
	OK        bool         `json:"ok"`
	Message   string       `json:"message"`
	ToolCount int          `json:"toolCount"`
	Tools     []ServerTool `json:"tools"`
	CheckedAt string       `json:"checkedAt"`
}

// CallLog is one mcp_call_log row.
type CallLog struct {
	ID         int64  `json:"id"`
	Direction  string `json:"direction"`
	ServerName string `json:"serverName"`
	ToolName   string `json:"toolName"`
	Status     string `json:"status"`
	DurationMs int64  `json:"durationMs"`
	Error      string `json:"error,omitempty"`
	CreatedAt  string `json:"createdAt"`
}

func intBool(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nowText(now func() time.Time) string {
	return now().UTC().Format(time.RFC3339)
}
