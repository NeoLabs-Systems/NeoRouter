// Package routing is the assistant's routing tools: routing groups, routing
// styles (weights and limits for "auto"), usage smoothing, and a preview of
// what auto would pick.
package routing

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "routing"

const (
	groupsRoute    = "/api/v1/routing/groups"
	stylesRoute    = "/api/v1/routing/profiles"
	smoothingRoute = "/api/v1/routing/smoothing"
	previewRoute   = "/api/v1/routing/preview"
	accountsRoute  = "/api/v1/providers/accounts"
)

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "routing groups (which accounts/models a key may use, fallbacks), routing styles (what auto optimises for), smoothing, preview of what auto picks",
		Keywords: []string{"routing", "route", "group", "gruppe", "style", "profile", "profil", "fallback", "smoothing", "auto"},
	})
	registerGroups(r)
	registerStyles(r)
	r.Add(
		agent.Tool{
			Name: "get_smoothing", Topic: Topic, Label: "Reading smoothing",
			Description: "Whether usage smoothing is on and whether there is enough history for it. Smoothing spreads usage of limited plans and free tiers over time.",
			Params:      kit.Params(nil),
			Run:         getSmoothing,
		},
		agent.Tool{
			Name: "set_smoothing", Topic: Topic, Label: "Changing smoothing", Write: true,
			Description: "Turn usage smoothing on or off.",
			Params:      smoothingFields.Params("enabled"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Usage smoothing", Rows: smoothingFields.Rows(args)}
			},
			Run: setSmoothing,
		},
		agent.Tool{
			Name: "preview_route", Topic: Topic, Label: "Previewing the route",
			Description: "Show which model auto would pick right now for a request, and the next candidates. Sends nothing to any provider.",
			Params:      previewFields.Params(),
			Run:         preview,
		},
	)
}

var smoothingFields = kit.Fields{
	kit.F("enabled", "Smoothing", kit.Boolean("On or off.")),
}

var previewFields = kit.Fields{
	kit.F("model", "Model", kit.String("What the request asks for: auto, auto:<style>, a group name or a model id. Default auto.")),
	kit.F("profile", "Style", kit.String("Routing style for plain auto: balanced, fast, smart or a custom style id. Default balanced.")),
	kit.F("mode", "Models", kit.Enum("Which models a key may use.", "free_only", "paid", "both")),
	kit.F("prompt", "Prompt", kit.String("Sample prompt; its difficulty changes the pick. Default 'Hello'.")),
	kit.F("tools", "Needs tools", kit.Boolean("The request uses tool calling.")),
	kit.F("vision", "Needs vision", kit.Boolean("The request has an image.")),
	kit.F("workload", "Workload", kit.Enum("subagent: route as a sub-agent request.", "subagent")),
}

func getSmoothing(ctx context.Context, _ map[string]any) (agent.Result, error) {
	body, err := kit.Get(ctx, smoothingRoute, nil)
	if err != nil {
		return agent.Result{}, err
	}
	return smoothingResult(kit.Obj(body)), nil
}

func setSmoothing(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPut, smoothingRoute, map[string]any{"enabled": kit.Bool(args, "enabled")})
	if err != nil {
		return agent.Result{}, err
	}
	return smoothingResult(kit.Obj(body)), nil
}

func smoothingResult(status map[string]any) agent.Result {
	ready := kit.Obj(status["readiness"])
	state := "off"
	switch {
	case kit.Bool(status, "active"):
		state = "on and active"
	case kit.Bool(status, "enabled"):
		state = "on, waiting for enough history"
	}
	return agent.Result{
		Data:    status,
		Summary: "Smoothing " + state,
		UI: []agent.Element{agent.StatsUI("Usage smoothing",
			agent.Stat{Label: "State", Value: state},
			agent.Stat{Label: "Days of history", Value: kit.Count(kit.Num(ready, "days"))},
			agent.Stat{Label: "Requests", Value: kit.Count(kit.Num(ready, "requests"))},
		)},
	}
}

func preview(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPost, previewRoute, kit.Pick(args, previewFields.Names()...))
	if err != nil {
		return agent.Result{}, err
	}
	result := kit.Obj(body)
	selection := kit.Obj(result["selection"])
	var candidates []map[string]any
	var rows [][]string
	for _, candidate := range kit.Objs(result["candidates"]) {
		kind := "paid"
		switch {
		case kit.Bool(candidate, "isFree"):
			kind = "free"
		case kit.Bool(candidate, "isPlan"):
			kind = "plan"
		}
		item := map[string]any{"model": kit.Str(candidate, "id"), "kind": kind}
		status := "ok"
		if reason := kit.Str(candidate, "rejected"); reason != "" {
			item["rejected"] = reason
			status = reason
		}
		if len(candidates) < 8 {
			candidates = append(candidates, item)
			rows = append(rows, []string{kit.Str(candidate, "id"), kind, status})
		}
	}
	data := map[string]any{"pick": kit.Str(selection, "model"), "candidates": candidates}
	if group := kit.Str(result, "group"); group != "" {
		data["group"] = group
	}
	if style := kit.Obj(result["profile"]); len(style) > 0 {
		data["style"] = kit.Str(style, "name")
	}
	pick := kit.Or(kit.Str(selection, "model"), "nothing available")
	out := agent.Result{Data: data, Summary: "Auto picks " + pick}
	if len(rows) > 0 {
		out.UI = []agent.Element{agent.TableUI("Auto would try", []string{"Model", "Kind", "Status"}, rows)}
	}
	return out, nil
}

// accountIDs resolves accounts given by id or label to ids. Values it cannot
// match pass through, so the API reports them.
func accountIDs(ctx context.Context, refs []string) ([]string, error) {
	if len(refs) == 0 {
		return refs, nil
	}
	body, err := kit.Get(ctx, accountsRoute, nil)
	if err != nil {
		if kit.IsStatus(err, http.StatusForbidden) {
			return refs, nil
		}
		return nil, err
	}
	accounts := kit.Objs(kit.Obj(body)["accounts"])
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		id := ref
		var byLabel []string
		for _, account := range accounts {
			if kit.Str(account, "id") == ref {
				byLabel = []string{ref}
				break
			}
			if strings.EqualFold(kit.Str(account, "label"), ref) {
				byLabel = append(byLabel, kit.Str(account, "id"))
			}
		}
		switch len(byLabel) {
		case 1:
			id = byLabel[0]
		case 0:
		default:
			return nil, fmt.Errorf("%d accounts are labelled %q; use ids from list_routing_options", len(byLabel), ref)
		}
		out = append(out, id)
	}
	return out, nil
}
