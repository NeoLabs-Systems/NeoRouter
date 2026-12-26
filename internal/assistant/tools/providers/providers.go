// Package providers is the assistant's provider and model tools: what the user
// has connected, what they could add, the models they can route to, and the
// safe maintenance actions (enable a model, re-check or sync an account).
//
// Connecting a provider needs the user's own API key, so no tool takes one:
// the assistant points to the providers page and the provider's key page.
package providers

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "providers"

const (
	accountsRoute    = "/api/v1/providers/accounts"
	definitionsRoute = "/api/v1/providers/definitions"
	modelsRoute      = "/api/v1/models"
)

var accountRef = kit.F("account", "Provider", kit.String("The connected account's id, label or provider name."))
var modelRef = kit.F("model", "Model", kit.String("The model's id (provider/model) or numeric ref from list_models."))

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "connected providers, which providers to add (free, private, local), models and their prices, privacy and scores",
		Keywords: []string{"provider", "anbieter", "model", "modell", "free", "kostenlos", "gratis", "privacy", "privat", "local", "lokal", "ollama", "groq", "openai", "gemini"},
	})
	r.Add(
		agent.Tool{
			Name: "list_providers", Topic: Topic, Label: "Reading your providers",
			Description: "List the user's connected provider accounts: status, billing, privacy, model counts.",
			Params:      kit.Params(nil),
			Run:         listProviders,
		},
		agent.Tool{
			Name: "recommend_providers", Topic: Topic, Label: "Finding providers to add",
			Description: "Suggest providers the user has not connected yet, ranked for a need. Returns where to get a key.",
			Params: kit.Params(map[string]any{
				"need":       kit.Enum("What matters most.", "free", "private", "local", "plan", "paid", "any"),
				"capability": kit.String("Optional capability the provider must offer, e.g. chat, image, embedding, tts, stt, video."),
			}),
			Run: recommend,
		},
		agent.Tool{
			Name: "list_models", Topic: Topic, Label: "Reading models",
			Description: "List models the user can route to, filtered and sorted.",
			Params: kit.Params(map[string]any{
				"capability": kit.String("chat (default), image, embedding, tts, stt, video, live …"),
				"freeOnly":   kit.Boolean("Only free models."),
				"minPrivacy": kit.Integer("Only models with at least this privacy score (0-10)."),
				"provider":   kit.String("Only this provider (slug or name)."),
				"tools":      kit.Boolean("Only models that support tool calls."),
				"sort":       kit.Enum("Order.", "intelligence", "speed", "price", "context", "reliability"),
				"limit":      kit.Integer("How many (default 15, max 50)."),
			}),
			Run: listModels,
		},
		agent.Tool{
			Name: "model_details", Topic: Topic, Label: "Reading a model",
			Description: "Everything about one model: prices, limits, privacy, scores, recent health.",
			Params:      kit.Params(kit.Fields{modelRef}.Props(), "model"),
			Run:         modelDetails,
		},
		agent.Tool{
			Name: "check_provider", Topic: Topic, Label: "Checking a provider",
			Description: "Test whether a connected account's key still works.",
			Params:      kit.Params(kit.Fields{accountRef}.Props(), "account"),
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				return accountAction(ctx, args, "/validate", "Checked")
			},
		},
		agent.Tool{
			Name: "set_model_enabled", Topic: Topic, Label: "Changing a model", Write: true,
			Description: "Turn a model on or off for routing.",
			Params:      kit.Fields{modelRef, kit.F("enabled", "Enabled", kit.Boolean("true turns it on, false off."))}.Params("model", "enabled"),
			Confirm: func(args map[string]any) agent.Confirm {
				verb := "Turn off"
				if b, _ := args["enabled"].(bool); b {
					verb = "Turn on"
				}
				return agent.Confirm{Title: verb + " model " + kit.Show(args["model"])}
			},
			Run: setModelEnabled,
		},
		agent.Tool{
			Name: "reset_model_health", Topic: Topic, Label: "Resetting a model", Write: true,
			Description: "Clear a model's cooldown after failures so routing tries it again.",
			Params:      kit.Params(kit.Fields{modelRef}.Props(), "model"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Retry model " + kit.Show(args["model"])}
			},
			Run: resetModel,
		},
		agent.Tool{
			Name: "sync_provider", Topic: Topic, Label: "Syncing a provider", Write: true,
			Description: "Fetch a connected account's current model list.",
			Params:      kit.Params(kit.Fields{accountRef}.Props(), "account"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Sync models of " + kit.Show(args["account"])}
			},
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				return accountAction(ctx, args, "/sync", "Synced")
			},
		},
		agent.Tool{
			Name: "mark_provider_fixed", Topic: Topic, Label: "Marking a provider fixed", Write: true,
			Description: "After the user fixed a failing account (new key, topped up credit), re-check it and give its models a fresh chance.",
			Params:      kit.Params(kit.Fields{accountRef}.Props(), "account"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Mark " + kit.Show(args["account"]) + " as fixed"}
			},
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				return accountAction(ctx, args, "/mark-fixed", "Fixed")
			},
		},
	)
}

