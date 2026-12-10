package routing

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// groupFields are every routing-group setting, as POST and PUT
// /api/v1/routing/groups take them.
var groupFields = kit.Fields{
	kit.F("name", "Name", kit.String("Lowercase letters, digits, - and _ (max 80), e.g. 'coding'. Keys and requests use it as the model name.")),
	kit.F("accounts", "Accounts", kit.Strings("Provider accounts (id or label) whose models are in the group.")),
	kit.F("models", "Models", kit.Strings("Model ids or patterns in the group, e.g. groq/* or */llama-3.3-70b*.")),
	kit.F("profile", "Routing style", kit.String("Style auto uses inside the group: balanced, fast, smart or a custom style id; null for the key's style.")),
	kit.F("minIntelligence", "Min intelligence", kit.Number("0-1: skip models weaker than this (0.7 = strong models only); null for no minimum.")),
	kit.F("fallback", "Fallback group", kit.String("Group to try when none of this group's models can answer; null for none.")),
	kit.F("subagentGroup", "Sub-agent group", kit.String("Group that sub-agent requests of this group use instead; null for none.")),
	kit.F("preferredAccount", "Preferred account", kit.String("Account (id or label) tried first when it can answer; null for none.")),
	kit.F("alwaysTryPreferred", "Always try preferred", kit.Boolean("Try the preferred account first even while it cools down after errors.")),
	kit.F("allowOutside", "Allow outside models", kit.Boolean("When nothing in the group can answer, allow any other model the key may use.")),
	kit.F("allowMetered", "Allow metered", kit.Boolean("Allow pay-per-use models in the group.")),
}

var groupRef = kit.F("group", "Group", kit.String("The group's name or id."))

// groupBody are the fields PUT replaces as a whole.
var groupBody = []string{"name", "accounts", "models", "profile", "minIntelligence", "fallback",
	"subagentGroup", "preferredAccount", "alwaysTryPreferred", "allowOutside", "allowMetered"}

func registerGroups(r *agent.Registry) {
	r.Add(
		agent.Tool{
			Name: "list_routing_groups", Topic: Topic, Label: "Reading routing groups",
			Description: "List the user's routing groups with their accounts, models, style, fallback and plan usage.",
			Params:      kit.Params(nil),
			Run:         listGroups,
		},
		agent.Tool{
			Name: "list_routing_options", Topic: Topic, Label: "Reading accounts and styles",
			Description: "The provider accounts and routing styles a group can use. Call before proposing a group.",
			Params:      kit.Params(nil),
			Run:         options,
		},
		agent.Tool{
			Name: "create_routing_group", Topic: Topic, Label: "Creating a routing group", Write: true,
			Description: "Create a routing group. Needs a name and at least one account or model pattern. A key then uses it via its routingGroup, or a request asks for it as the model.",
			Params:      groupFields.Params("name"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Create routing group", Rows: groupFields.Rows(args)}
			},
			Run: createGroup,
		},
		agent.Tool{
			Name: "update_routing_group", Topic: Topic, Label: "Changing a routing group", Write: true,
			Description: "Change a routing group. Send only what changes; accounts and models replace the whole list; null clears a setting.",
			Params:      groupFields.With(groupRef).Params("group"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change group " + kit.Show(args["group"]), Rows: groupFields.Rows(args)}
			},
			Run: updateGroup,
		},
		agent.Tool{
			Name: "delete_routing_group", Topic: Topic, Label: "Deleting a routing group", Write: true,
			Description: "Delete a routing group.",
			Params:      kit.Fields{groupRef}.Params("group"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Delete group " + kit.Show(args["group"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "Keys and requests that name this group stop working. This cannot be undone."}}}
			},
			Run: deleteGroup,
		},
	)
}

func groups(ctx context.Context) ([]map[string]any, error) {
	body, err := kit.Get(ctx, groupsRoute, nil)
	if err != nil {
		return nil, err
	}
	return kit.Objs(kit.Obj(body)["groups"]), nil
}

// findGroup resolves a routing group by id or name.
func findGroup(ctx context.Context, ref string) (map[string]any, error) {
	list, err := groups(ctx)
	if err != nil {
		return nil, err
	}
	return kit.Lookup{What: "routing group", List: "list_routing_groups"}.Find(list, ref)
}

// briefGroup is what the model reads about a group.
func briefGroup(group map[string]any) map[string]any {
	out := kit.Clean(kit.Pick(group, groupBody...))
	out["id"] = kit.Str(group, "id")
	var plans []map[string]any
	for _, plan := range kit.Objs(group["plans"]) {
		item := map[string]any{"account": kit.Str(plan, "name")}
		if plan["usedShare"] != nil {
			item["used"] = kit.Pct(kit.Num(plan, "usedShare"))
		}
		plans = append(plans, item)
	}
	if len(plans) > 0 {
		out["plans"] = plans
	}
	return out
}

