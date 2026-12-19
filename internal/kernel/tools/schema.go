package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
)

// CheckStrictObjectSchema verifies that a tool schema is a strict JSON object
// (type=object, additionalProperties=false, every property has a supported type).
func CheckStrictObjectSchema(schema map[string]any) error {
	if schema == nil {
		return errors.New("schema is required")
	}
	if typ, _ := schema["type"].(string); typ != "object" {
		return errors.New("schema type must be object")
	}
	if ap, ok := schema["additionalProperties"].(bool); !ok || ap {
		return errors.New("schema must set additionalProperties: false")
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return errors.New("schema properties must be an object")
	}
	for name, raw := range props {
		prop, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("property %q must be an object", name)
		}
		if err := checkProp(prop, name); err != nil {
			return err
		}
	}
	if req, ok := schema["required"]; ok {
		list, ok := req.([]any)
		if !ok {
			return errors.New("required must be an array")
		}
		for _, r := range list {
			s, ok := r.(string)
			if !ok {
				return errors.New("required entries must be strings")
			}
			if _, exists := props[s]; !exists {
				return fmt.Errorf("required property %q is not defined", s)
			}
		}
	}
	return nil
}

func checkProp(prop map[string]any, path string) error {
	t, _ := prop["type"].(string)
	switch t {
	case "string", "integer", "number", "boolean":
		if enum, ok := prop["enum"]; ok {
			if _, ok := enum.([]any); !ok {
				// Accept typed slices produced by Go literals.
				if !isSlice(enum) {
					return fmt.Errorf("%s: enum must be an array", path)
				}
			}
		}
		return nil
	case "array":
		items, ok := prop["items"].(map[string]any)
		if !ok {
			return fmt.Errorf("%s: array items schema is required", path)
		}
		return checkProp(items, path+"[]")
	case "object":
		sub := map[string]any{"type": "object", "properties": prop["properties"], "additionalProperties": prop["additionalProperties"]}
		if err := CheckStrictObjectSchema(sub); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	default:
		return fmt.Errorf("%s: unsupported type %q", path, t)
	}
}

func isSlice(v any) bool {
	switch v.(type) {
	case []string, []int, []int64, []float64, []bool, []any:
		return true
	}
	return false
}

// Validate checks args against a strict JSON schema object. Numbers decoded from
// JSON arrive as float64; integers are accepted when they have no fraction.
func Validate(schema map[string]any, args map[string]any) error {
	if args == nil {
		args = map[string]any{}
	}
	props, _ := schema["properties"].(map[string]any)
	if ap, ok := schema["additionalProperties"].(bool); ok && !ap {
		for k := range args {
			if _, defined := props[k]; !defined {
				return fmt.Errorf("unknown argument %q", k)
			}
		}
	}
	if req, ok := schema["required"]; ok {
		for _, r := range toStrings(req) {
			if v, exists := args[r]; !exists || v == nil {
				return fmt.Errorf("missing required argument %q", r)
			}
		}
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := args[k]
		if v == nil {
			continue
		}
		raw, ok := props[k]
		if !ok {
			continue
		}
		prop, _ := raw.(map[string]any)
		if err := validateValue(prop, v, k); err != nil {
			return err
		}
	}
	return nil
}

func validateValue(prop map[string]any, v any, path string) error {
	typ, _ := prop["type"].(string)
	if enum, ok := prop["enum"]; ok {
		if !enumContains(enum, v) {
			return fmt.Errorf("%s must be one of the allowed values", path)
		}
	}
	switch typ {
	case "string":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("%s must be a string", path)
		}
		if n, ok := numProp(prop, "minLength"); ok && float64(len([]rune(s))) < n {
			return fmt.Errorf("%s is too short", path)
		}
		if n, ok := numProp(prop, "maxLength"); ok && float64(len([]rune(s))) > n {
			return fmt.Errorf("%s is too long", path)
		}
	case "integer":
		f, ok := asFloat(v)
		if !ok || math.Trunc(f) != f {
			return fmt.Errorf("%s must be an integer", path)
		}
		if err := checkRange(prop, f, path); err != nil {
			return err
		}
	case "number":
		f, ok := asFloat(v)
		if !ok {
			return fmt.Errorf("%s must be a number", path)
		}
		if err := checkRange(prop, f, path); err != nil {
			return err
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("%s must be a boolean", path)
		}
	case "array":
		list, ok := toSlice(v)
		if !ok {
			return fmt.Errorf("%s must be an array", path)
		}
		if n, ok := numProp(prop, "minItems"); ok && float64(len(list)) < n {
			return fmt.Errorf("%s needs at least %.0f items", path, n)
		}
		if n, ok := numProp(prop, "maxItems"); ok && float64(len(list)) > n {
			return fmt.Errorf("%s allows at most %.0f items", path, n)
		}
		if items, ok := prop["items"].(map[string]any); ok {
			for i, item := range list {
				if err := validateValue(items, item, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("%s must be an object", path)
		}
		sub := map[string]any{"type": "object", "properties": prop["properties"], "additionalProperties": prop["additionalProperties"], "required": prop["required"]}
		if err := Validate(sub, obj); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func checkRange(prop map[string]any, f float64, path string) error {
	if n, ok := numProp(prop, "minimum"); ok && f < n {
		return fmt.Errorf("%s must be at least %v", path, n)
	}
	if n, ok := numProp(prop, "maximum"); ok && f > n {
		return fmt.Errorf("%s must be at most %v", path, n)
	}
	return nil
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

func numProp(prop map[string]any, key string) (float64, bool) {
	v, ok := prop[key]
	if !ok {
		return 0, false
	}
	f, ok := asFloat(v)
	return f, ok
}

func toStrings(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func toSlice(v any) ([]any, bool) {
	switch x := v.(type) {
	case []any:
		return x, true
	case []string:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out, true
	case []int64:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out, true
	}
	return nil, false
}

func enumContains(enum any, v any) bool {
	switch list := enum.(type) {
	case []any:
		for _, e := range list {
			if fmt.Sprint(e) == fmt.Sprint(v) {
				return true
			}
		}
	case []string:
		for _, e := range list {
			if e == fmt.Sprint(v) {
				return true
			}
		}
	}
	return false
}