// ---- accounts --------------------------------------------------------------

func accounts(ctx context.Context) ([]map[string]any, error) {
	body, err := kit.Get(ctx, accountsRoute, nil)
	if err != nil {
		return nil, err
	}
	return kit.Objs(kit.Obj(body)["accounts"]), nil
}

// findAccount resolves a connected account by id, label or provider.
func findAccount(ctx context.Context, ref string) (map[string]any, error) {
	list, err := accounts(ctx)
	if err != nil {
		return nil, err
	}
	return kit.Lookup{What: "connected provider", List: "list_providers", Names: []string{"label", "slug", "providerName", "definitionId"}}.Find(list, ref)
}

// privacyOf is an account's or model's privacy score, nil when unknown.
func privacyOf(m map[string]any) any {
	if score, ok := m["privacyScore"].(float64); ok {
		return score
	}
	if score, ok := kit.Obj(m["privacy"])["score"].(float64); ok {
		return score
	}
	return nil
}

func briefAccount(account map[string]any) map[string]any {
	models := kit.Obj(account["models"])
	out := map[string]any{
		"id":       kit.Str(account, "id"),
		"label":    kit.Str(account, "label"),
		"provider": kit.Str(account, "providerName"),
		"billing":  kit.Str(account, "billingMode"),
		"status":   kit.Str(account, "status"),
		"enabled":  kit.Bool(account, "enabled"),
		"models":   kit.Num(models, "total"),
		"free":     kit.Num(models, "free"),
	}
	if score := privacyOf(account); score != nil {
		out["privacy"] = score
	}
	if msg := kit.Str(account, "statusMessage"); msg != "" {
		out["problem"] = msg
	}
	if msg := kit.Str(account, "billingMessage"); msg != "" {
		out["billingNote"] = msg
	}
	return out
}

