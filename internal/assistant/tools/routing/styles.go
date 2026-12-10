package routing

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// styleFields are a routing style's settings, flat so small models fill them
// easily; body() nests them the way the API takes them.
var styleFields = kit.Fields{
	kit.F("name", "Name", kit.String("Style name (max 80), e.g. 'Cheap and fast'.")),
	kit.F("intelligence", "Weight: intelligence", kit.Number("0-1: how much model quality counts.")),
	kit.F("speed", "Weight: speed", kit.Number("0-1: how much speed counts.")),
	kit.F("reliability", "Weight: reliability", kit.Number("0-1: how much a low error rate counts.")),
	kit.F("cost", "Weight: cost", kit.Number("0-1: how much a low price counts.")),
	kit.F("minIntelligence", "Min intelligence", kit.Number("0-1: never pick weaker models; null for no minimum.")),
	kit.F("maxPriceOut", "Max output price", kit.Number("USD per million output tokens; null for no cap.")),
	kit.F("maxTtftMs", "Max time to first token (ms)", kit.Integer("Skip models slower to start than this; null for no cap.")),
	kit.F("includeProviders", "Only providers", kit.Strings("Only these providers (e.g. groq, openrouter); empty for all.")),
	kit.F("excludeProviders", "Never providers", kit.Strings("Never these providers.")),
	kit.F("excludeModels", "Never models", kit.Strings("Never these model ids or patterns.")),
	kit.F("adaptive", "Learn from results", kit.Boolean("Let routing learn from past results (default on).")),
	kit.F("exploration", "Exploration", kit.Number("0-1: share of requests that try other good models to keep learning (default 0.08).")),
	kit.F("kindFree", "Kind weight: free", kit.Number("0-1: preference for free models.")),
	kit.F("kindPlan", "Kind weight: plan", kit.Number("0-1: preference for models in prepaid plans.")),
	kit.F("kindPaid", "Kind weight: paid", kit.Number("0-1: preference for pay-per-use models.")),
}

var styleRef = kit.F("style", "Style", kit.String("The style's id or name."))

var (
	weightNames     = []string{"intelligence", "speed", "reliability", "cost"}
	constraintNames = []string{"minIntelligence", "maxPriceOut", "maxTtftMs", "includeProviders", "excludeProviders", "excludeModels", "adaptive", "exploration"}
	kindNames       = map[string]string{"kindFree": "free", "kindPlan": "plan", "kindPaid": "paid"}
)

func registerStyles(r *agent.Registry) {
	r.Add(
		agent.Tool{
			Name: "list_routing_styles", Topic: Topic, Label: "Reading routing styles",
			Description: "List routing styles: the built-in balanced, fast and smart, and the user's own, with weights and limits. A key's or group's style decides what auto optimises for.",
			Params:      kit.Params(nil),
			Run:         listStyles,
		},
		agent.Tool{
			Name: "create_routing_style", Topic: Topic, Label: "Creating a routing style", Write: true,
			Description: "Create a custom routing style. Needs a name and at least one weight above 0; unset weights are 0.",
			Params:      styleFields.Params("name"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Create routing style", Rows: styleFields.Rows(args)}
			},
			Run: createStyle,
		},
		agent.Tool{
			Name: "update_routing_style", Topic: Topic, Label: "Changing a routing style", Write: true,
			Description: "Change a custom routing style (built-in ones cannot change). Send only what changes.",
			Params:      styleFields.With(styleRef).Params("style"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change style " + kit.Show(args["style"]), Rows: styleFields.Rows(args)}
			},
			Run: updateStyle,
		},
		agent.Tool{
			Name: "delete_routing_style", Topic: Topic, Label: "Deleting a routing style", Write: true,
			Description: "Delete a custom routing style. Keys using it go back to balanced; groups to the key's style.",
			Params:      kit.Fields{styleRef}.Params("style"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Delete style " + kit.Show(args["style"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "Keys using it switch to balanced. This cannot be undone."}}}
			},
			Run: deleteStyle,
		},
	)
}

func styles(ctx context.Context) ([]map[string]any, error) {
	body, err := kit.Get(ctx, stylesRoute, nil)
	if err != nil {
		return nil, err
	}
	return kit.Objs(kit.Obj(body)["profiles"]), nil
}

// findStyle resolves a routing style by id, slug or name.
func findStyle(ctx context.Context, ref string) (map[string]any, error) {
	list, err := styles(ctx)
	if err != nil {
		return nil, err
	}
	return kit.Lookup{What: "routing style", List: "list_routing_styles", IDs: []string{"id", "slug"}}.Find(list, ref)
}

