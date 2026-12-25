package mcpserver

type mcpToolAnnotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	IdempotentHint  bool `json:"idempotentHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

type mcpToolSchema struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	InputSchema map[string]any     `json:"inputSchema"`
	Annotations mcpToolAnnotations `json:"annotations"`
}

func readOnlyToolAnnotations() mcpToolAnnotations {
	return mcpToolAnnotations{ReadOnlyHint: true, DestructiveHint: false, IdempotentHint: true, OpenWorldHint: false}
}

func localActionToolAnnotations(idempotent bool) mcpToolAnnotations {
	return mcpToolAnnotations{ReadOnlyHint: false, DestructiveHint: false, IdempotentHint: idempotent, OpenWorldHint: false}
}

func objSchema(props map[string]any, req ...string) map[string]any {
	out := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(req) > 0 {
		out["required"] = req
	}
	return out
}

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func enumProp(values []string, desc string) map[string]any {
	return map[string]any{"type": "string", "enum": values, "description": desc}
}

func intProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func intRangeProp(minVal, maxVal int64, desc string) map[string]any {
	return map[string]any{"type": "integer", "minimum": minVal, "maximum": maxVal, "description": desc}
}

func intEnumProp(values []int, desc string) map[string]any {
	return map[string]any{"type": "integer", "enum": values, "description": desc}
}

func boolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func strArrProp(desc string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": desc}
}

func strArrBoundsProp(minItems, maxItems int, desc string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "minItems": minItems, "maxItems": maxItems, "description": desc}
}