func listProviders(ctx context.Context, _ map[string]any) (agent.Result, error) {
	list, err := accounts(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := make([]map[string]any, 0, len(list))
	rows := make([][]string, 0, len(list))
	for _, account := range list {
		brief := briefAccount(account)
		data = append(data, brief)
		models := kit.Obj(account["models"])
		privacy := "—"
		if score := privacyOf(account); score != nil {
			privacy = kit.Show(score) + "/10"
		}
		status := kit.Str(account, "status")
		if !kit.Bool(account, "enabled") {
			status = "off"
		}
		rows = append(rows, []string{
			kit.Or(kit.Str(account, "label"), kit.Str(account, "providerName")),
			billingWord(kit.Str(account, "billingMode")),
			fmt.Sprintf("%s (%s free)", kit.Count(kit.Num(models, "total")), kit.Count(kit.Num(models, "free"))),
			privacy, status,
		})
	}
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d providers", len(list))}
	if len(rows) > 0 {
		result.UI = []agent.Element{agent.TableUI("Providers", []string{"Provider", "Billing", "Models", "Privacy", "Status"}, rows)}
	} else {
		result.UI = []agent.Element{agent.LinkUI("Connect a provider", "providers")}
	}
	return result, nil
}

func billingWord(mode string) string {
	switch mode {
	case "free_tier":
		return "free"
	case "plan", "plan_paid", "flat_rate":
		return "plan"
	case "paid":
		return "paid"
	}
	return kit.Or(mode, "—")
}

// accountAction posts to an account's sub-route and reports the outcome.
func accountAction(ctx context.Context, args map[string]any, suffix, done string) (agent.Result, error) {
	account, err := findAccount(ctx, kit.Str(args, "account"))
	if err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPost, kit.Path(accountsRoute, kit.Str(account, "id"))+suffix, nil)
	if err != nil {
		return agent.Result{}, err
	}
	out := kit.Obj(body)
	data := map[string]any{"account": briefAccount(kit.Obj(out["account"]))}
	if v := kit.Obj(out["validation"]); len(v) > 0 {
		data["validation"] = kit.Pick(v, "status", "message")
	}
	if f := kit.Obj(out["fixed"]); len(f) > 0 {
		data["fixed"] = f
	}
	if s, ok := out["sync"]; ok && s != nil {
		data["sync"] = s
	}
	summary := done + " " + kit.Or(kit.Str(account, "label"), kit.Str(account, "providerName"))
	if status := kit.Str(kit.Obj(out["validation"]), "status"); status != "" {
		summary += ": " + status
	}
	return agent.Result{Data: data, Summary: summary}, nil
}

// ---- recommendations ---------------------------------------------------------

// skipCategories are definitions that are not AI providers or not addable here.
var skipCategories = map[string]bool{"search": true, "weather": true, "pool": true, "sandbox": true, "custom": true}

type candidate struct {
	def   map[string]any
	score float64
	why   []string
}

func recommend(ctx context.Context, args map[string]any) (agent.Result, error) {
	need := kit.Or(kit.Str(args, "need"), "any")
	capability := strings.ToLower(strings.TrimSpace(kit.Str(args, "capability")))
	body, err := kit.Get(ctx, definitionsRoute, nil)
	if err != nil {
		return agent.Result{}, err
	}
	connected := map[string]bool{}
	if list, err := accounts(ctx); err == nil {
		for _, account := range list {
			connected[kit.Str(account, "definitionId")] = true
		}
	}
	var picks []candidate
	for _, def := range kit.Objs(kit.Obj(body)["definitions"]) {
		category := kit.Str(def, "category")
		if connected[kit.Str(def, "id")] || skipCategories[category] {
			continue
		}
		if capability != "" && !contains(kit.Strs(def, "capabilities"), capability) {
			continue
		}
		c := rank(def, need)
		if c.score <= 0 && need != "any" {
			continue
		}
		picks = append(picks, c)
	}
	sort.SliceStable(picks, func(a, b int) bool { return picks[a].score > picks[b].score })
	if len(picks) > 8 {
		picks = picks[:8]
	}
	data := make([]map[string]any, 0, len(picks))
	rows := make([][]string, 0, len(picks))
	for _, c := range picks {
		item := map[string]any{
			"id":       kit.Str(c.def, "id"),
			"name":     kit.Str(c.def, "label"),
			"category": kit.Str(c.def, "category"),
			"why":      strings.Join(c.why, ", "),
		}
		if score, ok := kit.Obj(c.def["privacy"])["score"].(float64); ok {
			item["privacyScore"] = score
		}
		if url := kit.Or(kit.Str(c.def, "keyUrl"), kit.Str(c.def, "website")); url != "" {
			item["getKey"] = url
		}
		if kit.Bool(c.def, "keyOptional") {
			item["noKeyNeeded"] = true
		}
		if note := kit.Str(kit.Obj(c.def["billing"]), "note"); note != "" {
			item["billingNote"] = note
		}
		data = append(data, item)
		rows = append(rows, []string{kit.Str(c.def, "label"), strings.Join(c.why, ", "), kit.Or(kit.Str(item, "getKey"), "—")})
	}
	result := agent.Result{
		Data: map[string]any{
			"suggestions": data,
			"howToAdd":    "The user adds a provider on the Providers page with their own key from getKey. You cannot add it for them and must never ask for the key.",
		},
		Summary: fmt.Sprintf("%d suggestions", len(picks)),
	}
	if len(rows) > 0 {
		result.UI = append(result.UI, agent.TableUI("Providers to add", []string{"Provider", "Why", "Get a key"}, rows))
	}
	result.UI = append(result.UI, agent.LinkUI("Open providers", "providers"))
	return result, nil
}

