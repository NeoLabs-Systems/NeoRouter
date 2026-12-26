package mail

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/mcp"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/schema"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeSealer marks sealed values so a test can tell them apart.
type fakeSealer struct{}

func (fakeSealer) Seal(plain string) (string, error) { return "sealed:" + plain, nil }
func (fakeSealer) Open(value string) (string, error) {
	if !strings.HasPrefix(value, "sealed:") {
		return "", errors.New("not sealed")
	}
	return strings.TrimPrefix(value, "sealed:"), nil
}

const (
	testUser     = "ada@example.test"
	testPassword = "app-password"
)

// imapFixture is an in-memory IMAP server with one user.
type imapFixture struct {
	user *imapmemserver.User
	port int
}

func startIMAP(t *testing.T) *imapFixture {
	t.Helper()
	mem := imapmemserver.New()
	user := imapmemserver.NewUser(testUser, testPassword)
	for _, name := range []string{"INBOX", "Sent", "Drafts", "Trash", "Archive"} {
		if err := user.Create(name, nil); err != nil {
			t.Fatal(err)
		}
	}
	mem.AddUser(user)
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return mem.NewSession(), nil, nil
		},
		Caps:         imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapUIDPlus: {}, imap.CapMove: {}},
		InsecureAuth: true,
		Logger:       discardLogger{},
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve(ln) }()
	t.Cleanup(func() { server.Close() })
	return &imapFixture{user: user, port: ln.Addr().(*net.TCPAddr).Port}
}

type discardLogger struct{}

func (discardLogger) Printf(string, ...any) {}

func (f *imapFixture) deliver(t *testing.T, folder, raw string, flags ...imap.Flag) {
	t.Helper()
	data := strings.ReplaceAll(raw, "\n", "\r\n")
	if _, err := f.user.Append(folder, literal{strings.NewReader(data), int64(len(data))}, &imap.AppendOptions{Flags: flags, Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
}

type literal struct {
	*strings.Reader
	size int64
}

func (l literal) Size() int64 { return l.size }

// smtpFixture is a minimal SMTP server that records what it receives.
type smtpFixture struct {
	mu       sync.Mutex
	port     int
	messages []sentMessage
	authed   bool
}

type sentMessage struct {
	from       string
	recipients []string
	data       string
}

func startSMTP(t *testing.T) *smtpFixture {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &smtpFixture{port: ln.Addr().(*net.TCPAddr).Port}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(conn)
		}
	}()
	return f
}

func (f *smtpFixture) serve(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	reply := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }
	reply("220 test ESMTP")
	var current sentMessage
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch verb {
		case "EHLO", "HELO":
			reply("250-test")
			reply("250 AUTH PLAIN LOGIN")
		case "AUTH":
			parts := strings.Fields(line)
			decoded, _ := base64.StdEncoding.DecodeString(parts[len(parts)-1])
			if string(decoded) == "\x00"+testUser+"\x00"+testPassword {
				f.mu.Lock()
				f.authed = true
				f.mu.Unlock()
				reply("235 ok")
			} else {
				reply("535 bad credentials")
			}
		case "MAIL":
			current = sentMessage{from: line}
			reply("250 ok")
		case "RCPT":
			current.recipients = append(current.recipients, strings.Trim(strings.TrimPrefix(line[8:], ":"), "<> "))
			reply("250 ok")
		case "DATA":
			reply("354 go")
			var data strings.Builder
			for {
				l, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				data.WriteString(l)
			}
			current.data = data.String()
			f.mu.Lock()
			f.messages = append(f.messages, current)
			f.mu.Unlock()
			reply("250 queued")
		case "QUIT":
			reply("221 bye")
			return
		default:
			reply("250 ok")
		}
	}
}

func (f *smtpFixture) sent() []sentMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentMessage(nil), f.messages...)
}

