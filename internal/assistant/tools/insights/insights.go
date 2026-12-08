// Package insights is the assistant's tools over the user's own traffic: how
// much, what it cost, which models do best for them, and what fails. Every
// figure is metadata; no tool reads or returns request content.
package insights

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "insights"

var rangeParam = kit.Enum("Time window (default 7d).", "24h", "7d", "30d")

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "the user's usage: requests, spend and savings over time, best models for them, failures and connection health",
		Keywords: []string{"usage", "nutzung", "analytics", "statistik", "cost", "kosten", "spend", "spent", "error", "fehler", "fail", "best model", "bestes modell", "learned", "gelernt", "requests", "anfragen"},
	})
	r.Add(
		agent.Tool{
			Name: "usage_overview", Topic: Topic, Label: "Reading your usage",
			Description: "Totals and a timeline of requests, cost, savings and speed.",
			Params:      kit.Params(map[string]any{"range": rangeParam}),
			Run:         overview,
		},
		agent.Tool{
			Name: "spend_breakdown", Topic: Topic, Label: "Breaking down usage",
			Description: "Requests and cost split by model, provider, key or routing group.",
			Params: kit.Params(map[string]any{
				"range": rangeParam,
				"by":    kit.Enum("Split by (default model).", "model", "provider", "key", "group"),
			}),
			Run: breakdown,
		},
		agent.Tool{
			Name: "model_performance", Topic: Topic, Label: "Reading what routing learned",
			Description: "Which models answer best for this user's tasks (quality, speed, reliability) and which are fastest.",
			Params:      kit.Params(map[string]any{"task": kit.String("Optional task to focus on, e.g. code, chat, writing.")}),
			Run:         performance,
		},
		agent.Tool{
			Name: "recent_failures", Topic: Topic, Label: "Reading failures",
			Description: "Recent failed requests grouped by cause, and connections that keep failing.",
			Params:      kit.Params(nil),
			Run:         failures,
		},
	)
}

func rangeOf(args map[string]any) string { return kit.Or(kit.Str(args, "range"), "7d") }

// ---- overview ------------------------------------------------------------------

func overview(ctx context.Context, args map[string]any) (agent.Result, error) {
	window := rangeOf(args)
	body, err := kit.Get(ctx, "/api/v1/usage/summary", url.Values{"range": {window}})
	if err != nil {
		return agent.Result{}, err
	}
	summary := kit.Obj(body)
	totals := kit.Obj(summary["totals"])
	requests := kit.Num(totals, "requests")
	data := map[string]any{
		"range":    window,
		"requests": requests,
		"costUsd":  kit.Round(kit.Num(totals, "costUsd"), 4),
		"savedUsd": kit.Round(kit.Num(totals, "savedUsd"), 4),
		"tokens":   kit.Num(totals, "inputTokens") + kit.Num(totals, "outputTokens"),
	}
	stats := []agent.Stat{
		{Label: "Requests", Value: kit.Count(requests)},
		{Label: "Cost", Value: kit.USD(kit.Num(totals, "costUsd"))},
		{Label: "Saved", Value: kit.USD(kit.Num(totals, "savedUsd")), Hint: "vs. paying list price"},
	}
	if rate, ok := totals["successRate"].(float64); ok {
		data["successRate"] = kit.Round(rate, 3)
		stats = append(stats, agent.Stat{Label: "Success", Value: kit.Pct(rate)})
	}
	if requests > 0 {
		share := kit.Num(totals, "freeRequests") / requests
		data["freeShare"] = kit.Round(share, 3)
		stats = append(stats, agent.Stat{Label: "Free", Value: kit.Pct(share)})
	}
	if latency, ok := totals["avgLatencyMs"].(float64); ok {
		data["avgLatencyMs"] = kit.Round(latency, 0)
		stats = append(stats, agent.Stat{Label: "Avg. latency", Value: kit.Ms(latency)})
	}
	if fallbacks := kit.Num(totals, "fallbacks"); fallbacks > 0 {
		data["fallbacks"] = fallbacks
	}
	var top []map[string]any
	for _, model := range first(kit.Objs(summary["topModels"]), 5) {
		top = append(top, map[string]any{"model": kit.Str(model, "model_label"), "requests": kit.Num(model, "requests"), "costUsd": kit.Round(kit.Num(model, "cost"), 4)})
	}
	if len(top) > 0 {
		data["topModels"] = top
	}
	var errs []map[string]any
	for _, row := range first(kit.Objs(summary["errors"]), 5) {
		errs = append(errs, map[string]any{"code": kit.Or(kit.Str(row, "error_code"), "unknown"), "count": kit.Num(row, "count")})
	}
	if len(errs) > 0 {
		data["errors"] = errs
	}

	ui := []agent.Element{agent.StatsUI("Last "+window, stats...)}
	series := kit.Objs(summary["series"])
	if len(series) > 1 {
		labels := make([]string, len(series))
		counts := make([]float64, len(series))
		for i, bucket := range series {
			labels[i] = bucketLabel(kit.Num(bucket, "bucket"), window)
			counts[i] = kit.Num(bucket, "requests")
		}
		ui = append(ui, agent.ChartUI("bar", "Requests", "", labels, agent.Series{Name: "Requests", Values: counts}))
	}
	ui = append(ui, agent.LinkUI("Open activity", "activity"))
	return agent.Result{Data: data, UI: ui, Summary: kit.Count(requests) + " requests"}, nil
}

