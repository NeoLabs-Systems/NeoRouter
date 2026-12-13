// Package mail is the assistant's mailbox tools: list, prepare, change, test
// and delete the mailboxes keys can read and send with. The assistant never
// handles a mailbox password: adding a mailbox ends in the app's own form.
package mail

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// Topic is the tools' topic name.
const Topic = "mail"

const route = "/api/v1/mail/mailboxes"

// page is the app page where mailboxes are added: the Email extension.
const page = "extensions/mail"

var security = []string{"tls", "starttls", "none"}

// settings are the mailbox settings a tool may change. The password is not one
// of them, by design.
var settings = kit.Fields{
	kit.F("name", "Name", kit.String("Label of the mailbox.")),
	kit.F("displayName", "Sender name", kit.String("Name shown as the sender.")),
	kit.F("username", "Username", kit.String("IMAP login name, usually the address.")),
	kit.F("imapHost", "IMAP server", kit.String("Incoming mail server.")),
	kit.F("imapPort", "IMAP port", kit.Integer("Usually 993.")),
	kit.F("imapSecurity", "IMAP security", kit.Enum("Connection security.", security...)),
	kit.F("smtpHost", "SMTP server", kit.String("Outgoing mail server.")),
	kit.F("smtpPort", "SMTP port", kit.Integer("Usually 465 or 587.")),
	kit.F("smtpSecurity", "SMTP security", kit.Enum("Connection security.", security...)),
	kit.F("smtpUsername", "SMTP username", kit.String("Only when it differs from the IMAP login.")),
	kit.F("sentFolder", "Sent folder", kit.String("Folder name for sent mail.")),
	kit.F("trashFolder", "Trash folder", kit.String("Folder name for deleted mail.")),
	kit.F("draftsFolder", "Drafts folder", kit.String("Folder name for drafts.")),
	kit.F("enabled", "Enabled", kit.Boolean("Off pauses the mailbox for every key.")),
}

var mailboxRef = kit.F("mailbox", "Mailbox", kit.String("The mailbox's id, name or email address."))

// Register adds the topic and its tools.
func Register(r *agent.Registry) {
	r.AddTopic(agent.Topic{
		Name:     Topic,
		Summary:  "mailboxes (IMAP/SMTP) that keys can read and send mail with: list, set up, change, test, delete",
		Keywords: []string{"mail", "email", "e-mail", "imap", "smtp", "gmail", "outlook", "postfach"},
	})
	r.Add(
		agent.Tool{
			Name: "list_mailboxes", Topic: Topic, Label: "Reading mailboxes",
			Description: "List the connected mailboxes and their last check.",
			Params:      kit.Params(nil),
			Run:         list,
		},
		agent.Tool{
			Name: "prepare_mailbox", Topic: Topic, Label: "Looking up mail settings",
			Description: "Find the server settings for an email address and send the user to the form where they add it with their (app) password. Use this to add a mailbox; you cannot add one yourself.",
			Params: kit.Params(map[string]any{
				"emailAddress": kit.String("The address to add."),
				"preset":       kit.String("Provider id (gmail, outlook, icloud, yahoo, fastmail, gmx, webde, proton, custom) when the domain does not tell."),
			}, "emailAddress"),
			Run: prepare,
		},
		agent.Tool{
			Name: "update_mailbox", Topic: Topic, Label: "Changing a mailbox", Write: true,
			Description: "Change a mailbox's servers, folders, name or turn it on/off. Send only what changes. Not the password.",
			Params:      settings.With(mailboxRef).Params("mailbox"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Change mailbox " + kit.Show(args["mailbox"]), Rows: settings.Rows(args)}
			},
			Run: update,
		},
		agent.Tool{
			Name: "test_mailbox", Topic: Topic, Label: "Testing a mailbox",
			Description: "Connect to a mailbox's IMAP and SMTP servers and report what works.",
			Params:      kit.Params(kit.Fields{mailboxRef}.Props(), "mailbox"),
			Run:         test,
		},
		agent.Tool{
			Name: "delete_mailbox", Topic: Topic, Label: "Removing a mailbox", Write: true,
			Description: "Remove a mailbox from NeoRouter. Mail on the server stays.",
			Params:      kit.Params(kit.Fields{mailboxRef}.Props(), "mailbox"),
			Confirm: func(args map[string]any) agent.Confirm {
				return agent.Confirm{Title: "Remove mailbox " + kit.Show(args["mailbox"]), Danger: true,
					Rows: []agent.Row{{Label: "Effect", Value: "Keys lose access to it. Mail on the server stays."}}}
			},
			Run: remove,
		},
	)
}