type harness struct {
	svc  *Service
	imap *imapFixture
	smtp *smtpFixture
	box  *Mailbox
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	db, err := dbx.Open(context.Background(), filepath.Join(t.TempDir(), "neorouter.sqlite3"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(context.Background(), db.W); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{"u-ada", "u-bob"} {
		if _, err := db.W.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES (?, ?, ?, 'x', 'user')`,
			user, user, user+"@example.test"); err != nil {
			t.Fatal(err)
		}
	}
	svc := New(db, fakeSealer{}, nil)
	svc.AllowAllPrivate = func() bool { return true }
	svc.IsAdmin = func(context.Context, string) bool { return false }
	h := &harness{svc: svc, imap: startIMAP(t), smtp: startSMTP(t)}
	h.box = h.createMailbox(t, "u-ada")
	return h
}

func ptr[T any](v T) *T { return &v }

func (h *harness) createMailbox(t *testing.T, owner string) *Mailbox {
	t.Helper()
	box, err := h.svc.CreateMailbox(context.Background(), owner, Actor{UserID: owner, Role: "user", IsOwner: true}, Input{
		EmailAddress: ptr(testUser), Password: ptr(testPassword), DisplayName: ptr("Ada"), Preset: ptr(PresetCustom),
		IMAPHost: ptr("127.0.0.1"), IMAPPort: ptr(h.imap.port), IMAPSecurity: ptr(SecurityNone),
		SMTPHost: ptr("127.0.0.1"), SMTPPort: ptr(h.smtp.port), SMTPSecurity: ptr(SecurityNone),
	})
	if err != nil {
		t.Fatalf("CreateMailbox: %v", err)
	}
	return box
}

func everything() *Access {
	return &Access{Mode: ModeAll, Permissions: Permissions}
}

func codeOf(err error) string {
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		return he.Code
	}
	return ""
}

const welcome = `From: Grace Hopper <grace@example.test>
To: Ada <ada@example.test>
Cc: Bob <bob@example.test>
Subject: Welcome aboard
Message-ID: <welcome-1@example.test>
Date: Mon, 02 Nov 2026 10:00:00 +0000
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="b1"

--b1
Content-Type: text/plain; charset=utf-8

Hello Ada, the notes are attached.
--b1
Content-Type: text/plain; name="notes.txt"
Content-Disposition: attachment; filename="notes.txt"

remember the compiler
--b1--
`

const newsletter = `From: News <news@example.test>
To: ada@example.test
Subject: Weekly news
Message-ID: <news-1@example.test>
Date: Tue, 03 Nov 2026 10:00:00 +0000
Content-Type: text/html; charset=utf-8

<html><body><p>Big <b>news</b>&amp; more</p><script>x()</script></body></html>
`

func TestMailboxStoreSealsAndHidesThePassword(t *testing.T) {
	h := newHarness(t)
	if h.box.Secret != "sealed:"+testPassword {
		t.Fatalf("secret = %q", h.box.Secret)
	}
	raw, _ := json.Marshal(h.box.Public())
	if strings.Contains(string(raw), testPassword) || strings.Contains(string(raw), "secret") {
		t.Fatalf("public mailbox leaks the password: %s", raw)
	}
	if h.box.Name != testUser || h.box.Username != testUser {
		t.Fatalf("defaults = %q / %q", h.box.Name, h.box.Username)
	}
	// An update without a password keeps it.
	updated, err := h.svc.UpdateMailbox(context.Background(), "u-ada", Actor{UserID: "u-ada"}, h.box.ID, Input{Name: ptr("Work")})
	if err != nil || updated.Secret != h.box.Secret || updated.Name != "Work" {
		t.Fatalf("update = %+v, %v", updated, err)
	}
	if _, err := h.svc.Get(context.Background(), "u-bob", h.box.ID); codeOf(err) != "MAILBOX_NOT_FOUND" {
		t.Fatalf("another user's mailbox = %v", err)
	}
}

// The account export carries the mailboxes without their passwords.
func TestMailboxesAreExportedWithoutThePassword(t *testing.T) {
	h := newHarness(t)
	out, err := h.svc.Extension().Export.Read(context.Background(), "u-ada")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"email_address"`) || strings.Contains(string(raw), "secret") {
		t.Fatalf("export = %s", raw)
	}
}

func TestPresetFromAddress(t *testing.T) {
	m, _, err := Input{EmailAddress: ptr("someone@gmail.com"), Password: ptr("x")}.newMailbox()
	if err != nil || m.Preset != "gmail" || m.IMAPHost != "imap.gmail.com" || m.SMTPPort != 465 {
		t.Fatalf("gmail preset = %+v, %v", m, err)
	}
	if _, _, err := (Input{EmailAddress: ptr("x@unknown.example"), Password: ptr("x")}).newMailbox(); codeOf(err) != "VALIDATION_ERROR" {
		t.Fatalf("custom without hosts = %v", err)
	}
	if _, _, err := (Input{EmailAddress: ptr("a@b.example"), Password: ptr("x"), IMAPHost: ptr("imap.b.example\r\nX"), SMTPHost: ptr("s")}).newMailbox(); err == nil {
		t.Fatal("a host with a line break was accepted")
	}
}

func TestReadSearchAndAttachments(t *testing.T) {
	h := newHarness(t)
	h.imap.deliver(t, "INBOX", welcome)
	h.imap.deliver(t, "INBOX", newsletter, imap.FlagSeen)
	caller := Caller{UserID: "u-ada", Access: everything()}
	ctx := context.Background()

	boxes, err := h.svc.Mailboxes(ctx, caller)
	if err != nil || len(boxes) != 1 || len(boxes[0].Permissions) != 4 {
		t.Fatalf("mailboxes = %+v, %v", boxes, err)
	}
	folders, err := h.svc.Folders(ctx, caller, h.box.ID)
	if err != nil {
		t.Fatal(err)
	}
	roles := map[string]string{}
	for _, f := range folders {
		roles[f.Name] = f.Role
	}
	if roles["INBOX"] != RoleInbox || roles["Sent"] != RoleSent || roles["Trash"] != RoleTrash || roles["Drafts"] != RoleDrafts {
		t.Fatalf("roles = %v", roles)
	}

	all, err := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{})
	if err != nil || all.Total != 2 || all.Messages[0].Subject != "Weekly news" {
		t.Fatalf("search = %+v, %v", all, err)
	}
	unread, err := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Unread: true})
	if err != nil || unread.Total != 1 || unread.Messages[0].Subject != "Welcome aboard" {
		t.Fatalf("unread = %+v, %v", unread, err)
	}
	page, err := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Limit: 1})
	if err != nil || len(page.Messages) != 1 || page.NextCursor == nil {
		t.Fatalf("page 1 = %+v, %v", page, err)
	}
	next, err := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Limit: 1, Cursor: *page.NextCursor})
	if err != nil || len(next.Messages) != 1 || next.Messages[0].Subject != "Welcome aboard" || next.NextCursor != nil {
		t.Fatalf("page 2 = %+v, %v", next, err)
	}

	welcomeID := unread.Messages[0].ID
	msg, err := h.svc.Read(ctx, caller, h.box.ID, welcomeID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg.Text, "notes are attached") || len(msg.Attachments) != 1 || msg.Attachments[0].Filename != "notes.txt" {
		t.Fatalf("read = %+v", msg)
	}
	if msg.Seen {
		t.Fatal("reading marked the message seen")
	}
	info, content, err := h.svc.Attachment(ctx, caller, h.box.ID, welcomeID, 0)
	if err != nil || info.Filename != "notes.txt" || strings.TrimSpace(string(content)) != "remember the compiler" {
		t.Fatalf("attachment = %+v %q %v", info, content, err)
	}
	news, err := h.svc.Read(ctx, caller, h.box.ID, all.Messages[0].ID)
	if err != nil || news.HTML == "" || news.Text != "Big news& more" {
		t.Fatalf("html message text = %q, %v", news.Text, err)
	}
	// The unread search did not mark it read either.
	again, _ := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Unread: true})
	if again.Total != 1 {
		t.Fatalf("unread after reading = %d", again.Total)
	}
}

