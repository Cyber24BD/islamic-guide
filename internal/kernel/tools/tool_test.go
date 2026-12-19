package tools

import (
	"context"
	"errors"
	"testing"
)

func okTool(name string, kind Kind, schema map[string]any) Tool {
	return Tool{
		Name: name, Description: "test tool " + name, Module: "test", Kind: kind, Schema: schema,
		Handler: func(_ context.Context, args map[string]any) (any, error) {
			return map[string]any{"echo": args}, nil
		},
	}
}

func objSchema(props map[string]any, required ...string) map[string]any {
	req := make([]any, len(required))
	for i, r := range required {
		req[i] = r
	}
	return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
}

func TestRegisterAndOrder(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(okTool("z_tool", KindRead, nil)); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(okTool("a_tool", KindWrite, nil)); err != nil {
		t.Fatal(err)
	}
	list := r.List()
	if len(list) != 2 || list[0].Name != "z_tool" || list[1].Name != "a_tool" {
		t.Fatalf("unexpected order: %+v", list)
	}
	if err := r.Register(okTool("z_tool", KindRead, nil)); err == nil {
		t.Fatal("duplicate tool must be rejected")
	}
	for _, bad := range []string{"", "Bad", "x", "has space", "1abc"} {
		if err := r.Register(okTool(bad, KindRead, nil)); err == nil {
			t.Errorf("tool name %q should be rejected", bad)
		}
	}
}

func TestStrictSchemaRequired(t *testing.T) {
	r := NewRegistry()
	lax := map[string]any{"type": "object", "properties": map[string]any{}}
	if err := r.Register(okTool("lax_tool", KindRead, lax)); err == nil {
		t.Fatal("schema without additionalProperties:false must be rejected")
	}
	schema := objSchema(map[string]any{
		"query": map[string]any{"type": "string", "minLength": 1, "maxLength": 10},
		"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 50},
		"mode":  map[string]any{"type": "string", "enum": []any{"a", "b"}},
	}, "query")
	if err := r.Register(okTool("search", KindRead, schema)); err != nil {
		t.Fatal(err)
	}
	valid := []map[string]any{
		{"query": "hi"},
		{"query": "hi", "limit": float64(5), "mode": "a"},
	}
	for _, a := range valid {
		if env := r.Call(context.Background(), "search", a); !env.OK {
			t.Errorf("args %v should be valid: %s", a, env.Error)
		}
	}
	invalid := []map[string]any{
		{},
		{"query": ""},
		{"query": "hi", "limit": float64(0)},
		{"query": "hi", "limit": 1.5},
		{"query": "hi", "limit": "5"},
		{"query": "hi", "extra": true},
		{"query": "hi", "mode": "c"},
		{"query": "this string is too long"},
	}
	for _, a := range invalid {
		if env := r.Call(context.Background(), "search", a); env.OK {
			t.Errorf("args %v should be invalid", a)
		}
	}
	if env := r.Call(context.Background(), "missing", nil); env.OK || env.Error == "" {
		t.Fatal("unknown tool must fail")
	}
}

func TestHandlerErrorEnvelope(t *testing.T) {
	r := NewRegistry()
	r.MustRegister(Tool{Name: "boom", Description: "fails", Kind: KindRead, Handler: func(context.Context, map[string]any) (any, error) {
		return nil, errors.New("kaput")
	}})
	env := r.Call(context.Background(), "boom", nil)
	if env.OK || env.Error != "kaput" {
		t.Fatalf("unexpected envelope %+v", env)
	}
}