// briefStyle is what the model reads about a style.
func briefStyle(style map[string]any) map[string]any {
	out := map[string]any{"id": kit.Str(style, "id"), "name": kit.Str(style, "name"), "weights": style["weights"]}
	if kit.Bool(style, "preset") {
		out["builtIn"] = true
	}
	constraints := kit.Clean(kit.Pick(kit.Obj(style["constraints"]), append(constraintNames, "kinds")...))
	for _, list := range []string{"includeProviders", "excludeProviders", "excludeModels"} {
		if len(kit.List(constraints[list])) == 0 {
			delete(constraints, list)
		}
	}
	if len(constraints) > 0 {
		out["limits"] = constraints
	}
	return out
}

func weightsLine(style map[string]any) string {
	weights := kit.Obj(style["weights"])
	parts := make([]string, 0, len(weightNames))
	for _, name := range weightNames {
		parts = append(parts, fmt.Sprintf("%s %s", name, kit.Pct(kit.Num(weights, name))))
	}
	return strings.Join(parts, ", ")
}

func listStyles(ctx context.Context, _ map[string]any) (agent.Result, error) {
	list, err := styles(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := make([]map[string]any, 0, len(list))
	rows := make([][]string, 0, len(list))
	for _, style := range list {
		data = append(data, briefStyle(style))
		kind := "custom"
		if kit.Bool(style, "preset") {
			kind = "built-in"
		}
		rows = append(rows, []string{kit.Str(style, "name"), kind, weightsLine(style)})
	}
	return agent.Result{
		Data:    data,
		Summary: fmt.Sprintf("%d styles", len(list)),
		UI:      []agent.Element{agent.TableUI("Routing styles", []string{"Name", "Kind", "Weights"}, rows)},
	}, nil
}

// styleBody nests the flat arguments onto base (the style as it is now, or
// empty), since the API replaces weights and limits as a whole.
func styleBody(base, args map[string]any) map[string]any {
	weights := kit.Pick(kit.Obj(base["weights"]), weightNames...)
	for _, name := range weightNames {
		if v, ok := args[name]; ok {
			weights[name] = v
		}
	}
	body := map[string]any{"weights": weights}
	if v, ok := args["name"]; ok {
		body["name"] = v
	}
	constraints := kit.Pick(kit.Obj(base["constraints"]), append(constraintNames, "kinds")...)
	changed := false
	for _, name := range constraintNames {
		if v, ok := args[name]; ok {
			constraints[name] = v
			changed = true
		}
	}
	kinds := kit.Obj(constraints["kinds"])
	for arg, kind := range kindNames {
		if v, ok := args[arg]; ok {
			if len(kinds) == 0 {
				kinds = map[string]any{"free": 0.0, "plan": 0.0, "paid": 0.0}
			}
			kinds[kind] = v
			changed = true
		}
	}
	if len(kinds) > 0 {
		constraints["kinds"] = kinds
	}
	if changed {
		body["constraints"] = constraints
	}
	return body
}

func createStyle(ctx context.Context, args map[string]any) (agent.Result, error) {
	return saveStyle(ctx, http.MethodPost, stylesRoute, styleBody(nil, args), args)
}

func updateStyle(ctx context.Context, args map[string]any) (agent.Result, error) {
	style, err := findStyle(ctx, kit.Str(args, "style"))
	if err != nil {
		return agent.Result{}, err
	}
	if kit.Bool(style, "preset") {
		return agent.Result{}, fmt.Errorf("%s is built in and cannot change; create a custom style instead", kit.Str(style, "name"))
	}
	return saveStyle(ctx, http.MethodPatch, kit.Path(stylesRoute, kit.Str(style, "id")), styleBody(style, args), args)
}

func saveStyle(ctx context.Context, method, path string, body, args map[string]any) (agent.Result, error) {
	answer, err := kit.Call(ctx, method, path, body)
	if err != nil {
		return agent.Result{}, err
	}
	style := kit.Obj(kit.Obj(answer)["profile"])
	return agent.Result{
		Data: map[string]any{
			"style": briefStyle(style),
			"use":   "Set a key's or group's profile to '" + kit.Str(style, "id") + "', or send model 'auto:" + kit.Or(kit.Str(style, "slug"), kit.Str(style, "id")) + "'.",
		},
		Summary: kit.Str(style, "name"),
		UI: []agent.Element{
			agent.FactsUI(kit.Str(style, "name"), styleFields.Rows(args)...),
			agent.LinkUI("Open routing", "routing"),
		},
	}, nil
}

func deleteStyle(ctx context.Context, args map[string]any) (agent.Result, error) {
	style, err := findStyle(ctx, kit.Str(args, "style"))
	if err != nil {
		return agent.Result{}, err
	}
	if kit.Bool(style, "preset") {
		return agent.Result{}, fmt.Errorf("%s is built in and cannot be deleted", kit.Str(style, "name"))
	}
	if _, err := kit.Call(ctx, http.MethodDelete, kit.Path(stylesRoute, kit.Str(style, "id")), nil); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: map[string]any{"done": true}, Summary: "Deleted " + kit.Str(style, "name")}, nil
}