func TestSendReplyOrganizeDelete(t *testing.T) {
	h := newHarness(t)
	h.imap.deliver(t, "INBOX", welcome)
	caller := Caller{UserID: "u-ada", Access: everything()}
	ctx := context.Background()

	sent, err := h.svc.Send(ctx, caller, h.box.ID, Outgoing{
		To: []string{"Grace <grace@example.test>"}, Bcc: []string{"hidden@example.test"}, Subject: "Hi", Text: "Plain",
		Attachments: []OutgoingAttachment{{Filename: "a.txt", Content: base64.StdEncoding.EncodeToString([]byte("abc"))}},
	})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if !sent.SavedToSent || !strings.HasSuffix(sent.MessageID, "@example.test>") {
		t.Fatalf("send result = %+v", sent)
	}
	got := h.smtp.sent()
	if len(got) != 1 || len(got[0].recipients) != 2 || strings.Contains(got[0].data, "hidden@example.test") {
		t.Fatalf("delivered = %+v", got)
	}
	if !strings.Contains(got[0].data, `From: "Ada" <ada@example.test>`) || !strings.Contains(got[0].data, "a.txt") {
		t.Fatalf("delivered data = %s", got[0].data)
	}
	sentFolder, err := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Folder: "Sent"})
	if err != nil || sentFolder.Total != 1 || !sentFolder.Messages[0].Seen {
		t.Fatalf("sent folder = %+v, %v", sentFolder, err)
	}

	inbox, _ := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{})
	original := inbox.Messages[0].ID
	if _, err := h.svc.Reply(ctx, caller, h.box.ID, original, ReplyInput{Text: "Thanks!", ReplyAll: true}); err != nil {
		t.Fatalf("reply: %v", err)
	}
	reply := h.smtp.sent()[1]
	for _, want := range []string{"Subject: Re: Welcome aboard", "In-Reply-To: <welcome-1@example.test>", "References: <welcome-1@example.test>"} {
		if !strings.Contains(reply.data, want) {
			t.Fatalf("reply lacks %q:\n%s", want, reply.data)
		}
	}
	if strings.Join(reply.recipients, ",") != "grace@example.test,bob@example.test" {
		t.Fatalf("reply recipients = %v", reply.recipients)
	}
	inbox, _ = h.svc.Search(ctx, caller, h.box.ID, SearchQuery{})
	if !inbox.Messages[0].Answered {
		t.Fatal("the original was not marked answered")
	}

	if _, err := h.svc.UpdateMessage(ctx, caller, h.box.ID, original, UpdateInput{Seen: ptr(true), Flagged: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	inbox, _ = h.svc.Search(ctx, caller, h.box.ID, SearchQuery{})
	if !inbox.Messages[0].Seen || !inbox.Messages[0].Flagged {
		t.Fatalf("flags = %+v", inbox.Messages[0])
	}
	moved, err := h.svc.UpdateMessage(ctx, caller, h.box.ID, original, UpdateInput{Folder: ptr("Archive")})
	if err != nil || !moved.Moved || moved.ID == "" || moved.ID == original {
		t.Fatalf("move = %+v, %v", moved, err)
	}
	if _, err := h.svc.Read(ctx, caller, h.box.ID, moved.ID); err != nil {
		t.Fatalf("read moved: %v", err)
	}

	draft, err := h.svc.SaveDraft(ctx, caller, h.box.ID, Outgoing{Subject: "Later", Text: "draft body"})
	if err != nil || draft.Folder != "Drafts" || draft.ID == "" {
		t.Fatalf("draft = %+v, %v", draft, err)
	}

	trashed, err := h.svc.DeleteMessage(ctx, caller, h.box.ID, moved.ID, false)
	if err != nil || trashed.Permanent || trashed.TrashFolder != "Trash" {
		t.Fatalf("delete = %+v, %v", trashed, err)
	}
	trash, _ := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Folder: "Trash"})
	if trash.Total != 1 {
		t.Fatalf("trash = %+v", trash)
	}
	gone, err := h.svc.DeleteMessage(ctx, caller, h.box.ID, trash.Messages[0].ID, false)
	if err != nil || !gone.Permanent {
		t.Fatalf("delete from trash = %+v, %v", gone, err)
	}
	trash, _ = h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Folder: "Trash"})
	if trash.Total != 0 {
		t.Fatalf("trash after permanent delete = %+v", trash)
	}
}