// rank scores a definition for a need from its category and billing.
func rank(def map[string]any, need string) candidate {
	c := candidate{def: def}
	category := kit.Str(def, "category")
	billing := kit.Obj(def["billing"])
	free := kit.Bool(billing, "freeTierAvailable")
	if free {
		if kit.Bool(billing, "freeTierPartial") {
			c.why = append(c.why, "some models free")
		} else {
			c.why = append(c.why, "free tier")
		}
	}
	if category == "local" {
		c.why = append(c.why, "runs on your machine")
	}
	if kit.Bool(billing, "planAvailable") || category == "plan" {
		c.why = append(c.why, "subscription plan")
	}
	if category == "aggregator" {
		c.why = append(c.why, "many models behind one key")
	}
	privacy, scored := kit.Obj(def["privacy"])["score"].(float64)
	if scored {
		c.why = append(c.why, fmt.Sprintf("privacy %.0f/10", privacy))
	} else if kit.Str(kit.Obj(def["privacy"]), "source") == "per_model" {
		c.why = append(c.why, "privacy varies per model")
	}
	switch need {
	case "free":
		if free {
			c.score += 3
			if !kit.Bool(billing, "freeTierPartial") {
				c.score++
			}
			if kit.Bool(billing, "hasAlwaysFreeModels") {
				c.score++
			}
		}
		if category == "local" {
			// Free too, but needs the user's own hardware.
			c.score += 0.5
		}
	case "local":
		if category == "local" {
			c.score += 5
		}
	case "private":
		if scored && privacy >= 6 {
			// 6/10 and up: no training on prompts; local scores 10.
			c.score += privacy / 2
		}
	case "plan":
		if kit.Bool(billing, "planAvailable") || category == "plan" {
			c.score += 3
		}
	case "paid":
		if category == "paid" || category == "aggregator" {
			c.score += 3
		}
	default:
		c.score = 1
		if free {
			c.score++
		}
		if category == "aggregator" {
			c.score++
		}
	}
	if kit.Bool(billing, "verified") {
		c.score += 0.5
	}
	return c
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if strings.EqualFold(item, want) {
			return true
		}
	}
	return false
}

// ---- models ----------------------------------------------------------------

func models(ctx context.Context, capability string) ([]map[string]any, error) {
	query := map[string][]string{}
	if capability != "" {
		query["capability"] = []string{capability}
	}
	body, err := kit.Get(ctx, modelsRoute, query)
	if err != nil {
		return nil, err
	}
	return kit.Objs(kit.Obj(body)["models"]), nil
}

