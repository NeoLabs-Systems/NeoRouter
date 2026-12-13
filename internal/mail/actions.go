package mail

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Caller is a router key using mail: whose mailboxes and what it may do.
type Caller struct {
	UserID string
	Access *Access
}

// ExtensionID is the mail extension's id: router keys store their mail access
// under it, and the extension registry switches mail on and off by it.
const ExtensionID = "mail"

// CallerOf is the caller a router key makes.
func CallerOf(row *routerkeys.Row) Caller {
	return Caller{UserID: row.UserID, Access: ParseAccess(row.ExtensionAccess(ExtensionID))}
}

// KeyMailbox is a mailbox as a router key sees it, with what it may do there.
type KeyMailbox struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	EmailAddress string   `json:"emailAddress"`
	DisplayName  string   `json:"displayName,omitempty"`
	Permissions  []string `json:"permissions"`
}

var errNoMailAccess = httpserver.New(http.StatusForbidden, "MAIL_NOT_ALLOWED",
	"This key has no email access. Turn it on in the key's settings.")

// Mailboxes are the enabled mailboxes the caller may use.
func (s *Service) Mailboxes(ctx context.Context, caller Caller) ([]KeyMailbox, error) {
	if caller.Access == nil {
		return nil, errNoMailAccess
	}
	all, err := s.List(ctx, caller.UserID)
	if err != nil {
		return nil, err
	}
	out := []KeyMailbox{}
	for _, m := range all {
		perms := caller.Access.PermissionsFor(m.ID)
		if !m.Enabled || len(perms) == 0 {
			continue
		}
		out = append(out, KeyMailbox{ID: m.ID, Name: m.Name, EmailAddress: m.EmailAddress, DisplayName: m.DisplayName,
			Permissions: append([]string{}, perms...)})
	}
	return out, nil
}

var permissionVerbs = map[string]string{
	PermRead: "read mail", PermSend: "send mail",
	PermOrganize: "organize mail", PermDelete: "delete mail",
}

// open finds a mailbox the caller may use with perm.
func (s *Service) open(ctx context.Context, caller Caller, mailboxID, perm string) (*Mailbox, error) {
	if caller.Access == nil {
		return nil, errNoMailAccess
	}
	perms := caller.Access.PermissionsFor(mailboxID)
	if len(perms) == 0 {
		return nil, errMailboxNotFound
	}
	m, err := s.Get(ctx, caller.UserID, mailboxID)
	if err != nil {
		return nil, err
	}
	if !m.Enabled {
		return nil, errMailboxNotFound
	}
	for _, p := range perms {
		if p == perm {
			return m, nil
		}
	}
	return nil, httpserver.New(http.StatusForbidden, "MAIL_PERMISSION",
		fmt.Sprintf("This key may not %s in this mailbox.", permissionVerbs[perm]), map[string]any{"required": perm})
}

// Folders lists a mailbox's folders.
func (s *Service) Folders(ctx context.Context, caller Caller, mailboxID string) ([]Folder, error) {
	m, err := s.open(ctx, caller, mailboxID, PermRead)
	if err != nil {
		return nil, err
	}
	var folders []Folder
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		folders, err = listFolders(c)
		return err
	})
	return folders, err
}

// Search lists a folder's messages matching a query, newest first.
func (s *Service) Search(ctx context.Context, caller Caller, mailboxID string, q SearchQuery) (*SearchResult, error) {
	m, err := s.open(ctx, caller, mailboxID, PermRead)
	if err != nil {
		return nil, err
	}
	if q.Folder == "" {
		q.Folder = "INBOX"
	}
	if q.Limit <= 0 {
		q.Limit = 25
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
	var result *SearchResult
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		result, err = searchFolder(c, q)
		return err
	})
	return result, err
}

// Read returns one message in full. Reading does not mark it seen.
func (s *Service) Read(ctx context.Context, caller Caller, mailboxID, messageID string) (*Message, error) {
	m, err := s.open(ctx, caller, mailboxID, PermRead)
	if err != nil {
		return nil, err
	}
	ref, err := DecodeMessageRef(messageID)
	if err != nil {
		return nil, err
	}
	var msg *Message
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		if err := selectRef(c, ref, true); err != nil {
			return err
		}
		buf, raw, err := fetchRaw(c, ref)
		if err != nil {
			return err
		}
		msg, err = parseMessage(summaryOf(ref.Folder, ref.UIDValidity, buf), buf.Envelope, raw)
		return err
	})
	return msg, err
}

