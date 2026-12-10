// Package pools is the assistant's pool tools: see, start and join pools of
// NeoRouters, invite partners, choose what each pool shares, pause, leave.
package pools

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "pools"

const route = "/api/v1/pools"

// page is the app page pools live on.
const page = "team"

var (
	poolName      = kit.F("name", "Pool name", kit.String("1-60 characters."))
	poolRef       = kit.F("pool", "Pool", kit.String("The pool's id or name."))
	linkField     = kit.F("link", "Invite link", kit.String("The pool invite link the user received."))
	selfName      = kit.F("selfName", "Your name in the pool", kit.String("How partners see this NeoRouter, 1-60 characters."))
	sharedField   = kit.F("sharedAccountIds", "Shared connections", kit.Strings("Ids or names of the user's provider connections to share (from list_pools 'shareable'). Empty shares none."))
	shareKindList = map[string]any{"type": "array", "description": "Kinds of models to share: free, plan, paid.",
		"items": map[string]any{"type": "string", "enum": []any{"free", "plan", "paid"}}}
)

// shareSettings are a pool's share caps; null means automatic.
var shareSettings = kit.Fields{
	kit.F("requestsPerDay", "Requests per day", kit.Integer("Cap per partner per day, 1-100000; null for automatic.")),
	kit.F("tokensPerDay", "Tokens per day", kit.Integer("Cap per partner per day, 1000-100000000; null for automatic.")),
	kit.F("concurrent", "Parallel requests", kit.Integer("Per partner, 1-20; null for automatic.")),
	kit.F("reserve", "Kept for you", kit.Number("Share of capacity always kept for the user's own requests, 0-0.9; null for automatic.")),
	sharedField,
	kit.F("shareKinds", "Kinds per connection", map[string]any{"type": "object",
		"description": `Per connection id, which kinds it shares, e.g. {"<id>":["free","plan"]}.`}),
}

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "pools: share providers with other NeoRouters; start, join, invite, share caps, pause, leave, activity",
		Keywords: []string{"pool", "partner", "share", "teilen"},
	})
	poolOnly := kit.Params(kit.Fields{poolRef}.Props(), "pool")
	r.Add(
		agent.Tool{
			Name: "list_pools", Topic: Topic, Label: "Reading your pools",
			Description: "List the user's pools with partners, share caps and invites, plus the connections that could be shared and the pool privacy switch.",
			Params:      kit.Params(nil),
			Run:         list,
		},
		agent.Tool{
			Name: "pool_activity", Topic: Topic, Label: "Reading pool activity",
			Description: "What partners used of the user's providers and what the user used of theirs.",
			Params: kit.Params(map[string]any{
				"pool": poolRef.Schema,
				"days": kit.Integer("Days to look back (default 7)."),
			}, "pool"),
			Run: activity,
		},
		agent.Tool{
			Name: "preview_pool_invite", Topic: Topic, Label: "Checking the invite",
			Description: "Show what a pool invite link leads to before joining.",
			Params:      kit.Params(kit.Fields{linkField}.Props(), "link"),
			Run:         preview,
		},
		agent.Tool{
			Name: "sync_pool", Topic: Topic, Label: "Syncing the pool",
			Description: "Refresh a pool's partners and models now.",
			Params:      poolOnly,
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				pool, err := findPool(ctx, kit.Str(args, "pool"))
				if err != nil {
					return agent.Result{}, err
				}
				return change(ctx, http.MethodPost, poolPath(pool, "sync"), nil, kit.Str(pool, "id"), "Synced")
			},
		},
		agent.Tool{
			Name: "create_pool", Topic: Topic, Label: "Starting a pool", Write: true,
			Description: "Start a pool the user hosts. Invite partners afterwards with create_pool_invite.",
			Params: kit.Fields{poolName, selfName, sharedField}.
				Params("name", "selfName"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Start pool", Rows: kit.Fields{poolName, selfName, sharedField}.Rows(args)}
			},
			Run: create,
		},
		agent.Tool{
			Name: "join_pool", Topic: Topic, Label: "Joining a pool", Write: true,
			Description: "Join a pool with an invite link.",
			Params:      kit.Fields{linkField, selfName, sharedField}.Params("link", "selfName"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Join pool", Rows: kit.Fields{selfName, sharedField}.Rows(args)}
			},
			Run: join,
		},
		agent.Tool{
			Name: "create_pool_invite", Topic: Topic, Label: "Creating an invite", Write: true,
			Description: "Create a single-use invite link for a pool the user hosts. The link is shown to the user, not to you.",
			Params:      poolOnly,
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Invite link for " + kit.Show(args["pool"])}
			},
			Run: invite,
		},
		agent.Tool{
			Name: "revoke_pool_invite", Topic: Topic, Label: "Revoking an invite", Write: true,
			Description: "Revoke an open invite link of a pool.",
			Params: kit.Params(map[string]any{
				"pool":   poolRef.Schema,
				"invite": kit.String("The invite's id (from list_pools)."),
			}, "pool", "invite"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Revoke invite of " + kit.Show(args["pool"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "The link stops working."}}}
			},
			Run: revokeInvite,
		},
		agent.Tool{
			Name: "update_pool_share", Topic: Topic, Label: "Changing what you share", Write: true,
			Description: "Change a pool's share caps, which connections it shares and their kinds. Send only what changes; null sets a cap back to automatic.",
			Params:      shareSettings.With(poolRef).Params("pool"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change sharing in " + kit.Show(args["pool"]), Rows: shareSettings.Rows(args)}
			},
			Run: updateShare,
		},
		agent.Tool{
			Name: "set_pool_connection_share", Topic: Topic, Label: "Changing a shared connection", Write: true,
			Description: "Share or stop sharing one provider connection in a pool, and which kinds of its models.",
			Params: kit.Params(map[string]any{
				"pool":       poolRef.Schema,
				"connection": kit.String("The connection's id or name (from list_pools 'shareable')."),
				"shared":     kit.Boolean("Share it (true) or stop (false)."),
				"kinds":      shareKindList,
			}, "pool", "connection"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Share " + kit.Show(args["connection"]) + " in " + kit.Show(args["pool"]),
					Rows: kit.Fields{kit.F("shared", "Shared", nil), kit.F("kinds", "Kinds", nil)}.Rows(args)}
			},
			Run: connectionShare,
		},
		toggle("pause_pool", "Pausing a pool", "Pause or resume a whole pool: paused, nobody uses anyone's providers through it.",
			"paused", "Pause (true) or resume (false).", "paused",
			func(args map[string]any) string { return pausedWord(args) + " pool " + kit.Show(args["pool"]) }),
		toggle("set_pool_relay", "Changing the relay", "Host only: let partners that cannot reach each other go through this NeoRouter.",
			"enabled", "Relay on (true) or off (false).", "relay",
			func(args map[string]any) string {
				return "Relay in " + kit.Show(args["pool"]) + ": " + kit.Show(args["enabled"])
			}),
		agent.Tool{
			Name: "set_pool_partner_paused", Topic: Topic, Label: "Pausing a partner", Write: true,
			Description: "Pause or resume one partner: paused, neither side uses the other's providers.",
			Params: kit.Params(map[string]any{
				"pool":    poolRef.Schema,
				"partner": kit.String("The partner's name or member id."),
				"paused":  kit.Boolean("Pause (true) or resume (false)."),
			}, "pool", "partner", "paused"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: pausedWord(args) + " partner " + kit.Show(args["partner"])}
			},
			Run: partnerPaused,
		},
		agent.Tool{
			Name: "set_pool_privacy", Topic: Topic, Label: "Changing pool privacy", Write: true,
			Description: "For all pools: keep requests with very sensitive content on the user's own providers.",
			Params:      kit.Params(map[string]any{"keepSensitivePrivate": kit.Boolean("Keep sensitive requests off pools.")}, "keepSensitivePrivate"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Pool privacy", Rows: []agent.Row{{Label: "Keep sensitive requests private", Value: kit.Show(args["keepSensitivePrivate"])}}}
			},
			Run: privacy,
		},
		agent.Tool{
			Name: "remove_pool_member", Topic: Topic, Label: "Removing a partner", Write: true,
			Description: "Host only: remove a partner from a pool.",
			Params: kit.Params(map[string]any{
				"pool":    poolRef.Schema,
				"partner": kit.String("The partner's name or member id."),
			}, "pool", "partner"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Remove " + kit.Show(args["partner"]) + " from " + kit.Show(args["pool"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "They lose access to this pool at once."}}}
			},
			Run: removeMember,
		},
		agent.Tool{
			Name: "leave_pool", Topic: Topic, Label: "Leaving a pool", Write: true,
			Description: "Leave a pool. If the user hosts it, the pool ends for everyone.",
			Params:      poolOnly,
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Leave pool " + kit.Show(args["pool"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "Sharing stops at once. Rejoining needs a new invite."}}}
			},
			Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
				pool, err := findPool(ctx, kit.Str(args, "pool"))
				if err != nil {
					return agent.Result{}, err
				}
				if _, err := kit.Call(ctx, http.MethodPost, poolPath(pool, "leave"), nil); err != nil {
					return agent.Result{}, err
				}
				return agent.Result{Data: map[string]any{"done": true}, Summary: "Left " + kit.Str(pool, "name")}, nil
			},
		},
	)
}

