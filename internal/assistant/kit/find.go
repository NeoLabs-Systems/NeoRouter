package kit

import (
	"fmt"
	"strings"
)

// Lookup is how a tool finds the item a user named: by an exact id, or else by
// a name that only one item has.
type Lookup struct {
	// What names the item in errors ("key", "mailbox").
	What string
	// List is the tool that lists them, so the model knows where to look.
	List string
	// IDs are matched exactly (default "id").
	IDs []string
	// Names are matched ignoring case (default "name").
	Names []string
}

// Find returns the one item ref names.
func (l Lookup) Find(items []map[string]any, ref string) (map[string]any, error) {
	ids, names := l.IDs, l.Names
	if len(ids) == 0 {
		ids = []string{"id"}
	}
	if len(names) == 0 {
		names = []string{"name"}
	}
	ref = strings.TrimSpace(ref)
	var matches []map[string]any
	for _, item := range items {
		for _, field := range ids {
			if value := Str(item, field); value != "" && value == ref {
				return item, nil
			}
		}
		for _, field := range names {
			if value := Str(item, field); value != "" && strings.EqualFold(value, ref) {
				matches = append(matches, item)
				break
			}
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return nil, fmt.Errorf("no %s %q; call %s", l.What, ref, l.List)
	default:
		return nil, fmt.Errorf("%d %ss match %q; use the id from %s", len(matches), l.What, ref, l.List)
	}
}