// Attachment returns one attachment of a message.
func (s *Service) Attachment(ctx context.Context, caller Caller, mailboxID, messageID string, index int) (*Attachment, []byte, error) {
	m, err := s.open(ctx, caller, mailboxID, PermRead)
	if err != nil {
		return nil, nil, err
	}
	ref, err := DecodeMessageRef(messageID)
	if err != nil {
		return nil, nil, err
	}
	var info *Attachment
	var content []byte
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		if err := selectRef(c, ref, true); err != nil {
			return err
		}
		_, raw, err := fetchRaw(c, ref)
		if err != nil {
			return err
		}
		info, content, err = attachmentOf(raw, index)
		return err
	})
	return info, content, err
}

// SendResult is what sending answered.
type SendResult struct {
	MessageID   string `json:"messageId"`
	SavedToSent bool   `json:"savedToSent"`
}

// Send sends a message from a mailbox and files a copy in its Sent folder
// unless the provider does that itself.
func (s *Service) Send(ctx context.Context, caller Caller, mailboxID string, out Outgoing) (*SendResult, error) {
	m, err := s.open(ctx, caller, mailboxID, PermSend)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, m, out)
}

func (s *Service) send(ctx context.Context, m *Mailbox, out Outgoing) (*SendResult, error) {
	msg, recipients, err := out.build(m, false)
	if err != nil {
		return nil, err
	}
	source, err := s.sendSMTP(ctx, m, msg, recipients)
	if err != nil {
		return nil, err
	}
	result := &SendResult{}
	if ids := msg.GetGenHeader("Message-ID"); len(ids) > 0 {
		result.MessageID = ids[0]
	}
	switch {
	case out.SaveToSent != nil && !*out.SaveToSent:
	case !m.savesSent():
		// The message is out; filing the copy is best effort.
		err := s.withIMAP(context.WithoutCancel(ctx), m, func(c *imapConn) error {
			folder, err := specialFolder(c, m, RoleSent)
			if err != nil || folder == "" {
				return err
			}
			if _, err := appendMessage(c, folder, []imap.Flag{imap.FlagSeen}, source); err != nil {
				return err
			}
			result.SavedToSent = true
			return nil
		})
		if err != nil {
			s.Log.Warn("mail: could not file the sent copy", "mailbox", m.ID, "error", err)
		}
	default:
		result.SavedToSent = true
	}
	return result, nil
}

// ReplyInput is a reply to a message.
type ReplyInput struct {
	Text        string               `json:"text"`
	HTML        string               `json:"html"`
	ReplyAll    bool                 `json:"replyAll"`
	Cc          []string             `json:"cc"`
	Bcc         []string             `json:"bcc"`
	Attachments []OutgoingAttachment `json:"attachments"`
}

// Reply answers a message: to its Reply-To or sender (and, for reply all, the
// other recipients), with the threading headers set and the original marked
// answered.
func (s *Service) Reply(ctx context.Context, caller Caller, mailboxID, messageID string, in ReplyInput) (*SendResult, error) {
	m, err := s.open(ctx, caller, mailboxID, PermSend)
	if err != nil {
		return nil, err
	}
	ref, err := DecodeMessageRef(messageID)
	if err != nil {
		return nil, err
	}
	var original *imapclient.FetchMessageBuffer
	var references []string
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		if err := selectRef(c, ref, true); err != nil {
			return err
		}
		section := &imap.FetchItemBodySection{Specifier: imap.PartSpecifierHeader, HeaderFields: []string{"References"}, Peek: true}
		buffers, err := c.Fetch(imap.UIDSetNum(ref.UID), &imap.FetchOptions{
			UID: true, Envelope: true, BodySection: []*imap.FetchItemBodySection{section},
		}).Collect()
		if err != nil {
			return err
		}
		if len(buffers) == 0 || buffers[0].Envelope == nil {
			return errBadMessageID
		}
		original = buffers[0]
		header := strings.TrimSpace(string(original.FindBodySection(section)))
		if _, value, ok := strings.Cut(header, ":"); ok {
			references = strings.Fields(strings.Join(strings.Fields(value), " "))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	env := original.Envelope
	out := Outgoing{Text: in.Text, HTML: in.HTML, Cc: in.Cc, Bcc: in.Bcc, Attachments: in.Attachments}
	targets := env.ReplyTo
	if len(targets) == 0 {
		targets = env.From
	}
	self := strings.ToLower(m.EmailAddress)
	seen := map[string]bool{self: true}
	add := func(list *[]string, from []imap.Address) {
		for _, a := range from {
			email := strings.ToLower(a.Addr())
			if email == "" || seen[email] {
				continue
			}
			seen[email] = true
			*list = append(*list, (&imapAddress{a}).String())
		}
	}
	add(&out.To, targets)
	if in.ReplyAll {
		add(&out.To, env.To)
		add(&out.Cc, env.Cc)
	}
	if len(out.To) == 0 {
		// Replying to one's own message goes back to its recipients.
		add(&out.To, env.To)
	}
	subject := env.Subject
	if !strings.HasPrefix(strings.ToLower(subject), "re:") {
		subject = "Re: " + subject
	}
	out.Subject = subject
	if env.MessageID != "" {
		id := "<" + strings.Trim(env.MessageID, "<>") + ">"
		out.inReplyTo = id
		out.references = append(references, id)
	}
	result, err := s.send(ctx, m, out)
	if err != nil {
		return nil, err
	}
	_ = s.withIMAP(context.WithoutCancel(ctx), m, func(c *imapConn) error {
		if err := selectRef(c, ref, false); err != nil {
			return err
		}
		return c.Store(imap.UIDSetNum(ref.UID), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true,
			Flags: []imap.Flag{imap.FlagAnswered}}, nil).Close()
	})
	return result, nil
}

