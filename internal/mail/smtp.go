package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	netmail "net/mail"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	gomailer "github.com/wneessen/go-mail"
	"github.com/wneessen/go-mail/smtp"
)

// sendTimeout bounds one SMTP session.
const sendTimeout = 60 * time.Second

// maxRecipients caps the recipients of one message.
const maxRecipients = 100

// maxAttachmentBytes caps the attachments of one message, decoded.
const maxAttachmentBytes = 20 << 20

// Outgoing is a message to send or save as a draft.
type Outgoing struct {
	To          []string             `json:"to"`
	Cc          []string             `json:"cc"`
	Bcc         []string             `json:"bcc"`
	Subject     string               `json:"subject"`
	Text        string               `json:"text"`
	HTML        string               `json:"html"`
	Attachments []OutgoingAttachment `json:"attachments"`
	// ReplyTo is where answers go, when not to the mailbox itself.
	ReplyTo string `json:"replyTo"`
	// Headers are extra headers; only those in allowedHeaders are accepted.
	Headers map[string]string `json:"headers"`
	// SaveToSent false skips filing a copy in Sent, e.g. for an app's own
	// notification mail. Unset means save it.
	SaveToSent *bool `json:"saveToSent"`

	inReplyTo  string
	references []string
}

// OutgoingAttachment is a file sent along, its content base64-encoded.
type OutgoingAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

// allowedHeaders are the extra headers a sender may set: the ones automated
// mail uses to mark itself and offer an unsubscribe link.
var allowedHeaders = map[string]string{
	"auto-submitted":           "Auto-Submitted",
	"x-auto-response-suppress": "X-Auto-Response-Suppress",
	"precedence":               "Precedence",
	"list-unsubscribe":         "List-Unsubscribe",
	"list-unsubscribe-post":    "List-Unsubscribe-Post",
	"list-id":                  "List-Id",
}

func badRequest(code, message string) error {
	return httpserver.New(http.StatusBadRequest, code, message)
}

// checkAddresses parses a recipient list, refusing anything that is not a
// plain address.
func checkAddresses(field string, list []string) ([]string, error) {
	out := make([]string, 0, len(list))
	for _, raw := range list {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if strings.ContainsAny(raw, "\r\n") {
			return nil, badRequest("INVALID_RECIPIENT", fmt.Sprintf("%s: %q is not a valid address.", field, raw))
		}
		parsed, err := netmail.ParseAddress(raw)
		if err != nil {
			return nil, badRequest("INVALID_RECIPIENT", fmt.Sprintf("%s: %q is not a valid address.", field, raw))
		}
		out = append(out, parsed.String())
	}
	return out, nil
}