// toggle is a write tool that PUTs {field: bool} to a pool's sub-route.
func toggle(name, label, description, field, fieldHelp, suffix string, title func(map[string]any) string) agent.Tool {
	return agent.Tool{
		Name: name, Topic: Topic, Label: label, Write: true, Description: description,
		Params: kit.Params(map[string]any{"pool": poolRef.Schema, field: kit.Boolean(fieldHelp)}, "pool", field),
		Confirm: func(args map[string]any) agent.Confirm {
			return agent.Confirm{Title: title(args)}
		},
		Run: func(ctx context.Context, args map[string]any) (agent.Result, error) {
			pool, err := findPool(ctx, kit.Str(args, "pool"))
			if err != nil {
				return agent.Result{}, err
			}
			return change(ctx, http.MethodPut, poolPath(pool, suffix), map[string]any{field: args[field]}, kit.Str(pool, "id"), "Changed")
		},
	}
}

func pausedWord(args map[string]any) string {
	if kit.Bool(args, "paused") {
		return "Pause"
	}
	return "Resume"
}

func summary(ctx context.Context) (map[string]any, error) {
	body, err := kit.Get(ctx, route, nil)
	if err != nil {
		return nil, err
	}
	return kit.Obj(body), nil
}

// findPool resolves a pool by id or name.
func findPool(ctx context.Context, ref string) (map[string]any, error) {
	sum, err := summary(ctx)
	if err != nil {
		return nil, err
	}
	return poolIn(sum, ref)
}