// bucketLabel names a time bucket: an hour for a day, a date otherwise.
func bucketLabel(ms float64, window string) string {
	at := time.UnixMilli(int64(ms)).UTC()
	if window == "24h" {
		return at.Format("15:04")
	}
	return at.Format("Jan 2")
}

// ---- breakdown -----------------------------------------------------------------

var breakdownField = map[string]string{"model": "byModel", "provider": "byProvider", "key": "byKey", "group": "byRoutingGroup"}

func breakdown(ctx context.Context, args map[string]any) (agent.Result, error) {
	window := rangeOf(args)
	by := kit.Or(kit.Str(args, "by"), "model")
	body, err := kit.Get(ctx, "/api/v1/usage/analytics", url.Values{"range": {window}})
	if err != nil {
		return agent.Result{}, err
	}
	rows := kit.Objs(kit.Obj(body)[breakdownField[by]])
	sort.SliceStable(rows, func(a, b int) bool {
		if ca, cb := kit.Num(rows[a], "costUsd"), kit.Num(rows[b], "costUsd"); ca != cb {
			return ca > cb
		}
		return kit.Num(rows[a], "requests") > kit.Num(rows[b], "requests")
	})
	rows = first(rows, 10)
	data := make([]map[string]any, 0, len(rows))
	table := make([][]string, 0, len(rows))
	labels := make([]string, 0, len(rows))
	costs := make([]float64, 0, len(rows))
	for _, row := range rows {
		name := kit.Or(kit.Str(row, "name"), kit.Or(kit.Str(row, "key"), "none"))
		item := map[string]any{
			"name":     name,
			"requests": kit.Num(row, "requests"),
			"costUsd":  kit.Round(kit.Num(row, "costUsd"), 4),
			"savedUsd": kit.Round(kit.Num(row, "savedUsd"), 4),
		}
		success := "—"
		if rate, ok := row["successRate"].(float64); ok {
			item["successRate"] = kit.Round(rate, 3)
			success = kit.Pct(rate)
		}
		latency := "—"
		if p50, ok := row["latencyP50"].(float64); ok {
			item["latencyP50Ms"] = p50
			latency = kit.Ms(p50)
		}
		data = append(data, item)
		table = append(table, []string{name, kit.Count(kit.Num(row, "requests")), kit.USD(kit.Num(row, "costUsd")), success, latency})
		labels = append(labels, name)
		costs = append(costs, kit.Round(kit.Num(row, "costUsd"), 4))
	}
	result := agent.Result{Data: map[string]any{"range": window, "by": by, "rows": data}, Summary: fmt.Sprintf("%d %ss", len(rows), by)}
	if len(table) > 0 {
		result.UI = []agent.Element{agent.TableUI("By "+by+", last "+window, []string{strings.ToUpper(by[:1]) + by[1:], "Requests", "Cost", "Success", "p50"}, table)}
		if sum(costs) > 0 && len(costs) > 1 {
			result.UI = append(result.UI, agent.ChartUI("bar", "Cost by "+by, "USD", labels, agent.Series{Name: "Cost", Values: costs}))
		}
	}
	return result, nil
}

// ---- performance ---------------------------------------------------------------

