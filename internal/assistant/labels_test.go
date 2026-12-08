package assistant

import (
	"sort"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools"
)

// TestLocalizeLabels translates tool labels and leaves the model's words and
// the user's data alone.
func TestLocalizeLabels(t *testing.T) {
	choices := agent.Element{Type: "choices", Title: "Name", Options: []agent.Option{{Value: "Free", Label: "Free"}}}
	table := agent.Element{Type: "table", Title: "Keys", Columns: []string{"Name", "Models", "Status"},
		Rows: [][]string{{"Free", "free + plan", "active"}, {"Cursor", "paid", "revoked"}}}
	in := view{Events: []Event{
		{Event: agent.Event{Type: "message", Text: "Deleted Cursor"}},
		{Event: agent.Event{Type: "tool.end", Label: "Deleting a key", Summary: "Deleted Cursor"}},
		{Event: agent.Event{Type: "tool.end", Label: "Reading your keys", Summary: "3 keys"}},
		{Event: agent.Event{Type: "tool.end", Label: "Removing a partner", Summary: "Removed Ana from Home"}},
		{Event: agent.Event{Type: "ui", Element: &table}},
		{Event: agent.Event{Type: "ui", Element: &choices}},
		{Event: agent.Event{Type: "approval", Approval: &agent.Approval{ID: "a", Confirm: agent.Confirm{
			Title: "Revoke key Cursor", Rows: []agent.Row{{Label: "Budget period", Value: "monthly"}, {Label: "Free models", Value: "on"}}}}}},
	}}
	out := localize("de", in)
	checks := []struct{ got, want string }{
		{out.Events[0].Text, "Deleted Cursor"},
		{out.Events[1].Label, "Key löschen"},
		{out.Events[1].Summary, "Cursor gelöscht"},
		{out.Events[2].Summary, "3 Keys"},
		{out.Events[3].Summary, "Ana aus Home entfernt"},
		{out.Events[4].Element.Columns[1], "Modelle"},
		{out.Events[4].Element.Rows[0][0], "Free"},
		{out.Events[4].Element.Rows[0][1], "kostenlos + Abo"},
		{out.Events[4].Element.Rows[1][2], "widerrufen"},
		{out.Events[5].Element.Options[0].Label, "Free"},
		{out.Events[5].Element.Title, "Name"},
		{out.Events[6].Approval.Title, "Key Cursor widerrufen"},
		{out.Events[6].Approval.Rows[0].Label, "Budget-Zeitraum"},
		{out.Events[6].Approval.Rows[0].Value, "monatlich"},
		{out.Events[6].Approval.Rows[1].Value, "an"},
	}
	for i, check := range checks {
		if check.got != check.want {
			t.Errorf("check %d: got %q, want %q", i, check.got, check.want)
		}
	}
	if table.Columns[1] != "Models" || in.Events[1].Label != "Deleting a key" {
		t.Fatal("localize changed the stored events")
	}
	if got := localize("en", in); got.Events[1].Label != "Deleting a key" {
		t.Fatalf("English changed: %q", got.Events[1].Label)
	}
}

// TestGermanCoversTools makes sure every step label, approval title and
// setting label of the tools has a German entry.
func TestGermanCoversTools(t *testing.T) {
	de := catalogs["de"]
	registry := agent.NewRegistry()
	tools.Register(registry)
	var missing []string
	need := func(s string) {
		if s != "" && !de.known(s) {
			missing = append(missing, s)
		}
	}
	for _, tool := range registry.Tools() {
		need(tool.Label)
		if tool.Confirm == nil {
			continue
		}
		args := map[string]any{}
		props, _ := tool.Params["properties"].(map[string]any)
		for name := range props {
			args[name] = "x"
		}
		confirm := tool.Confirm(args)
		need(confirm.Title)
		for _, row := range confirm.Rows {
			need(row.Label)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Fatalf("no German label for: %q", missing)
	}
}

// known reports whether the catalog has an entry for s.
func (c *catalog) known(s string) bool {
	if _, ok := c.exact[s]; ok {
		return true
	}
	for _, t := range c.templates {
		if t.match.MatchString(s) {
			return true
		}
	}
	return false
}