func poolIn(sum map[string]any, ref string) (map[string]any, error) {
	return kit.Lookup{What: "pool", List: "list_pools"}.Find(kit.Objs(sum["pools"]), ref)
}

// findPartner resolves a partner of pool by member id, link id or name.
func findPartner(pool map[string]any, ref string) (map[string]any, error) {
	return kit.Lookup{What: "partner", List: "list_pools", IDs: []string{"memberId", "linkId"}}.Find(kit.Objs(pool["partners"]), ref)
}

// connectionID resolves a shareable connection by id or label.
func connectionID(sum map[string]any, ref string) (string, error) {
	account, err := kit.Lookup{What: "shareable connection", List: "list_pools", Names: []string{"label"}}.Find(kit.Objs(sum["shareable"]), ref)
	return kit.Str(account, "id"), err
}

// connectionIDs resolves sharedAccountIds in args, if present.
func connectionIDs(sum map[string]any, args map[string]any) error {
	raw, ok := args["sharedAccountIds"]
	if !ok || raw == nil {
		return nil
	}
	ids := []any{}
	for _, item := range kit.List(raw) {
		id, err := connectionID(sum, kit.Show(item))
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}
	args["sharedAccountIds"] = ids
	return nil
}

func poolPath(pool map[string]any, suffix ...string) string {
	return kit.Path(route, append([]string{kit.Str(pool, "id")}, suffix...)...)
}

