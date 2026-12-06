package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message"
	"github.com/emersion/go-message/charset"
	gomail "github.com/emersion/go-message/mail"
)

// callTimeout bounds one IMAP operation, login included.
const callTimeout = 60 * time.Second

// maxMessageBytes is the largest message read in full.
const maxMessageBytes = 40 << 20

// maxBodyChars caps the text and HTML bodies a read returns.
const maxBodyChars = 512 << 10

var wordDecoder = &mime.WordDecoder{CharsetReader: charset.Reader}

// connectIMAP opens and logs in an IMAP connection for a mailbox.
func (s *Service) connectIMAP(ctx context.Context, m *Mailbox, password string, allowPrivate bool) (*imapConn, error) {
	raw, err := s.dial(ctx, m.IMAPHost, m.IMAPPort, allowPrivate)
	if err != nil {
		return nil, err
	}
	_ = raw.SetDeadline(time.Now().Add(callTimeout))
	tlsConfig := &tls.Config{ServerName: m.IMAPHost, MinVersion: tls.VersionTLS12}
	options := &imapclient.Options{TLSConfig: tlsConfig, WordDecoder: wordDecoder}
	var client *imapclient.Client
	conn := raw
	switch m.IMAPSecurity {
	case SecurityTLS:
		tlsConn := tls.Client(raw, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, fmt.Errorf("secure connection to %s failed: %w", m.IMAPHost, err)
		}
		conn = tlsConn
		client = imapclient.New(tlsConn, options)
	case SecurityStartTLS:
		client, err = imapclient.NewStartTLS(raw, options)
		if err != nil {
			return nil, fmt.Errorf("STARTTLS with %s failed: %w", m.IMAPHost, err)
		}
	default:
		client = imapclient.New(raw, options)
	}
	if err := client.WaitGreeting(); err != nil {
		client.Close()
		return nil, fmt.Errorf("no greeting from %s: %w", m.IMAPHost, err)
	}
	if err := client.Login(m.Username, password).Wait(); err != nil {
		client.Close()
		return nil, fmt.Errorf("IMAP login failed: %s", imapMessage(err))
	}
	return &imapConn{Client: client, raw: conn}, nil
}

// imapMessage is the server's text of a failed command.
func imapMessage(err error) string {
	var imapErr *imap.Error
	if errors.As(err, &imapErr) && imapErr.Text != "" {
		return imapErr.Text
	}
	return err.Error()
}

// withIMAP runs fn on a logged-in connection of the mailbox, reusing an idle
// one when there is one. A connection that failed below the IMAP protocol is
// dropped; one the server answered with NO or BAD is kept.
func (s *Service) withIMAP(ctx context.Context, m *Mailbox, fn func(c *imapConn) error) error {
	client, gen := s.conns.take(m.ID)
	if client != nil {
		_ = client.raw.SetDeadline(time.Now().Add(callTimeout))
		if err := client.Noop().Wait(); err != nil {
			go closeClient(client)
			client = nil
		}
	}
	if client == nil {
		password, err := s.password(m)
		if err != nil {
			return err
		}
		client, err = s.connectIMAP(ctx, m, password, s.allowPrivate(ctx, m))
		if err != nil {
			s.recordCheck(context.WithoutCancel(ctx), m.ID, err)
			return mailboxUnavailable(err)
		}
	}
	_ = client.raw.SetDeadline(time.Now().Add(callTimeout))
	err := fn(client)
	var imapErr *imap.Error
	var httpErr *httpserver.HttpError
	if err != nil && !errors.As(err, &imapErr) && !errors.As(err, &httpErr) {
		go closeClient(client)
		return mailboxUnavailable(err)
	}
	_ = client.raw.SetDeadline(time.Time{})
	s.conns.put(m.ID, client, gen)
	if errors.As(err, &imapErr) {
		return httpserver.New(http.StatusBadGateway, "MAIL_SERVER_ERROR", "The mail server refused: "+imapMessage(err))
	}
	return err
}

func mailboxUnavailable(err error) error {
	if errors.Is(err, errPrivateAddress) {
		return httpserver.New(http.StatusForbidden, "PRIVATE_ADDRESS",
			"This mailbox's server is on a local or private network, which only the instance admin can use.")
	}
	return httpserver.New(http.StatusBadGateway, "MAIL_SERVER_UNAVAILABLE", "Could not reach the mail server: "+err.Error())
}

// Folder is one IMAP folder.
type Folder struct {
	Name       string `json:"name"`
	Role       string `json:"role,omitempty"`
	Delimiter  string `json:"delimiter,omitempty"`
	Selectable bool   `json:"selectable"`
}

