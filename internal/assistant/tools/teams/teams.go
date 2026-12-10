// Package teams is the assistant's team tools: who helps manage this NeoRouter,
// invite links, what each member may do, and joining or leaving someone's team.
package teams

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
	spaces "github.com/NeoLabs-Systems/neorouter/internal/teams"
)

// Topic is the tools' topic name.
const Topic = "teams"

const route = "/api/v1/teams"

// page is the app page the team lives on.
const page = "team"

// permissionList is the rights an owner can grant.
var permissionList = func() map[string]any {
	values := make([]any, len(spaces.PERMISSIONS))
	for i, permission := range spaces.PERMISSIONS {
		values[i] = permission
	}
	return map[string]any{"type": "array",
		"description": "Rights to grant. Each create/edit/delete right brings its view right.",
		"items":       map[string]any{"type": "string", "enum": values}}
}()

var (
	permissions = kit.F("permissions", "Rights", permissionList)
	preset      = kit.F("preset", "Preset", kit.Enum("A ready set instead of permissions: view (look only), keys (manage keys), full (everything).", "view", "keys", "full"))
	memberRef   = kit.F("member", "Member", kit.String("The member's user id, username or display name."))
	linkField   = kit.F("link", "Invite link", kit.String("The team invite link the user received."))
)

var inviteFields = kit.Fields{
	kit.F("label", "Label", kit.String("Who the invite is for, up to 80 characters.")),
	permissions, preset,
	kit.F("expiresInHours", "Expires after (hours)", kit.Integer("1-2160; null for never.")),
	kit.F("singleUse", "Single use", kit.Boolean("The link works once.")),
}

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "team: members who help manage this NeoRouter, invite links, member rights, joining or leaving a team",
		Keywords: []string{"team", "member", "invite", "einladen", "mitglied", "permission", "recht"},
	})
	r.Add(
		agent.Tool{
			Name: "get_team", Topic: Topic, Label: "Reading your team",
			Description: "List team members with their rights, open invites, and whose team the user is in.",
			Params:      kit.Params(nil),
			Run:         get,
		},
		agent.Tool{
			Name: "preview_team_invite", Topic: Topic, Label: "Checking the invite",
			Description: "Show whose team an invite link leads to and the rights it grants.",
			Params:      kit.Params(kit.Fields{linkField}.Props(), "link"),
			Run:         preview,
		},
		agent.Tool{
			Name: "create_team_invite", Topic: Topic, Label: "Creating an invite", Write: true,
			Description: "Create a link that invites someone into the user's team with the given rights (permissions or preset). The link is shown to the user, not to you.",
			Params:      inviteFields.Params(),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Team invite", Rows: inviteFields.Rows(args)}
			},
			Run: createInvite,
		},
		agent.Tool{
			Name: "revoke_team_invite", Topic: Topic, Label: "Revoking an invite", Write: true,
			Description: "Revoke an open team invite link.",
			Params:      kit.Params(map[string]any{"invite": kit.String("The invite's id or label.")}, "invite"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Revoke invite " + kit.Show(args["invite"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "The link stops working."}}}
			},
			Run: revokeInvite,
		},
		agent.Tool{
			Name: "set_member_permissions", Topic: Topic, Label: "Changing rights", Write: true,
			Description: "Set what a team member may do (replaces their rights). Use permissions or preset.",
			Params:      kit.Fields{memberRef, permissions, preset}.Params("member"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Rights of " + kit.Show(args["member"]), Rows: kit.Fields{permissions, preset}.Rows(args)}
			},
			Run: setPermissions,
		},
		agent.Tool{
			Name: "remove_team_member", Topic: Topic, Label: "Removing a member", Write: true,
			Description: "Remove someone from the user's team.",
			Params:      kit.Fields{memberRef}.Params("member"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Remove " + kit.Show(args["member"]) + " from your team", Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "They lose access to this NeoRouter at once."}}}
			},
			Run: removeMember,
		},
		agent.Tool{
			Name: "join_team", Topic: Topic, Label: "Joining a team", Write: true,
			Description: "Join someone's team with an invite link.",
			Params:      kit.Fields{linkField}.Params("link"),
			Confirm: func(map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Join team"}
			},
			Run: join,
		},
		agent.Tool{
			Name: "leave_team", Topic: Topic, Label: "Leaving the team", Write: true,
			Description: "Leave the team the user is a member of.",
			Params:      kit.Params(nil),
			Confirm: func(map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Leave team", Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "You lose access to that space. Rejoining needs a new invite."}}}
			},
			Run: func(ctx context.Context, _ map[string]any) (agent.Result, error) {
				body, err := kit.Call(ctx, http.MethodPost, route+"/leave", nil)
				if err != nil {
					return agent.Result{}, err
				}
				return agent.Result{Data: brief(kit.Obj(body)), Summary: "Left the team"}, nil
			},
		},
	)
}

