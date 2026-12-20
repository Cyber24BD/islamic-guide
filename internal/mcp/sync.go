package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"islamic-guide/internal/kernel/tools"
)

const (
	connectTimeout = 20 * time.Second
	callTimeout    = 90 * time.Second
)

func (s *Service) clientID() string { return s.name }

// stdioFor returns the kept-alive stdio client for a server, creating it lazily.
func (s *Service) stdioFor(server ExternalServer) *stdioClient {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.stdio[server.ID]; ok {
		return c
	}
	c := newStdioClient(server, s.version, s.name)
	s.stdio[server.ID] = c
	return c
}

func (s *Service) closeClient(serverID int64) {
	s.mu.Lock()
	c := s.stdio[serverID]
	delete(s.stdio, serverID)
	s.mu.Unlock()
	if c != nil {
		_ = c.Close()
	}
}

// openTransport returns a transport ready for requests plus a cleanup func.
// HTTP transports perform the initialize handshake here; stdio clients
// handshake automatically when started on first use.
func (s *Service) openTransport(ctx context.Context, server ExternalServer) (clientTransport, func(), error) {
	if server.Transport == TransportHTTP {
		tr := newHTTPTransport(server.URL, server.Headers, nil)
		if err := handshake(ctx, tr, s.version, s.name); err != nil {
			return nil, nil, err
		}
		return tr, func() { _ = tr.Close() }, nil
	}
	return s.stdioFor(server), func() {}, nil
}