// imapAddress formats an envelope address for a header.
type imapAddress struct{ imap.Address }

func (a *imapAddress) String() string {
	if a.Name == "" {
		return a.Addr()
	}
	return fmt.Sprintf("%q <%s>", a.Name, a.Addr())
}

// UpdateInput changes a message: its seen and flagged marks, or its folder.
type UpdateInput struct {
	Seen    *bool   `json:"seen"`
	Flagged *bool   `json:"flagged"`
	Folder  *string `json:"folder"`
}

// UpdateResult is the message after an update; a move gives it a new id when
// the server reports one.
type UpdateResult struct {
	ID     string `json:"id"`
	Folder string `json:"folder"`
	Moved  bool   `json:"moved"`
}

// UpdateMessage marks or moves a message.
func (s *Service) UpdateMessage(ctx context.Context, caller Caller, mailboxID, messageID string, in UpdateInput) (*UpdateResult, error) {
	m, err := s.open(ctx, caller, mailboxID, PermOrganize)
	if err != nil {
		return nil, err
	}
	ref, err := DecodeMessageRef(messageID)
	if err != nil {
		return nil, err
	}
	if in.Folder != nil && (strings.TrimSpace(*in.Folder) == "" || strings.ContainsAny(*in.Folder, "\r\n")) {
		return nil, badRequest("INVALID_FOLDER", "Name the folder to move the message to.")
	}
	result := &UpdateResult{ID: messageID, Folder: ref.Folder}
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		if err := selectRef(c, ref, false); err != nil {
			return err
		}
		uid := imap.UIDSetNum(ref.UID)
		for _, change := range []struct {
			value *bool
			flag  imap.Flag
		}{{in.Seen, imap.FlagSeen}, {in.Flagged, imap.FlagFlagged}} {
			if change.value == nil {
				continue
			}
			op := imap.StoreFlagsDel
			if *change.value {
				op = imap.StoreFlagsAdd
			}
			if err := c.Store(uid, &imap.StoreFlags{Op: op, Silent: true, Flags: []imap.Flag{change.flag}}, nil).Close(); err != nil {
				return err
			}
		}
		if in.Folder != nil && *in.Folder != ref.Folder {
			moved, err := moveMessage(c, ref, *in.Folder)
			if err != nil {
				return err
			}
			result.ID, result.Folder, result.Moved = moved, *in.Folder, true
		}
		return nil
	})
	return result, err
}

// moveMessage moves a message and returns its new id ("" when the server does
// not report the new UID).
func moveMessage(c *imapConn, ref MessageRef, folder string) (string, error) {
	data, err := c.Move(imap.UIDSetNum(ref.UID), folder).Wait()
	if err != nil {
		return "", err
	}
	if data != nil && data.UIDValidity != 0 {
		if dest, ok := data.DestUIDs.(imap.UIDSet); ok {
			if uids, ok := dest.Nums(); ok && len(uids) == 1 {
				return MessageRef{Folder: folder, UIDValidity: data.UIDValidity, UID: uids[0]}.Encode(), nil
			}
		}
	}
	return "", nil
}