func summary(ctx context.Context) (map[string]any, error) {
	body, err := kit.Get(ctx, route, nil)
	if err != nil {
		return nil, err
	}
	return kit.Obj(body), nil
}

func userName(user map[string]any) string {
	return kit.Or(kit.Str(user, "displayName"), kit.Str(user, "username"))
}

// brief is what the model reads about the team.
func brief(sum map[string]any) map[string]any {
	var members []map[string]any
	for _, member := range kit.Objs(sum["members"]) {
		user := kit.Obj(member["user"])
		members = append(members, map[string]any{
			"id": kit.Str(user, "id"), "username": kit.Str(user, "username"), "displayName": kit.Str(user, "displayName"),
			"permissions": member["permissions"], "joinedAt": member["joinedAt"],
		})
	}
	out := map[string]any{
		"members": members,
		"invites": kit.Only(kit.Objs(sum["invites"]), "id", "label", "permissions", "singleUse", "useCount", "expiresAt", "status"),
	}
	if memberOf := kit.Obj(sum["memberOf"]); len(memberOf) > 0 {
		out["memberOf"] = map[string]any{"owner": userName(kit.Obj(memberOf["owner"])), "permissions": memberOf["permissions"]}
	}
	return out
}

func get(ctx context.Context, _ map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := brief(sum)
	data["presets"] = sum["presets"]
	members := kit.Objs(sum["members"])
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d members", len(members))}
	if len(members) > 0 {
		rows := make([][]string, 0, len(members))
		for _, member := range members {
			rows = append(rows, []string{userName(kit.Obj(member["user"])), rightsText(kit.Strs(member, "permissions"), sum)})
		}
		result.UI = append(result.UI, agent.TableUI("Team", []string{"Member", "Rights"}, rows))
	}
	var open [][]string
	for _, invite := range kit.Objs(sum["invites"]) {
		if kit.Str(invite, "status") == "active" || kit.Str(invite, "status") == "" {
			open = append(open, []string{kit.Or(kit.Str(invite, "label"), "—"), rightsText(kit.Strs(invite, "permissions"), sum), kit.Or(kit.Str(invite, "expiresAt"), "never")})
		}
	}
	if len(open) > 0 {
		result.UI = append(result.UI, agent.TableUI("Open invites", []string{"For", "Rights", "Expires"}, open))
	}
	return result, nil
}

// rightsText names a preset when the rights match one, else counts them.
func rightsText(granted []string, sum map[string]any) string {
	presets := kit.Obj(sum["presets"])
	for _, name := range []string{"full", "keys", "view"} {
		if sameSet(granted, kit.Strs(presets, name)) {
			return name
		}
	}
	return fmt.Sprintf("%d rights", len(granted))
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	set := map[string]bool{}
	for _, item := range a {
		set[item] = true
	}
	for _, item := range b {
		if !set[item] {
			return false
		}
	}
	return true
}

// rights resolves permissions or a preset into the list the API takes.
func rights(ctx context.Context, args map[string]any, required bool) ([]any, bool, error) {
	if name := kit.Str(args, "preset"); name != "" {
		sum, err := summary(ctx)
		if err != nil {
			return nil, false, err
		}
		list := kit.List(kit.Obj(sum["presets"])[name])
		if list == nil {
			return nil, false, fmt.Errorf("unknown preset %q", name)
		}
		return list, true, nil
	}
	if list, ok := args["permissions"]; ok {
		return kit.List(list), true, nil
	}
	if required {
		return nil, false, fmt.Errorf("give permissions or a preset")
	}
	return nil, false, nil
}