// connectionNames maps connection ids to their names.
func connectionNames(sum map[string]any) map[string]string {
	names := map[string]string{}
	for _, account := range kit.Objs(sum["shareable"]) {
		names[kit.Str(account, "id")] = kit.Str(account, "label")
	}
	return names
}

// brief is what the model reads about a pool.
func brief(pool map[string]any, names map[string]string) map[string]any {
	out := kit.Pick(pool, "id", "name", "isHost", "paused", "selfName", "lastSyncAt", "share", "shareKinds")
	out["relay"] = kit.Obj(pool["relay"])
	var shared []string
	for _, id := range kit.Strs(pool, "sharedAccountIds") {
		shared = append(shared, kit.Or(names[id], id))
	}
	out["shared"] = shared
	var partners []map[string]any
	for _, partner := range kit.Objs(pool["partners"]) {
		p := kit.Pick(partner, "memberId", "name", "isHost", "state", "problem", "models")
		if balance := kit.Obj(partner["balance"]); len(balance) > 0 {
			p["balance"] = kit.Str(balance, "state")
		}
		partners = append(partners, p)
	}
	out["partners"] = partners
	out["invites"] = kit.Only(kit.Objs(pool["invites"]), "id", "expiresAt")
	return out
}

func list(ctx context.Context, _ map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	names := connectionNames(sum)
	pools := kit.Objs(sum["pools"])
	data := map[string]any{
		"privacy":   sum["privacy"],
		"maxPools":  sum["maxPools"],
		"shareable": kit.Only(kit.Objs(sum["shareable"]), "id", "label", "definitionId", "enabled", "freeModels", "planModels", "paidModels"),
	}
	var briefs []map[string]any
	rows := make([][]string, 0, len(pools))
	for _, pool := range pools {
		briefs = append(briefs, brief(pool, names))
		role := "member"
		if kit.Bool(pool, "isHost") {
			role = "host"
		}
		state := "active"
		if kit.Bool(pool, "paused") {
			state = "paused"
		}
		rows = append(rows, []string{kit.Str(pool, "name"), role, strconv.Itoa(len(kit.List(pool["partners"]))),
			strconv.Itoa(len(kit.List(pool["sharedAccountIds"]))), state})
	}
	data["pools"] = briefs
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d pools", len(pools))}
	if len(rows) > 0 {
		result.UI = []agent.Element{agent.TableUI("Pools", []string{"Pool", "Role", "Partners", "Shared", "Status"}, rows)}
	}
	return result, nil
}

