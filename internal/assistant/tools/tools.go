// Package tools registers every topic of the assistant. A topic is a package
// under tools/ with a Register function; add one here to offer it.
package tools

import (
	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/help"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/insights"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/keys"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/mail"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/pools"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/privacy"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/profile"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/routing"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/sandboxes"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools/teams"
)

// Register adds all topics and their tools.
func Register(r *agent.Registry) {
	help.Register(r)
	keys.Register(r)
	routing.Register(r)
	providers.Register(r)
	insights.Register(r)
	privacy.Register(r)
	pools.Register(r)
	teams.Register(r)
	mail.Register(r)
	sandboxes.Register(r)
	profile.Register(r)
}