// Folder roles, from SPECIAL-USE or the usual names.
const (
	RoleInbox   = "inbox"
	RoleSent    = "sent"
	RoleDrafts  = "drafts"
	RoleTrash   = "trash"
	RoleJunk    = "junk"
	RoleArchive = "archive"
)

var roleAttrs = map[imap.MailboxAttr]string{
	imap.MailboxAttrSent: RoleSent, imap.MailboxAttrDrafts: RoleDrafts, imap.MailboxAttrTrash: RoleTrash,
	imap.MailboxAttrJunk: RoleJunk, imap.MailboxAttrArchive: RoleArchive,
}

// roleNames are folder names servers without SPECIAL-USE commonly use.
var roleNames = map[string]string{
	"sent": RoleSent, "sent items": RoleSent, "sent messages": RoleSent, "sent mail": RoleSent, "gesendet": RoleSent,
	"gesendete objekte": RoleSent, "gesendete elemente": RoleSent,
	"drafts": RoleDrafts, "draft": RoleDrafts, "entwürfe": RoleDrafts,
	"trash": RoleTrash, "deleted items": RoleTrash, "deleted messages": RoleTrash, "bin": RoleTrash, "papierkorb": RoleTrash,
	"gelöschte elemente": RoleTrash, "gelöscht": RoleTrash,
	"junk": RoleJunk, "spam": RoleJunk, "junk e-mail": RoleJunk,
	"archive": RoleArchive, "archiv": RoleArchive,
}

func listFolders(c *imapConn) ([]Folder, error) {
	data, err := c.List("", "*", nil).Collect()
	if err != nil {
		return nil, err
	}
	folders := make([]Folder, 0, len(data))
	for _, item := range data {
		folder := Folder{Name: item.Mailbox, Selectable: true}
		if item.Delim != 0 {
			folder.Delimiter = string(item.Delim)
		}
		for _, attr := range item.Attrs {
			if attr == imap.MailboxAttrNoSelect || attr == imap.MailboxAttrNonExistent {
				folder.Selectable = false
			}
			if role, ok := roleAttrs[attr]; ok {
				folder.Role = role
			}
		}
		if strings.EqualFold(item.Mailbox, "INBOX") {
			folder.Role = RoleInbox
		}
		folders = append(folders, folder)
	}
	// Name guesses only fill roles no folder announced.
	taken := map[string]bool{}
	for _, f := range folders {
		taken[f.Role] = true
	}
	for i := range folders {
		if folders[i].Role != "" {
			continue
		}
		leaf := folders[i].Name
		if folders[i].Delimiter != "" {
			parts := strings.Split(leaf, folders[i].Delimiter)
			leaf = parts[len(parts)-1]
		}
		if role, ok := roleNames[strings.ToLower(leaf)]; ok && !taken[role] {
			folders[i].Role = role
			taken[role] = true
		}
	}
	sort.SliceStable(folders, func(i, j int) bool {
		return folders[i].Role == RoleInbox && folders[j].Role != RoleInbox
	})
	return folders, nil
}

// specialFolder is the folder of a role: the one set on the mailbox, else the
// one the server names.
func specialFolder(c *imapConn, m *Mailbox, role string) (string, error) {
	var configured *string
	switch role {
	case RoleSent:
		configured = m.SentFolder
	case RoleTrash:
		configured = m.TrashFolder
	case RoleDrafts:
		configured = m.DraftsFolder
	}
	if configured != nil && *configured != "" {
		return *configured, nil
	}
	folders, err := listFolders(c)
	if err != nil {
		return "", err
	}
	for _, f := range folders {
		if f.Role == role && f.Selectable {
			return f.Name, nil
		}
	}
	return "", nil
}

// MessageRef points at one message: its folder, the folder's UIDVALIDITY and
// its UID. It is handed out as an opaque id.
type MessageRef struct {
	Folder      string
	UIDValidity uint32
	UID         imap.UID
}

// Encode is the opaque id of the reference.
func (r MessageRef) Encode() string {
	raw := strconv.FormatUint(uint64(r.UIDValidity), 10) + "|" + strconv.FormatUint(uint64(r.UID), 10) + "|" + r.Folder
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

var errBadMessageID = httpserver.New(http.StatusNotFound, "MESSAGE_NOT_FOUND", "This message does not exist.")

// DecodeMessageRef reads an id Encode made.
func DecodeMessageRef(id string) (MessageRef, error) {
	raw, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		return MessageRef{}, errBadMessageID
	}
	parts := strings.SplitN(string(raw), "|", 3)
	if len(parts) != 3 || parts[2] == "" {
		return MessageRef{}, errBadMessageID
	}
	validity, err1 := strconv.ParseUint(parts[0], 10, 32)
	uid, err2 := strconv.ParseUint(parts[1], 10, 32)
	if err1 != nil || err2 != nil || uid == 0 {
		return MessageRef{}, errBadMessageID
	}
	return MessageRef{Folder: parts[2], UIDValidity: uint32(validity), UID: imap.UID(uid)}, nil
}

