package mcp

import "strings"

// sanitizeSchema converts an external JSON schema into the strict object subset
// accepted by tools.Registry. Unsupported keywords (oneOf, $ref, nested
// definitions, …) are dropped so the tool remains usable by the AI loop.
func sanitizeSchema(raw map[string]any) map[string]any {
	out := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{},
		"additionalProperties": false,
	}
	if raw == nil {
		return out
	}
	propsOut := out["properties"].(map[string]any)
	if props, ok := raw["properties"].(map[string]any); ok {
		for name, v := range props {
			if pm, ok := v.(map[string]any); ok {
				propsOut[name] = sanitizeProp(pm)
			}
		}
	}
	if req := requiredKeys(raw["required"], propsOut); len(req) > 0 {
		out["required"] = req
	}
	return out
}

func sanitizeProp(prop map[string]any) map[string]any {
	t, _ := prop["type"].(string)
	out := map[string]any{}
	switch t {
	case "string", "integer", "number", "boolean":
		out["type"] = t
		if enum, ok := sanitizeEnum(prop["enum"], t); ok {
			out["enum"] = enum
		}
	case "array":
		out["type"] = "array"
		if items, ok := prop["items"].(map[string]any); ok {
			out["items"] = sanitizeProp(items)
		} else {
			out["items"] = map[string]any{"type": "string"}
		}
	case "object":
		nested := sanitizeSchema(prop)
		out["type"] = "object"
		out["properties"] = nested["properties"]
		out["additionalProperties"] = false
		if req, ok := nested["required"]; ok {
			out["required"] = req
		}
	default:
		// Unknown or missing type (e.g. anyOf/nullable): fall back to string.
		out["type"] = "string"
	}
	if desc, ok := prop["description"].(string); ok && strings.TrimSpace(desc) != "" {
		if len(desc) > 300 {
			desc = desc[:300]
		}
		out["description"] = desc
	}
	return out
}

func sanitizeEnum(enum any, typ string) ([]any, bool) {
	list, ok := enum.([]any)
	if !ok || len(list) == 0 || len(list) > 100 {
		return nil, false
	}
	out := make([]any, 0, len(list))
	for _, v := range list {
		switch typ {
		case "string":
			if _, ok := v.(string); !ok {
				return nil, false
			}
		case "integer", "number":
			if _, ok := toFloat(v); !ok {
				return nil, false
			}
		case "boolean":
			if _, ok := v.(bool); !ok {
				return nil, false
			}
		}
		out = append(out, v)
	}
	return out, true
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

func requiredKeys(raw any, props map[string]any) []any {
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := []any{}
	seen := map[string]bool{}
	for _, v := range list {
		s, ok := v.(string)
		if !ok || seen[s] {
			continue
		}
		if _, exists := props[s]; !exists {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// RegisteredToolName builds the AI-facing tool name mcp_<server>_<tool>,
// sanitized to [a-z0-9_] and limited to 60 characters.
func RegisteredToolName(serverName, toolName string) string {
	srv := sanitizeNamePart(serverName)
	tool := sanitizeNamePart(toolName)
	if srv == "" {
		srv = "server"
	}
	if tool == "" {
		tool = "tool"
	}
	full := "mcp_" + srv + "_" + tool
	if len(full) > maxToolNameLen {
		full = strings.TrimRight(full[:maxToolNameLen], "_")
	}
	if len(full) < 3 {
		full = "mcp_tool"
	}
	return full
}

func sanitizeNamePart(s string) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastUnderscore = false
		} else if !lastUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

// truncateResult limits external tool output to 50k characters with a note.
func truncateResult(s string) string {
	const limit = 50000
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "\n\n[ফলাফল ৫০,০০০ অক্ষরে সংক্ষিপ্ত করা হয়েছে]"
}
