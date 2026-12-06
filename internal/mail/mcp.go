package mail

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxMCPAttachmentBytes caps an attachment handed back inline over MCP.
const maxMCPAttachmentBytes = 10 << 20

// mcpHandler serves /v1/mcp: a stateless streamable-HTTP MCP server built per
// request, carrying only the tools the calling key may use.
func (s *Service) mcpHandler() http.Handler {
	return sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server {
		row, ok := s.KeyAuth.Key(r)
		if !ok || row == nil {
			return nil
		}
		return s.mcpServer(CallerOf(row))
	}, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

// grants reports which permissions the caller holds on at least one mailbox.
func grants(caller Caller) map[string]bool {
	out := map[string]bool{}
	if caller.Access == nil {
		return out
	}
	if caller.Access.Mode == routerkeys.MailModeAll {
		for _, p := range caller.Access.Permissions {
			out[p] = true
		}
		return out
	}
	for _, grant := range caller.Access.Mailboxes {
		for _, p := range grant.Permissions {
			out[p] = true
		}
	}
	return out
}

// toolError turns a service failure into the text a model reads.
func toolError(err error) error {
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		return errors.New(he.Message)
	}
	return errors.New("the mail request failed")
}

type mailboxArg struct {
	MailboxID string `json:"mailbox_id" jsonschema:"id of the mailbox, from mail_list_mailboxes"`
}

type messageArg struct {
	MailboxID string `json:"mailbox_id" jsonschema:"id of the mailbox, from mail_list_mailboxes"`
	MessageID string `json:"message_id" jsonschema:"id of the message, from mail_search"`
}

type searchArgs struct {
	MailboxID string `json:"mailbox_id" jsonschema:"id of the mailbox, from mail_list_mailboxes"`
	Folder    string `json:"folder,omitempty" jsonschema:"folder to search (default INBOX), from mail_list_folders"`
	Query     string `json:"query,omitempty" jsonschema:"words to find anywhere in the message"`
	From      string `json:"from,omitempty" jsonschema:"part of the sender address or name"`
	To        string `json:"to,omitempty" jsonschema:"part of a recipient address or name"`
	Subject   string `json:"subject,omitempty" jsonschema:"part of the subject"`
	Unread    bool   `json:"unread,omitempty" jsonschema:"only unread messages"`
	Flagged   bool   `json:"flagged,omitempty" jsonschema:"only flagged messages"`
	Since     string `json:"since,omitempty" jsonschema:"only messages on or after this date (YYYY-MM-DD)"`
	Before    string `json:"before,omitempty" jsonschema:"only messages before this date (YYYY-MM-DD)"`
	Limit     int    `json:"limit,omitempty" jsonschema:"how many messages to return, 1 to 100 (default 25)"`
	Cursor    string `json:"cursor,omitempty" jsonschema:"nextCursor of the previous page, to continue"`
}

type attachmentArgs struct {
	MailboxID string `json:"mailbox_id" jsonschema:"id of the mailbox"`
	MessageID string `json:"message_id" jsonschema:"id of the message"`
	Index     int    `json:"index" jsonschema:"index of the attachment, from mail_read"`
}

type sendArgs struct {
	MailboxID   string               `json:"mailbox_id" jsonschema:"id of the mailbox to send from"`
	To          []string             `json:"to" jsonschema:"recipient addresses"`
	Cc          []string             `json:"cc,omitempty" jsonschema:"copy recipients"`
	Bcc         []string             `json:"bcc,omitempty" jsonschema:"blind copy recipients"`
	Subject     string               `json:"subject" jsonschema:"subject line"`
	Text        string               `json:"text,omitempty" jsonschema:"plain text body"`
	HTML        string               `json:"html,omitempty" jsonschema:"HTML body"`
	Attachments []OutgoingAttachment `json:"attachments,omitempty" jsonschema:"files to attach, content base64-encoded"`
}

func (a sendArgs) outgoing() Outgoing {
	return Outgoing{To: a.To, Cc: a.Cc, Bcc: a.Bcc, Subject: a.Subject, Text: a.Text, HTML: a.HTML, Attachments: a.Attachments}
}

