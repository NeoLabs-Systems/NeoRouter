package mail

import "strings"

// Security is how a connection to a mail server is protected.
const (
	SecurityTLS      = "tls"      // TLS from the first byte (IMAPS 993, SMTPS 465)
	SecurityStartTLS = "starttls" // plain connection upgraded with STARTTLS (587, 143)
	SecurityNone     = "none"     // no encryption (local bridges and test servers)
)

// Preset is a known email provider whose server settings the setup fills in.
type Preset struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	IMAPHost     string   `json:"imapHost"`
	IMAPPort     int      `json:"imapPort"`
	IMAPSecurity string   `json:"imapSecurity"`
	SMTPHost     string   `json:"smtpHost"`
	SMTPPort     int      `json:"smtpPort"`
	SMTPSecurity string   `json:"smtpSecurity"`
	Domains      []string `json:"domains"`
	// AppPasswordURL is where the provider explains app passwords, which these
	// providers need instead of the normal password.
	AppPasswordURL string `json:"appPasswordUrl,omitempty"`
	// SavesSent is set when the provider files sent mail itself, so a copy must
	// not be appended to the Sent folder.
	SavesSent bool `json:"savesSent"`
}

// PresetCustom is a mailbox whose servers were entered by hand.
const PresetCustom = "custom"

// Presets lists the providers the setup knows, Custom last.
var Presets = []Preset{
	{ID: "gmail", Name: "Gmail", IMAPHost: "imap.gmail.com", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "smtp.gmail.com", SMTPPort: 465, SMTPSecurity: SecurityTLS,
		Domains: []string{"gmail.com", "googlemail.com"}, AppPasswordURL: "https://myaccount.google.com/apppasswords", SavesSent: true},
	{ID: "outlook", Name: "Outlook / Microsoft 365", IMAPHost: "outlook.office365.com", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "smtp.office365.com", SMTPPort: 587, SMTPSecurity: SecurityStartTLS,
		Domains:        []string{"outlook.com", "hotmail.com", "live.com", "msn.com", "outlook.de", "hotmail.de"},
		AppPasswordURL: "https://support.microsoft.com/account-billing/5896ed9b-4263-e681-128a-a6f2979a7944", SavesSent: true},
	{ID: "icloud", Name: "iCloud Mail", IMAPHost: "imap.mail.me.com", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "smtp.mail.me.com", SMTPPort: 587, SMTPSecurity: SecurityStartTLS,
		Domains: []string{"icloud.com", "me.com", "mac.com"}, AppPasswordURL: "https://support.apple.com/102654"},
	{ID: "yahoo", Name: "Yahoo Mail", IMAPHost: "imap.mail.yahoo.com", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "smtp.mail.yahoo.com", SMTPPort: 465, SMTPSecurity: SecurityTLS,
		Domains: []string{"yahoo.com", "yahoo.de", "ymail.com"}, AppPasswordURL: "https://help.yahoo.com/kb/SLN15241.html"},
	{ID: "fastmail", Name: "Fastmail", IMAPHost: "imap.fastmail.com", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "smtp.fastmail.com", SMTPPort: 465, SMTPSecurity: SecurityTLS,
		Domains: []string{"fastmail.com", "fastmail.fm"}, AppPasswordURL: "https://www.fastmail.help/hc/en-us/articles/360058752854"},
	{ID: "gmx", Name: "GMX", IMAPHost: "imap.gmx.net", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "mail.gmx.net", SMTPPort: 587, SMTPSecurity: SecurityStartTLS,
		Domains: []string{"gmx.de", "gmx.net", "gmx.at", "gmx.ch", "gmx.com"}},
	{ID: "webde", Name: "WEB.DE", IMAPHost: "imap.web.de", IMAPPort: 993, IMAPSecurity: SecurityTLS,
		SMTPHost: "smtp.web.de", SMTPPort: 587, SMTPSecurity: SecurityStartTLS,
		Domains: []string{"web.de"}},
	{ID: "proton", Name: "Proton Mail (Bridge)", IMAPHost: "127.0.0.1", IMAPPort: 1143, IMAPSecurity: SecurityStartTLS,
		SMTPHost: "127.0.0.1", SMTPPort: 1025, SMTPSecurity: SecurityStartTLS,
		Domains: []string{"proton.me", "protonmail.com", "pm.me"}, SavesSent: true},
	{ID: PresetCustom, Name: "Other", IMAPPort: 993, IMAPSecurity: SecurityTLS, SMTPPort: 465, SMTPSecurity: SecurityTLS},
}

// PresetByID finds a preset, nil when none has that id.
func PresetByID(id string) *Preset {
	for i := range Presets {
		if Presets[i].ID == id {
			return &Presets[i]
		}
	}
	return nil
}

// PresetForAddress is the preset an email address's domain belongs to, nil when
// none does.
func PresetForAddress(address string) *Preset {
	at := strings.LastIndexByte(address, '@')
	if at < 0 {
		return nil
	}
	domain := strings.ToLower(address[at+1:])
	for i := range Presets {
		for _, d := range Presets[i].Domains {
			if d == domain {
				return &Presets[i]
			}
		}
	}
	return nil
}