func performance(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Get(ctx, "/api/v1/usage/learning", nil)
	if err != nil {
		return agent.Result{}, err
	}
	learning := kit.Obj(body)
	task := strings.ToLower(strings.TrimSpace(kit.Str(args, "task")))
	byTask := map[string][]map[string]any{}
	for _, cell := range kit.Objs(learning["cells"]) {
		name := kit.Str(cell, "task")
		if task != "" && !strings.Contains(strings.ToLower(name), task) {
			continue
		}
		byTask[name] = append(byTask[name], cell)
	}
	tasks := make([]string, 0, len(byTask))
	for name := range byTask {
		tasks = append(tasks, name)
	}
	sort.Strings(tasks)
	best := map[string]any{}
	var table [][]string
	for _, name := range tasks {
		cells := byTask[name]
		sort.SliceStable(cells, func(a, b int) bool { return kit.Num(cells[a], "score") > kit.Num(cells[b], "score") })
		var top []map[string]any
		for _, cell := range first(cells, 3) {
			item := map[string]any{
				"model":       kit.Or(kit.Str(cell, "name"), kit.Str(cell, "model")),
				"score":       kit.Round(kit.Num(cell, "score"), 2),
				"quality":     kit.Round(kit.Num(cell, "quality"), 2),
				"speed":       kit.Round(kit.Num(cell, "speed"), 2),
				"reliability": kit.Round(kit.Num(cell, "reliability"), 2),
				"answers":     kit.Num(cell, "answers"),
			}
			if cell["free"] != nil {
				item["free"] = true
			}
			top = append(top, item)
			table = append(table, []string{name, kit.Str(item, "model"), strconv.FormatFloat(kit.Num(item, "score"), 'f', 2, 64), kit.Count(kit.Num(item, "answers"))})
		}
		best[name] = top
	}
	var fastest []map[string]any
	for _, model := range first(kit.Objs(learning["fastest"]), 5) {
		item := map[string]any{"model": kit.Or(kit.Str(model, "name"), kit.Str(model, "model")), "samples": kit.Num(model, "samples")}
		for _, field := range []string{"latencyMs", "tps", "reliability"} {
			if v, ok := model[field].(float64); ok {
				item[field] = kit.Round(v, 2)
			}
		}
		fastest = append(fastest, item)
	}
	data := map[string]any{"bestByTask": best, "fastest": fastest, "answers": kit.Num(learning, "answers")}
	if now, ok := learning["firstTryNow"].(float64); ok {
		data["firstTryRate"] = kit.Round(now, 3)
	}
	if len(best) == 0 {
		data["note"] = "Not enough traffic yet to rank models for this user."
	}
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d tasks", len(tasks))}
	if len(table) > 0 {
		result.UI = []agent.Element{agent.TableUI("Best models by task", []string{"Task", "Model", "Score", "Answers"}, table)}
	}
	return result, nil
}

// ---- failures ------------------------------------------------------------------

// failureLogs is how many recent failed requests are read.
const failureLogs = 100

func failures(ctx context.Context, _ map[string]any) (agent.Result, error) {
	body, err := kit.Get(ctx, "/api/v1/usage/logs", url.Values{"status": {"error"}, "limit": {strconv.Itoa(failureLogs)}})
	if err != nil {
		return agent.Result{}, err
	}
	type group struct {
		code, model, message string
		count                int
		last                 float64
	}
	groups := map[string]*group{}
	var order []string
	for _, row := range kit.Objs(kit.Obj(body)["logs"]) {
		code := kit.Or(kit.Str(row, "errorCode"), "unknown")
		model := kit.Or(kit.Str(row, "model"), kit.Str(row, "requestedModel"))
		id := code + "|" + model
		g, ok := groups[id]
		if !ok {
			// The error text is the upstream's; it is clipped because a provider
			// may echo part of a request in it.
			g = &group{code: code, model: model, message: kit.Clip(kit.Str(row, "errorMessage"), 120)}
			groups[id] = g
			order = append(order, id)
		}
		g.count++
		g.last = max(g.last, kit.Num(row, "createdAt"))
	}
	sort.SliceStable(order, func(a, b int) bool { return groups[order[a]].count > groups[order[b]].count })
	var causes []map[string]any
	var table [][]string
	for _, id := range first(order, 8) {
		g := groups[id]
		item := map[string]any{"code": g.code, "model": g.model, "count": g.count}
		if g.message != "" {
			item["message"] = g.message
		}
		if g.last > 0 {
			item["last"] = time.UnixMilli(int64(g.last)).UTC().Format(time.RFC3339)
		}
		causes = append(causes, item)
		table = append(table, []string{g.code, g.model, strconv.Itoa(g.count)})
	}
	data := map[string]any{"recentFailures": causes}

	if health, err := kit.Get(ctx, "/api/v1/usage/health", nil); err == nil {
		h := kit.Obj(health)
		summary := map[string]any{"requests24h": kit.Num(h, "requests"), "failed24h": kit.Num(h, "failed"), "unanswered24h": kit.Num(h, "noCapacity")}
		if kit.Bool(h, "shortOfCapacity") {
			summary["shortOfCapacity"] = true
		}
		var failing []map[string]any
		for _, slug := range first(kit.Objs(h["failing"]), 5) {
			item := map[string]any{"provider": kit.Or(kit.Str(slug, "label"), kit.Str(slug, "slug")), "attempts": kit.Num(slug, "attempts"), "successes": kit.Num(slug, "successes")}
			if problem := kit.Str(slug, "lastProblem"); problem != "" {
				item["lastProblem"] = kit.Clip(problem, 120)
			}
			failing = append(failing, item)
		}
		if len(failing) > 0 {
			summary["failingConnections"] = failing
		}
		data["health"] = summary
	}
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d causes", len(causes))}
	if len(table) > 0 {
		result.UI = []agent.Element{agent.TableUI("Recent failures", []string{"Cause", "Model", "Count"}, table)}
	}
	result.UI = append(result.UI, agent.LinkUI("Open activity", "activity"))
	return result, nil
}

// ---- helpers -------------------------------------------------------------------

func first[T any](list []T, n int) []T {
	if len(list) > n {
		return list[:n]
	}
	return list
}

func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}