func TestAppMailSkipsSentAndKeepsItsHeaders(t *testing.T) {
	h := newHarness(t)
	caller := Caller{UserID: "u-ada", Access: everything()}
	ctx := context.Background()
	no := false
	sent, err := h.svc.Send(ctx, caller, h.box.ID, Outgoing{
		To: []string{"grace@example.test"}, Subject: "Your code", Text: "123456", ReplyTo: "help@example.test",
		Headers: map[string]string{"auto-submitted": "auto-generated"}, SaveToSent: &no,
	})
	if err != nil || sent.SavedToSent {
		t.Fatalf("send = %+v, %v", sent, err)
	}
	got := h.smtp.sent()
	if len(got) != 1 || !strings.Contains(got[0].data, "Auto-Submitted: auto-generated") || !strings.Contains(got[0].data, "Reply-To: <help@example.test>") {
		t.Fatalf("delivered = %+v", got)
	}
	if sentFolder, err := h.svc.Search(ctx, caller, h.box.ID, SearchQuery{Folder: "Sent"}); err != nil || sentFolder.Total != 0 {
		t.Fatalf("sent folder = %+v, %v", sentFolder, err)
	}
}

func TestSendRefusesHeaderInjectionAndEmptyMessages(t *testing.T) {
	h := newHarness(t)
	caller := Caller{UserID: "u-ada", Access: everything()}
	cases := map[string]Outgoing{
		"INVALID_SUBJECT":   {To: []string{"a@example.test"}, Subject: "Hi\r\nBcc: evil@example.test", Text: "x"},
		"INVALID_RECIPIENT": {To: []string{"a@example.test\r\nBcc: evil@example.test"}, Text: "x"},
		"NO_RECIPIENTS":     {Subject: "x", Text: "x"},
		"EMPTY_MESSAGE":     {To: []string{"a@example.test"}},
		"INVALID_HEADER":    {To: []string{"a@example.test"}, Text: "x", Headers: map[string]string{"Bcc": "evil@example.test"}},
	}
	injected := Outgoing{To: []string{"a@example.test"}, Text: "x", Headers: map[string]string{"Auto-Submitted": "no\r\nBcc: evil@example.test"}}
	if _, err := h.svc.Send(context.Background(), caller, h.box.ID, injected); codeOf(err) != "INVALID_HEADER" {
		t.Errorf("header value injection: got %v", err)
	}
	for code, out := range cases {
		if _, err := h.svc.Send(context.Background(), caller, h.box.ID, out); codeOf(err) != code {
			t.Errorf("%s: got %v", code, err)
		}
	}
	if len(h.smtp.sent()) != 0 {
		t.Fatal("a refused message was sent")
	}
}

