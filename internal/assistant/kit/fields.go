package kit

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
)

// Field is one setting a tool takes: its argument name, the label the approval
// card shows, and its schema. Declaring it once keeps the two in step.
type Field struct {
	Name   string
	Label  string
	Schema map[string]any
}

// Fields is a tool's settings in display order.
type Fields []Field

// Props is the "properties" of the tool's schema.
func (f Fields) Props() map[string]any {
	props := make(map[string]any, len(f))
	for _, field := range f {
		props[field.Name] = field.Schema
	}
	return props
}

// Params is the tool's schema.
func (f Fields) Params(required ...string) map[string]any {
	return Params(f.Props(), required...)
}

// Names are the argument names.
func (f Fields) Names() []string {
	names := make([]string, len(f))
	for i, field := range f {
		names[i] = field.Name
	}
	return names
}

// With is f plus more fields.
func (f Fields) With(more ...Field) Fields {
	return append(append(Fields{}, f...), more...)
}

// Rows are the approval card lines for the arguments present, in order.
func (f Fields) Rows(args map[string]any) []agent.Row {
	var rows []agent.Row
	for _, field := range f {
		value, ok := args[field.Name]
		if !ok {
			continue
		}
		rows = append(rows, agent.Row{Label: field.Label, Value: Show(value)})
	}
	return rows
}

// Show formats an argument for people.
func Show(value any) string {
	switch v := value.(type) {
	case nil:
		return "none"
	case bool:
		if v {
			return "on"
		}
		return "off"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		return v
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, Show(item))
		}
		if len(parts) == 0 {
			return "none"
		}
		return strings.Join(parts, ", ")
	default:
		return fmt.Sprint(v)
	}
}

// F is a Field.
func F(name, label string, schema map[string]any) Field {
	return Field{Name: name, Label: label, Schema: schema}
}
