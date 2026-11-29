package telemetry

import (
	"context"
	"database/sql"
	"strconv"

	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

// Snapshots registers the hourly setup and features_in_use snapshots, read
// from db, and records the onboarding steps the database shows were taken.
// privacyFilter reports whether the local privacy filter is switched on; nil
// reports false.
func Snapshots(c *neoanalytics.Client, db *sql.DB, privacyFilter func(context.Context) bool) {
	if c == nil || db == nil {
		return
	}
	c.Snapshot(EventSetup, func(ctx context.Context) (neoanalytics.Props, bool) {
		var s setupCounts
		if err := s.read(ctx, db); err != nil {
			return nil, false
		}
		s.steps(c)
		return neoanalytics.Props{
			"users":          neoanalytics.CountBand(s.users),
			"teams":          neoanalytics.CountBand(s.teams),
			"connections":    neoanalytics.CountBand(s.connections),
			"providers":      neoanalytics.CountBand(s.providers),
			"api_keys":       neoanalytics.CountBand(s.keys),
			"free_only_keys": neoanalytics.CountBand(s.freeOnlyKeys),
		}, true
	})
	c.Snapshot(EventFeaturesInUse, func(ctx context.Context) (neoanalytics.Props, bool) {
		exists := func(query string) (bool, error) {
			var found int
			err := db.QueryRowContext(ctx, `SELECT EXISTS (`+query+`)`).Scan(&found)
			return found == 1, err
		}
		props := neoanalytics.Props{}
		for name, query := range map[string]string{
			"local_models":     `SELECT 1 FROM local_models WHERE status = 'installed'`,
			"pools":            `SELECT 1 FROM pool_shared_accounts UNION ALL SELECT 1 FROM provider_accounts WHERE definition_id = 'neorouter_peer'`,
			"mail":             `SELECT 1 FROM mailboxes`,
			"proxies":          `SELECT 1 FROM outbound_proxies WHERE enabled = 1`,
			"routing_profiles": `SELECT 1 FROM routing_profiles`,
		} {
			found, err := exists(query)
			if err != nil {
				return nil, false
			}
			props[name] = strconv.FormatBool(found)
		}
		props["privacy_filter"] = strconv.FormatBool(privacyFilter != nil && privacyFilter(ctx))
		return props, true
	})
}

// setupCounts is the size of an installation, counted exactly here and sent
// only as bands.
type setupCounts struct {
	users, admins, teams, connections, providers, keys, freeOnlyKeys int
	answered                                                         bool
}

func (s *setupCounts) read(ctx context.Context, db *sql.DB) error {
	// Keys a pool partner holds (peer_link_id) are not this installation's own.
	const ownKeys = `revoked_at IS NULL AND peer_link_id IS NULL`
	var answered int
	err := db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM users WHERE disabled_at IS NULL),
		(SELECT COUNT(*) FROM users WHERE role = 'admin'),
		(SELECT COUNT(DISTINCT owner_user_id) FROM team_members),
		(SELECT COUNT(*) FROM provider_accounts),
		(SELECT COUNT(DISTINCT definition_id) FROM provider_accounts),
		(SELECT COUNT(*) FROM router_keys WHERE `+ownKeys+`),
		(SELECT COUNT(*) FROM router_keys WHERE `+ownKeys+` AND mode = 'free_only'),
		EXISTS (SELECT 1 FROM requests WHERE status = 'success')`).
		Scan(&s.users, &s.admins, &s.teams, &s.connections, &s.providers, &s.keys, &s.freeOnlyKeys, &answered)
	s.answered = answered == 1
	return err
}

// steps records the onboarding steps the database shows. Each step is sent
// once per installation, so repeating them every hour costs nothing.
func (s setupCounts) steps(c *neoanalytics.Client) {
	if s.admins > 0 {
		c.Step(EventOnboarding, StepAdminCreated)
	}
	if s.connections > 0 {
		c.Step(EventOnboarding, StepProviderConnected)
	}
	if s.keys > 0 {
		c.Step(EventOnboarding, StepKeyCreated)
	}
	if s.answered {
		c.Step(EventOnboarding, StepFirstRequest)
	}
}