func all(ctx context.Context) ([]map[string]any, error) {
	body, err := kit.Get(ctx, route, nil)
	if err != nil {
		return nil, err
	}
	return kit.Objs(kit.Obj(body)["mailboxes"]), nil
}

// find resolves a mailbox by id, name or address.
func find(ctx context.Context, ref string) (map[string]any, error) {
	boxes, err := all(ctx)
	if err != nil {
		return nil, err
	}
	return kit.Lookup{What: "mailbox", List: "list_mailboxes", Names: []string{"name", "emailAddress"}}.Find(boxes, ref)
}

func brief(box map[string]any) map[string]any {
	out := kit.Pick(box, "id", "name", "emailAddress", "displayName", "preset", "username", "imapHost", "imapPort",
		"imapSecurity", "smtpHost", "smtpPort", "smtpSecurity", "smtpUsername", "sentFolder", "trashFolder",
		"draftsFolder", "enabled", "lastCheckedAt", "lastError")
	for name, value := range out {
		if value == nil {
			delete(out, name)
		}
	}
	return out
}

func state(box map[string]any) string {
	switch {
	case !kit.Bool(box, "enabled"):
		return "paused"
	case kit.Str(box, "lastError") != "":
		return "error"
	case kit.Str(box, "lastCheckedAt") == "":
		return "not checked"
	}
	return "ok"
}

func list(ctx context.Context, _ map[string]any) (agent.Result, error) {
	boxes, err := all(ctx)
	if err != nil {
		return agent.Result{}, err
	}
	data := make([]map[string]any, 0, len(boxes))
	rows := make([][]string, 0, len(boxes))
	for _, box := range boxes {
		data = append(data, brief(box))
		rows = append(rows, []string{kit.Str(box, "name"), kit.Str(box, "emailAddress"), state(box)})
	}
	result := agent.Result{Data: data, Summary: fmt.Sprintf("%d mailboxes", len(boxes))}
	if len(rows) > 0 {
		result.UI = []agent.Element{agent.TableUI("Mailboxes", []string{"Name", "Address", "Status"}, rows)}
	}
	return result, nil
}

// preset finds the provider settings for an address, or by id.
func preset(ctx context.Context, address, id string) (map[string]any, error) {
	body, err := kit.Get(ctx, "/api/v1/mail/presets", nil)
	if err != nil {
		return nil, err
	}
	presets := kit.Objs(kit.Obj(body)["presets"])
	domain := ""
	if at := strings.LastIndexByte(address, '@'); at >= 0 {
		domain = strings.ToLower(address[at+1:])
	}
	var custom map[string]any
	for _, p := range presets {
		if id != "" && strings.EqualFold(kit.Str(p, "id"), id) {
			return p, nil
		}
		for _, d := range kit.Strs(p, "domains") {
			if id == "" && d == domain {
				return p, nil
			}
		}
		if kit.Str(p, "id") == "custom" {
			custom = p
		}
	}
	return custom, nil
}

