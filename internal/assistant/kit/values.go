package kit

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Obj is v as a JSON object, or an empty one.
func Obj(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

// List is v as a JSON array, or nil.
func List(v any) []any {
	list, _ := v.([]any)
	return list
}

// Objs is the objects of a JSON array.
func Objs(v any) []map[string]any {
	var out []map[string]any
	for _, item := range List(v) {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// Str is m[key] as text ("" when absent or null).
func Str(m map[string]any, key string) string {
	switch v := m[key].(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

// Num is m[key] as a number (0 when absent).
func Num(m map[string]any, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

// Bool is m[key] as a boolean.
func Bool(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}

// Strs is m[key] as a list of text, blanks dropped.
func Strs(m map[string]any, key string) []string {
	var out []string
	for _, item := range List(m[key]) {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

// Clean drops null values, so the model reads only what is set.
func Clean(m map[string]any) map[string]any {
	for name, value := range m {
		if value == nil {
			delete(m, name)
		}
	}
	return m
}

// Round rounds to places decimals.
func Round(v float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(v*scale) / scale
}

// Clip shortens text to at most n characters, marking the cut.
func Clip(text string, n int) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return strings.TrimSpace(string(runes[:n])) + "…"
}

// Pick copies the keys present in args, so a PATCH only sends what the user
// asked to change; an explicit null clears the setting.
func Pick(args map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for _, key := range keys {
		if v, ok := args[key]; ok {
			out[key] = v
		}
	}
	return out
}

// Only keeps the listed fields of each object, so the model reads less.
func Only(items []map[string]any, keys ...string) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, Pick(item, keys...))
	}
	return out
}

// USD formats dollars: $0, $0.0042, $1.20, $1,234.
func USD(v float64) string {
	switch {
	case v == 0:
		return "$0"
	case math.Abs(v) < 0.01:
		return "$" + strconv.FormatFloat(v, 'f', 4, 64)
	case math.Abs(v) < 1000:
		return "$" + strconv.FormatFloat(v, 'f', 2, 64)
	default:
		return "$" + Count(v)
	}
}

// Count formats a whole number with thousands separators; big numbers shorten
// to 12.3k and 4.5M.
func Count(v float64) string {
	switch a := math.Abs(v); {
	case a >= 1e6:
		return strconv.FormatFloat(v/1e6, 'f', 1, 64) + "M"
	case a >= 1e4:
		return strconv.FormatFloat(v/1e3, 'f', 1, 64) + "k"
	}
	s := strconv.FormatInt(int64(math.Round(v)), 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

// Pct formats a 0..1 share as a percentage.
func Pct(v float64) string {
	return strconv.FormatFloat(v*100, 'f', 0, 64) + "%"
}

// Ms formats milliseconds: 850 ms, 2.4 s.
func Ms(v float64) string {
	if v >= 1000 {
		return strconv.FormatFloat(v/1000, 'f', 1, 64) + " s"
	}
	return strconv.FormatFloat(v, 'f', 0, 64) + " ms"
}

// Or is value, or fallback when value is empty.
func Or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// YesNo is "yes" or "no".
func YesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}