// SyncServer tests the connection, fetches tools/list and stores the tool
// catalogue. New tools default to enabled; existing tools keep their toggle;
// tools no longer advertised are removed.
func (s *Service) SyncServer(id int64) (SyncResult, error) {
	server, err := s.GetServer(id)
	if err != nil {
		return SyncResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	res := SyncResult{CheckedAt: nowText(s.now), Tools: []ServerTool{}}
	tr, cleanup, err := s.openTransport(ctx, server)
	if err != nil {
		res.Message = "সংযোগ ব্যর্থ: " + err.Error()
		return res, nil
	}
	defer cleanup()
	remote, err := listRemoteTools(ctx, tr)
	if err != nil {
		res.Message = "সংযোগ ব্যর্থ: " + err.Error()
		return res, nil
	}
	if err := s.storeRemoteTools(server.ID, remote); err != nil {
		return SyncResult{}, err
	}
	stored, err := s.ListServerTools(server.ID)
	if err != nil {
		return SyncResult{}, err
	}
	s.refreshServerTools(server)
	res.OK = true
	res.ToolCount = len(stored)
	res.Tools = stored
	res.Message = fmt.Sprintf("সংযোগ সফল: %dটি টুল পাওয়া গেছে", len(stored))
	s.bus.Changed("mcp", "server-synced", server.ID)
	return res, nil
}

func (s *Service) storeRemoteTools(serverID int64, remote []remoteTool) error {
	existing := map[string]bool{}
	rows, err := s.st.DB().Query(`SELECT tool_name, enabled FROM mcp_server_tools WHERE server_id=?`, serverID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var name string
		var enabled int
		if err := rows.Scan(&name, &enabled); err != nil {
			rows.Close()
			return err
		}
		existing[name] = enabled == 1
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	tx, err := s.st.DB().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	seen := map[string]bool{}
	for _, rt := range remote {
		name := strings.TrimSpace(rt.Name)
		if name == "" || len(name) > 200 || seen[name] {
			continue
		}
		seen[name] = true
		schema := sanitizeSchema(rt.InputSchema)
		desc := strings.TrimSpace(rt.Description)
		if len(desc) > 1024 {
			desc = desc[:1024]
		}
		schema["description"] = desc
		schema["x-read-only"] = rt.Annotations.ReadOnlyHint
		b, err := json.Marshal(schema)
		if err != nil {
			return err
		}
		enabled := 1
		if prev, ok := existing[name]; ok {
			if prev {
				enabled = 1
			} else {
				enabled = 0
			}
		}
		if _, err := tx.Exec(`INSERT INTO mcp_server_tools(server_id, tool_name, enabled, schema_json) VALUES(?,?,?,?)
			ON CONFLICT(server_id, tool_name) DO UPDATE SET schema_json=excluded.schema_json`,
			serverID, name, enabled, string(b)); err != nil {
			return err
		}
	}
	for name := range existing {
		if !seen[name] {
			if _, err := tx.Exec(`DELETE FROM mcp_server_tools WHERE server_id=? AND tool_name=?`, serverID, name); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// SetToolEnabled toggles one external tool and updates the AI tool registry.
func (s *Service) SetToolEnabled(serverID int64, toolName string, enabled bool) error {
	server, err := s.GetServer(serverID)
	if err != nil {
		return err
	}
	res, err := s.st.DB().Exec(`UPDATE mcp_server_tools SET enabled=? WHERE server_id=? AND tool_name=?`, intBool(enabled), serverID, toolName)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.refreshServerTools(server)
	s.bus.Changed("mcp", "tool-toggled", serverID)
	return nil
}

// RegisterExternalTools registers the cached enabled tools of every enabled
// server into the shared tool registry (called at startup).
func (s *Service) RegisterExternalTools() {
	servers, err := s.ListServers()
	if err != nil {
		return
	}
	for _, srv := range servers {
		s.refreshServerTools(srv)
	}
}

func (s *Service) unregisterServerTools(serverID int64) {
	s.mu.Lock()
	names := s.registered[serverID]
	delete(s.registered, serverID)
	s.mu.Unlock()
	if s.reg == nil {
		return
	}
	for _, n := range names {
		s.reg.Remove(n)
	}
}

func (s *Service) refreshServerTools(server ExternalServer) {
	s.unregisterServerTools(server.ID)
	if s.reg == nil || !server.Enabled {
		return
	}
	toolsList, err := s.ListServerTools(server.ID)
	if err != nil {
		return
	}
	names := []string{}
	for _, t := range toolsList {
		if !t.Enabled {
			continue
		}
		regName := s.uniqueToolName(server.Name, t.ToolName)
		kind := tools.KindWrite
		if t.ReadOnly {
			kind = tools.KindRead
		}
		desc := strings.TrimSpace(t.Description)
		if desc == "" {
			desc = server.Name + ": " + t.ToolName
		}
		if len([]rune(desc)) > 400 {
			desc = string([]rune(desc)[:400])
		}
		srvID, srvName, orig := server.ID, server.Name, t.ToolName
		err := s.reg.Upsert(tools.Tool{
			Name:        regName,
			Description: desc,
			Module:      externalModule,
			Kind:        kind,
			Schema:      sanitizeSchema(t.Schema),
			Handler: func(ctx context.Context, args map[string]any) (any, error) {
				return s.callExternal(ctx, srvID, srvName, orig, args)
			},
		})
		if err == nil {
			names = append(names, regName)
		}
	}
	s.mu.Lock()
	s.registered[server.ID] = names
	s.mu.Unlock()
}

func (s *Service) uniqueToolName(serverName, toolName string) string {
	base := RegisteredToolName(serverName, toolName)
	if s.reg == nil {
		return base
	}
	if _, err := s.reg.Get(base); err != nil {
		return base
	}
	for i := 2; i < 100; i++ {
		suffix := fmt.Sprintf("_%d", i)
		prefix := base
		if len(prefix)+len(suffix) > maxToolNameLen {
			prefix = strings.TrimRight(prefix[:maxToolNameLen-len(suffix)], "_")
		}
		candidate := prefix + suffix
		if _, err := s.reg.Get(candidate); err != nil {
			return candidate
		}
	}
	return base
}

func (s *Service) callExternal(ctx context.Context, serverID int64, serverName, toolName string, args map[string]any) (any, error) {
	server, err := s.GetServer(serverID)
	if err != nil {
		return nil, err
	}
	if !server.Enabled {
		return nil, errors.New("mcp server is disabled")
	}
	start := time.Now()
	callCtx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	tr, cleanup, err := s.openTransport(callCtx, server)
	if err != nil {
		s.logCallNamed("out", serverName, toolName, "error", time.Since(start), err.Error())
		return nil, err
	}
	defer cleanup()
	text, err := callRemoteTool(callCtx, tr, toolName, args)
	dur := time.Since(start)
	if err != nil {
		s.logCallNamed("out", serverName, toolName, "error", dur, err.Error())
		return nil, err
	}
	s.logCallNamed("out", serverName, toolName, "ok", dur, "")
	return truncateResult(text), nil
}