// build renders an outgoing message from the mailbox's address. draft skips the
// recipient requirement.
func (o Outgoing) build(m *Mailbox, draft bool) (*gomailer.Msg, []string, error) {
	to, err := checkAddresses("to", o.To)
	if err != nil {
		return nil, nil, err
	}
	cc, err := checkAddresses("cc", o.Cc)
	if err != nil {
		return nil, nil, err
	}
	bcc, err := checkAddresses("bcc", o.Bcc)
	if err != nil {
		return nil, nil, err
	}
	recipients := append(append(append([]string{}, to...), cc...), bcc...)
	if !draft && len(recipients) == 0 {
		return nil, nil, badRequest("NO_RECIPIENTS", "Add at least one recipient.")
	}
	if len(recipients) > maxRecipients {
		return nil, nil, badRequest("TOO_MANY_RECIPIENTS", fmt.Sprintf("A message can have at most %d recipients.", maxRecipients))
	}
	if strings.ContainsAny(o.Subject, "\r\n") {
		return nil, nil, badRequest("INVALID_SUBJECT", "The subject must be on one line.")
	}
	if len(o.Subject) > 998 {
		return nil, nil, badRequest("INVALID_SUBJECT", "The subject is too long.")
	}
	if o.Text == "" && o.HTML == "" && !draft {
		return nil, nil, badRequest("EMPTY_MESSAGE", "Add a text or HTML body.")
	}

	msg := gomailer.NewMsg(gomailer.WithNoDefaultUserAgent())
	if err := msg.FromFormat(m.DisplayName, m.EmailAddress); err != nil {
		return nil, nil, fmt.Errorf("mail: sender address: %w", err)
	}
	if len(to) > 0 {
		if err := msg.To(to...); err != nil {
			return nil, nil, badRequest("INVALID_RECIPIENT", err.Error())
		}
	}
	if len(cc) > 0 {
		if err := msg.Cc(cc...); err != nil {
			return nil, nil, badRequest("INVALID_RECIPIENT", err.Error())
		}
	}
	if len(bcc) > 0 {
		if err := msg.Bcc(bcc...); err != nil {
			return nil, nil, badRequest("INVALID_RECIPIENT", err.Error())
		}
	}
	msg.Subject(o.Subject)
	// The id names the sender's domain, never this server's host name.
	msg.SetMessageIDWithValue(newMessageID(m.EmailAddress))
	msg.SetDate()
	if reply := strings.TrimSpace(o.ReplyTo); reply != "" {
		addr, err := checkAddresses("replyTo", []string{reply})
		if err != nil {
			return nil, nil, err
		}
		if err := msg.ReplyTo(addr[0]); err != nil {
			return nil, nil, badRequest("INVALID_RECIPIENT", err.Error())
		}
	}
	for name, value := range o.Headers {
		canonical, ok := allowedHeaders[strings.ToLower(strings.TrimSpace(name))]
		if !ok {
			return nil, nil, badRequest("INVALID_HEADER", fmt.Sprintf("The header '%s' can't be set.", name))
		}
		if strings.ContainsAny(value, "\r\n") || len(value) > 998 {
			return nil, nil, badRequest("INVALID_HEADER", fmt.Sprintf("The header '%s' must be one short line.", canonical))
		}
		msg.SetGenHeader(gomailer.Header(canonical), value)
	}
	if o.inReplyTo != "" {
		msg.SetGenHeader(gomailer.HeaderInReplyTo, o.inReplyTo)
	}
	if len(o.references) > 0 {
		msg.SetGenHeader(gomailer.HeaderReferences, strings.Join(o.references, " "))
	}
	switch {
	case o.Text != "" && o.HTML != "":
		msg.SetBodyString(gomailer.TypeTextPlain, o.Text)
		msg.AddAlternativeString(gomailer.TypeTextHTML, o.HTML)
	case o.HTML != "":
		msg.SetBodyString(gomailer.TypeTextHTML, o.HTML)
	default:
		msg.SetBodyString(gomailer.TypeTextPlain, o.Text)
	}
	total := 0
	for i, attachment := range o.Attachments {
		data, err := base64.StdEncoding.DecodeString(attachment.Content)
		if err != nil {
			return nil, nil, badRequest("INVALID_ATTACHMENT", fmt.Sprintf("attachments[%d].content is not valid base64.", i))
		}
		total += len(data)
		if total > maxAttachmentBytes {
			return nil, nil, badRequest("ATTACHMENTS_TOO_LARGE", "Attachments can be at most 20 MB together.")
		}
		name := strings.TrimSpace(attachment.Filename)
		if name == "" || strings.ContainsAny(name, "\r\n/\\") {
			return nil, nil, badRequest("INVALID_ATTACHMENT", fmt.Sprintf("attachments[%d].filename is missing or not valid.", i))
		}
		var opts []gomailer.FileOption
		if ct := strings.TrimSpace(attachment.ContentType); ct != "" {
			if strings.ContainsAny(ct, "\r\n") {
				return nil, nil, badRequest("INVALID_ATTACHMENT", fmt.Sprintf("attachments[%d].contentType is not valid.", i))
			}
			opts = append(opts, gomailer.WithFileContentType(gomailer.ContentType(ct)))
		}
		if err := msg.AttachReader(name, bytes.NewReader(data), opts...); err != nil {
			return nil, nil, badRequest("INVALID_ATTACHMENT", err.Error())
		}
	}
	return msg, recipients, nil
}

// newMessageID is a random Message-ID local part at the sender's domain.
func newMessageID(address string) string {
	domain := "neorouter.invalid"
	if at := strings.LastIndexByte(address, '@'); at >= 0 && at < len(address)-1 {
		domain = address[at+1:]
	}
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	return hex.EncodeToString(random) + "@" + domain
}

