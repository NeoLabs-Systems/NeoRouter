package help

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
)

func TestSearchFindsTheRightSectionFirst(t *testing.T) {
	cases := []struct{ query, want string }{
		{"how do I use this with cursor", "Use with Cursor"},
		{"what is auto:smart", "auto:smart, auto:fast and auto:balanced"},
		{"Datenschutz", "Privacy shield (hide personal data)"},
		{"budget per key", "Budget per key (spending limit)"},
		{"base url", "Base URL and address"},
		{"always try the preferred connection first", "Routing group options"},
		{"share with friends", "Pools (sharing with friends)"},
		{"Kostenlose Anbieter", "Free providers worth adding"},
		{"compress prompts", "Prompt compression"},
		{"invite someone to my team", "Teams (let others help manage)"},
		{"NO_MODEL_AVAILABLE", "No model available or only free models busy"},
	}
	for _, c := range cases {
		got := Search(c.query, 3)
		if len(got) == 0 || got[0].Title != c.want {
			var titles []string
			for _, section := range got {
				titles = append(titles, section.Title)
			}
			t.Errorf("%q: got %q, want %q first", c.query, titles, c.want)
		}
	}
}

func TestKnowledgeIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, section := range base.sections {
		if section.Text == "" {
			t.Errorf("%q has no text", section.Title)
		}
		if seen[section.Title] {
			t.Errorf("%q twice", section.Title)
		}
		seen[section.Title] = true
	}
	if len(base.sections) < 40 {
		t.Fatalf("only %d sections", len(base.sections))
	}
}

func TestToolOffersTopicsWhenNothingMatches(t *testing.T) {
	r := agent.NewRegistry()
	Register(r)
	tool, ok := r.Tool("search_help")
	if !ok || tool.Topic != "" || tool.Write {
		t.Fatalf("tool = %+v", tool)
	}
	result, err := tool.Run(context.Background(), map[string]any{"query": "zzzqqq"})
	if err != nil {
		t.Fatal(err)
	}
	data := result.Data.(map[string]any)
	if topics, _ := data["topics"].([]string); len(topics) != len(base.sections) {
		t.Fatalf("topics = %v", data["topics"])
	}
	result, _ = tool.Run(context.Background(), map[string]any{"query": "cursor"})
	if !strings.Contains(result.Summary, "Cursor") {
		t.Fatalf("summary = %q", result.Summary)
	}
}
