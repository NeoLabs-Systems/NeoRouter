package gateway

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
)

const (
	headerMinPrivacy   = "X-NeoRouter-Min-Privacy"
	headerPrivacyScore = "X-NeoRouter-Privacy-Score"
	bodyMinPrivacyKey  = "neorouter_min_privacy"
)

// extractMinPrivacy reads an optional per-request minimum privacy score (0..10)
// from the X-NeoRouter-Min-Privacy header and/or the neorouter_min_privacy JSON
// body field. When present in the body, neorouter_min_privacy is deleted so it
// is never forwarded to upstream providers. If both are given, the stricter
// (higher) value wins.
func extractMinPrivacy(req *http.Request, canonical *Obj) (*int, error) {
	var fromHeader *int
	if req != nil {
		if raw := strings.TrimSpace(req.Header.Get(headerMinPrivacy)); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 0 || v > 10 {
				return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR",
					headerMinPrivacy+" must be an integer between 0 and 10.")
			}
			fromHeader = &v
		}
	}
	var fromBody *int
	if canonical != nil {
		if raw, present := canonical.Get(bodyMinPrivacyKey); present {
			canonical.Delete(bodyMinPrivacyKey)
			if raw != nil {
				num, ok := raw.(float64)
				if !ok || math.IsNaN(num) || math.IsInf(num, 0) || math.Trunc(num) != num || num < 0 || num > 10 {
					return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR",
						bodyMinPrivacyKey+" must be an integer between 0 and 10.")
				}
				v := int(num)
				fromBody = &v
			}
		}
	}
	return routing.MaxMinPrivacy(fromHeader, fromBody), nil
}