// envelopeAddress is the bare address of a formatted one.
func envelopeAddress(formatted string) string {
	if parsed, err := netmail.ParseAddress(formatted); err == nil {
		return parsed.Address
	}
	return formatted
}

// openSMTP connects, secures and logs in to a mailbox's SMTP server.
func (s *Service) openSMTP(ctx context.Context, m *Mailbox, password string, allowPrivate bool) (*smtp.Client, error) {
	raw, err := s.dial(ctx, m.SMTPHost, m.SMTPPort, allowPrivate)
	if err != nil {
		return nil, err
	}
	_ = raw.SetDeadline(time.Now().Add(sendTimeout))
	tlsConfig := &tls.Config{ServerName: m.SMTPHost, MinVersion: tls.VersionTLS12}
	conn := raw
	if m.SMTPSecurity == SecurityTLS {
		tlsConn := tls.Client(raw, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, fmt.Errorf("secure connection to %s failed: %w", m.SMTPHost, err)
		}
		conn = tlsConn
	}
	client, err := smtp.NewClient(conn, m.SMTPHost)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("no greeting from %s: %w", m.SMTPHost, err)
	}
	if err := client.Hello("localhost"); err != nil {
		client.Close()
		return nil, fmt.Errorf("SMTP hello failed: %w", err)
	}
	if m.SMTPSecurity == SecurityStartTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			client.Close()
			return nil, fmt.Errorf("%s does not offer STARTTLS", m.SMTPHost)
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			client.Close()
			return nil, fmt.Errorf("STARTTLS with %s failed: %w", m.SMTPHost, err)
		}
	}
	if ok, mechs := client.Extension("AUTH"); ok {
		auth := pickAuth(mechs, m.smtpUser(), password, m.SMTPHost)
		if auth == nil {
			client.Close()
			return nil, fmt.Errorf("%s offers no sign-in method NeoRouter supports (%s)", m.SMTPHost, mechs)
		}
		if err := client.Auth(auth); err != nil {
			client.Close()
			return nil, fmt.Errorf("SMTP login failed: %w", err)
		}
	}
	return client, nil
}

// pickAuth chooses the sign-in mechanism; plain ones are refused by the smtp
// package on an unencrypted connection to anything but localhost.
func pickAuth(mechs, user, password, host string) smtp.Auth {
	offered := strings.Fields(strings.ToUpper(mechs))
	has := func(name string) bool {
		for _, m := range offered {
			if m == name {
				return true
			}
		}
		return false
	}
	switch {
	case has("PLAIN"):
		return smtp.PlainAuth("", user, password, host, false)
	case has("LOGIN"):
		return smtp.LoginAuth(user, password, host, false)
	case has("SCRAM-SHA-256"):
		return smtp.ScramSHA256Auth(user, password)
	case has("CRAM-MD5"):
		return smtp.CRAMMD5Auth(user, password)
	}
	return nil
}

// sendSMTP delivers a built message and returns its source, for the Sent copy.
func (s *Service) sendSMTP(ctx context.Context, m *Mailbox, msg *gomailer.Msg, recipients []string) ([]byte, error) {
	var source bytes.Buffer
	if _, err := msg.WriteTo(&source); err != nil {
		return nil, fmt.Errorf("mail: render message: %w", err)
	}
	password, err := s.password(m)
	if err != nil {
		return nil, err
	}
	client, err := s.openSMTP(ctx, m, password, s.allowPrivate(ctx, m))
	if err != nil {
		s.recordCheck(context.WithoutCancel(ctx), m.ID, err)
		return nil, mailboxUnavailable(err)
	}
	defer client.Close()
	refused := func(err error) error {
		return httpserver.New(http.StatusBadGateway, "MAIL_SEND_FAILED", "The mail server did not accept the message: "+err.Error())
	}
	if err := client.Mail(m.EmailAddress); err != nil {
		return nil, refused(err)
	}
	for _, rcpt := range recipients {
		if err := client.Rcpt(envelopeAddress(rcpt)); err != nil {
			return nil, refused(err)
		}
	}
	writer, err := client.Data()
	if err != nil {
		return nil, refused(err)
	}
	if _, err := writer.Write(source.Bytes()); err != nil {
		return nil, refused(err)
	}
	if err := writer.Close(); err != nil {
		return nil, refused(err)
	}
	_ = client.Quit()
	return source.Bytes(), nil
}
