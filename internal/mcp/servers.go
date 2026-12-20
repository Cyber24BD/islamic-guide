package mcp

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	maxServerNameRunes = 80
	maxToolNameLen     = 60
)

func validateServerInput(in ServerInput) (ServerInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > maxServerNameRunes {
		return in, fmt.Errorf("%w: নাম ১ থেকে ৮০ অক্ষরের হতে হবে", ErrValidation)
	}
	in.Transport = strings.ToLower(strings.TrimSpace(in.Transport))
	switch in.Transport {
	case TransportStdio:
		in.Command = strings.TrimSpace(in.Command)
		if in.Command == "" || len(in.Command) > 500 {
			return in, fmt.Errorf("%w: কমান্ড আবশ্যক", ErrValidation)
		}
		if len(in.Args) > 64 {
			return in, fmt.Errorf("%w: অনেক বেশি আর্গুমেন্ট", ErrValidation)
		}
		for _, a := range in.Args {
			if len(a) > 1000 {
				return in, fmt.Errorf("%w: আর্গুমেন্ট খুব বড়", ErrValidation)
			}
		}
		if details := validateStringMap(in.Env, "env", 64, 2000); details != "" {
			return in, fmt.Errorf("%w: %s", ErrValidation, details)
		}
		in.URL = ""
		in.Headers = map[string]string{}
	case TransportHTTP:
		in.URL = strings.TrimRight(strings.TrimSpace(in.URL), "/")
		if in.URL == "" || len(in.URL) > 500 {
			return in, fmt.Errorf("%w: URL আবশ্যক", ErrValidation)
		}
		u, err := url.Parse(in.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return in, fmt.Errorf("%w: URL অবশ্যই http:// বা https:// দিয়ে শুরু হতে হবে", ErrValidation)
		}
		if details := validateStringMap(in.Headers, "headers", 32, 4000); details != "" {
			return in, fmt.Errorf("%w: %s", ErrValidation, details)
		}
		in.Command = ""
		in.Args = []string{}
		in.Env = map[string]string{}
		in.Cwd = ""
	default:
		return in, fmt.Errorf("%w: transport অবশ্যই stdio বা http হতে হবে", ErrValidation)
	}
	if len(in.Cwd) > 500 {
		return in, fmt.Errorf("%w: cwd খুব বড়", ErrValidation)
	}
	if in.Args == nil {
		in.Args = []string{}
	}
	if in.Env == nil {
		in.Env = map[string]string{}
	}
	if in.Headers == nil {
		in.Headers = map[string]string{}
	}
	return in, nil
}

func validateStringMap(m map[string]string, label string, maxKeys, maxValLen int) string {
	if len(m) > maxKeys {
		return label + " has too many entries"
	}
	for k, v := range m {
		if strings.TrimSpace(k) == "" || len(k) > 200 || strings.ContainsAny(k, "\r\n\x00") {
			return label + " contains an invalid key"
		}
		if len(v) > maxValLen || strings.ContainsAny(v, "\x00") {
			return label + " contains too long or invalid value"
		}
	}
	return ""
}

func jsonOr(v any, fallback string) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fallback
	}
	return string(b)
}

func (s *Service) scanServer(sc interface{ Scan(...any) error }) (ExternalServer, error) {
	var e ExternalServer
	var argsJSON, envJSON, headersJSON string
	var enabled int
	err := sc.Scan(&e.ID, &e.Name, &e.Transport, &e.Command, &argsJSON, &envJSON, &e.Cwd, &e.URL, &headersJSON, &enabled, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e, ErrNotFound
		}
		return e, err
	}
	e.Enabled = enabled == 1
	e.Args = []string{}
	e.Env = map[string]string{}
	e.Headers = map[string]string{}
	_ = json.Unmarshal([]byte(argsJSON), &e.Args)
	_ = json.Unmarshal([]byte(envJSON), &e.Env)
	_ = json.Unmarshal([]byte(headersJSON), &e.Headers)
	if e.Args == nil {
		e.Args = []string{}
	}
	if e.Env == nil {
		e.Env = map[string]string{}
	}
	if e.Headers == nil {
		e.Headers = map[string]string{}
	}
	return e, nil
}

const serverColumns = `id, name, transport, command, args_json, env_json, cwd, url, headers_json, enabled, created_at, updated_at`

