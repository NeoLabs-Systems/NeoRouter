package assistant

import "github.com/NeoLabs-Systems/neolabs-go/agent/host"

// Tools write their fixed labels in English; neolabs-go's host.Catalog
// translates them on the way to the client. What the model writes and the
// user's own data are never translated.

// catalogs holds every language besides English.
var catalogs = map[string]*host.Catalog{"de": host.NewCatalog(german)}
