package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/mcp"
)

// MCPService is the Wails-bound facade for the local MCP server, bearer token
// management and external MCP clients.
type MCPService struct{ rt *app.Runtime }

// NewMCPService creates the MCP facade.
func NewMCPService(rt *app.Runtime) *MCPService { return &MCPService{rt: rt} }

// Status returns the local server state (available=false on Android).
func (s *MCPService) Status() mcp.ServerStatus {
	return s.rt.MCP.Status()
}

// StartServer starts the loopback server.
func (s *MCPService) StartServer() (mcp.ServerStatus, error) {
	return s.rt.MCP.StartServer()
}

// StopServer stops the loopback server.
func (s *MCPService) StopServer() mcp.ServerStatus {
	return s.rt.MCP.StopServer()
}

// RestartServer restarts the loopback server.
func (s *MCPService) RestartServer() (mcp.ServerStatus, error) {
	return s.rt.MCP.RestartServer()
}

// SetPort persists mcp_port and restarts a running server.
func (s *MCPService) SetPort(port int) (mcp.ServerStatus, error) {
	return s.rt.MCP.SetPort(port)
}

// SetReadOnly toggles read-only mode for MCP clients.
func (s *MCPService) SetReadOnly(enabled bool) (mcp.ServerStatus, error) {
	return s.rt.MCP.SetReadOnly(enabled)
}

// RevealToken returns the current bearer token for the local settings UI.
func (s *MCPService) RevealToken() (string, error) {
	return s.rt.MCP.Token()
}

// RotateToken replaces the bearer token and invalidates the old one.
func (s *MCPService) RotateToken() (string, error) {
	return s.rt.MCP.RotateToken()
}

// ListServers returns all configured external MCP servers with their tools.
func (s *MCPService) ListServers() ([]mcp.ExternalServer, error) {
	return s.rt.MCP.ListServers()
}

// GetServer returns one external MCP server.
func (s *MCPService) GetServer(id int64) (mcp.ExternalServer, error) {
	return s.rt.MCP.GetServer(id)
}

// CreateServer adds an external MCP server.
func (s *MCPService) CreateServer(in mcp.ServerInput) (mcp.ExternalServer, error) {
	return s.rt.MCP.CreateServer(in)
}

// UpdateServer edits an external MCP server.
func (s *MCPService) UpdateServer(id int64, in mcp.ServerInput) (mcp.ExternalServer, error) {
	return s.rt.MCP.UpdateServer(id, in)
}

// DeleteServer removes an external MCP server and its AI tools.
func (s *MCPService) DeleteServer(id int64) error {
	return s.rt.MCP.DeleteServer(id)
}

// SyncServer tests the connection and syncs the external tool catalogue.
func (s *MCPService) SyncServer(id int64) (mcp.SyncResult, error) {
	return s.rt.MCP.SyncServer(id)
}

// ListServerTools returns stored tools for a server.
func (s *MCPService) ListServerTools(serverID int64) ([]mcp.ServerTool, error) {
	return s.rt.MCP.ListServerTools(serverID)
}

// SetToolEnabled toggles one external tool for the AI assistant.
func (s *MCPService) SetToolEnabled(serverID int64, toolName string, enabled bool) error {
	return s.rt.MCP.SetToolEnabled(serverID, toolName, enabled)
}

// ListCallLog returns recent inbound and outbound MCP tool calls.
func (s *MCPService) ListCallLog(limit int) ([]mcp.CallLog, error) {
	return s.rt.MCP.ListCallLog(limit)
}
