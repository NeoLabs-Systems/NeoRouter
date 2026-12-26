// Package sandboxes is the assistant's cloud sandbox tools: see what runs and
// what each provider has left, stop a sandbox, change the auto-stop rules.
package sandboxes

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "sandboxes"

const route = "/api/v1/sandboxes"

// page is the app page sandboxes live on.
const page = "sandboxes"

// rules are the limits PATCH /api/v1/sandboxes/settings takes.
var rules = kit.Fields{
	kit.F("autoStopMode", "Auto-stop", kit.Enum("smart: learn from each key's pauses when to stop an idle sandbox; fixed: always wait idleTimeoutSec.", "smart", "fixed")),
	kit.F("maxConcurrent", "Running at once", kit.Integer("How many sandboxes may run at once, 1-20.")),
	kit.F("idleTimeoutSec", "Idle time (seconds)", kit.Integer("Stop a sandbox after this long without a command, 60-3600 seconds.")),
	kit.F("maxLifetimeSec", "Longest run (seconds)", kit.Integer("Stop a sandbox after this long in any case, 300-28800 seconds.")),
}

var sandboxRef = kit.F("sandbox", "Sandbox", kit.String("The sandbox's id from list_sandboxes."))

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "cloud sandboxes: running sandboxes, credit and allowance left per provider, stop one, auto-stop rules",
		Keywords: []string{"sandbox", "sandboxes", "vcpu", "modal", "daytona", "e2b"},
	})
	r.Add(
		agent.Tool{
			Name: "list_sandboxes", Topic: Topic, Label: "Reading your sandboxes",
			Description: "Show running sandboxes, the auto-stop rules, which provider the next one starts on, and what each sandbox provider has left. " +
				"An allowance with source 'provider' was reported by the provider; 'estimate' is worked out from sandboxes started here and misses usage from elsewhere, so say so.",
			Params: kit.Params(nil),
			Run:    list,
		},
		agent.Tool{
			Name: "stop_sandbox", Topic: Topic, Label: "Stopping a sandbox", Write: true,
			Description: "Stop and delete a running sandbox at its provider. Files in it are lost.",
			Params:      kit.Fields{sandboxRef}.Params("sandbox"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Stop sandbox", Danger: true, Rows: append(kit.Fields{sandboxRef}.Rows(args),
					agent.Row{Label: "Effect", Value: "Unsaved files in it are lost."})}
			},
			Run: stop,
		},
		agent.Tool{
			Name: "update_sandbox_rules", Topic: Topic, Label: "Changing sandbox rules", Write: true,
			Description: "Change when sandboxes stop by themselves and how many may run at once. Send only the settings to change.",
			Params:      rules.Params(),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Sandbox rules", Rows: rules.Rows(args)}
			},
			Run: update,
		},
	)
}

// explain says where to switch sandboxes on when that is what is missing.
func explain(err error) error {
	var refusal *kit.APIError
	if errors.As(err, &refusal) && refusal.Code == "EXTENSION_OFF" {
		return errors.New("Sandboxes is off. The user turns it on in the app under Extensions → Sandboxes.")
	}
	return err
}

// left is an allowance in words, as the provider's own unit has it.
func left(allowance map[string]any) string {
	remaining, total := kit.Num(allowance, "remaining"), kit.Num(allowance, "total")
	amount := func(v float64) string { return strconv.FormatFloat(kit.Round(v, 1), 'f', -1, 64) }
	unit := " vCPU-h"
	if kit.Str(allowance, "metric") == "credit_usd" {
		amount, unit = kit.USD, ""
	}
	switch {
	case total > 0:
		return amount(remaining) + " / " + amount(total) + unit
	case kit.Str(allowance, "source") == "provider":
		return amount(remaining) + unit
	}
	return "—"
}

