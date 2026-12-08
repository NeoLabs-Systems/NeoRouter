package assistant

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
)

// Tools write their fixed labels (step names, card titles, row labels, table
// headers, on/off) in English. A catalog translates them when events go to the
// client, so stored history stays in one language and follows the app's
// language when it changes. What the model writes and the user's own data are
// never translated.

// catalog maps English labels to one language. A key may hold placeholders:
// {} matches any text and {n} only a number; the matched parts are translated
// too, and fill the same placeholders of the translation in order.
type catalog struct {
	exact     map[string]string
	templates []template
}

type template struct {
	match *regexp.Regexp
	out   []string // the translation split around its placeholders
}

var placeholder = regexp.MustCompile(`\{n?\}`)

func newCatalog(entries map[string]string) *catalog {
	c := &catalog{exact: map[string]string{}}
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	// Longer fixed text first, so "Revoke invite of {}" wins over "Revoke {}".
	sort.Slice(keys, func(a, b int) bool {
		la, lb := len(placeholder.ReplaceAllString(keys[a], "")), len(placeholder.ReplaceAllString(keys[b], ""))
		if la != lb {
			return la > lb
		}
		return keys[a] < keys[b]
	})
	for _, key := range keys {
		value := entries[key]
		if !placeholder.MatchString(key) {
			c.exact[key] = value
			continue
		}
		var pattern strings.Builder
		pattern.WriteString("^")
		last := 0
		for _, loc := range placeholder.FindAllStringIndex(key, -1) {
			pattern.WriteString(regexp.QuoteMeta(key[last:loc[0]]))
			if key[loc[0]:loc[1]] == "{n}" {
				pattern.WriteString(`([\d.,]+[kM%]?)`)
			} else {
				pattern.WriteString(`(.+?)`)
			}
			last = loc[1]
		}
		pattern.WriteString(regexp.QuoteMeta(key[last:]) + "$")
		c.templates = append(c.templates, template{
			match: regexp.MustCompile(pattern.String()),
			out:   placeholder.Split(value, -1),
		})
	}
	return c
}

// value translates a data cell: a known lower-case word or a phrase, or a list
// of them ("free + plan"). A single capitalised word is a name ("Free" as a
// key's name), so it stays.
func (c *catalog) value(s string) string {
	if s == "" || (unicode.IsUpper([]rune(s)[0]) && !strings.Contains(s, " ")) {
		return s
	}
	if out, ok := c.exact[s]; ok {
		return out
	}
	for _, sep := range []string{"; ", ", ", " + "} {
		if strings.Contains(s, sep) {
			parts := strings.Split(s, sep)
			for i, part := range parts {
				parts[i] = c.value(part)
			}
			return strings.Join(parts, sep)
		}
	}
	return c.text(s)
}

// text translates a label; anything the catalog does not know stays as it is.
func (c *catalog) text(s string) string {
	if s == "" {
		return s
	}
	if out, ok := c.exact[s]; ok {
		return out
	}
	for _, t := range c.templates {
		parts := t.match.FindStringSubmatch(s)
		if parts == nil {
			continue
		}
		var out strings.Builder
		for i, piece := range t.out {
			out.WriteString(piece)
			if i+1 < len(t.out) && i+1 < len(parts) {
				out.WriteString(c.value(parts[i+1]))
			}
		}
		return out.String()
	}
	return s
}

// catalogs holds every language besides English.
var catalogs = map[string]*catalog{"de": newCatalog(german)}

// localize returns the events with their fixed labels in lang.
func localize(lang string, v view) view {
	c := catalogs[lang]
	if c == nil {
		return v
	}
	v.Events = append([]Event(nil), v.Events...)
	for i := range v.Events {
		c.event(&v.Events[i].Event)
	}
	if v.Pending != nil {
		pending := *v.Pending
		pending.Confirm = c.confirm(pending.Confirm)
		v.Pending = &pending
	}
	return v
}

func (c *catalog) event(ev *agent.Event) {
	switch ev.Type {
	case "tool.start", "tool.end":
		ev.Label = c.text(ev.Label)
		ev.Summary = c.text(ev.Summary)
	case "decision":
		ev.Text = c.text(ev.Text)
	case "approval":
		if ev.Approval != nil {
			approval := *ev.Approval
			approval.Confirm = c.confirm(approval.Confirm)
			ev.Approval = &approval
		}
	case "ui":
		if ev.Element != nil {
			element := c.element(*ev.Element)
			ev.Element = &element
		}
	}
}

func (c *catalog) confirm(in agent.Confirm) agent.Confirm {
	in.Title = c.text(in.Title)
	in.Rows = c.rows(in.Rows)
	return in
}

func (c *catalog) rows(in []agent.Row) []agent.Row {
	if in == nil {
		return nil
	}
	out := make([]agent.Row, len(in))
	for i, row := range in {
		out[i] = agent.Row{Label: c.text(row.Label), Value: c.value(row.Value)}
	}
	return out
}

// element translates tool-made elements. Choices and forms come from the
// model (ask_user), so they stay as written.
func (c *catalog) element(e agent.Element) agent.Element {
	switch e.Type {
	case "choices", "form":
		return e
	}
	e.Title = c.text(e.Title)
	e.Note = c.text(e.Note)
	e.Facts = c.rows(e.Facts)
	if e.Stats != nil {
		stats := make([]agent.Stat, len(e.Stats))
		for i, stat := range e.Stats {
			stats[i] = agent.Stat{Label: c.text(stat.Label), Value: c.value(stat.Value), Hint: c.text(stat.Hint)}
		}
		e.Stats = stats
	}
	if e.Columns != nil {
		columns := make([]string, len(e.Columns))
		for i, column := range e.Columns {
			columns[i] = c.text(column)
		}
		e.Columns = columns
	}
	if e.Rows != nil {
		rows := make([][]string, len(e.Rows))
		for i, row := range e.Rows {
			cells := make([]string, len(row))
			for j, cell := range row {
				cells[j] = c.value(cell)
			}
			rows[i] = cells
		}
		e.Rows = rows
	}
	if e.Series != nil {
		series := make([]agent.Series, len(e.Series))
		for i, s := range e.Series {
			series[i] = agent.Series{Name: c.text(s.Name), Values: s.Values}
		}
		e.Series = series
	}
	return e
}