type draftArgs struct {
	MailboxID   string               `json:"mailbox_id" jsonschema:"id of the mailbox"`
	To          []string             `json:"to,omitempty" jsonschema:"recipient addresses"`
	Cc          []string             `json:"cc,omitempty" jsonschema:"copy recipients"`
	Bcc         []string             `json:"bcc,omitempty" jsonschema:"blind copy recipients"`
	Subject     string               `json:"subject,omitempty" jsonschema:"subject line"`
	Text        string               `json:"text,omitempty" jsonschema:"plain text body"`
	HTML        string               `json:"html,omitempty" jsonschema:"HTML body"`
	Attachments []OutgoingAttachment `json:"attachments,omitempty" jsonschema:"files to attach, content base64-encoded"`
}

type replyArgs struct {
	MailboxID   string               `json:"mailbox_id" jsonschema:"id of the mailbox"`
	MessageID   string               `json:"message_id" jsonschema:"id of the message to answer"`
	Text        string               `json:"text,omitempty" jsonschema:"plain text body of the reply"`
	HTML        string               `json:"html,omitempty" jsonschema:"HTML body of the reply"`
	ReplyAll    bool                 `json:"reply_all,omitempty" jsonschema:"also answer everyone the message went to"`
	Cc          []string             `json:"cc,omitempty" jsonschema:"extra copy recipients"`
	Bcc         []string             `json:"bcc,omitempty" jsonschema:"blind copy recipients"`
	Attachments []OutgoingAttachment `json:"attachments,omitempty" jsonschema:"files to attach, content base64-encoded"`
}

type updateArgs struct {
	MailboxID string  `json:"mailbox_id" jsonschema:"id of the mailbox"`
	MessageID string  `json:"message_id" jsonschema:"id of the message"`
	Seen      *bool   `json:"seen,omitempty" jsonschema:"mark read (true) or unread (false)"`
	Flagged   *bool   `json:"flagged,omitempty" jsonschema:"flag (true) or unflag (false)"`
	Folder    *string `json:"folder,omitempty" jsonschema:"folder to move the message to"`
}

type deleteArgs struct {
	MailboxID string `json:"mailbox_id" jsonschema:"id of the mailbox"`
	MessageID string `json:"message_id" jsonschema:"id of the message"`
	Permanent bool   `json:"permanent,omitempty" jsonschema:"remove for good instead of moving to Trash"`
}

func mcpDay(value string) (time.Time, error) {
	t, err := parseDay("date", value)
	if err != nil {
		return time.Time{}, toolError(err)
	}
	return t, nil
}