// selectRef selects a message's folder and checks the id is still valid there.
func selectRef(c *imapConn, ref MessageRef, readOnly bool) error {
	data, err := c.Select(ref.Folder, &imap.SelectOptions{ReadOnly: readOnly}).Wait()
	if err != nil {
		var imapErr *imap.Error
		if errors.As(err, &imapErr) {
			return errBadMessageID
		}
		return err
	}
	if data.UIDValidity != ref.UIDValidity {
		return httpserver.New(http.StatusNotFound, "MESSAGE_GONE",
			"This folder was rebuilt on the server, so the message id is no longer valid. List the messages again.")
	}
	return nil
}

// Address is one sender or recipient.
type Address struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

func addresses(list []imap.Address) []Address {
	out := []Address{}
	for _, a := range list {
		if email := a.Addr(); email != "" {
			out = append(out, Address{Name: a.Name, Email: email})
		}
	}
	return out
}

// MessageSummary is a message as a listing shows it.
type MessageSummary struct {
	ID        string    `json:"id"`
	Folder    string    `json:"folder"`
	UID       uint32    `json:"uid"`
	MessageID string    `json:"messageId,omitempty"`
	Subject   string    `json:"subject"`
	From      []Address `json:"from"`
	To        []Address `json:"to"`
	Cc        []Address `json:"cc"`
	Date      time.Time `json:"date"`
	Size      int64     `json:"size"`
	Seen      bool      `json:"seen"`
	Flagged   bool      `json:"flagged"`
	Answered  bool      `json:"answered"`
	Draft     bool      `json:"draft"`
}

func summaryOf(folder string, validity uint32, buf *imapclient.FetchMessageBuffer) MessageSummary {
	summary := MessageSummary{
		ID:     MessageRef{Folder: folder, UIDValidity: validity, UID: buf.UID}.Encode(),
		Folder: folder, UID: uint32(buf.UID), Date: buf.InternalDate, Size: buf.RFC822Size,
		From: []Address{}, To: []Address{}, Cc: []Address{},
	}
	if env := buf.Envelope; env != nil {
		summary.Subject = env.Subject
		summary.MessageID = env.MessageID
		summary.From, summary.To, summary.Cc = addresses(env.From), addresses(env.To), addresses(env.Cc)
		if !env.Date.IsZero() {
			summary.Date = env.Date
		}
	}
	for _, flag := range buf.Flags {
		switch flag {
		case imap.FlagSeen:
			summary.Seen = true
		case imap.FlagFlagged:
			summary.Flagged = true
		case imap.FlagAnswered:
			summary.Answered = true
		case imap.FlagDraft:
			summary.Draft = true
		}
	}
	return summary
}

// SearchQuery filters a folder's messages; empty fields match everything.
type SearchQuery struct {
	Folder  string
	Text    string
	From    string
	To      string
	Subject string
	Unread  bool
	Flagged bool
	Since   time.Time
	Before  time.Time
	Limit   int
	// Cursor continues a listing: the nextCursor of the previous page.
	Cursor string
}

// SearchResult is one page of messages, newest first.
type SearchResult struct {
	Folder     string           `json:"folder"`
	Total      int              `json:"total"`
	Messages   []MessageSummary `json:"messages"`
	NextCursor *string          `json:"nextCursor"`
}

func (q SearchQuery) criteria() *imap.SearchCriteria {
	criteria := &imap.SearchCriteria{Since: q.Since, Before: q.Before}
	for _, field := range []struct{ key, value string }{{"From", q.From}, {"To", q.To}, {"Subject", q.Subject}} {
		if field.value != "" {
			criteria.Header = append(criteria.Header, imap.SearchCriteriaHeaderField{Key: field.key, Value: field.value})
		}
	}
	if q.Text != "" {
		criteria.Text = []string{q.Text}
	}
	if q.Unread {
		criteria.NotFlag = append(criteria.NotFlag, imap.FlagSeen)
	}
	if q.Flagged {
		criteria.Flag = append(criteria.Flag, imap.FlagFlagged)
	}
	criteria.NotFlag = append(criteria.NotFlag, imap.FlagDeleted)
	return criteria
}