func activity(ctx context.Context, args map[string]any) (agent.Result, error) {
	pool, err := findPool(ctx, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	var query url.Values
	if days := kit.Num(args, "days"); days > 0 {
		query = url.Values{"days": {strconv.Itoa(int(days))}}
	}
	body, err := kit.Get(ctx, poolPath(pool, "activity"), query)
	if err != nil {
		return agent.Result{}, err
	}
	act := kit.Obj(body)
	given, taken := kit.Obj(act["given"]), kit.Obj(act["taken"])
	rowsOf := func(side map[string]any, key string) []map[string]any {
		return kit.Only(kit.Objs(side[key]), "name", "requests", "tokens", "costUsd")
	}
	data := map[string]any{
		"days": act["days"],
		"given": map[string]any{"requests": given["requests"], "tokens": given["tokens"], "costUsd": given["costUsd"],
			"byPartner": rowsOf(given, "byPartner"), "byModel": rowsOf(given, "byModel"), "byConnection": rowsOf(given, "byConnection")},
		"taken": map[string]any{"requests": taken["requests"], "tokens": taken["tokens"], "costUsd": taken["costUsd"],
			"byPartner": rowsOf(taken, "byPartner"), "byModel": rowsOf(taken, "byModel")},
	}
	ui := []agent.Element{agent.StatsUI(fmt.Sprintf("%s, last %s days", kit.Str(pool, "name"), kit.Str(act, "days")),
		agent.Stat{Label: "Given", Value: kit.Count(kit.Num(given, "requests")) + " req", Hint: kit.Count(kit.Num(given, "tokens")) + " tokens"},
		agent.Stat{Label: "Taken", Value: kit.Count(kit.Num(taken, "requests")) + " req", Hint: kit.Count(kit.Num(taken, "tokens")) + " tokens"},
		agent.Stat{Label: "Value taken", Value: kit.USD(kit.Num(taken, "costUsd"))},
	)}
	partners := map[string][2]float64{}
	var order []string
	for i, side := range []map[string]any{given, taken} {
		for _, row := range kit.Objs(side["byPartner"]) {
			name := kit.Or(kit.Str(row, "name"), "?")
			if _, seen := partners[name]; !seen {
				order = append(order, name)
			}
			v := partners[name]
			v[i] = kit.Num(row, "requests")
			partners[name] = v
		}
	}
	if len(order) > 0 {
		rows := make([][]string, 0, len(order))
		for _, name := range order {
			rows = append(rows, []string{name, kit.Count(partners[name][0]), kit.Count(partners[name][1])})
		}
		ui = append(ui, agent.TableUI("By partner (requests)", []string{"Partner", "Given", "Taken"}, rows))
	}
	return agent.Result{Data: data, UI: ui, Summary: kit.Str(pool, "name")}, nil
}

func preview(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPost, route+"/preview", map[string]any{"link": args["link"]})
	if err != nil {
		return agent.Result{}, err
	}
	p := kit.Obj(body)
	var members []string
	for _, member := range kit.Objs(p["members"]) {
		members = append(members, kit.Str(member, "name"))
	}
	data := map[string]any{
		"pool": kit.Str(kit.Obj(p["pool"]), "name"), "host": kit.Str(kit.Obj(p["host"]), "name"),
		"members": members, "alreadyMember": p["alreadyMember"], "relay": p["relay"],
	}
	return agent.Result{
		Data:    data,
		Summary: kit.Str(kit.Obj(p["pool"]), "name"),
		UI: []agent.Element{agent.FactsUI(kit.Str(kit.Obj(p["pool"]), "name"),
			agent.Row{Label: "Host", Value: kit.Str(kit.Obj(p["host"]), "name")},
			agent.Row{Label: "Members", Value: kit.Or(strings.Join(members, ", "), "none yet")},
			agent.Row{Label: "Already a member", Value: kit.YesNo(kit.Bool(p, "alreadyMember"))},
		)},
	}, nil
}

// afterJoin answers create and join: the pool now in the summary.
func afterJoin(body any, verb string) agent.Result {
	sum := kit.Obj(body)
	id := kit.Str(sum, "poolId")
	pool, err := poolIn(sum, id)
	if err != nil {
		return agent.Result{Data: map[string]any{"poolId": id}, Summary: verb}
	}
	return agent.Result{
		Data:    brief(pool, connectionNames(sum)),
		Summary: verb + " " + kit.Str(pool, "name"),
		UI:      []agent.Element{agent.LinkUI("Open pools", page)},
	}
}

func create(ctx context.Context, args map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	if err := connectionIDs(sum, args); err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPost, route, kit.Pick(args, "name", "selfName", "sharedAccountIds"))
	if err != nil {
		return agent.Result{}, err
	}
	return afterJoin(body, "Started"), nil
}

func join(ctx context.Context, args map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	if err := connectionIDs(sum, args); err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPost, route+"/join", kit.Pick(args, "link", "selfName", "sharedAccountIds"))
	if err != nil {
		return agent.Result{}, err
	}
	return afterJoin(body, "Joined"), nil
}

func invite(ctx context.Context, args map[string]any) (agent.Result, error) {
	pool, err := findPool(ctx, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPost, poolPath(pool, "invites"), nil)
	if err != nil {
		return agent.Result{}, err
	}
	inv := kit.Obj(body)
	return agent.Result{
		Data: map[string]any{
			"id": inv["id"], "expiresAt": inv["expiresAt"],
			"note": "The link is shown to the user with a copy button. It works once; send it to one partner.",
		},
		Summary: "Invite for " + kit.Str(pool, "name"),
		UI: []agent.Element{agent.SecretUI("Invite to "+kit.Str(pool, "name"), kit.Str(inv, "link"),
			"Send it to one partner. It works once and expires "+kit.Str(inv, "expiresAt")+".")},
	}, nil
}