// SaveDraft files a message in the Drafts folder.
func (s *Service) SaveDraft(ctx context.Context, caller Caller, mailboxID string, out Outgoing) (*UpdateResult, error) {
	m, err := s.open(ctx, caller, mailboxID, PermOrganize)
	if err != nil {
		return nil, err
	}
	msg, _, err := out.build(m, true)
	if err != nil {
		return nil, err
	}
	var source strings.Builder
	if _, err := msg.WriteTo(&source); err != nil {
		return nil, fmt.Errorf("mail: render draft: %w", err)
	}
	result := &UpdateResult{}
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		folder, err := specialFolder(c, m, RoleDrafts)
		if err != nil {
			return err
		}
		if folder == "" {
			return httpserver.New(http.StatusConflict, "NO_DRAFTS_FOLDER",
				"This mailbox has no Drafts folder. Set one in the mailbox settings.")
		}
		data, err := appendMessage(c, folder, []imap.Flag{imap.FlagDraft, imap.FlagSeen}, []byte(source.String()))
		if err != nil {
			return err
		}
		result.Folder = folder
		if data != nil && data.UID != 0 {
			result.ID = MessageRef{Folder: folder, UIDValidity: data.UIDValidity, UID: data.UID}.Encode()
		}
		return nil
	})
	return result, err
}

// DeleteResult is what deleting did.
type DeleteResult struct {
	Deleted     bool   `json:"deleted"`
	Permanent   bool   `json:"permanent"`
	TrashFolder string `json:"trashFolder,omitempty"`
}

// DeleteMessage moves a message to Trash, or removes it for good when permanent is
// set or it already is in Trash.
func (s *Service) DeleteMessage(ctx context.Context, caller Caller, mailboxID, messageID string, permanent bool) (*DeleteResult, error) {
	m, err := s.open(ctx, caller, mailboxID, PermDelete)
	if err != nil {
		return nil, err
	}
	ref, err := DecodeMessageRef(messageID)
	if err != nil {
		return nil, err
	}
	result := &DeleteResult{Deleted: true}
	err = s.withIMAP(ctx, m, func(c *imapConn) error {
		trash := ""
		if !permanent {
			if trash, err = specialFolder(c, m, RoleTrash); err != nil {
				return err
			}
			if trash == "" {
				return httpserver.New(http.StatusConflict, "NO_TRASH_FOLDER",
					"This mailbox has no Trash folder. Delete permanently instead, or set one in the mailbox settings.")
			}
		}
		if err := selectRef(c, ref, false); err != nil {
			return err
		}
		if !permanent && trash != ref.Folder {
			result.TrashFolder = trash
			_, err := moveMessage(c, ref, trash)
			return err
		}
		result.Permanent = true
		uid := imap.UIDSetNum(ref.UID)
		if err := c.Store(uid, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err != nil {
			return err
		}
		if c.Caps().Has(imap.CapUIDPlus) {
			return c.UIDExpunge(uid).Close()
		}
		return c.Expunge().Close()
	})
	return result, err
}

// appendMessage stores a message source in a folder.
func appendMessage(c *imapConn, folder string, flags []imap.Flag, source []byte) (*imap.AppendData, error) {
	cmd := c.Append(folder, int64(len(source)), &imap.AppendOptions{Flags: flags, Time: time.Now()})
	if _, err := cmd.Write(source); err != nil {
		return nil, err
	}
	if err := cmd.Close(); err != nil {
		return nil, err
	}
	return cmd.Wait()
}

// TestResult is the outcome of a connection test, IMAP and SMTP apart.
type TestResult struct {
	IMAP TestOutcome `json:"imap"`
	SMTP TestOutcome `json:"smtp"`
	OK   bool        `json:"ok"`
}

// TestOutcome is one half of a connection test.
type TestOutcome struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// test signs in to both servers of a mailbox without changing anything.
func (s *Service) test(ctx context.Context, m *Mailbox, password string, allowPrivate bool) TestResult {
	var result TestResult
	if client, err := s.connectIMAP(ctx, m, password, allowPrivate); err != nil {
		result.IMAP.Error = testMessage(err)
	} else {
		result.IMAP.OK = true
		closeClient(client)
	}
	if client, err := s.openSMTP(ctx, m, password, allowPrivate); err != nil {
		result.SMTP.Error = testMessage(err)
	} else {
		result.SMTP.OK = true
		_ = client.Quit()
		client.Close()
	}
	result.OK = result.IMAP.OK && result.SMTP.OK
	return result
}

func testMessage(err error) string {
	if err == errPrivateAddress {
		return "This server is on a local or private network. Only the instance admin can use those."
	}
	return err.Error()
}