func searchFolder(c *imapConn, q SearchQuery) (*SearchResult, error) {
	selected, err := c.Select(q.Folder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		var imapErr *imap.Error
		if errors.As(err, &imapErr) {
			return nil, httpserver.New(http.StatusNotFound, "FOLDER_NOT_FOUND", "This folder does not exist.")
		}
		return nil, err
	}
	result := &SearchResult{Folder: q.Folder, Messages: []MessageSummary{}}
	if selected.NumMessages == 0 {
		return result, nil
	}
	found, err := c.UIDSearch(q.criteria(), nil).Wait()
	if err != nil {
		return nil, err
	}
	uids := found.AllUIDs()
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
	result.Total = len(uids)
	if q.Cursor != "" {
		below, err := strconv.ParseUint(q.Cursor, 10, 32)
		if err != nil {
			return nil, httpserver.New(http.StatusBadRequest, "INVALID_CURSOR", "This cursor is not valid.")
		}
		start := sort.Search(len(uids), func(i int) bool { return uint64(uids[i]) < below })
		uids = uids[start:]
	}
	if len(uids) > q.Limit {
		next := strconv.FormatUint(uint64(uids[q.Limit-1]), 10)
		result.NextCursor = &next
		uids = uids[:q.Limit]
	}
	if len(uids) == 0 {
		return result, nil
	}
	buffers, err := c.Fetch(imap.UIDSetNum(uids...), &imap.FetchOptions{
		UID: true, Envelope: true, Flags: true, InternalDate: true, RFC822Size: true,
	}).Collect()
	if err != nil {
		return nil, err
	}
	sort.Slice(buffers, func(i, j int) bool { return buffers[i].UID > buffers[j].UID })
	for _, buf := range buffers {
		result.Messages = append(result.Messages, summaryOf(q.Folder, selected.UIDValidity, buf))
	}
	return result, nil
}

// Message is one message read in full.
type Message struct {
	MessageSummary
	ReplyTo     []Address    `json:"replyTo"`
	Bcc         []Address    `json:"bcc"`
	InReplyTo   string       `json:"inReplyTo,omitempty"`
	References  []string     `json:"references,omitempty"`
	Text        string       `json:"text"`
	HTML        string       `json:"html,omitempty"`
	Truncated   bool         `json:"truncated,omitempty"`
	Attachments []Attachment `json:"attachments"`
}