// ListServers returns all configured external MCP servers with their tools.
func (s *Service) ListServers() ([]ExternalServer, error) {
	rows, err := s.st.DB().Query(`SELECT ` + serverColumns + ` FROM mcp_servers ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExternalServer{}
	for rows.Next() {
		e, err := s.scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		tools, err := s.ListServerTools(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Tools = tools
	}
	return out, nil
}

// GetServer returns one external server with its tools.
func (s *Service) GetServer(id int64) (ExternalServer, error) {
	e, err := s.scanServer(s.st.DB().QueryRow(`SELECT `+serverColumns+` FROM mcp_servers WHERE id=?`, id))
	if err != nil {
		return e, err
	}
	tools, err := s.ListServerTools(id)
	if err != nil {
		return e, err
	}
	e.Tools = tools
	return e, nil
}

// CreateServer validates and stores a new external MCP server.
func (s *Service) CreateServer(in ServerInput) (ExternalServer, error) {
	in, err := validateServerInput(in)
	if err != nil {
		return ExternalServer{}, err
	}
	now := nowText(s.now)
	res, err := s.st.DB().Exec(`INSERT INTO mcp_servers(name, transport, command, args_json, env_json, cwd, url, headers_json, enabled, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, in.Name, in.Transport, in.Command, jsonOr(in.Args, "[]"), jsonOr(in.Env, "{}"),
		in.Cwd, in.URL, jsonOr(in.Headers, "{}"), intBool(in.Enabled), now, now)
	if err != nil {
		return ExternalServer{}, err
	}
	id, _ := res.LastInsertId()
	s.bus.Changed("mcp", "server-created", id)
	return s.GetServer(id)
}

// UpdateServer edits an existing external server and refreshes its AI tools.
func (s *Service) UpdateServer(id int64, in ServerInput) (ExternalServer, error) {
	if _, err := s.GetServer(id); err != nil {
		return ExternalServer{}, err
	}
	in, err := validateServerInput(in)
	if err != nil {
		return ExternalServer{}, err
	}
	_, err = s.st.DB().Exec(`UPDATE mcp_servers SET name=?, transport=?, command=?, args_json=?, env_json=?, cwd=?, url=?, headers_json=?, enabled=?, updated_at=? WHERE id=?`,
		in.Name, in.Transport, in.Command, jsonOr(in.Args, "[]"), jsonOr(in.Env, "{}"), in.Cwd, in.URL, jsonOr(in.Headers, "{}"), intBool(in.Enabled), nowText(s.now), id)
	if err != nil {
		return ExternalServer{}, err
	}
	s.closeClient(id)
	s.bus.Changed("mcp", "server-updated", id)
	updated, err := s.GetServer(id)
	if err != nil {
		return updated, err
	}
	s.refreshServerTools(updated)
	return updated, nil
}

// DeleteServer removes a server, its tools and closes any running client.
func (s *Service) DeleteServer(id int64) error {
	if _, err := s.GetServer(id); err != nil {
		return err
	}
	s.closeClient(id)
	s.unregisterServerTools(id)
	if _, err := s.st.DB().Exec(`DELETE FROM mcp_servers WHERE id=?`, id); err != nil {
		return err
	}
	s.bus.Changed("mcp", "server-deleted", id)
	return nil
}

// ListServerTools returns the stored tool catalogue of a server.
func (s *Service) ListServerTools(serverID int64) ([]ServerTool, error) {
	var name string
	if err := s.st.DB().QueryRow(`SELECT name FROM mcp_servers WHERE id=?`, serverID).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rows, err := s.st.DB().Query(`SELECT server_id, tool_name, enabled, schema_json FROM mcp_server_tools WHERE server_id=? ORDER BY tool_name`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ServerTool{}
	for rows.Next() {
		var t ServerTool
		var enabled int
		var schemaJSON string
		if err := rows.Scan(&t.ServerID, &t.ToolName, &enabled, &schemaJSON); err != nil {
			return nil, err
		}
		t.Enabled = enabled == 1
		t.Schema = map[string]any{}
		_ = json.Unmarshal([]byte(schemaJSON), &t.Schema)
		meta := toolMetaFromSchema(t.Schema)
		t.Description = meta.description
		t.ReadOnly = meta.readOnly
		t.RegisteredName = RegisteredToolName(name, t.ToolName)
		out = append(out, t)
	}
	return out, rows.Err()
}

type toolMeta struct {
	description string
	readOnly    bool
}

// toolMetaFromSchema reads the description and readOnlyHint kept next to the schema.
func toolMetaFromSchema(schema map[string]any) toolMeta {
	meta := toolMeta{}
	if v, ok := schema["description"].(string); ok {
		meta.description = v
	}
	if v, ok := schema["x-read-only"].(bool); ok {
		meta.readOnly = v
	}
	return meta
}

// ListCallLog returns the newest MCP call log rows first.
func (s *Service) ListCallLog(limit int) ([]CallLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.st.DB().Query(`SELECT id, direction, server_name, tool_name, status, duration_ms, error, created_at FROM mcp_call_log ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CallLog{}
	for rows.Next() {
		var l CallLog
		if err := rows.Scan(&l.ID, &l.Direction, &l.ServerName, &l.ToolName, &l.Status, &l.DurationMs, &l.Error, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Service) logCall(direction, toolName, status string, dur interface{ Milliseconds() int64 }, errMsg string) {
	s.logCallNamed(direction, "", toolName, status, dur, errMsg)
}

func (s *Service) logCallNamed(direction, serverName, toolName, status string, dur interface{ Milliseconds() int64 }, errMsg string) {
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}
	_, _ = s.st.DB().Exec(`INSERT INTO mcp_call_log(direction, server_name, tool_name, status, duration_ms, error, created_at) VALUES(?,?,?,?,?,?,?)`,
		direction, serverName, toolName, status, dur.Milliseconds(), errMsg, nowText(s.now))
}
