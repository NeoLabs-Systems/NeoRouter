// Package profile is the assistant's account tools: read the profile, change
// the display name, and say where the security settings are. Anything that
// needs the password (email, password, two-factor, passkeys, deleting the
// account) stays in the app's settings.
package profile

import (
	"context"
	"fmt"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "profile"

// page is the app page with the account settings.
const page = "settings"

var displayName = kit.F("displayName", "Display name", kit.String("Name shown in the app and to teammates (up to 80 characters); empty resets it to the username."))

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "the user's own account: profile, display name, where to change email, password, two-factor and passkeys",
		Keywords: []string{"profile", "profil", "display name", "my account", "mein konto", "password", "passwort", "2fa", "two-factor", "passkey"},
	})
	r.Add(
		agent.Tool{
			Name: "get_profile", Topic: Topic, Label: "Reading your profile",
			Description: "Show the user's profile: name, username, email, role, two-factor.",
			Params:      kit.Params(nil),
			Run:         get,
		},
		agent.Tool{
			Name: "update_profile", Topic: Topic, Label: "Changing your profile", Write: true,
			Description: "Change the user's display name.",
			Params:      kit.Fields{displayName}.Params("displayName"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change profile", Rows: kit.Fields{displayName}.Rows(args)}
			},
			Run: update,
		},
		agent.Tool{
			Name: "account_security", Topic: Topic, Label: "Checking account security",
			Description: "Status of two-factor and passkeys, and where the user changes email, password, two-factor, passkeys, sessions or deletes the account (you cannot).",
			Params:      kit.Params(nil),
			Run:         security,
		},
	)
}

func me(ctx context.Context) (map[string]any, error) {
	body, err := kit.Get(ctx, "/api/v1/auth/me", nil)
	return kit.Obj(body), err
}

// brief is what the model reads about the user: no ids or tokens.
func brief(body map[string]any) map[string]any {
	user := kit.Obj(body["user"])
	out := kit.Pick(user, "username", "displayName", "email", "emailVerified", "role", "createdAt", "lastLoginAt")
	if twoFactor, ok := body["twoFactor"].(map[string]any); ok {
		out["twoFactor"] = kit.Bool(twoFactor, "enabled")
	}
	if pending := kit.Str(body, "pendingEmail"); pending != "" {
		out["pendingEmail"] = pending
	}
	return out
}

func get(ctx context.Context, _ map[string]any) (agent.Result, error) {
	body, err := me(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := brief(body)
	facts := []agent.Row{
		{Label: "Name", Value: kit.Str(data, "displayName")},
		{Label: "Username", Value: kit.Str(data, "username")},
		{Label: "Email", Value: kit.Str(data, "email") + verified(data)},
		{Label: "Role", Value: kit.Str(data, "role")},
		{Label: "Two-factor", Value: kit.Show(data["twoFactor"])},
	}
	return agent.Result{Data: data, Summary: kit.Str(data, "displayName"), UI: []agent.Element{agent.FactsUI("Profile", facts...)}}, nil
}

func verified(data map[string]any) string {
	if pending := kit.Str(data, "pendingEmail"); pending != "" {
		return " (changing to " + pending + ")"
	}
	if !kit.Bool(data, "emailVerified") {
		return " (not confirmed)"
	}
	return ""
}

func update(ctx context.Context, args map[string]any) (agent.Result, error) {
	body, err := kit.Call(ctx, http.MethodPatch, "/api/v1/auth/profile", kit.Pick(args, "displayName"))
	if err != nil {
		return agent.Result{}, err
	}
	user := kit.Obj(kit.Obj(body)["user"])
	return agent.Result{
		Data:    kit.Pick(user, "displayName", "username"),
		Summary: kit.Str(user, "displayName"),
		UI:      []agent.Element{agent.FactsUI("Profile", agent.Row{Label: "Name", Value: kit.Str(user, "displayName")})},
	}, nil
}

func security(ctx context.Context, _ map[string]any) (agent.Result, error) {
	raw, err := me(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	twoFactor := kit.Obj(raw["twoFactor"])
	passkeys := -1
	if keys, err := kit.Get(ctx, "/api/v1/settings/security-keys", nil); err == nil {
		passkeys = len(kit.List(kit.Obj(keys)["credentials"]))
	}
	data := map[string]any{
		"twoFactor":     kit.Bool(twoFactor, "enabled"),
		"recoveryCodes": kit.Num(twoFactor, "recoveryCodesRemaining"),
		"where":         "Settings page in the app: email, password, two-factor, passkeys, signed-in sessions, export and account deletion. These need the user's password, so you cannot do them.",
	}
	facts := []agent.Row{{Label: "Two-factor", Value: kit.Show(data["twoFactor"])}}
	if kit.Bool(twoFactor, "enabled") {
		facts = append(facts, agent.Row{Label: "Recovery codes left", Value: kit.Count(kit.Num(twoFactor, "recoveryCodesRemaining"))})
	}
	if passkeys >= 0 {
		data["passkeys"] = passkeys
		facts = append(facts, agent.Row{Label: "Passkeys", Value: fmt.Sprint(passkeys)})
	}
	return agent.Result{
		Data:    data,
		Summary: "Two-factor " + kit.Show(data["twoFactor"]),
		UI:      []agent.Element{agent.FactsUI("Account security", facts...), agent.LinkUI("Open settings", page)},
	}, nil
}
