package mail

import (
	"fmt"
	"net/http"
	netmail "net/mail"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Input is a create or update body for a mailbox. Fields left out keep their
// value on update; on create, a preset fills the servers.
type Input struct {
	Name         *string `json:"name"`
	EmailAddress *string `json:"emailAddress"`
	DisplayName  *string `json:"displayName"`
	Preset       *string `json:"preset"`
	Username     *string `json:"username"`
	Password     *string `json:"password"`
	IMAPHost     *string `json:"imapHost"`
	IMAPPort     *int    `json:"imapPort"`
	IMAPSecurity *string `json:"imapSecurity"`
	SMTPHost     *string `json:"smtpHost"`
	SMTPPort     *int    `json:"smtpPort"`
	SMTPSecurity *string `json:"smtpSecurity"`
	SMTPUsername *string `json:"smtpUsername"`
	SentFolder   *string `json:"sentFolder"`
	TrashFolder  *string `json:"trashFolder"`
	DraftsFolder *string `json:"draftsFolder"`
	Enabled      *bool   `json:"enabled"`
}

func validationError(path, message string) error {
	return httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", path+": "+message,
		[]map[string]any{{"path": []string{path}, "message": message}})
}

// newMailbox builds a mailbox from a create body, with the plain password.
func (in Input) newMailbox() (*Mailbox, string, error) {
	if in.EmailAddress == nil {
		return nil, "", validationError("emailAddress", "Required")
	}
	if in.Password == nil || *in.Password == "" {
		return nil, "", validationError("password", "Required")
	}
	m := &Mailbox{Enabled: true, Preset: PresetCustom}
	preset := PresetForAddress(*in.EmailAddress)
	if in.Preset != nil {
		preset = PresetByID(*in.Preset)
		if preset == nil {
			return nil, "", validationError("preset", "Unknown preset")
		}
	}
	if preset != nil {
		m.Preset = preset.ID
		m.IMAPHost, m.IMAPPort, m.IMAPSecurity = preset.IMAPHost, preset.IMAPPort, preset.IMAPSecurity
		m.SMTPHost, m.SMTPPort, m.SMTPSecurity = preset.SMTPHost, preset.SMTPPort, preset.SMTPSecurity
	} else {
		m.IMAPPort, m.IMAPSecurity, m.SMTPPort, m.SMTPSecurity = 993, SecurityTLS, 465, SecurityTLS
	}
	out, err := in.apply(m)
	if err != nil {
		return nil, "", err
	}
	if out.Name == "" {
		out.Name = out.EmailAddress
	}
	if out.Username == "" {
		out.Username = out.EmailAddress
	}
	if out.IMAPHost == "" {
		return nil, "", validationError("imapHost", "Required")
	}
	if out.SMTPHost == "" {
		return nil, "", validationError("smtpHost", "Required")
	}
	if err := checkText("password", *in.Password, 1, 1024); err != nil {
		return nil, "", err
	}
	return out, *in.Password, nil
}

// apply returns a copy of m with the body's fields applied and checked.
func (in Input) apply(current *Mailbox) (*Mailbox, error) {
	m := *current
	if in.Preset != nil {
		if PresetByID(*in.Preset) == nil {
			return nil, validationError("preset", "Unknown preset")
		}
		m.Preset = *in.Preset
	}
	if in.EmailAddress != nil {
		address := strings.TrimSpace(*in.EmailAddress)
		parsed, err := netmail.ParseAddress(address)
		if err != nil || parsed.Address != address || len(address) > 254 {
			return nil, validationError("emailAddress", "Enter a valid email address")
		}
		m.EmailAddress = address
	}
	texts := []struct {
		path   string
		value  *string
		target *string
		min    int
		max    int
	}{
		{"name", in.Name, &m.Name, 0, 80},
		{"displayName", in.DisplayName, &m.DisplayName, 0, 120},
		{"username", in.Username, &m.Username, 0, 254},
		{"imapHost", in.IMAPHost, &m.IMAPHost, 1, 253},
		{"smtpHost", in.SMTPHost, &m.SMTPHost, 1, 253},
	}
	for _, field := range texts {
		if field.value == nil {
			continue
		}
		value := strings.TrimSpace(*field.value)
		if err := checkText(field.path, value, field.min, field.max); err != nil {
			return nil, err
		}
		if strings.ContainsAny(value, "\r\n") {
			return nil, validationError(field.path, "Must be on one line")
		}
		*field.target = value
	}
	for _, host := range []struct{ path, value string }{{"imapHost", m.IMAPHost}, {"smtpHost", m.SMTPHost}} {
		if strings.ContainsAny(host.value, " /:@") {
			return nil, validationError(host.path, "Enter a host name without a scheme or port")
		}
	}
	ports := []struct {
		path   string
		value  *int
		target *int
	}{{"imapPort", in.IMAPPort, &m.IMAPPort}, {"smtpPort", in.SMTPPort, &m.SMTPPort}}
	for _, port := range ports {
		if port.value == nil {
			continue
		}
		if *port.value < 1 || *port.value > 65535 {
			return nil, validationError(port.path, "Enter a port between 1 and 65535")
		}
		*port.target = *port.value
	}
	for _, sec := range []struct {
		path   string
		value  *string
		target *string
	}{{"imapSecurity", in.IMAPSecurity, &m.IMAPSecurity}, {"smtpSecurity", in.SMTPSecurity, &m.SMTPSecurity}} {
		if sec.value == nil {
			continue
		}
		switch *sec.value {
		case SecurityTLS, SecurityStartTLS, SecurityNone:
			*sec.target = *sec.value
		default:
			return nil, validationError(sec.path, "Expected 'tls' | 'starttls' | 'none'")
		}
	}
	optional := []struct {
		path   string
		value  *string
		target **string
	}{
		{"smtpUsername", in.SMTPUsername, &m.SMTPUsername},
		{"sentFolder", in.SentFolder, &m.SentFolder},
		{"trashFolder", in.TrashFolder, &m.TrashFolder},
		{"draftsFolder", in.DraftsFolder, &m.DraftsFolder},
	}
	for _, field := range optional {
		if field.value == nil {
			continue
		}
		value := strings.TrimSpace(*field.value)
		if err := checkText(field.path, value, 0, 254); err != nil {
			return nil, err
		}
		if strings.ContainsAny(value, "\r\n") {
			return nil, validationError(field.path, "Must be on one line")
		}
		if value == "" {
			*field.target = nil
		} else {
			*field.target = &value
		}
	}
	if in.Enabled != nil {
		m.Enabled = *in.Enabled
	}
	return &m, nil
}

func checkText(path, value string, minLength, maxLength int) error {
	if len(value) < minLength {
		if minLength == 1 {
			return validationError(path, "Required")
		}
		return validationError(path, fmt.Sprintf("String must contain at least %d character(s)", minLength))
	}
	if len(value) > maxLength {
		return validationError(path, fmt.Sprintf("String must contain at most %d character(s)", maxLength))
	}
	return nil
}
