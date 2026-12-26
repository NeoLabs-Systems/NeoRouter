package sandbox

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
)

// APIRoutes registers the /v1/sandboxes endpoints router keys use.
func (s *Service) APIRoutes(mux *http.ServeMux) {
	mux.Handle("POST /v1/sandboxes", s.keyed(s.apiStart))
	mux.Handle("GET /v1/sandboxes", s.keyed(s.apiList))
	mux.Handle("GET /v1/sandboxes/{id}", s.keyed(s.apiGet))
	mux.Handle("POST /v1/sandboxes/{id}/exec", s.keyed(s.apiExec))
	mux.Handle("GET /v1/sandboxes/{id}/files/{path...}", s.keyed(s.apiReadFile))
	mux.Handle("PUT /v1/sandboxes/{id}/files/{path...}", s.keyed(s.apiWriteFile))
	mux.Handle("DELETE /v1/sandboxes/{id}", s.keyed(s.apiStop))
}

type keyCall struct {
	w   http.ResponseWriter
	r   *http.Request
	key *routerkeys.Row
}

var errInvalidKey = httpserver.New(http.StatusUnauthorized, "INVALID_API_KEY", "A valid NeoRouter key (nrt_…) is required.")

func (s *Service) keyed(handler func(*keyCall) error) http.Handler {
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.keyAuth == nil {
			s.writeAPIError(w, r, errInvalidKey)
			return
		}
		row, ok := s.keyAuth.Key(r)
		if !ok || row == nil {
			s.writeAPIError(w, r, errInvalidKey)
			return
		}
		if s.consumeRPM != nil {
			if result := s.consumeRPM(row, s.now()); !result.Allowed {
				err := httpserver.New(http.StatusTooManyRequests, "KEY_RATE_LIMITED",
					"This router key exceeded its requests-per-minute limit.",
					map[string]any{"retryAfterSeconds": result.RetryAfterSeconds})
				err.RetryAfter = result.RetryAfterSeconds
				s.writeAPIError(w, r, err)
				return
			}
		}
		if !s.active(r.Context(), row.UserID) {
			s.writeAPIError(w, r, errSandboxOff)
			return
		}
		if !row.AllowSandboxes() {
			s.writeAPIError(w, r, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes."))
			return
		}
		if err := handler(&keyCall{w: w, r: r, key: row}); err != nil {
			s.writeAPIError(w, r, err)
		}
	})
	if s.keyAuth == nil {
		return serve
	}
	return s.keyAuth.Require(serve)
}

func (s *Service) writeAPIError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", "An internal error occurred."
	var details any
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		if he.Status != 0 {
			status = he.Status
		}
		if he.Code != "" {
			code = he.Code
		}
		message, details = he.Message, he.Details
		if he.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(he.RetryAfter))
		}
	} else {
		s.log.Error("sandbox: request failed", "path", r.URL.Path, "error", err)
	}
	kind := "invalid_request_error"
	switch {
	case status == http.StatusUnauthorized:
		kind = "authentication_error"
	case status == http.StatusForbidden:
		kind = "permission_error"
	case status == http.StatusNotFound:
		kind = "not_found_error"
	case status == http.StatusTooManyRequests:
		kind = "rate_limit_error"
	case status >= 500:
		kind = "api_error"
	}
	body := map[string]any{"message": message, "type": kind, "code": code}
	if details != nil {
		body["details"] = details
	}
	httpx.WriteJSON(w, status, map[string]any{"error": body})
}

func (s *Service) apiStart(c *keyCall) error {
	var in StartInput
	if c.r.ContentLength != 0 {
		if err := httpserver.ReadJSON(c.w, c.r, &in, httpserver.DefaultJSONBodyLimit); err != nil {
			return nil
		}
	}
	result, err := s.Start(c.r.Context(), c.key, httpserver.RequestIDFrom(c.r.Context()), in)
	if err != nil {
		return err
	}
	if len(result.Trail) > 0 {
		if encoded, err := json.Marshal(result.Trail); err == nil {
			c.w.Header().Set("X-NeoRouter-Trail", string(encoded))
		}
	}
	httpx.WriteJSON(c.w, http.StatusCreated, result.Sandbox)
	return nil
}

