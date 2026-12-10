// Package privacy is the assistant's privacy shield and compression tools:
// read and change the processing settings, show what they saved, and preview
// what a text looks like after them.
package privacy

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "privacy"

const route = "/api/v1/processing"

// categories are the shield's detectors (processing/shield/data/categories.json).
var categories = []string{"email", "phone", "person", "address", "birthdate", "iban", "card", "crypto",
	"id", "ip", "location", "vehicle", "secret", "custom", "organization"}

var modesSchema = map[string]any{
	"type": "object",
	"description": "Per category: off (send as is), restore (replace with a placeholder, put the real value back in the answer) " +
		"or hide (replace for good). Categories: " + strings.Join(categories, ", ") + ". Only list the ones to change.",
}

var enginesSchema = map[string]any{
	"type": "object",
	"description": "Turn single compression steps on/off, e.g. {\"jsonTables\":false}. Steps: whitespace, jsonMinify, dedupe (lossless); " +
		"repeatedLines, jsonTables, trimToolOutput (balanced); maskOldToolOutput, condenseHistory, tokenTarget (aggressive).",
}

// settings are every processing setting, flattened for the model.
var settings = kit.Fields{
	kit.F("privacyEnabled", "Privacy shield", kit.Boolean("Replace personal data in prompts before they reach a provider.")),
	kit.F("modes", "Categories", modesSchema),
	kit.F("customTerms", "Always hide", kit.Strings("Words or names (2-200 chars) always treated as private; the full list replaces the old one.")),
	kit.F("allowTerms", "Never hide", kit.Strings("Words the shield must leave alone; the full list replaces the old one.")),
	kit.F("aiDetection", "AI detection", kit.Boolean("Also use the local AI model to find names and organisations (more memory).")),
	kit.F("compressionLevel", "Compression", kit.Enum("off; lossless (no information lost); balanced; aggressive (drops old tool output, condenses history).", "off", "lossless", "balanced", "aggressive")),
	kit.F("engines", "Compression steps", enginesSchema),
	kit.F("minTokens", "Compress above (tokens)", kit.Integer("Lossy steps start only above this request size (0-1000000, default 2000).")),
	kit.F("targetTokens", "Token target", kit.Integer("Aggressive only: squeeze requests to about this many tokens (500-2000000); null for none.")),
	kit.F("keepRecent", "Keep recent turns", kit.Integer("Latest messages never condensed (1-50, default 6).")),
}

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "privacy shield (hide personal data from providers) and prompt compression (save tokens): settings, savings, preview",
		Keywords: []string{"privacy", "private", "personal data", "redact", "compress", "datenschutz", "komprim", "pii", "gdpr", "dsgvo"},
	})
	r.Add(
		agent.Tool{
			Name: "get_privacy_settings", Topic: Topic, Label: "Reading privacy settings",
			Description: "Show the privacy shield and compression settings.",
			Params:      kit.Params(nil),
			Run:         get,
		},
		agent.Tool{
			Name: "update_privacy_settings", Topic: Topic, Label: "Changing privacy settings", Write: true,
			Description: "Change privacy shield or compression settings. Send only what changes.",
			Params:      settings.Params(),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change privacy & compression", Rows: rows(args)}
			},
			Run: update,
		},
		agent.Tool{
			Name: "privacy_stats", Topic: Topic, Label: "Reading savings",
			Description: "What the shield and compression did in the last 30 days.",
			Params:      kit.Params(nil),
			Run:         stats,
		},
		agent.Tool{
			Name: "preview_privacy", Topic: Topic, Label: "Previewing",
			Description: "Show what a sample text looks like after the shield and compression, with the current settings.",
			Params:      kit.Params(map[string]any{"text": kit.String("Sample prompt text.")}, "text"),
			Run:         preview,
		},
	)
}

func current(ctx context.Context) (map[string]any, error) {
	body, err := kit.Get(ctx, route+"/settings", nil)
	if err != nil {
		return nil, err
	}
	return kit.Obj(kit.Obj(body)["settings"]), nil
}

// brief flattens the stored settings the way the tool takes them.
func brief(s map[string]any) map[string]any {
	p, c := kit.Obj(s["privacy"]), kit.Obj(s["compression"])
	return map[string]any{
		"privacyEnabled":   kit.Bool(p, "enabled"),
		"modes":            p["modes"],
		"customTerms":      kit.Strs(p, "customTerms"),
		"allowTerms":       kit.Strs(p, "allowTerms"),
		"aiDetection":      kit.Bool(kit.Obj(p["ai"]), "enabled"),
		"compressionLevel": kit.Str(c, "level"),
		"engines":          c["engines"],
		"minTokens":        c["minTokens"],
		"targetTokens":     c["targetTokens"],
		"keepRecent":       c["keepRecent"],
	}
}

func facts(flat map[string]any) []agent.Row {
	hidden := []string{}
	for category, mode := range kit.Obj(flat["modes"]) {
		if mode != "off" {
			hidden = append(hidden, category+" ("+fmt.Sprint(mode)+")")
		}
	}
	sort.Strings(hidden)
	return []agent.Row{
		{Label: "Privacy shield", Value: kit.Show(flat["privacyEnabled"])},
		{Label: "Protected", Value: kit.Or(strings.Join(hidden, ", "), "none")},
		{Label: "AI detection", Value: kit.Show(flat["aiDetection"])},
		{Label: "Compression", Value: kit.Show(flat["compressionLevel"])},
	}
}