// Attachment describes one attachment; its content is fetched on its own.
type Attachment struct {
	Index       int    `json:"index"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int    `json:"size"`
	Inline      bool   `json:"inline,omitempty"`
}

// fetchRaw reads a message's full source without marking it seen.
func fetchRaw(c *imapConn, ref MessageRef) (*imapclient.FetchMessageBuffer, []byte, error) {
	section := &imap.FetchItemBodySection{Peek: true}
	buffers, err := c.Fetch(imap.UIDSetNum(ref.UID), &imap.FetchOptions{
		UID: true, Envelope: true, Flags: true, InternalDate: true, RFC822Size: true,
		BodySection: []*imap.FetchItemBodySection{section},
	}).Collect()
	if err != nil {
		return nil, nil, err
	}
	if len(buffers) == 0 {
		return nil, nil, errBadMessageID
	}
	buf := buffers[0]
	if buf.RFC822Size > maxMessageBytes {
		return nil, nil, httpserver.New(http.StatusRequestEntityTooLarge, "MESSAGE_TOO_LARGE", "This message is too large to read.")
	}
	return buf, buf.FindBodySection(section), nil
}

// parsedPart is one leaf of a message walked by walkParts.
type parsedPart struct {
	header     message.Header
	attachment bool
	filename   string
	mediaType  string
	body       io.Reader
}

// walkParts calls visit for every leaf part of a message. Parts in unknown
// charsets are still visited, undecoded.
func walkParts(raw []byte, visit func(parsedPart) error) error {
	reader, err := gomail.CreateReader(bytes.NewReader(raw))
	if err != nil && !message.IsUnknownCharset(err) {
		return fmt.Errorf("read message: %w", err)
	}
	if reader == nil {
		return nil
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return nil
		}
		if err != nil && !message.IsUnknownCharset(err) {
			return fmt.Errorf("read message part: %w", err)
		}
		if part == nil {
			continue
		}
		parsed := parsedPart{body: part.Body}
		switch h := part.Header.(type) {
		case *gomail.InlineHeader:
			parsed.header = h.Header
			parsed.mediaType, _, _ = h.ContentType()
		case *gomail.AttachmentHeader:
			parsed.header = h.Header
			parsed.attachment = true
			parsed.mediaType, _, _ = h.ContentType()
			parsed.filename, _ = h.Filename()
		}
		if parsed.mediaType == "" {
			parsed.mediaType = "text/plain"
		}
		if err := visit(parsed); err != nil {
			return err
		}
	}
}

// isBodyPart reports whether an inline part is the text or HTML body rather
// than something shown inline (an image).
func isBodyPart(p parsedPart) bool {
	return !p.attachment && (p.mediaType == "text/plain" || p.mediaType == "text/html")
}

func parseMessage(summary MessageSummary, env *imap.Envelope, raw []byte) (*Message, error) {
	msg := &Message{MessageSummary: summary, ReplyTo: []Address{}, Bcc: []Address{}, Attachments: []Attachment{}}
	if env != nil {
		msg.ReplyTo, msg.Bcc = addresses(env.ReplyTo), addresses(env.Bcc)
		if len(env.InReplyTo) > 0 {
			msg.InReplyTo = env.InReplyTo[0]
		}
	}
	index := 0
	err := walkParts(raw, func(p parsedPart) error {
		if msg.References == nil {
			if refs := p.header.Get("References"); refs != "" {
				msg.References = strings.Fields(refs)
			}
		}
		if isBodyPart(p) {
			content, err := io.ReadAll(io.LimitReader(p.body, maxBodyChars+1))
			if err != nil {
				return nil
			}
			if len(content) > maxBodyChars {
				content = content[:maxBodyChars]
				msg.Truncated = true
			}
			if p.mediaType == "text/plain" && msg.Text == "" {
				msg.Text = string(content)
			} else if p.mediaType == "text/html" && msg.HTML == "" {
				msg.HTML = string(content)
			}
			return nil
		}
		size, _ := io.Copy(io.Discard, p.body)
		name := p.filename
		if name == "" {
			name = "attachment-" + strconv.Itoa(index+1)
		}
		msg.Attachments = append(msg.Attachments, Attachment{
			Index: index, Filename: name, ContentType: p.mediaType, Size: int(size), Inline: !p.attachment,
		})
		index++
		return nil
	})
	if err != nil {
		return nil, err
	}
	if msg.Text == "" && msg.HTML != "" {
		msg.Text = htmlToText(msg.HTML)
	}
	return msg, nil
}

// attachmentOf returns the content of attachment index of a message.
func attachmentOf(raw []byte, want int) (*Attachment, []byte, error) {
	index := 0
	var found *Attachment
	var content []byte
	err := walkParts(raw, func(p parsedPart) error {
		if found != nil || isBodyPart(p) {
			return nil
		}
		if index == want {
			data, err := io.ReadAll(p.body)
			if err != nil {
				return err
			}
			name := p.filename
			if name == "" {
				name = "attachment-" + strconv.Itoa(index+1)
			}
			found = &Attachment{Index: index, Filename: name, ContentType: p.mediaType, Size: len(data), Inline: !p.attachment}
			content = data
		}
		index++
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if found == nil {
		return nil, nil, httpserver.New(http.StatusNotFound, "ATTACHMENT_NOT_FOUND", "This attachment does not exist.")
	}
	return found, content, nil
}

// htmlToText is a plain reading of an HTML body for callers that only take
// text: tags dropped, block ends as line breaks, entities decoded.
func htmlToText(html string) string {
	var out strings.Builder
	lower := strings.ToLower(html)
	for i := 0; i < len(html); {
		if html[i] != '<' {
			out.WriteByte(html[i])
			i++
			continue
		}
		end := strings.IndexByte(html[i:], '>')
		if end < 0 {
			break
		}
		tag := lower[i+1 : i+end]
		for _, skip := range []string{"script", "style", "head"} {
			if strings.HasPrefix(tag, skip) {
				if close := strings.Index(lower[i:], "</"+skip); close >= 0 {
					end = close + strings.IndexByte(lower[i+close:], '>')
				}
			}
		}
		name := strings.TrimPrefix(strings.Fields(tag + " ")[0], "/")
		switch name {
		case "br", "p", "div", "tr", "li", "h1", "h2", "h3", "h4", "h5", "h6", "table", "blockquote":
			out.WriteByte('\n')
		}
		i += end + 1
	}
	text := strings.NewReplacer("&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", "\"", "&#39;", "'").Replace(out.String())
	lines := strings.Split(text, "\n")
	kept := lines[:0]
	blank := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}
