// Package tools is the schema-validated, audited tool registry shared by the AI
// assistant and the local MCP server.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Kind classifies a tool's side effects. Deletes always require explicit approval.
type Kind string

const (
	KindRead   Kind = "read"
	KindWrite  Kind = "write"
	KindDelete Kind = "delete"
)

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,59}$`)

// Tool is one callable operation.
type Tool struct {
	Name        string                                                      `json:"name"`
	Description string                                                      `json:"description"`
	Module      string                                                      `json:"module"`
	Kind        Kind                                                        `json:"kind"`
	Schema      map[string]any                                              `json:"inputSchema"`
	Handler     func(ctx context.Context, args map[string]any) (any, error) `json:"-"`
	// Undo reverses an applied mutation. Optional; write tools should provide it.
	Undo func(ctx context.Context, beforeJSON string) error `json:"-"`
}

// Envelope is the JSON result returned to the model and MCP clients.
type Envelope struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// ErrNotFound is returned when a tool name is unknown.
var ErrNotFound = errors.New("tool not found")

// Registry stores tools in registration order.
type Registry struct {
	mu    sync.RWMutex
	order []string
	tools map[string]Tool
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{tools: map[string]Tool{}}
}

// Register validates and adds a tool. Duplicate names are rejected.
func (r *Registry) Register(t Tool) error {
	if err := validateTool(t); err != nil {
		return err
	}
	if t.Schema == nil {
		t.Schema = map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[t.Name]; exists {
		return fmt.Errorf("duplicate tool %q", t.Name)
	}
	r.tools[t.Name] = t
	r.order = append(r.order, t.Name)
	return nil
}

func validateTool(t Tool) error {
	if !nameRe.MatchString(t.Name) {
		return fmt.Errorf("invalid tool name %q", t.Name)
	}
	if strings.TrimSpace(t.Description) == "" {
		return fmt.Errorf("tool %s: description is required", t.Name)
	}
	if t.Kind != KindRead && t.Kind != KindWrite && t.Kind != KindDelete {
		return fmt.Errorf("tool %s: invalid kind %q", t.Name, t.Kind)
	}
	if t.Handler == nil {
		return fmt.Errorf("tool %s: handler is required", t.Name)
	}
	if t.Schema == nil {
		t.Schema = map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}
	}
	if err := CheckStrictObjectSchema(t.Schema); err != nil {
		return fmt.Errorf("tool %s: %w", t.Name, err)
	}
	return nil
}

// Upsert validates and adds a tool, replacing an existing tool with the same
// name while keeping its registration order (used for dynamic MCP tools).
func (r *Registry) Upsert(t Tool) error {
	if err := validateTool(t); err != nil {
		return err
	}
	if t.Schema == nil {
		t.Schema = map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[t.Name]; !exists {
		r.order = append(r.order, t.Name)
	}
	r.tools[t.Name] = t
	return nil
}

// Remove deletes a tool by name. Missing names are ignored.
func (r *Registry) Remove(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[name]; !exists {
		return
	}
	delete(r.tools, name)
	for i, n := range r.order {
		if n == name {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
}

// MustRegister registers and panics on error (used during wiring).
func (r *Registry) MustRegister(t Tool) {
	if err := r.Register(t); err != nil {
		panic(err)
	}
}

// Get returns a tool by name.
func (r *Registry) Get(name string) (Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	if !ok {
		return Tool{}, ErrNotFound
	}
	return t, nil
}

// List returns all tools in stable registration order.
func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Tool, 0, len(r.order))
	for _, n := range r.order {
		out = append(out, r.tools[n])
	}
	return out
}

// Filter returns tools accepted by keep, in registration order.
func (r *Registry) Filter(keep func(Tool) bool) []Tool {
	all := r.List()
	out := make([]Tool, 0, len(all))
	for _, t := range all {
		if keep == nil || keep(t) {
			out = append(out, t)
		}
	}
	return out
}

// Names returns the sorted tool names (used by tests and docs checks).
func (r *Registry) Names() []string {
	all := r.List()
	out := make([]string, len(all))
	for i, t := range all {
		out[i] = t.Name
	}
	sort.Strings(out)
	return out
}

// Validate checks args against the tool's strict schema.
func (r *Registry) Validate(name string, args map[string]any) error {
	t, err := r.Get(name)
	if err != nil {
		return err
	}
	return Validate(t.Schema, args)
}

// Call validates args and runs the handler, wrapping errors into an Envelope.
func (r *Registry) Call(ctx context.Context, name string, args map[string]any) Envelope {
	t, err := r.Get(name)
	if err != nil {
		return Envelope{OK: false, Error: "unknown tool: " + name}
	}
	if args == nil {
		args = map[string]any{}
	}
	if err := Validate(t.Schema, args); err != nil {
		return Envelope{OK: false, Error: "invalid arguments: " + err.Error()}
	}
	data, err := t.Handler(ctx, args)
	if err != nil {
		return Envelope{OK: false, Error: err.Error()}
	}
	return Envelope{OK: true, Data: data}
}

// Args helpers ---------------------------------------------------------------

func StringArg(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return v
}

func IntArg(args map[string]any, key string, fallback int64) int64 {
	switch v := args[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
	}
	return fallback
}

func BoolArg(args map[string]any, key string, fallback bool) bool {
	if v, ok := args[key].(bool); ok {
		return v
	}
	return fallback
}
