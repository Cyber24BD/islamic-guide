package tools

// Schema builder helpers keep tool definitions short and strict.

// PStr is a string property.
func PStr(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

// PStrRange is a length-bounded string property.
func PStrRange(desc string, minLen, maxLen int) map[string]any {
	return map[string]any{"type": "string", "description": desc, "minLength": minLen, "maxLength": maxLen}
}

// PInt is an integer property with optional bounds (pass nil to omit).
func PInt(desc string, minVal, maxVal *float64) map[string]any {
	p := map[string]any{"type": "integer", "description": desc}
	if minVal != nil {
		p["minimum"] = *minVal
	}
	if maxVal != nil {
		p["maximum"] = *maxVal
	}
	return p
}

// PBool is a boolean property.
func PBool(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

// PEnum is a string property restricted to fixed values.
func PEnum(desc string, values ...string) map[string]any {
	list := make([]any, len(values))
	for i, v := range values {
		list[i] = v
	}
	return map[string]any{"type": "string", "description": desc, "enum": list}
}

// PArray is an array property with a scalar item type ("string", "integer", "number").
func PArray(desc, itemType string) map[string]any {
	return map[string]any{"type": "array", "description": desc, "items": map[string]any{"type": itemType}}
}

// Obj builds a strict object schema.
func Obj(props map[string]any, required ...string) map[string]any {
	req := make([]any, len(required))
	for i, r := range required {
		req[i] = r
	}
	return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
}

// Num is a helper to take a pointer to a float64 bound.
func Num(v float64) *float64 { return &v }
