package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
)

// Format is the export document version.
const Format = 1

const (
	exportKindAccount = "neorouter-account"
	exportKindKeys    = "neorouter-keys"
)

// internalDefinitions are connections NeoRouter makes for itself (pool
// partners); their keys are not the user's, so exports leave them out.
var internalDefinitions = []string{"neorouter_peer"}

// prepaidModes maps the stored prepaid marker to the paid arrangement it names.
var prepaidModes = map[int64]string{1: "plan", 2: "plan_paid", 3: "flat_rate"}

// AuditEvent is one teams audit row.
type AuditEvent struct {
	Action        string
	ActorUserID   *string
	SubjectUserID *string
	Detail        any
}

// AccountData is the account's own data: everything stored for a person as
// an export (Exporter, for neolabs-go/account), the provider keys they saved
// (ExportKeys), and the pools they leave before their account is deleted.
//
// The routes (POST /api/v1/auth/account/export, /export-keys and /delete)
// belong to auth, which asks for the password again and, when two-factor is
// on, for a code; exporting the keys requires two-factor either way, because
// they leave the server in plain text.
//
// TwoFactorEnabled, RoutingGroups, RecordAudit and LeavePool belong to other
// domains and must be wired by internal/app; ProviderLabel is optional.
// AccountData never imports them.
type AccountData struct {
	DB     *dbx.DB
	Log    *slog.Logger
	Sealer Sealer
	// Now is the clock the exportedAt timestamps come from; nil means time.Now.
	Now func() time.Time

	// TwoFactorEnabled is two_factor_service.isEnabled.
	TwoFactorEnabled func(ctx context.Context, userID string) (bool, error)
	// RoutingGroups is routing/groups.list, the account's routing groups as JSON.
	RoutingGroups func(ctx context.Context, userID string) (json.RawMessage, error)
	// RecordAudit is teams/audit.record.
	RecordAudit func(ctx context.Context, event AuditEvent)
	// LeavePool is the pools domain's leave: it tells a pool partner that this
	// person is gone.
	LeavePool func(ctx context.Context, userID, poolID string) error
	// ProviderLabel is the label of a provider definition; nil keeps the
	// definition id.
	ProviderLabel func(definitionID string) string
	// ExtensionExports are the blocks the extensions add to the export; nil
	// adds none.
	ExtensionExports func() []extensions.Export
}

func (a *AccountData) log() *slog.Logger {
	if a.Log != nil {
		return a.Log
	}
	return slog.Default()
}

