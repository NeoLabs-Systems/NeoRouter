// Package keys is the assistant's router-key tools: list, create, change,
// revoke and delete keys with every setting the keys page has.
package keys

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "keys"

const route = "/api/v1/keys"

// settings are every key setting, as POST and PATCH /api/v1/keys take them.
var settings = kit.Fields{
	kit.F("name", "Name", kit.String("What the key is for, e.g. 'Cursor' or 'Home Assistant'.")),
	kit.F("allowFree", "Free models", kit.Boolean("Allow free models (default on).")),
	kit.F("allowPlan", "Plan models", kit.Boolean("Allow models included in a prepaid plan the user connected (default on).")),
	kit.F("allowPaid", "Paid models", kit.Boolean("Allow pay-per-use models that cost money (default on).")),
	kit.F("budgetUsd", "Budget (USD)", kit.Number("Spending cap in US dollars; null removes it.")),
	kit.F("budgetPeriod", "Budget period", kit.Enum("When the budget resets.", "total", "monthly", "daily")),
	kit.F("tokenLimit", "Token limit", kit.Integer("Cap on tokens; null removes it.")),
	kit.F("tokenPeriod", "Token period", kit.Enum("When the token limit resets.", "total", "monthly", "daily")),
	kit.F("rpmLimit", "Requests per minute", kit.Integer("Rate limit; null removes it.")),
	kit.F("concurrentLimit", "Parallel requests", kit.Integer("How many requests may run at once; null removes it.")),
	kit.F("maxPricePerMillion", "Max price per 1M tokens", kit.Number("Never use models dearer than this (USD per million tokens); null removes it.")),
	kit.F("minPrivacyScore", "Min privacy score", kit.Integer("0-10: only use models whose provider scores at least this for privacy; null removes it.")),
	kit.F("minCensorship", "Lowest censorship level", kit.Enum("Only use models at least this open (strict < standard < relaxed < uncensored); null removes it.", "strict", "standard", "relaxed", "uncensored")),
	kit.F("maxCensorship", "Highest censorship level", kit.Enum("Only use models at most this open, e.g. standard for a shared family key; null removes it.", "strict", "standard", "relaxed", "uncensored")),
	kit.F("poolAccess", "Pools", kit.Enum("pool (default): also models shared through the user's pools; own: only the user's own providers.", "own", "pool")),
	kit.F("priority", "Priority", kit.Enum("Queue priority when providers are busy.", "low", "normal", "high")),
	kit.F("allowedModels", "Allowed models", kit.Strings("Only these model ids (e.g. groq/llama-3.3-70b); empty list allows all.")),
	kit.F("routingGroup", "Routing group", kit.String("Name of a routing group every request of this key uses; null removes it.")),
	kit.F("profile", "Routing style", kit.String("What 'auto' optimises for: balanced, fast, smart, or a custom style's id.")),
	kit.F("allowSandboxes", "Cloud sandboxes", kit.Boolean("Let the key start cloud sandboxes and run commands in them (default off). Needs the Sandboxes extension.")),
	kit.F("expiresAt", "Expires", kit.String("ISO date-time the key stops working; null for never.")),
	kit.F("access", "Extension access", map[string]any{
		"type": "object",
		"description": `Rights on extensions, by extension id; null for one removes it, extensions left out keep theirs. Only extensions the user turned on accept access. ` +
			`Email: {"mail":{"mode":"all","permissions":["read","send"]}} or {"mail":{"mode":"selected","mailboxes":[{"id":"...","permissions":["read"]}]}}.`,
	}),
}

// keyRef finds a key by id, name or prefix.
var keyRef = kit.F("key", "Key", kit.String("The key's id, name or prefix (nrt_…)."))

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "router API keys: list, create, change limits/models/routing, revoke, delete",
		Keywords: []string{"api key", "key", "schlüssel", "token", "budget", "limit"},
	})
	r.Add(
		agent.Tool{
			Name: "list_keys", Topic: Topic, Label: "Reading your keys",
			Description: "List the user's router keys with their limits, spend and routing.",
			Params:      kit.Params(nil),
			Run:         list,
		},
		agent.Tool{
			Name: "create_key", Topic: Topic, Label: "Creating a key", Write: true,
			Description: "Create a router key. Only name is required; leave other settings out to keep defaults.",
			Params:      settings.Params("name"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Create key", Rows: settings.Rows(args)}
			},
			Run: create,
		},
		agent.Tool{
			Name: "update_key", Topic: Topic, Label: "Changing a key", Write: true,
			Description: "Change settings of a key. Send only the settings to change; null clears a limit.",
			Params:      settings.With(keyRef).Params("key"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change key " + kit.Show(args["key"]), Rows: settings.Rows(args)}
			},
			Run: update,
		},
		agent.Tool{
			Name: "revoke_key", Topic: Topic, Label: "Revoking a key", Write: true,
			Description: "Revoke a key: it stops working at once but stays listed. Cannot be undone.",
			Params:      kit.Params(kit.Fields{keyRef}.Props(), "key"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Revoke key " + kit.Show(args["key"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "Apps using it stop working. This cannot be undone."}}}
			},
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				return act(ctx, args, http.MethodPost, "/revoke", "Revoked")
			},
		},
		agent.Tool{
			Name: "delete_key", Topic: Topic, Label: "Deleting a key", Write: true,
			Description: "Delete a key and its settings for good.",
			Params:      kit.Params(kit.Fields{keyRef}.Props(), "key"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Delete key " + kit.Show(args["key"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "Apps using it stop working. This cannot be undone."}}}
			},
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				return act(ctx, args, http.MethodDelete, "", "Deleted")
			},
		},
	)
}