func get(ctx context.Context, _ map[string]any) (agent.Result, error) {
	s, err := current(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	flat := brief(s)
	return agent.Result{
		Data:    flat,
		Summary: "Shield " + kit.Show(flat["privacyEnabled"]) + ", compression " + kit.Show(flat["compressionLevel"]),
		UI:      []agent.Element{agent.FactsUI("Privacy & compression", facts(flat)...), agent.LinkUI("Open privacy settings", "processing")},
	}, nil
}

// rows are the approval lines; modes read as "email: hide".
func rows(args map[string]any) []agent.Row {
	out := settings.Rows(args)
	for i := range out {
		if out[i].Label == "Categories" || out[i].Label == "Compression steps" {
			out[i].Value = pairs(kit.Obj(args[settingByLabel(out[i].Label)]))
		}
	}
	return out
}

func settingByLabel(label string) string {
	for _, f := range settings {
		if f.Label == label {
			return f.Name
		}
	}
	return ""
}

func pairs(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+kit.Show(m[k]))
	}
	return kit.Or(strings.Join(parts, ", "), "none")
}

// merge applies the changed fields to the stored settings; PUT takes them whole.
func merge(s, args map[string]any) map[string]any {
	p, c := kit.Obj(s["privacy"]), kit.Obj(s["compression"])
	if len(p) == 0 {
		p = map[string]any{}
	}
	if len(c) == 0 {
		c = map[string]any{}
	}
	if v, ok := args["privacyEnabled"]; ok && v != nil {
		p["enabled"] = v
	}
	if v, ok := args["modes"].(map[string]any); ok {
		modes := kit.Obj(p["modes"])
		if len(modes) == 0 {
			modes = map[string]any{}
		}
		for k, mode := range v {
			modes[k] = strings.ToLower(fmt.Sprint(mode))
		}
		p["modes"] = modes
	}
	for _, name := range []string{"customTerms", "allowTerms"} {
		if v, ok := args[name]; ok {
			if v == nil {
				v = []any{}
			}
			p[name] = v
		}
	}
	if v, ok := args["aiDetection"]; ok && v != nil {
		p["ai"] = map[string]any{"enabled": v}
	}
	if v, ok := args["compressionLevel"]; ok && v != nil {
		c["level"] = v
	}
	if v, ok := args["engines"].(map[string]any); ok {
		engines := kit.Obj(c["engines"])
		if len(engines) == 0 {
			engines = map[string]any{}
		}
		for k, on := range v {
			engines[k] = on
		}
		c["engines"] = engines
	}
	for _, name := range []string{"minTokens", "keepRecent"} {
		if v, ok := args[name]; ok && v != nil {
			c[name] = v
		}
	}
	if v, ok := args["targetTokens"]; ok {
		c["targetTokens"] = v
	}
	return map[string]any{"privacy": p, "compression": c}
}

func update(ctx context.Context, args map[string]any) (agent.Result, error) {
	s, err := current(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPut, route+"/settings", merge(s, args))
	if err != nil {
		return agent.Result{}, err
	}
	flat := brief(kit.Obj(kit.Obj(body)["settings"]))
	return agent.Result{
		Data:    flat,
		Summary: "Settings saved",
		UI:      []agent.Element{agent.FactsUI("Privacy & compression", facts(flat)...)},
	}, nil
}

func stats(ctx context.Context, _ map[string]any) (agent.Result, error) {
	body, err := kit.Get(ctx, route+"/stats", nil)
	if err != nil {
		return agent.Result{}, err
	}
	s := kit.Obj(body)
	return agent.Result{
		Data:    s,
		Summary: kit.Count(kit.Num(s, "savedTokens")) + " tokens saved",
		UI: []agent.Element{agent.StatsUI("Last 30 days",
			agent.Stat{Label: "Requests", Value: kit.Count(kit.Num(s, "requests"))},
			agent.Stat{Label: "Protected", Value: kit.Count(kit.Num(s, "protectedRequests")), Hint: kit.Count(kit.Num(s, "redacted")) + " items hidden"},
			agent.Stat{Label: "Compressed", Value: kit.Count(kit.Num(s, "compressedRequests"))},
			agent.Stat{Label: "Tokens saved", Value: kit.Count(kit.Num(s, "savedTokens"))},
		)},
	}, nil
}

func preview(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPost, route+"/preview", map[string]any{"text": kit.Str(args, "text")})
	if err != nil {
		return agent.Result{}, err
	}
	result := kit.Obj(body)
	var sent []string
	for _, message := range kit.Objs(result["messages"]) {
		if text, ok := message["content"].(string); ok {
			sent = append(sent, text)
		}
	}
	var found []string
	for _, finding := range kit.Objs(result["findings"]) {
		found = append(found, kit.Str(finding, "token")+" = "+kit.Str(finding, "category"))
	}
	compression := kit.Obj(kit.Obj(result["stats"])["compression"])
	out := strings.Join(sent, "\n")
	rows := []agent.Row{
		{Label: "Sent to the provider", Value: out},
		{Label: "Hidden", Value: kit.Or(strings.Join(found, ", "), "nothing")},
		{Label: "Tokens", Value: kit.Count(kit.Num(compression, "beforeTokens")) + " → " + kit.Count(kit.Num(compression, "afterTokens"))},
	}
	return agent.Result{
		Data:    map[string]any{"sent": out, "hidden": found, "savedTokens": kit.Num(compression, "savedTokens")},
		Summary: fmt.Sprintf("%d hidden", len(found)),
		UI:      []agent.Element{agent.FactsUI("Preview", rows...)},
	}, nil
}
