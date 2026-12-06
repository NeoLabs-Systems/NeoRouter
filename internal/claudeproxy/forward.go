package claudeproxy

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

func (p *Proxy) fetchAnthropicModels(ctx context.Context, anthropicBase string, clientHeaders http.Header) []AnthropicModelItem {
	reqCtx, cancel := context.WithTimeout(ctx, upstreamModelTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, anthropicBase+"/v1/models", nil)
	if err != nil {
		return nil
	}
	req.Header = copyHeadersForAnthropic(clientHeaders)
	req.Header.Del("Accept-Encoding")
	if req.Header.Get("Anthropic-Version") == "" {
		req.Header.Set("Anthropic-Version", anthropicAPIVersion)
	}
	resp, err := p.proxyClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogBodyBytes))
	if err != nil {
		return nil
	}
	var parsed AnthropicModelList
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil
	}
	return parsed.Data
}

func (p *Proxy) forwardStream(w http.ResponseWriter, r *http.Request, targetBase string, headers http.Header, body io.Reader, contentLength int64) {
	targetURL, err := joinUpstreamURL(targetBase, r.URL)
	if err != nil {
		p.errorCount.Add(1)
		writeAnthropicError(w, http.StatusBadGateway, "api_error", "Invalid upstream URL.")
		return
	}
	upReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, body)
	if err != nil {
		p.errorCount.Add(1)
		writeAnthropicError(w, http.StatusBadGateway, "api_error", "Could not create upstream request.")
		return
	}
	upReq.Header = headers
	if contentLength >= 0 {
		upReq.ContentLength = contentLength
		upReq.Header.Set("Content-Length", strconv.FormatInt(contentLength, 10))
	}

	resp, err := p.proxyClient.Do(upReq)
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		p.errorCount.Add(1)
		writeAnthropicError(w, http.StatusBadGateway, "api_error", "Upstream service could not be reached.")
		return
	}
	defer resp.Body.Close()

	copyResponseHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	flushCopy(w, resp.Body)
}

func joinUpstreamURL(base string, reqURL *url.URL) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	basePath := strings.TrimRight(parsed.Path, "/")
	reqPath := reqURL.EscapedPath()
	if reqPath == "" {
		reqPath = "/"
	}
	out := *parsed
	out.Path = basePath + reqPath
	out.RawPath = ""
	out.RawQuery = reqURL.RawQuery
	return out.String(), nil
}

var hopByHopHeaders = map[string]bool{
	"connection":          true,
	"keep-alive":          true,
	"proxy-authenticate":  true,
	"proxy-authorization": true,
	"te":                  true,
	"trailer":             true,
	"transfer-encoding":   true,
	"upgrade":             true,
}

var sensitiveClientAuthHeaders = map[string]bool{
	"authorization":       true,
	"x-api-key":           true,
	"cookie":              true,
	"proxy-authorization": true,
	"x-goog-api-key":      true,
}

func copyHeadersForAnthropic(src http.Header) http.Header {
	dst := make(http.Header, len(src))
	connectionDrop := connectionTokens(src)
	for k, vals := range src {
		lower := strings.ToLower(k)
		if hopByHopHeaders[lower] || connectionDrop[lower] || lower == "host" || lower == "content-length" {
			continue
		}
		copied := make([]string, len(vals))
		copy(copied, vals)
		dst[k] = copied
	}
	return dst
}

// copyHeadersForNeoRouter strips every Anthropic / client credential header and
// attaches only the configured NeoRouter router key.
func copyHeadersForNeoRouter(src http.Header, neorouterKey string) http.Header {
	dst := make(http.Header, len(src)+2)
	connectionDrop := connectionTokens(src)
	for k, vals := range src {
		lower := strings.ToLower(k)
		if hopByHopHeaders[lower] || connectionDrop[lower] || sensitiveClientAuthHeaders[lower] {
			continue
		}
		if lower == "host" || lower == "content-length" || lower == "accept-encoding" {
			continue
		}
		if lower == "anthropic-beta" {
			if filtered := stripOAuthBetaTokens(vals); len(filtered) > 0 {
				dst.Set("Anthropic-Beta", strings.Join(filtered, ","))
			}
			continue
		}
		copied := make([]string, len(vals))
		copy(copied, vals)
		dst[k] = copied
	}
	dst.Set("Authorization", "Bearer "+neorouterKey)
	if dst.Get("Anthropic-Version") == "" {
		dst.Set("Anthropic-Version", anthropicAPIVersion)
	}
	return dst
}

func stripOAuthBetaTokens(vals []string) []string {
	var kept []string
	for _, raw := range vals {
		for _, token := range strings.Split(raw, ",") {
			trimmed := strings.TrimSpace(token)
			if trimmed == "" || strings.HasPrefix(strings.ToLower(trimmed), "oauth-") {
				continue
			}
			kept = append(kept, trimmed)
		}
	}
	return kept
}

func copyResponseHeaders(dst, src http.Header) {
	connectionDrop := connectionTokens(src)
	for k, vals := range src {
		lower := strings.ToLower(k)
		if hopByHopHeaders[lower] || connectionDrop[lower] {
			continue
		}
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}

func connectionTokens(h http.Header) map[string]bool {
	out := map[string]bool{}
	for _, raw := range h.Values("Connection") {
		for _, part := range strings.Split(raw, ",") {
			if token := strings.ToLower(strings.TrimSpace(part)); token != "" {
				out[token] = true
			}
		}
	}
	return out
}

func hasClientCredentials(h http.Header) bool {
	for k, vals := range h {
		lower := strings.ToLower(k)
		if (lower == "authorization" || lower == "x-api-key") && len(vals) > 0 && strings.TrimSpace(vals[0]) != "" {
			return true
		}
	}
	return false
}

func isBrowserRequest(r *http.Request) bool {
	if strings.TrimSpace(r.Header.Get("Origin")) != "" {
		return true
	}
	for k := range r.Header {
		if strings.HasPrefix(strings.ToLower(k), "sec-fetch-") {
			return true
		}
	}
	return false
}

func remoteIsLoopback(remoteAddr string) bool {
	trimmed := strings.TrimSpace(remoteAddr)
	if trimmed == "" {
		return true
	}
	host, _, err := net.SplitHostPort(trimmed)
	if err != nil {
		host = trimmed
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

func flushCopy(w http.ResponseWriter, src io.Reader) {
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err != nil {
			return
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeAnthropicError(w http.ResponseWriter, status int, errType, message string) {
	writeJSON(w, status, map[string]any{
		"type": "error",
		"error": map[string]any{
			"type":    errType,
			"message": message,
		},
	})
}
