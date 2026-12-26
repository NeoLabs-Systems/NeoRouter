package routerkeys

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Canonical service groups for per-service key access rules.
const (
	ServiceLLM     = "llm"
	ServiceMedia   = "media"
	ServiceSearch  = "search"
	ServiceWeather = "weather"
	ServiceSandbox = "sandbox"
)

var validServiceGroups = map[string]bool{
	ServiceLLM:     true,
	ServiceMedia:   true,
	ServiceSearch:  true,
	ServiceWeather: true,
	ServiceSandbox: true,
}

// ServiceTierAccess describes whether a router key may call a service group and
// which billing tiers (free, prepaid plan, paid) it may spend on that service.
type ServiceTierAccess struct {
	Enabled   bool `json:"enabled"`
	AllowFree bool `json:"allowFree"`
	AllowPlan bool `json:"allowPlan"`
	AllowPaid bool `json:"allowPaid"`
}

// ServiceAccessMap maps service group ids ("llm", "media", "search", "weather",
// "sandbox") to their access & billing rules.
type ServiceAccessMap map[string]ServiceTierAccess

// ServiceGroupForCapability maps a NeoRouter capability/kind into its service
// access group.
func ServiceGroupForCapability(capability string) string {
	switch strings.ToLower(strings.TrimSpace(capability)) {
	case "search":
		return ServiceSearch
	case "weather":
		return ServiceWeather
	case "sandbox":
		return ServiceSandbox
	case "image", "speech", "transcription", "video":
		return ServiceMedia
	default:
		return ServiceLLM
	}
}

// ParseServiceAccess decodes a stored service_access_json column.
func ParseServiceAccess(stored *string) ServiceAccessMap {
	if stored == nil || *stored == "" {
		return nil
	}
	var out ServiceAccessMap
	if err := json.Unmarshal([]byte(*stored), &out); err != nil {
		return nil
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ServiceAccess returns the key's per-service access overrides, or nil when
// using the key's global billing flags. Pool partner keys never expose or grant
// sandbox access.
func (r *Row) ServiceAccess() ServiceAccessMap {
	if r == nil {
		return nil
	}
	parsed := ParseServiceAccess(r.ServiceAccessJSON)
	if parsed == nil {
		return nil
	}
	if r.PeerLinkID != nil {
		if sb, ok := parsed[ServiceSandbox]; ok && sb.Enabled {
			cloned := make(ServiceAccessMap, len(parsed))
			for k, v := range parsed {
				cloned[k] = v
			}
			cloned[ServiceSandbox] = ServiceTierAccess{}
			return cloned
		}
	}
	return parsed
}

// TiersForCapability resolves the effective access & billing tiers for one
// capability ("chat", "search", "weather", "image", "sandbox", …). When no
// per-service override is stored, it falls back cleanly to the key's global
// allow_free / allow_plan / mode / sandbox_access flags.
func (r *Row) TiersForCapability(capability string) ServiceTierAccess {
	if r == nil {
		return ServiceTierAccess{}
	}
	group := ServiceGroupForCapability(capability)
	if group == ServiceSandbox && r.PeerLinkID != nil {
		return ServiceTierAccess{}
	}
	if access := r.ServiceAccess(); access != nil {
		if entry, ok := access[group]; ok {
			if !entry.Enabled || (!entry.AllowFree && !entry.AllowPlan && !entry.AllowPaid) {
				return ServiceTierAccess{}
			}
			return entry
		}
	}
	global := ServiceTierAccess{
		Enabled:   true,
		AllowFree: r.AllowFree,
		AllowPlan: r.AllowPlan,
		AllowPaid: r.Mode != ModeFreeOnly,
	}
	if group == ServiceSandbox {
		if !r.AllowSandboxes() {
			return ServiceTierAccess{}
		}
		return global
	}
	return global
}

// encodeServiceAccess validates and serializes a ServiceAccessMap for storage.
// Pool partner keys have sandbox access stripped unconditionally.
func encodeServiceAccess(access *ServiceAccessMap, isPeer bool) (any, error) {
	if access == nil || len(*access) == 0 {
		return nil, nil
	}
	clean := make(ServiceAccessMap, len(*access))
	for rawKey, entry := range *access {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		if !validServiceGroups[key] {
			return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", fmt.Sprintf("serviceAccess: unknown service %q.", rawKey))
		}
		if key == ServiceSandbox && isPeer {
			clean[key] = ServiceTierAccess{}
			continue
		}
		if entry.Enabled && !entry.AllowFree && !entry.AllowPlan && !entry.AllowPaid {
			return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", fmt.Sprintf("serviceAccess.%s: enable at least one billing tier (free, plan, or paid).", key))
		}
		if !entry.Enabled {
			clean[key] = ServiceTierAccess{
				Enabled:   false,
				AllowFree: entry.AllowFree,
				AllowPlan: entry.AllowPlan,
				AllowPaid: entry.AllowPaid,
			}
			continue
		}
		clean[key] = entry
	}
	encoded, err := json.Marshal(clean)
	if err != nil {
		return nil, fmt.Errorf("routerkeys: encode service access: %w", err)
	}
	return string(encoded), nil
}