func revokeInvite(ctx context.Context, args map[string]any) (agent.Result, error) {
	pool, err := findPool(ctx, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	if _, err := kit.Call(ctx, http.MethodDelete, poolPath(pool, "invites", kit.Str(args, "invite")), nil); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: map[string]any{"done": true}, Summary: "Invite revoked"}, nil
}

// change sends one pool change and answers with the pool as it is now.
func change(ctx context.Context, method, path string, body any, poolID, verb string) (agent.Result, error) {
	answer, err := kit.Call(ctx, method, path, body)
	if err != nil {
		return agent.Result{}, err
	}
	sum := kit.Obj(answer)
	pool, err := poolIn(sum, poolID)
	if err != nil {
		return agent.Result{Data: map[string]any{"done": true}, Summary: verb}, nil
	}
	return agent.Result{Data: brief(pool, connectionNames(sum)), Summary: verb + " " + kit.Str(pool, "name")}, nil
}

func updateShare(ctx context.Context, args map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	pool, err := poolIn(sum, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	if err := connectionIDs(sum, args); err != nil {
		return agent.Result{}, err
	}
	if kinds, ok := args["shareKinds"].(map[string]any); ok {
		resolved := map[string]any{}
		for ref, list := range kinds {
			id, err := connectionID(sum, ref)
			if err != nil {
				return agent.Result{}, err
			}
			resolved[id] = list
		}
		args["shareKinds"] = resolved
	}
	result, err := change(ctx, http.MethodPut, poolPath(pool, "share"), kit.Pick(args, shareSettings.Names()...), kit.Str(pool, "id"), "Changed")
	if err == nil {
		result.UI = []agent.Element{agent.FactsUI("Sharing in "+kit.Str(pool, "name"), shareSettings.Rows(args)...)}
	}
	return result, err
}

func connectionShare(ctx context.Context, args map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	pool, err := poolIn(sum, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	id, err := connectionID(sum, kit.Str(args, "connection"))
	if err != nil {
		return agent.Result{}, err
	}
	body := kit.Pick(args, "shared", "kinds")
	if len(body) == 0 {
		body["shared"] = true
	}
	return change(ctx, http.MethodPut, poolPath(pool, "accounts", id, "share"), body, kit.Str(pool, "id"), "Changed")
}

func partnerPaused(ctx context.Context, args map[string]any) (agent.Result, error) {
	pool, err := findPool(ctx, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	partner, err := findPartner(pool, kit.Str(args, "partner"))
	if err != nil {
		return agent.Result{}, err
	}
	link := kit.Str(partner, "linkId")
	if link == "" {
		return agent.Result{}, fmt.Errorf("%s cannot be paused on its own here (no direct link); pause the pool instead", kit.Str(partner, "name"))
	}
	return change(ctx, http.MethodPut, kit.Path(route, "partners", link, "paused"),
		map[string]any{"paused": args["paused"]}, kit.Str(pool, "id"), pausedWord(args)+"d")
}

func privacy(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPut, route+"/privacy", kit.Pick(args, "keepSensitivePrivate"))
	if err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: kit.Obj(body)["privacy"], Summary: "Pool privacy saved"}, nil
}

func removeMember(ctx context.Context, args map[string]any) (agent.Result, error) {
	pool, err := findPool(ctx, kit.Str(args, "pool"))
	if err != nil {
		return agent.Result{}, err
	}
	partner, err := findPartner(pool, kit.Str(args, "partner"))
	if err != nil {
		return agent.Result{}, err
	}
	return change(ctx, http.MethodDelete, poolPath(pool, "members", kit.Str(partner, "memberId")), nil,
		kit.Str(pool, "id"), "Removed "+kit.Str(partner, "name")+" from")
}