func listGroups(ctx context.Context, _ map[string]any) (agent.Result, error) {
	list, err := groups(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := make([]map[string]any, 0, len(list))
	rows := make([][]string, 0, len(list))
	for _, group := range list {
		data = append(data, briefGroup(group))
		scope := []string{}
		if n := len(kit.List(group["accounts"])); n > 0 {
			scope = append(scope, fmt.Sprintf("%d accounts", n))
		}
		if models := kit.Strs(group, "models"); len(models) > 0 {
			scope = append(scope, strings.Join(models, ", "))
		}
		rows = append(rows, []string{kit.Str(group, "name"), strings.Join(scope, "; "),
			kit.Or(kit.Str(group, "profile"), "key's style"), kit.Or(kit.Str(group, "fallback"), "—")})
	}
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d groups", len(list))}
	if len(rows) > 0 {
		result.UI = []agent.Element{agent.TableUI("Routing groups", []string{"Name", "Contains", "Style", "Fallback"}, rows)}
	}
	return result, nil
}

func options(ctx context.Context, _ map[string]any) (agent.Result, error) {
	data := map[string]any{}
	count := 0
	body, err := kit.Get(ctx, accountsRoute, nil)
	switch {
	case err == nil:
		var accounts []map[string]any
		for _, account := range kit.Objs(kit.Obj(body)["accounts"]) {
			accounts = append(accounts, kit.Clean(map[string]any{
				"id":       kit.Str(account, "id"),
				"label":    kit.Str(account, "label"),
				"provider": kit.Or(kit.Str(account, "providerName"), kit.Str(account, "providerLabel")),
				"billing":  account["billingMode"],
				"enabled":  kit.Bool(account, "enabled"),
				"status":   kit.Str(account, "status"),
			}))
		}
		data["accounts"] = accounts
		count = len(accounts)
	case kit.IsStatus(err, http.StatusForbidden):
		data["accounts"] = "not visible with this user's rights"
	default:
		return agent.Result{}, err
	}
	list, err := styles(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	var names []map[string]any
	for _, style := range list {
		names = append(names, map[string]any{"id": kit.Str(style, "id"), "name": kit.Str(style, "name")})
	}
	data["styles"] = names
	data["modelPatterns"] = "provider/model ids; * matches anything, e.g. groq/* or */*llama*"
	return agent.Result{Data: data, Summary: fmt.Sprintf("%d accounts", count)}, nil
}

// groupInput resolves account labels in args to ids.
func groupInput(ctx context.Context, args map[string]any) (map[string]any, error) {
	body := kit.Pick(args, groupBody...)
	if _, ok := body["accounts"]; ok {
		ids, err := accountIDs(ctx, kit.Strs(body, "accounts"))
		if err != nil {
			return nil, err
		}
		body["accounts"] = ids
	}
	if ref, ok := body["preferredAccount"].(string); ok && ref != "" {
		ids, err := accountIDs(ctx, []string{ref})
		if err != nil {
			return nil, err
		}
		body["preferredAccount"] = ids[0]
	}
	return body, nil
}

func createGroup(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := groupInput(ctx, args)
	if err != nil {
		return agent.Result{}, err
	}
	for _, list := range []string{"accounts", "models"} {
		if body[list] == nil {
			body[list] = []string{}
		}
	}
	return saveGroup(ctx, http.MethodPost, groupsRoute, body, args)
}

func updateGroup(ctx context.Context, args map[string]any) (agent.Result, error) {
	group, err := findGroup(ctx, kit.Str(args, "group"))
	if err != nil {
		return agent.Result{}, err
	}
	changes, err := groupInput(ctx, args)
	if err != nil {
		return agent.Result{}, err
	}
	// PUT replaces the group, so start from what it is now.
	body := kit.Pick(group, groupBody...)
	for name, value := range changes {
		body[name] = value
	}
	return saveGroup(ctx, http.MethodPut, kit.Path(groupsRoute, kit.Str(group, "id")), body, args)
}

func saveGroup(ctx context.Context, method, path string, body, args map[string]any) (agent.Result, error) {
	answer, err := kit.Call(ctx, method, path, body)
	if err != nil {
		return agent.Result{}, err
	}
	group := kit.Obj(kit.Obj(answer)["group"])
	name := kit.Str(group, "name")
	return agent.Result{
		Data: map[string]any{
			"group": briefGroup(group),
			"use":   "Set a key's routingGroup to '" + name + "', or send model '" + name + "' in a request.",
		},
		Summary: name,
		UI: []agent.Element{
			agent.FactsUI(name, groupFields.Rows(args)...),
			agent.LinkUI("Open routing groups", "groups"),
		},
	}, nil
}

func deleteGroup(ctx context.Context, args map[string]any) (agent.Result, error) {
	group, err := findGroup(ctx, kit.Str(args, "group"))
	if err != nil {
		return agent.Result{}, err
	}
	if _, err := kit.Call(ctx, http.MethodDelete, kit.Path(groupsRoute, kit.Str(group, "id")), nil); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: map[string]any{"done": true}, Summary: "Deleted " + kit.Str(group, "name")}, nil
}