func prepare(ctx context.Context, args map[string]any) (agent.Result, error) {
	address := strings.TrimSpace(kit.Str(args, "emailAddress"))
	p, err := preset(ctx, address, kit.Str(args, "preset"))
	if err != nil {
		return agent.Result{}, err
	}
	data := map[string]any{
		"emailAddress": address,
		"note":         "Mailboxes need the user's password, so the user adds it in the app under Extensions → Email. Tell them which provider settings apply and where to get an app password if listed.",
	}
	facts := []agent.Row{{Label: "Address", Value: address}}
	if p != nil && kit.Str(p, "id") != "custom" {
		data["preset"] = kit.Pick(p, "id", "name", "imapHost", "imapPort", "imapSecurity", "smtpHost", "smtpPort", "smtpSecurity", "appPasswordUrl")
		facts = append(facts,
			agent.Row{Label: "Provider", Value: kit.Str(p, "name")},
			agent.Row{Label: "IMAP", Value: fmt.Sprintf("%s:%s (%s)", kit.Str(p, "imapHost"), kit.Str(p, "imapPort"), kit.Str(p, "imapSecurity"))},
			agent.Row{Label: "SMTP", Value: fmt.Sprintf("%s:%s (%s)", kit.Str(p, "smtpHost"), kit.Str(p, "smtpPort"), kit.Str(p, "smtpSecurity"))},
		)
		if url := kit.Str(p, "appPasswordUrl"); url != "" {
			facts = append(facts, agent.Row{Label: "App password", Value: url})
		}
	} else {
		data["preset"] = "unknown provider: the user enters the IMAP and SMTP servers by hand (ask their mail provider)"
		facts = append(facts, agent.Row{Label: "Provider", Value: "Other: enter the servers by hand"})
	}
	return agent.Result{
		Data:    data,
		Summary: kit.Or(kit.Str(p, "name"), "Other"),
		UI:      []agent.Element{agent.FactsUI("Mail settings", facts...), agent.LinkUI("Add mailbox", page)},
	}, nil
}

func update(ctx context.Context, args map[string]any) (agent.Result, error) {
	box, err := find(ctx, kit.Str(args, "mailbox"))
	if err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPatch, kit.Path(route, kit.Str(box, "id")), kit.Pick(args, settings.Names()...))
	if err != nil {
		return agent.Result{}, err
	}
	changed := kit.Obj(kit.Obj(body)["mailbox"])
	return agent.Result{
		Data:    brief(changed),
		Summary: kit.Str(changed, "name"),
		UI:      []agent.Element{agent.FactsUI(kit.Str(changed, "name"), settings.Rows(args)...)},
	}, nil
}

func test(ctx context.Context, args map[string]any) (agent.Result, error) {
	box, err := find(ctx, kit.Str(args, "mailbox"))
	if err != nil {
		return agent.Result{}, err
	}
	body, err := kit.Call(ctx, http.MethodPost, kit.Path(route, kit.Str(box, "id"))+"/test", nil)
	if err != nil {
		return agent.Result{}, err
	}
	result := kit.Obj(body)
	outcome := func(half string) string {
		o := kit.Obj(result[half])
		if kit.Bool(o, "ok") {
			return "works"
		}
		return kit.Or(kit.Str(o, "error"), "failed")
	}
	summary := "Works"
	if !kit.Bool(result, "ok") {
		summary = "Problem found"
	}
	return agent.Result{
		Data:    result,
		Summary: summary,
		UI: []agent.Element{agent.FactsUI(kit.Str(box, "name"),
			agent.Row{Label: "Reading (IMAP)", Value: outcome("imap")},
			agent.Row{Label: "Sending (SMTP)", Value: outcome("smtp")})},
	}, nil
}

func remove(ctx context.Context, args map[string]any) (agent.Result, error) {
	box, err := find(ctx, kit.Str(args, "mailbox"))
	if err != nil {
		return agent.Result{}, err
	}
	if _, err := kit.Call(ctx, http.MethodDelete, kit.Path(route, kit.Str(box, "id")), nil); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{Data: map[string]any{"done": true}, Summary: "Removed " + kit.Str(box, "name")}, nil
}
