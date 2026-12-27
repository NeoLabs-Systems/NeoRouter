package routing

import (
	"slices"
	"strings"
)

// Scopes limit an auto to some sources of models ("auto-free",
// "auto-free-pool:fast"). This table is the one place a scope is defined:
// parsing, routing, group membership, /v1/models and telemetry read it.

// Scope is one limited auto tier: "auto-<ID>" routes over Sources only.
type Scope struct {
	ID      string
	Sources []string
	// Label is what a variant's name says it is limited to.
	Label string
}

// Sources are the source classes a model can belong to (SourceKind). A pool
// partner's model is its own class, separate from our free ones.
var Sources = []string{kindFree, kindPlan, kindPaid, kindPool}

// Scopes are the limited auto tiers, in the order they are listed.
var Scopes = []Scope{
	{ID: kindFree, Sources: []string{kindFree}, Label: "free models"},
	{ID: kindPlan, Sources: []string{kindPlan}, Label: "subscriptions"},
	{ID: kindPaid, Sources: []string{kindPaid}, Label: "paid models"},
	{ID: kindPool, Sources: []string{kindPool}, Label: "pooled models"},
	{ID: "free-pool", Sources: []string{kindFree, kindPool}, Label: "free and pooled models"},
}

// ScopeByID finds a scope; ok is false for "" (no limit) and unknown names.
func ScopeByID(id string) (Scope, bool) {
	for _, scope := range Scopes {
		if scope.ID == id {
			return scope, true
		}
	}
	return Scope{}, false
}

// SourceKind is the source class of a model for auto scopes.
func SourceKind(entry *Entry) string {
	if entry != nil && entry.DefinitionID == peerDefinition {
		return kindPool
	}
	return ModelKind(entry)
}

// ScopeAllows reports whether an auto scope admits a model; "" admits all.
func ScopeAllows(id string, entry *Entry) bool {
	if id == "" {
		return true
	}
	scope, ok := ScopeByID(id)
	return ok && slices.Contains(scope.Sources, SourceKind(entry))
}

// scopeAlternation is the scope names as a regular expression alternation.
func scopeAlternation() string {
	ids := make([]string, 0, len(Scopes))
	for _, scope := range Scopes {
		ids = append(ids, scope.ID)
	}
	return strings.Join(ids, "|")
}