func preview(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPost, route+"/invites/preview", map[string]any{"link": args["link"]})
	if err != nil {
		return agent.Result{}, err
	}
	p := kit.Obj(body)
	owner := userName(kit.Obj(p["owner"]))
	return agent.Result{
		Data:    map[string]any{"owner": owner, "permissions": p["permissions"], "expiresAt": p["expiresAt"], "singleUse": p["singleUse"]},
		Summary: owner,
		UI: []agent.Element{agent.FactsUI("Team of "+owner,
			agent.Row{Label: "Rights", Value: strings.Join(kit.Strs(p, "permissions"), ", ")},
			agent.Row{Label: "Expires", Value: kit.Or(kit.Str(p, "expiresAt"), "never")},
		)},
	}, nil
}

func createInvite(ctx context.Context, args map[string]any) (agent.Result, error) {
	granted, _, err := rights(ctx, args, true)
	if err != nil {
		return agent.Result{}, err
	}
	body := kit.Pick(args, "label", "expiresInHours", "singleUse")
	body["permissions"] = granted
	answer, err := kit.Call(ctx, http.MethodPost, route+"/invites", body)
	if err != nil {
		return agent.Result{}, err
	}
	invite := kit.Obj(kit.Obj(answer)["invite"])
	return agent.Result{
		Data: map[string]any{
			"invite": kit.Pick(invite, "id", "label", "permissions", "singleUse", "expiresAt"),
			"note":   "The link is shown to the user with a copy button. You never see it.",
		},
		Summary: kit.Or(kit.Str(invite, "label"), "Invite"),
		UI: []agent.Element{
			agent.SecretUI(kit.Or(kit.Str(invite, "label"), "Team invite"), kit.Str(kit.Obj(answer), "link"),
				"Send it to the person you invite. Anyone with the link can join with these rights."),
			agent.LinkUI("Open team", page),
		},
	}, nil
}

func revokeInvite(ctx context.Context, args map[string]any) (agent.Result, error) {
	sum, err := summary(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	ref := strings.TrimSpace(kit.Str(args, "invite"))
	var matches []map[string]any
	for _, invite := range kit.Objs(sum["invites"]) {
		if kit.Str(invite, "id") == ref {
			matches = []map[string]any{invite}
			break
		}
		if strings.EqualFold(kit.Str(invite, "label"), ref) {
			matches = append(matches, invite)
		}
	}
	if len(matches) != 1 {
		return agent.Result{}, fmt.Errorf("found %d invites matching %q; use the id from get_team", len(matches), ref)
	}
	answer, err := kit.Call(ctx, http.MethodDelete, kit.Path(route, "invites", kit.Str(matches[0], "id")), nil)
	if err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: brief(kit.Obj(answer)), Summary: "Invite revoked"}, nil
}

// findMember resolves a team member by id, username or display name.
func findMember(ctx context.Context, ref string) (map[string]any, error) {
	sum, err := summary(ctx)
	if err != nil {
		return nil, err
	}
	var users []map[string]any
	for _, member := range kit.Objs(sum["members"]) {
		users = append(users, kit.Obj(member["user"]))
	}
	return kit.Lookup{What: "team member", List: "get_team", Names: []string{"username", "displayName"}}.Find(users, ref)
}

func setPermissions(ctx context.Context, args map[string]any) (agent.Result, error) {
	member, err := findMember(ctx, kit.Str(args, "member"))
	if err != nil {
		return agent.Result{}, err
	}
	granted, _, err := rights(ctx, args, true)
	if err != nil {
		return agent.Result{}, err
	}
	answer, err := kit.Call(ctx, http.MethodPut, kit.Path(route, "members", kit.Str(member, "id"), "permissions"),
		map[string]any{"permissions": granted})
	if err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: brief(kit.Obj(answer)), Summary: userName(member)}, nil
}

func removeMember(ctx context.Context, args map[string]any) (agent.Result, error) {
	member, err := findMember(ctx, kit.Str(args, "member"))
	if err != nil {
		return agent.Result{}, err
	}
	answer, err := kit.Call(ctx, http.MethodDelete, kit.Path(route, "members", kit.Str(member, "id")), nil)
	if err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: brief(kit.Obj(answer)), Summary: "Removed " + userName(member)}, nil
}

func join(ctx context.Context, args map[string]any) (agent.Result, error) {
	answer, err := kit.Call(ctx, http.MethodPost, route+"/invites/redeem", map[string]any{"link": args["link"]})
	if err != nil {
		return agent.Result{}, err
	}
	data := brief(kit.Obj(answer))
	return agent.Result{
		Data:    data,
		Summary: "Joined",
		UI:      []agent.Element{agent.LinkUI("Open team", page)},
	}, nil
}