// mcpServer is the MCP server one caller sees.
func (s *Service) mcpServer(caller Caller) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "neorouter-mail", Title: "NeoRouter Mail", Version: "1"}, &sdk.ServerOptions{
		Instructions: "Email tools for the mailboxes this NeoRouter key may use. Start with mail_list_mailboxes.",
	})
	can := grants(caller)
	if len(can) == 0 {
		return server
	}
	ro := &sdk.ToolAnnotations{ReadOnlyHint: true}
	sdk.AddTool(server, &sdk.Tool{Name: "mail_list_mailboxes", Description: "List the mailboxes this key may use, with what it may do in each.", Annotations: ro},
		func(ctx context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, any, error) {
			list, err := s.Mailboxes(ctx, caller)
			if err != nil {
				return nil, nil, toolError(err)
			}
			return nil, map[string]any{"mailboxes": list}, nil
		})
	if can[routerkeys.MailRead] {
		sdk.AddTool(server, &sdk.Tool{Name: "mail_list_folders", Description: "List the folders of a mailbox, with their roles (inbox, sent, drafts, trash, junk, archive).", Annotations: ro},
			func(ctx context.Context, _ *sdk.CallToolRequest, in mailboxArg) (*sdk.CallToolResult, any, error) {
				folders, err := s.Folders(ctx, caller, in.MailboxID)
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, map[string]any{"folders": folders}, nil
			})
		sdk.AddTool(server, &sdk.Tool{Name: "mail_search", Description: "Search or list messages in a folder, newest first. Returns summaries with message ids.", Annotations: ro},
			func(ctx context.Context, _ *sdk.CallToolRequest, in searchArgs) (*sdk.CallToolResult, any, error) {
				q := SearchQuery{Folder: in.Folder, Text: in.Query, From: in.From, To: in.To, Subject: in.Subject,
					Unread: in.Unread, Flagged: in.Flagged, Limit: in.Limit, Cursor: in.Cursor}
				var err error
				if q.Since, err = mcpDay(in.Since); err != nil {
					return nil, nil, err
				}
				if q.Before, err = mcpDay(in.Before); err != nil {
					return nil, nil, err
				}
				result, err := s.Search(ctx, caller, in.MailboxID, q)
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, result, nil
			})
		sdk.AddTool(server, &sdk.Tool{Name: "mail_read", Description: "Read one message in full: headers, text and HTML body, and its attachments. Does not mark it read.", Annotations: ro},
			func(ctx context.Context, _ *sdk.CallToolRequest, in messageArg) (*sdk.CallToolResult, any, error) {
				msg, err := s.Read(ctx, caller, in.MailboxID, in.MessageID)
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, msg, nil
			})
		sdk.AddTool(server, &sdk.Tool{Name: "mail_get_attachment", Description: "Get one attachment of a message, base64-encoded (up to 10 MB).", Annotations: ro},
			func(ctx context.Context, _ *sdk.CallToolRequest, in attachmentArgs) (*sdk.CallToolResult, any, error) {
				info, content, err := s.Attachment(ctx, caller, in.MailboxID, in.MessageID, in.Index)
				if err != nil {
					return nil, nil, toolError(err)
				}
				if len(content) > maxMCPAttachmentBytes {
					return nil, nil, errors.New("this attachment is larger than 10 MB; download it from the REST endpoint instead")
				}
				return nil, map[string]any{"attachment": info, "content": base64.StdEncoding.EncodeToString(content)}, nil
			})
	}
	if can[routerkeys.MailSend] {
		sdk.AddTool(server, &sdk.Tool{Name: "mail_send", Description: "Send a new email from a mailbox."},
			func(ctx context.Context, _ *sdk.CallToolRequest, in sendArgs) (*sdk.CallToolResult, any, error) {
				result, err := s.Send(ctx, caller, in.MailboxID, in.outgoing())
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, result, nil
			})
		sdk.AddTool(server, &sdk.Tool{Name: "mail_reply", Description: "Reply to a message, keeping it in the same thread."},
			func(ctx context.Context, _ *sdk.CallToolRequest, in replyArgs) (*sdk.CallToolResult, any, error) {
				result, err := s.Reply(ctx, caller, in.MailboxID, in.MessageID, ReplyInput{Text: in.Text, HTML: in.HTML,
					ReplyAll: in.ReplyAll, Cc: in.Cc, Bcc: in.Bcc, Attachments: in.Attachments})
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, result, nil
			})
	}
	if can[routerkeys.MailOrganize] {
		idempotent := &sdk.ToolAnnotations{IdempotentHint: true}
		sdk.AddTool(server, &sdk.Tool{Name: "mail_update", Description: "Mark a message read or unread, flag or unflag it, or move it to another folder.", Annotations: idempotent},
			func(ctx context.Context, _ *sdk.CallToolRequest, in updateArgs) (*sdk.CallToolResult, any, error) {
				result, err := s.UpdateMessage(ctx, caller, in.MailboxID, in.MessageID, UpdateInput{Seen: in.Seen, Flagged: in.Flagged, Folder: in.Folder})
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, result, nil
			})
		sdk.AddTool(server, &sdk.Tool{Name: "mail_save_draft", Description: "Save a message in the Drafts folder without sending it."},
			func(ctx context.Context, _ *sdk.CallToolRequest, in draftArgs) (*sdk.CallToolResult, any, error) {
				result, err := s.SaveDraft(ctx, caller, in.MailboxID, Outgoing{To: in.To, Cc: in.Cc, Bcc: in.Bcc,
					Subject: in.Subject, Text: in.Text, HTML: in.HTML, Attachments: in.Attachments})
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, result, nil
			})
	}
	if can[routerkeys.MailDelete] {
		destructive := true
		sdk.AddTool(server, &sdk.Tool{Name: "mail_delete", Description: "Move a message to Trash, or delete it for good with permanent.",
			Annotations: &sdk.ToolAnnotations{DestructiveHint: &destructive}},
			func(ctx context.Context, _ *sdk.CallToolRequest, in deleteArgs) (*sdk.CallToolResult, any, error) {
				result, err := s.DeleteMessage(ctx, caller, in.MailboxID, in.MessageID, in.Permanent)
				if err != nil {
					return nil, nil, toolError(err)
				}
				return nil, result, nil
			})
	}
	return server
}
