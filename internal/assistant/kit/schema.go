package kit

// Small JSON-schema builders, so a tool's parameters read like a form.

// Params is an object schema; required names the fields that must be present.
func Params(props map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

// String is a text field.
func String(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// Enum is a text field with fixed values.
func Enum(description string, values ...string) map[string]any {
	list := make([]any, len(values))
	for i, v := range values {
		list[i] = v
	}
	return map[string]any{"type": "string", "description": description, "enum": list}
}

// Number is a numeric field.
func Number(description string) map[string]any {
	return map[string]any{"type": "number", "description": description}
}

// Integer is a whole-number field.
func Integer(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

// Boolean is a yes/no field.
func Boolean(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

// Strings is a list of text.
func Strings(description string) map[string]any {
	return map[string]any{"type": "array", "description": description, "items": map[string]any{"type": "string"}}
}

// EnumStrings is a list of text with fixed values.
func EnumStrings(description string, values ...string) map[string]any {
	item := Enum("", values...)
	delete(item, "description")
	return map[string]any{"type": "array", "description": description, "items": item}
}

// Object is a free-form object; describe its shape in description.
func Object(description string) map[string]any {
	return map[string]any{"type": "object", "description": description}
}