// findModel resolves a model by numeric ref or id (provider/model).
func findModel(ctx context.Context, ref string) (map[string]any, error) {
	ref = strings.TrimSpace(ref)
	if _, err := strconv.ParseInt(ref, 10, 64); err == nil {
		body, err := kit.Get(ctx, kit.Path(modelsRoute, ref), nil)
		if err != nil {
			return nil, err
		}
		return kit.Obj(kit.Obj(body)["model"]), nil
	}
	list, err := models(ctx, "")
	if err != nil {
		return nil, err
	}
	var matches []map[string]any
	for _, model := range list {
		if kit.Str(model, "id") == ref {
			return model, nil
		}
		if strings.EqualFold(kit.Str(model, "modelId"), ref) || strings.EqualFold(kit.Str(model, "name"), ref) {
			matches = append(matches, model)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return nil, fmt.Errorf("no model %q; call list_models", ref)
	default:
		return nil, fmt.Errorf("%d models match %q; use provider/model from list_models", len(matches), ref)
	}
}

func briefModel(model map[string]any) map[string]any {
	out := map[string]any{
		"ref":      kit.Num(model, "ref"),
		"id":       kit.Str(model, "id"),
		"provider": kit.Str(model, "providerSlug"),
		"free":     kit.Bool(model, "isFree"),
	}
	if !kit.Bool(model, "enabled") {
		out["enabled"] = false
	}
	if !kit.Bool(model, "available") {
		out["available"] = false
	}
	if score := privacyOf(model); score != nil {
		out["privacy"] = score
	}
	for _, field := range []string{"contextWindow", "priceIn", "priceOut", "intelligence"} {
		if v, ok := model[field].(float64); ok {
			out[field] = kit.Round(v, 2)
		}
	}
	if kit.Bool(model, "isPlan") {
		out["plan"] = true
	}
	if v, ok := model["tools"].(bool); ok && v {
		out["tools"] = true
	}
	for _, field := range []string{"speedScore", "reliability"} {
		if v, ok := model[field].(float64); ok && v > 0 {
			out[field] = kit.Round(v, 2)
		}
	}
	return out
}

func listModels(ctx context.Context, args map[string]any) (agent.Result, error) {
	list, err := models(ctx, kit.Str(args, "capability"))
	if err != nil {
		return agent.Result{}, err
	}
	freeOnly := kit.Bool(args, "freeOnly")
	toolsOnly := kit.Bool(args, "tools")
	provider := strings.ToLower(kit.Str(args, "provider"))
	minPrivacy, hasMin := args["minPrivacy"].(float64)
	var kept []map[string]any
	for _, model := range list {
		if !kit.Bool(model, "enabled") && !kit.Bool(model, "available") {
			continue
		}
		if freeOnly && !kit.Bool(model, "isFree") {
			continue
		}
		if toolsOnly {
			if v, _ := model["tools"].(bool); !v {
				continue
			}
		}
		if provider != "" && !strings.Contains(strings.ToLower(kit.Str(model, "providerSlug")), provider) &&
			!strings.Contains(strings.ToLower(kit.Str(model, "definitionId")), provider) {
			continue
		}
		if hasMin {
			score, ok := privacyOf(model).(float64)
			if !ok || score < minPrivacy {
				continue
			}
		}
		kept = append(kept, model)
	}
	sortModels(kept, kit.Or(kit.Str(args, "sort"), "intelligence"))
	limit := 15
	if n, ok := args["limit"].(float64); ok && n > 0 {
		limit = int(min(n, 50))
	}
	total := len(kept)
	if len(kept) > limit {
		kept = kept[:limit]
	}
	data := make([]map[string]any, 0, len(kept))
	rows := make([][]string, 0, len(kept))
	for _, model := range kept {
		data = append(data, briefModel(model))
		price := "free"
		if !kit.Bool(model, "isFree") {
			price = priceText(model)
		}
		privacy := "—"
		if score := privacyOf(model); score != nil {
			privacy = kit.Show(score)
		}
		rows = append(rows, []string{kit.Str(model, "id"), price, privacy, contextText(model)})
	}
	result := agent.Result{
		Data:    map[string]any{"models": data, "matching": total},
		Summary: fmt.Sprintf("%d of %d models", len(kept), total),
	}
	if len(rows) > 0 {
		result.UI = []agent.Element{agent.TableUI("Models", []string{"Model", "Price /1M in·out", "Privacy", "Context"}, rows)}
	}
	return result, nil
}

func sortModels(list []map[string]any, by string) {
	value := func(m map[string]any) float64 {
		switch by {
		case "speed":
			return kit.Num(m, "speedScore")
		case "reliability":
			return kit.Num(m, "reliability")
		case "context":
			return kit.Num(m, "contextWindow")
		case "price":
			if kit.Bool(m, "isFree") {
				return 0
			}
			if _, ok := m["priceIn"].(float64); !ok {
				return 1e9
			}
			return kit.Num(m, "priceIn") + kit.Num(m, "priceOut")
		}
		return kit.Num(m, "intelligence")
	}
	sort.SliceStable(list, func(a, b int) bool {
		if by == "price" {
			return value(list[a]) < value(list[b])
		}
		return value(list[a]) > value(list[b])
	})
}

func priceText(model map[string]any) string {
	in, okIn := model["priceIn"].(float64)
	out, okOut := model["priceOut"].(float64)
	if !okIn && !okOut {
		if kit.Bool(model, "isPlan") {
			return "plan"
		}
		return "—"
	}
	return kit.USD(in) + " · " + kit.USD(out)
}

func contextText(model map[string]any) string {
	if v, ok := model["contextWindow"].(float64); ok && v > 0 {
		return kit.Count(v)
	}
	return "—"
}

func modelDetails(ctx context.Context, args map[string]any) (agent.Result, error) {
	model, err := findModel(ctx, kit.Str(args, "model"))
	if err != nil {
		return agent.Result{}, err
	}
	data := briefModel(model)
	data["name"] = kit.Str(model, "name")
	for _, field := range []string{"maxOutput", "vision", "reasoning", "json", "freeReason", "releaseDate", "paramsB"} {
		if v, ok := model[field]; ok && v != nil {
			data[field] = v
		}
	}
	stats := kit.Obj(model["stats"])
	health := map[string]any{"successes": kit.Round(kit.Num(stats, "successes"), 0), "failures": kit.Round(kit.Num(stats, "failures"), 0)}
	for _, field := range []string{"latencyMs", "ttftMs", "tps"} {
		if v, ok := stats[field].(float64); ok {
			health[field] = kit.Round(v, 0)
		}
	}
	if until := kit.Num(stats, "cooldownUntil"); until > 0 {
		health["coolingDown"] = true
		if reason := kit.Str(stats, "cooldownReason"); reason != "" {
			health["cooldownReason"] = reason
		}
	}
	if last := kit.Str(stats, "lastError"); last != "" {
		health["lastError"] = kit.Clip(last, 160)
	}
	data["health"] = health

	facts := []agent.Row{
		{Label: "Provider", Value: kit.Str(model, "providerSlug")},
		{Label: "Price /1M in · out", Value: map[bool]string{true: "free", false: priceText(model)}[kit.Bool(model, "isFree")]},
		{Label: "Context", Value: contextText(model)},
	}
	if score := privacyOf(model); score != nil {
		facts = append(facts, agent.Row{Label: "Privacy", Value: kit.Show(score) + "/10"})
	}
	if v, ok := model["intelligence"].(float64); ok {
		facts = append(facts, agent.Row{Label: "Intelligence", Value: strconv.FormatFloat(v, 'f', 0, 64)})
	}
	if v, ok := stats["latencyMs"].(float64); ok {
		facts = append(facts, agent.Row{Label: "Latency", Value: kit.Ms(v)})
	}
	return agent.Result{
		Data:    data,
		Summary: kit.Str(model, "id"),
		UI:      []agent.Element{agent.FactsUI(kit.Str(model, "id"), facts...)},
	}, nil
}

func setModelEnabled(ctx context.Context, args map[string]any) (agent.Result, error) {
	model, err := findModel(ctx, kit.Str(args, "model"))
	if err != nil {
		return agent.Result{}, err
	}
	ref := strconv.FormatFloat(kit.Num(model, "ref"), 'f', 0, 64)
	body, err := kit.Call(ctx, http.MethodPatch, kit.Path(modelsRoute, ref), map[string]any{"enabled": kit.Bool(args, "enabled")})
	if err != nil {
		return agent.Result{}, err
	}
	changed := kit.Obj(kit.Obj(body)["model"])
	state := "off"
	if kit.Bool(changed, "enabled") {
		state = "on"
	}
	return agent.Result{Data: briefModel(changed), Summary: kit.Str(changed, "id") + " " + state}, nil
}

func resetModel(ctx context.Context, args map[string]any) (agent.Result, error) {
	model, err := findModel(ctx, kit.Str(args, "model"))
	if err != nil {
		return agent.Result{}, err
	}
	ref := strconv.FormatFloat(kit.Num(model, "ref"), 'f', 0, 64)
	if _, err := kit.Call(ctx, http.MethodPost, kit.Path(modelsRoute, ref)+"/reset-health", nil); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: map[string]any{"done": true}, Summary: "Reset " + kit.Str(model, "id")}, nil
}