func all(ctx context.Context) ([]map[string]any, error) {
	body, err := kit.Get(ctx, route, nil)
	if err != nil {
		return nil, err
	}
	return kit.Objs(kit.Obj(body)["keys"]), nil
}

// find resolves a key by id, prefix (or a full secret's prefix) or name.
func find(ctx context.Context, ref string) (map[string]any, error) {
	keys, err := all(ctx)
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		if prefix := kit.Str(key, "prefix"); prefix != "" && strings.HasPrefix(strings.TrimSpace(ref), prefix+"_") {
			return key, nil
		}
	}
	return lookup.Find(keys, ref)
}

var lookup = kit.Lookup{What: "key", List: "list_keys", IDs: []string{"id", "prefix"}}

// brief is what the model reads about a key.
func brief(key map[string]any) map[string]any {
	out := kit.Pick(key, "id", "name", "prefix", "allowFree", "allowPlan", "allowPaid", "budgetUsd", "budgetPeriod",
		"spentUsd", "tokenLimit", "tokenPeriod", "rpmLimit", "concurrentLimit", "maxPricePerMillion", "minPrivacyScore",
		"minCensorship", "maxCensorship", "poolAccess", "priority", "allowedModels", "routingGroup", "profile", "allowSandboxes", "expiresAt", "lastUsedAt", "system")
	if kit.Bool(key, "revoked") {
		out["revoked"] = true
	}
	if kit.Bool(key, "expired") {
		out["expired"] = true
	}
	if app := kit.Obj(key["app"]); len(app) > 0 {
		out["app"] = kit.Str(app, "name")
	}
	return kit.Clean(out)
}

// kinds is which kinds of models a key may use, in words.
func kinds(key map[string]any) string {
	var parts []string
	for _, kind := range []struct{ field, word string }{{"allowFree", "free"}, {"allowPlan", "plan"}, {"allowPaid", "paid"}} {
		if kit.Bool(key, kind.field) {
			parts = append(parts, kind.word)
		}
	}
	return strings.Join(parts, " + ")
}

func status(key map[string]any) string {
	switch {
	case kit.Bool(key, "revoked"):
		return "revoked"
	case kit.Bool(key, "expired"):
		return "expired"
	case kit.Str(key, "system") != "":
		return "assistant"
	}
	return "active"
}

func list(ctx context.Context, _ map[string]any) (agent.Result, error) {
	keys, err := all(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := make([]map[string]any, 0, len(keys))
	rows := make([][]string, 0, len(keys))
	for _, key := range keys {
		data = append(data, brief(key))
		budget := "—"
		if b := kit.Num(key, "budgetUsd"); key["budgetUsd"] != nil {
			budget = kit.USD(kit.Num(key, "spentUsd")) + " / " + kit.USD(b)
		}
		rows = append(rows, []string{kit.Str(key, "name"), kinds(key), budget, kit.Or(kit.Str(key, "routingGroup"), "—"), status(key)})
	}
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d keys", len(keys))}
	if len(rows) > 0 {
		result.UI = []agent.Element{agent.TableUI("Keys", []string{"Name", "Models", "Spent", "Group", "Status"}, rows)}
	}
	return result, nil
}

func create(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPost, route, kit.Pick(args, settings.Names()...))
	if err != nil {
		return agent.Result{}, err
	}
	key := kit.Obj(kit.Obj(body)["key"])
	secret := kit.Str(kit.Obj(body), "secret")
	return agent.Result{
		Data: map[string]any{
			"key":  brief(key),
			"note": "The secret is shown to the user once in the app, with a copy button. You never see it; do not ask for it.",
		},
		Summary: kit.Str(key, "name"),
		UI: []agent.Element{
			agent.SecretUI(kit.Str(key, "name"), secret, "Copy it now: it is shown only once."),
			agent.LinkUI("Open keys", "keys"),
		},
	}, nil
}

func update(ctx context.Context, args map[string]any) (agent.Result, error) {
	key, err := find(ctx, kit.Str(args, "key"))
	if err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPatch, kit.Path(route, kit.Str(key, "id")), kit.Pick(args, settings.Names()...))
	if err != nil {
		return agent.Result{}, err
	}
	changed := kit.Obj(kit.Obj(body)["key"])
	return agent.Result{
		Data:    brief(changed),
		Summary: kit.Str(changed, "name"),
		UI:      []agent.Element{agent.FactsUI(kit.Str(changed, "name"), settings.Rows(args)...)},
	}, nil
}

// act runs a revoke or delete on a resolved key.
func act(ctx context.Context, args map[string]any, method, suffix, done string) (agent.Result, error) {
	key, err := find(ctx, kit.Str(args, "key"))
	if err != nil {
		return agent.Result{}, err
	}
	if _, err := kit.Call(ctx, method, kit.Path(route, kit.Str(key, "id"))+suffix, nil); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: map[string]any{"done": true}, Summary: done + " " + kit.Str(key, "name")}, nil
}