func (a *AccountData) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// isoMillis is ISO 8601 UTC with milliseconds, as exports date themselves.
func isoMillis(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// Exporter builds the account export: everything stored for this person,
// without passwords, keys or other secrets, in the order of format 1.
func (a *AccountData) Exporter() *account.Exporter {
	sections := []account.Section{
		section("profile", a.profile),
		section("twoFactor", func(ctx context.Context, userID string) (ExportTwoFactor, error) {
			enabled, err := a.twoFactorEnabled(ctx, userID)
			return ExportTwoFactor{Enabled: enabled}, err
		}),
		section("settings", a.listSettings),
		section("connections", a.listConnections),
		section("routingGroups", a.routingGroups),
		section("routingProfiles", a.listRoutingProfiles),
		section("routerKeys", a.listRouterKeys),
	}
	if a.ExtensionExports != nil {
		for _, export := range a.ExtensionExports() {
			sections = append(sections, section(export.Key, export.Read))
		}
	}
	sections = append(sections,
		section("team", a.team),
		section("pools", a.listPools),
		section("requests", a.listRequests),
		section("mediaJobs", a.listMediaJobs),
	)
	return &account.Exporter{
		Format: account.JSON,
		Filename: func(acc account.Account, now time.Time) string {
			return "neorouter-account-" + acc.Username + "-" + now.UTC().Format("2006-01-02") + ".json"
		},
		Head: func(_ context.Context, _ account.Account, now time.Time) ([]account.Field, error) {
			return []account.Field{{Key: "format", Value: Format}, {Key: "kind", Value: exportKindAccount},
				{Key: "exportedAt", Value: isoMillis(now)}}, nil
		},
		Sections: sections,
		Now:      a.Now,
	}
}

// section is one export block read for the account.
func section[T any](key string, read func(ctx context.Context, userID string) (T, error)) account.Section {
	return account.Section{Key: key, Value: func(ctx context.Context, acc account.Account) (any, error) {
		value, err := read(ctx, string(acc.ID))
		return value, err
	}}
}

// profile is the account itself.
func (a *AccountData) profile(ctx context.Context, userID string) (ExportProfile, error) {
	user, err := a.userRow(ctx, userID)
	return ExportProfile{
		ID:          user.id,
		Username:    user.username,
		Email:       user.email,
		DisplayName: user.displayName,
		Role:        user.role,
		CreatedAt:   user.createdAt,
		LastLoginAt: user.lastLoginAt,
	}, err
}

// ExportKeys returns the provider keys this person saved, in plain text. The
// route confirms the password and a code first, because the keys leave the
// server.
func (a *AccountData) ExportKeys(ctx context.Context, userID string) (*KeysExport, error) {
	// The account must exist even when it holds no keys.
	if _, err := a.userRow(ctx, userID); err != nil {
		return nil, err
	}
	accounts, err := a.ownAccounts(ctx, userID)
	if err != nil {
		return nil, err
	}
	keys := []ExportedKey{}
	for _, account := range accounts {
		if account.secretEncrypted == nil || *account.secretEncrypted == "" {
			continue
		}
		// The key material is read only when a value actually has to be
		// decrypted.
		if a.Sealer == nil {
			return nil, ErrNoSealer
		}
		secret, err := a.Sealer.Open(*account.secretEncrypted)
		if err != nil {
			return nil, fmt.Errorf("settings: open saved key of %q: %w", account.id, err)
		}
		concurrent, err := a.concurrentLimit(ctx, account.id)
		if err != nil {
			return nil, err
		}
		key := ExportedKey{
			Provider:       a.providerName(account.definitionID),
			DefinitionID:   account.definitionID,
			Label:          account.label,
			BaseURL:        account.baseURL,
			Secret:         secret,
			BillingMode:    publicBilling(account.billingMode, account.prepaid),
			Classification: "auto",
			OverflowPolicy: account.overflowPolicy,
			SlotWaitMS:     account.slotWaitMS,
			Concurrent:     concurrent,
		}
		if account.classification != nil && *account.classification != "" {
			key.Classification = *account.classification
		}
		// Everything else needed to add the connection again, with the headers
		// kept as their own member.
		if options, ok := parseOrderedObject([]byte(account.options)); ok {
			if headers, present := options.remove("headers"); present && jsTruthy(headers) {
				key.Headers = headers
			}
			if options.len() > 0 {
				key.Options = options
			}
		}
		keys = append(keys, key)
	}
	if a.RecordAudit == nil {
		return nil, errors.New("settings: RecordAudit is not wired")
	}
	detail := map[string]int{"count": len(keys)}
	a.RecordAudit(ctx, AuditEvent{
		Action:        "account.keys_exported",
		ActorUserID:   &userID,
		SubjectUserID: &userID,
		Detail:        detail,
	})
	a.log().Info("Saved keys exported", "userId", userID, "count", len(keys))
	return &KeysExport{
		Format:     Format,
		Kind:       exportKindKeys,
		ExportedAt: isoMillis(a.now()),
		Keys:       keys,
	}, nil
}

// LeavePools takes an account that is about to be deleted out of its pools, so
// partners are told. A pool that cannot be left is logged and does not keep the
// account alive.
func (a *AccountData) LeavePools(ctx context.Context, userID string) error {
	if a.LeavePool == nil {
		return errors.New("settings: LeavePool is not wired")
	}
	poolIDs, err := a.poolIDs(ctx, userID)
	if err != nil {
		return err
	}
	for _, poolID := range poolIDs {
		if err := a.LeavePool(ctx, userID, poolID); err != nil {
			a.log().Warn("Could not tell a pool that the account is gone", "userId", userID,
				"poolId", poolID, "error", err)
		}
	}
	return nil
}

func (a *AccountData) twoFactorEnabled(ctx context.Context, userID string) (bool, error) {
	if a.TwoFactorEnabled == nil {
		return false, errors.New("settings: TwoFactorEnabled is not wired")
	}
	return a.TwoFactorEnabled(ctx, userID)
}

func (a *AccountData) routingGroups(ctx context.Context, userID string) (json.RawMessage, error) {
	if a.RoutingGroups == nil {
		return nil, errors.New("settings: RoutingGroups is not wired")
	}
	groups, err := a.RoutingGroups(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("settings: read routing groups: %w", err)
	}
	if len(groups) == 0 {
		return json.RawMessage("[]"), nil
	}
	return groups, nil
}

func (a *AccountData) providerName(definitionID string) string {
	if a.ProviderLabel == nil {
		return definitionID
	}
	if label := a.ProviderLabel(definitionID); label != "" {
		return label
	}
	return definitionID
}

// publicBilling is the reverse of the stored prepaid marker, else the billing
// mode.
func publicBilling(mode string, prepaid int64) string {
	if name, ok := prepaidModes[prepaid]; ok {
		return name
	}
	return mode
}