func (s *Service) apiList(c *keyCall) error {
	includeStopped := strings.EqualFold(c.r.URL.Query().Get("status"), "all")
	items, err := s.ListForKey(c.r.Context(), c.key, includeStopped)
	if err != nil {
		return err
	}
	httpx.WriteJSON(c.w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   items,
	})
	return nil
}

func (s *Service) apiGet(c *keyCall) error {
	view, err := s.GetForKey(c.r.Context(), c.key, c.r.PathValue("id"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(c.w, http.StatusOK, view)
	return nil
}

type execBody struct {
	Command        string            `json:"command"`
	Cwd            string            `json:"cwd,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
}

func (s *Service) apiExec(c *keyCall) error {
	var in execBody
	if err := httpserver.ReadJSON(c.w, c.r, &in, httpserver.DefaultJSONBodyLimit); err != nil {
		return nil
	}
	timeout := DefaultExecTimeout
	if in.TimeoutSeconds > 0 {
		timeout = time.Duration(in.TimeoutSeconds) * time.Second
	}
	res, err := s.Exec(c.r.Context(), c.key, c.r.PathValue("id"), providers.SandboxExecRequest{
		Command: in.Command,
		Cwd:     in.Cwd,
		Env:     in.Env,
		Timeout: timeout,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(c.w, http.StatusOK, map[string]any{
		"exit_code":   res.ExitCode,
		"stdout":      res.Stdout,
		"stderr":      res.Stderr,
		"duration_ms": res.DurationMS,
		"timed_out":   res.TimedOut,
	})
	return nil
}

func (s *Service) apiReadFile(c *keyCall) error {
	filePath := c.r.PathValue("path")
	data, err := s.ReadFile(c.r.Context(), c.key, c.r.PathValue("id"), filePath)
	if err != nil {
		return err
	}
	if strings.EqualFold(c.r.URL.Query().Get("format"), "json") || strings.Contains(c.r.Header.Get("Accept"), "application/json") {
		httpx.WriteJSON(c.w, http.StatusOK, map[string]any{
			"path":     filePath,
			"encoding": "base64",
			"content":  base64.StdEncoding.EncodeToString(data),
			"size":     len(data),
		})
		return nil
	}
	c.w.Header().Set("Content-Type", "application/octet-stream")
	c.w.Header().Set("X-Content-Type-Options", "nosniff")
	c.w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	c.w.WriteHeader(http.StatusOK)
	_, _ = c.w.Write(data)
	return nil
}

type writeFileJSON struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"` // utf8 (default) | base64
}

func (s *Service) apiWriteFile(c *keyCall) error {
	filePath := c.r.PathValue("path")
	var data []byte
	contentType := strings.ToLower(c.r.Header.Get("Content-Type"))
	if strings.HasPrefix(contentType, "application/json") {
		var body writeFileJSON
		if err := httpserver.ReadJSON(c.w, c.r, &body, MaxFileBytes+1<<20); err != nil {
			return nil
		}
		if strings.EqualFold(body.Encoding, "base64") {
			decoded, err := base64.StdEncoding.DecodeString(body.Content)
			if err != nil {
				return httpserver.New(http.StatusBadRequest, "INVALID_BASE64", "content is not valid base64.")
			}
			data = decoded
		} else {
			data = []byte(body.Content)
		}
	} else {
		limited := io.LimitReader(c.r.Body, MaxFileBytes+1)
		raw, err := io.ReadAll(limited)
		if err != nil {
			return httpserver.New(http.StatusBadRequest, "READ_BODY_FAILED", "Could not read file body.")
		}
		if len(raw) > MaxFileBytes {
			return httpserver.New(http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "The file exceeds the 10 MB transfer limit.")
		}
		data = raw
	}
	if err := s.WriteFile(c.r.Context(), c.key, c.r.PathValue("id"), filePath, data); err != nil {
		return err
	}
	httpx.WriteJSON(c.w, http.StatusOK, map[string]any{
		"path": filePath,
		"size": len(data),
	})
	return nil
}

func (s *Service) apiStop(c *keyCall) error {
	view, err := s.StopForKey(c.r.Context(), c.key, c.r.PathValue("id"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(c.w, http.StatusOK, view)
	return nil
}