func TestAccessMatrix(t *testing.T) {
	h := newHarness(t)
	h.imap.deliver(t, "INBOX", welcome)
	other := h.createMailbox(t, "u-ada")
	bobs := h.createMailbox(t, "u-bob")
	ctx := context.Background()

	readOnly := Caller{UserID: "u-ada", Access: &Access{Mode: ModeSelected,
		Mailboxes: []Grant{{ID: h.box.ID, Permissions: []string{PermRead}}}}}
	if _, err := h.svc.Search(ctx, readOnly, h.box.ID, SearchQuery{}); err != nil {
		t.Fatalf("read with read: %v", err)
	}
	for name, err := range map[string]error{
		"send":     second(h.svc.Send(ctx, readOnly, h.box.ID, Outgoing{To: []string{"a@example.test"}, Text: "x"})),
		"organize": second(h.svc.SaveDraft(ctx, readOnly, h.box.ID, Outgoing{})),
		"delete":   second(h.svc.DeleteMessage(ctx, readOnly, h.box.ID, "x", false)),
	} {
		if codeOf(err) != "MAIL_PERMISSION" {
			t.Errorf("%s with read only = %v", name, err)
		}
	}
	if _, err := h.svc.Search(ctx, readOnly, other.ID, SearchQuery{}); codeOf(err) != "MAILBOX_NOT_FOUND" {
		t.Errorf("mailbox not granted = %v", err)
	}
	boxes, _ := h.svc.Mailboxes(ctx, readOnly)
	if len(boxes) != 1 || boxes[0].ID != h.box.ID {
		t.Errorf("visible mailboxes = %+v", boxes)
	}

	// "all" never reaches another person's mailbox.
	all := Caller{UserID: "u-ada", Access: everything()}
	if _, err := h.svc.Search(ctx, all, bobs.ID, SearchQuery{}); codeOf(err) != "MAILBOX_NOT_FOUND" {
		t.Errorf("another user's mailbox = %v", err)
	}
	// No access at all.
	if _, err := h.svc.Mailboxes(ctx, Caller{UserID: "u-ada"}); codeOf(err) != "MAIL_NOT_ALLOWED" {
		t.Errorf("no access = %v", err)
	}
	// A disabled mailbox disappears.
	if _, err := h.svc.UpdateMailbox(ctx, "u-ada", Actor{}, h.box.ID, Input{Enabled: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Search(ctx, all, h.box.ID, SearchQuery{}); codeOf(err) != "MAILBOX_NOT_FOUND" {
		t.Errorf("disabled mailbox = %v", err)
	}
}

func second[T any](_ T, err error) error { return err }

func TestKeyRowsOfPartnersHaveNoMail(t *testing.T) {
	access := `{"mail":{"mode":"all","permissions":["read"]}}`
	app := "Some app"
	peer := "peer"
	if CallerOf(&routerkeys.Row{ExtensionAccessJSON: &access, AppName: &app}).Access == nil {
		t.Error("a connected app's key lost the mail access it was given")
	}
	if CallerOf(&routerkeys.Row{ExtensionAccessJSON: &access, PeerLinkID: &peer}).Access != nil {
		t.Error("a pool partner key has mail access")
	}
	if CallerOf(&routerkeys.Row{ExtensionAccessJSON: &access}).Access == nil {
		t.Error("a normal key lost its mail access")
	}
}

func TestPrivateServersNeedTheAdmin(t *testing.T) {
	h := newHarness(t)
	h.svc.AllowAllPrivate = func() bool { return false }
	ctx := context.Background()
	in := Input{EmailAddress: ptr(testUser), Password: ptr(testPassword), Preset: ptr(PresetCustom),
		IMAPHost: ptr("127.0.0.1"), SMTPHost: ptr("127.0.0.1")}
	if _, err := h.svc.CreateMailbox(ctx, "u-ada", Actor{UserID: "u-ada", Role: "user", IsOwner: true}, in); codeOf(err) != "PRIVATE_ADDRESS" {
		t.Fatalf("non-admin private server = %v", err)
	}
	// The admin, in their own space, may.
	h.svc.IsAdmin = func(_ context.Context, id string) bool { return id == "u-ada" }
	if _, err := h.svc.CreateMailbox(ctx, "u-ada", Actor{UserID: "u-ada", Role: "admin", IsOwner: true}, in); err != nil {
		t.Fatalf("admin private server = %v", err)
	}
	// A team member acting in the admin's space may not.
	if _, err := h.svc.CreateMailbox(ctx, "u-ada", Actor{UserID: "u-bob", Role: "admin", IsOwner: false}, in); codeOf(err) != "PRIVATE_ADDRESS" {
		t.Fatalf("member in the admin's space = %v", err)
	}

	// A public name that later resolves inwards is refused when connecting.
	h.svc.IsAdmin = func(context.Context, string) bool { return false }
	resolveTo := netip.MustParseAddr("93.184.216.34")
	h.svc.Resolver = func(context.Context, string) ([]netip.Addr, error) { return []netip.Addr{resolveTo}, nil }
	box, err := h.svc.CreateMailbox(ctx, "u-ada", Actor{UserID: "u-ada", Role: "user", IsOwner: true}, Input{
		EmailAddress: ptr(testUser), Password: ptr(testPassword), Preset: ptr(PresetCustom),
		IMAPHost: ptr("mail.example.test"), IMAPPort: ptr(h.imap.port), IMAPSecurity: ptr(SecurityNone),
		SMTPHost: ptr("mail.example.test"), SMTPPort: ptr(h.smtp.port), SMTPSecurity: ptr(SecurityNone),
	})
	if err != nil {
		t.Fatal(err)
	}
	resolveTo = netip.MustParseAddr("127.0.0.1")
	caller := Caller{UserID: "u-ada", Access: everything()}
	if _, err := h.svc.Search(ctx, caller, box.ID, SearchQuery{}); codeOf(err) != "PRIVATE_ADDRESS" {
		t.Fatalf("rebinding to loopback = %v", err)
	}
	if _, err := h.svc.Send(ctx, caller, box.ID, Outgoing{To: []string{"a@example.test"}, Text: "x"}); codeOf(err) != "PRIVATE_ADDRESS" {
		t.Fatalf("sending after rebinding = %v", err)
	}
}

func TestMessageRefs(t *testing.T) {
	ref := MessageRef{Folder: "Projects/2026 | big", UIDValidity: 42, UID: 7}
	back, err := DecodeMessageRef(ref.Encode())
	if err != nil || back != ref {
		t.Fatalf("round trip = %+v, %v", back, err)
	}
	for _, bad := range []string{"", "!!", base64.RawURLEncoding.EncodeToString([]byte("1|0|INBOX"))} {
		if _, err := DecodeMessageRef(bad); err == nil {
			t.Errorf("%q decoded", bad)
		}
	}
	h := newHarness(t)
	h.imap.deliver(t, "INBOX", welcome)
	caller := Caller{UserID: "u-ada", Access: everything()}
	list, _ := h.svc.Search(context.Background(), caller, h.box.ID, SearchQuery{})
	stale, _ := DecodeMessageRef(list.Messages[0].ID)
	stale.UIDValidity++
	if _, err := h.svc.Read(context.Background(), caller, h.box.ID, stale.Encode()); codeOf(err) != "MESSAGE_GONE" {
		t.Fatalf("stale id = %v", err)
	}
}

func TestConnectionTest(t *testing.T) {
	h := newHarness(t)
	m := *h.box
	if result := h.svc.test(context.Background(), &m, testPassword, true); !result.OK {
		t.Fatalf("good settings = %+v", result)
	}
	result := h.svc.test(context.Background(), &m, "wrong", true)
	if result.IMAP.OK || result.SMTP.OK || result.IMAP.Error == "" {
		t.Fatalf("wrong password = %+v", result)
	}
}

// fakeKeyAuth resolves every request to one key row.
type fakeKeyAuth struct{ row *routerkeys.Row }

func (f fakeKeyAuth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.row == nil {
			writeAPIError(w, nil, r, errInvalidKey)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (f fakeKeyAuth) Key(*http.Request) (*routerkeys.Row, bool) { return f.row, f.row != nil }

func keyRow(t *testing.T, access *Access) *routerkeys.Row {
	t.Helper()
	row := &routerkeys.Row{ID: "k1", UserID: "u-ada"}
	if access != nil {
		raw, _ := json.Marshal(map[string]any{ExtensionID: access})
		text := string(raw)
		row.ExtensionAccessJSON = &text
	}
	return row
}

func TestRESTAndMCP(t *testing.T) {
	h := newHarness(t)
	h.imap.deliver(t, "INBOX", welcome)
	readOnly := &Access{Mode: ModeSelected,
		Mailboxes: []Grant{{ID: h.box.ID, Permissions: []string{PermRead}}}}
	auth := &fakeKeyAuth{row: keyRow(t, readOnly)}
	h.svc.KeyAuth = auth
	mux := http.NewServeMux()
	h.svc.APIRoutes(mux)
	mcpSvc := mcp.New(nil)
	mcpSvc.KeyAuth = auth
	mcpSvc.Register(mcp.ProviderFunc{ProviderName: "mail", Fn: h.svc.RegisterMCP})
	mcpSvc.Routes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := http.Get(server.URL + "/v1/mail/mailboxes/" + h.box.ID + "/messages?unread=true&limit=5")
	if err != nil {
		t.Fatal(err)
	}
	var listing SearchResult
	_ = json.NewDecoder(resp.Body).Decode(&listing)
	resp.Body.Close()
	if resp.StatusCode != 200 || listing.Total != 1 {
		t.Fatalf("GET messages = %d %+v", resp.StatusCode, listing)
	}
	attachment, err := http.Get(server.URL + "/v1/mail/mailboxes/" + h.box.ID + "/messages/" + listing.Messages[0].ID + "/attachments/0")
	if err != nil {
		t.Fatal(err)
	}
	attachment.Body.Close()
	if attachment.StatusCode != 200 || !strings.HasPrefix(attachment.Header.Get("Content-Disposition"), "attachment") ||
		attachment.Header.Get("Content-Security-Policy") != "sandbox" {
		t.Fatalf("attachment = %d %v", attachment.StatusCode, attachment.Header)
	}
	send, err := http.Post(server.URL+"/v1/mail/mailboxes/"+h.box.ID+"/send", "application/json",
		strings.NewReader(`{"to":["a@example.test"],"text":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	var failure struct {
		Error struct{ Code, Type string }
	}
	_ = json.NewDecoder(send.Body).Decode(&failure)
	send.Body.Close()
	if send.StatusCode != 403 || failure.Error.Code != "MAIL_PERMISSION" || failure.Error.Type != "permission_error" {
		t.Fatalf("send with read only = %d %+v", send.StatusCode, failure)
	}

	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: server.URL + "/v1/mcp"}, nil)
	if err != nil {
		t.Fatalf("mcp connect: %v", err)
	}
	defer session.Close()
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	if strings.Join(names, ",") != "mail_get_attachment,mail_list_folders,mail_list_mailboxes,mail_read,mail_search" {
		t.Fatalf("read-only tools = %v", names)
	}
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: "mail_search",
		Arguments: map[string]any{"mailbox_id": h.box.ID, "unread": true}})
	if err != nil || result.IsError {
		t.Fatalf("mail_search = %+v, %v", result, err)
	}
	text := result.Content[0].(*sdk.TextContent).Text
	if !strings.Contains(text, "Welcome aboard") {
		t.Fatalf("mail_search text = %s", text)
	}
	result, err = session.CallTool(context.Background(), &sdk.CallToolParams{Name: "mail_search",
		Arguments: map[string]any{"mailbox_id": "nope"}})
	if err != nil || !result.IsError {
		t.Fatalf("unknown mailbox = %+v, %v", result, err)
	}

	// A key without mail access sees no tools and gets 403 on REST.
	auth.row = keyRow(t, nil)
	none, _ := http.Get(server.URL + "/v1/mail/mailboxes")
	none.Body.Close()
	if none.StatusCode != 403 {
		t.Fatalf("no access = %d", none.StatusCode)
	}
	session2, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: server.URL + "/v1/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session2.Close()
	if tools, err := session2.ListTools(context.Background(), nil); err != nil || len(tools.Tools) != 0 {
		t.Fatalf("no-access tools = %+v, %v", tools, err)
	}
}

func TestPlaygroundActsAsTheChosenKey(t *testing.T) {
	h := newHarness(t)
	h.imap.deliver(t, "INBOX", welcome)
	readOnly := keyRow(t, &Access{Mode: ModeSelected,
		Mailboxes: []Grant{{ID: h.box.ID, Permissions: []string{PermRead}}}})
	h.svc.Space = func(*http.Request) (Space, bool) {
		return Space{OwnerID: "u-ada", ActorID: "u-ada", IsOwner: true}, true
	}
	h.svc.KeyRow = func(userID, keyID string) (*routerkeys.Row, error) {
		if userID != "u-ada" || keyID != "k1" {
			return nil, httpserver.New(http.StatusNotFound, "NOT_FOUND", "no key")
		}
		return readOnly, nil
	}
	mux := http.NewServeMux()
	h.svc.PlaygroundRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	base := server.URL + "/api/v1/playground/mail/mailboxes"

	resp, err := http.Get(base + "?keyId=k1")
	if err != nil {
		t.Fatal(err)
	}
	var boxes struct{ Mailboxes []KeyMailbox }
	_ = json.NewDecoder(resp.Body).Decode(&boxes)
	resp.Body.Close()
	if resp.StatusCode != 200 || len(boxes.Mailboxes) != 1 || len(boxes.Mailboxes[0].Permissions) != 1 {
		t.Fatalf("mailboxes = %d %+v", resp.StatusCode, boxes)
	}
	list, err := http.Get(base + "/" + h.box.ID + "/messages?keyId=k1")
	if err != nil {
		t.Fatal(err)
	}
	list.Body.Close()
	if list.StatusCode != 200 {
		t.Fatalf("messages = %d", list.StatusCode)
	}
	send, err := http.Post(base+"/"+h.box.ID+"/send?keyId=k1", "application/json", strings.NewReader(`{"to":["a@example.test"],"text":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	send.Body.Close()
	if send.StatusCode != 403 || len(h.smtp.sent()) != 0 {
		t.Fatalf("a read-only key sent from the playground: %d", send.StatusCode)
	}
	for _, query := range []string{"", "?keyId=other"} {
		other, err := http.Get(base + query)
		if err != nil {
			t.Fatal(err)
		}
		other.Body.Close()
		if other.StatusCode < 400 {
			t.Errorf("GET %q = %d", query, other.StatusCode)
		}
	}
}