func list(ctx context.Context, _ map[string]any) (agent.Result, error) {
	body, err := kit.Get(ctx, route+"/overview", nil)
	if err != nil {
		return agent.Result{}, explain(err)
	}
	overview := kit.Obj(body)
	var providers, running []map[string]any
	var providerRows, runningRows [][]string
	for _, provider := range kit.Objs(overview["providers"]) {
		allowance := kit.Obj(provider["allowance"])
		source := "estimate"
		if kit.Str(allowance, "source") == "provider" {
			source = "from the provider"
		}
		entry := kit.Pick(provider, "label", "providerLabel", "billingMode", "isFree", "enabled", "status", "activeCount", "maxConcurrent", "eligible", "skipReason")
		entry["allowance"] = kit.Clean(kit.Pick(allowance, "metric", "period", "total", "used", "remaining", "estimatedHours", "exhausted", "hourlyCostUsd", "note", "source"))
		if at := kit.Num(allowance, "resetsAt"); at > 0 {
			kit.Obj(entry["allowance"])["resetsAt"] = when(at)
		}
		providers = append(providers, kit.Clean(entry))
		amount := left(allowance)
		if amount == "—" {
			source = "—"
		}
		providerRows = append(providerRows, []string{kit.Str(provider, "label"), amount, source, kit.Str(provider, "activeCount")})
	}
	for _, sandbox := range kit.Objs(overview["running"]) {
		entry := kit.Pick(sandbox, "id", "status", "provider_label", "key_name", "vcpus", "memory_mib", "is_free", "command_count", "accrued_vcpu_hours", "accrued_cost_usd")
		entry["startedAt"], entry["stopsWhenIdleAt"] = when(kit.Num(sandbox, "created_at")), when(kit.Num(sandbox, "idle_expires_at"))
		running = append(running, entry)
		runningRows = append(runningRows, []string{kit.Str(sandbox, "id"), kit.Or(kit.Str(sandbox, "provider_label"), kit.Str(sandbox, "provider")),
			kit.Or(kit.Str(sandbox, "key_name"), "—"), kit.USD(kit.Num(sandbox, "accrued_cost_usd"))})
	}
	result := agent.Result{
		Data: map[string]any{
			"next":      kit.Pick(kit.Obj(overview["next"]), "label", "isFree", "reason"),
			"providers": providers,
			"running":   running,
			"rules":     overview["rules"],
		},
		Summary: fmt.Sprintf("%d running", len(running)),
	}
	if len(providerRows) > 0 {
		result.UI = append(result.UI, agent.TableUI("Sandbox providers", []string{"Provider", "Left", "Source", "Running"}, providerRows))
	}
	if len(runningRows) > 0 {
		result.UI = append(result.UI, agent.TableUI("Running sandboxes", []string{"Sandbox", "Provider", "Key", "Cost"}, runningRows))
	}
	result.UI = append(result.UI, agent.LinkUI("Open sandboxes", page))
	return result, nil
}

func when(ms float64) string {
	return time.UnixMilli(int64(ms)).UTC().Format(time.RFC3339)
}

func stop(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodDelete, kit.Path(route, kit.Str(args, "sandbox")), nil)
	if err != nil {
		return agent.Result{}, explain(err)
	}
	sandbox := kit.Obj(kit.Obj(body)["sandbox"])
	data := kit.Clean(kit.Pick(sandbox, "id", "status", "accrued_cost_usd", "error"))
	if data["error"] != nil {
		data["note"] = "The provider did not confirm the deletion; the user should check the provider's own dashboard."
	}
	return agent.Result{Data: data, Summary: "Stopped " + kit.Str(sandbox, "id")}, nil
}

func update(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPatch, route+"/settings", kit.Pick(args, rules.Names()...))
	if err != nil {
		return agent.Result{}, explain(err)
	}
	return agent.Result{
		Data:    kit.Obj(body)["rules"],
		Summary: "Settings saved",
		UI:      []agent.Element{agent.FactsUI("Sandbox rules", rules.Rows(args)...)},
	}, nil
}
