package mail

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// APIRoutes registers the mail endpoints router keys use under /v1/mail.
func (s *Service) APIRoutes(mux *http.ServeMux) {
	const base = "/v1/mail/mailboxes"
	mux.Handle("GET "+base, s.keyed(s.apiMailboxes))
	mux.Handle("GET "+base+"/{id}/folders", s.keyed(s.apiFolders))
	mux.Handle("GET "+base+"/{id}/messages", s.keyed(s.apiSearch))
	mux.Handle("GET "+base+"/{id}/messages/{mid}", s.keyed(s.apiRead))
	mux.Handle("GET "+base+"/{id}/messages/{mid}/attachments/{index}", s.keyed(s.apiAttachment))
	mux.Handle("POST "+base+"/{id}/send", s.keyed(s.apiSend))
	mux.Handle("POST "+base+"/{id}/messages/{mid}/reply", s.keyed(s.apiReply))
	mux.Handle("PATCH "+base+"/{id}/messages/{mid}", s.keyed(s.apiUpdate))
	mux.Handle("POST "+base+"/{id}/drafts", s.keyed(s.apiDraft))
	mux.Handle("DELETE "+base+"/{id}/messages/{mid}", s.keyed(s.apiDelete))
	mux.Handle("/v1/mcp", s.keyedHandler(s.mcpHandler()))
}

// keyCall is one /v1 mail request with its key.
type keyCall struct {
	w      http.ResponseWriter
	r      *http.Request
	caller Caller
}

// keyed wraps a /v1 handler with the router key check, the key's rate limit
// and the gateway error shape.
func (s *Service) keyed(handler func(*keyCall) error) http.Handler {
	return s.keyedHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		row, _ := s.KeyAuth.Key(r)
		if err := handler(&keyCall{w: w, r: r, caller: CallerOf(row)}); err != nil {
			writeAPIError(w, s, r, err)
		}
	}))
}

// keyedHandler requires a router key and counts the call against its
// requests-per-minute limit.
func (s *Service) keyedHandler(next http.Handler) http.Handler {
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.KeyAuth == nil {
			writeAPIError(w, s, r, errInvalidKey)
			return
		}
		row, ok := s.KeyAuth.Key(r)
		if !ok || row == nil {
			writeAPIError(w, s, r, errInvalidKey)
			return
		}
		if !s.active(r.Context(), row.UserID) {
			writeAPIError(w, s, r, errMailOff)
			return
		}
		if s.ConsumeRPM != nil {
			if result := s.ConsumeRPM(row, time.Now()); !result.Allowed {
				err := httpserver.New(http.StatusTooManyRequests, "KEY_RATE_LIMITED", "This router key exceeded its requests-per-minute limit.",
					map[string]any{"retryAfterSeconds": result.RetryAfterSeconds})
				err.RetryAfter = result.RetryAfterSeconds
				writeAPIError(w, s, r, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
	if s.KeyAuth == nil {
		return serve
	}
	return s.KeyAuth.Require(serve)
}

var errInvalidKey = httpserver.New(http.StatusUnauthorized, "INVALID_API_KEY", "A valid NeoRouter key (nrt_…) is required.")

// writeAPIError answers a failed /v1 mail call in the OpenAI error shape.
func writeAPIError(w http.ResponseWriter, s *Service, r *http.Request, err error) {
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
	} else if s != nil {
		s.Log.Error("mail: request failed", "path", r.URL.Path, "error", err)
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

func (c *keyCall) json(status int, value any) error {
	httpx.WriteJSON(c.w, status, value)
	return nil
}

// readBody decodes a JSON body; a written failure is reported as handled.
func (s *Service) readBody(c *keyCall, dst any) bool {
	return httpserver.ReadJSON(c.w, c.r, dst, s.maxBody()) == nil
}

func (s *Service) apiMailboxes(c *keyCall) error {
	list, err := s.Mailboxes(c.r.Context(), c.caller)
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, map[string]any{"mailboxes": list})
}

func (s *Service) apiFolders(c *keyCall) error {
	folders, err := s.Folders(c.r.Context(), c.caller, c.r.PathValue("id"))
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, map[string]any{"folders": folders})
}

// parseDay reads a date as YYYY-MM-DD or an RFC 3339 instant.
func parseDay(field, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}
	return time.Time{}, badRequest("INVALID_DATE", fmt.Sprintf("%s must be a date like 2026-01-31.", field))
}

func parseBool(value string) bool {
	switch strings.ToLower(value) {
	case "1", "true", "yes":
		return true
	}
	return false
}

func (s *Service) apiSearch(c *keyCall) error {
	query := c.r.URL.Query()
	q := SearchQuery{
		Folder: query.Get("folder"), Text: query.Get("q"), From: query.Get("from"), To: query.Get("to"),
		Subject: query.Get("subject"), Unread: parseBool(query.Get("unread")), Flagged: parseBool(query.Get("flagged")),
		Cursor: query.Get("cursor"),
	}
	var err error
	if q.Since, err = parseDay("since", query.Get("since")); err != nil {
		return err
	}
	if q.Before, err = parseDay("before", query.Get("before")); err != nil {
		return err
	}
	if limit := query.Get("limit"); limit != "" {
		if q.Limit, err = strconv.Atoi(limit); err != nil || q.Limit < 1 {
			return badRequest("INVALID_LIMIT", "limit must be a number from 1 to 100.")
		}
	}
	result, err := s.Search(c.r.Context(), c.caller, c.r.PathValue("id"), q)
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, result)
}

func (s *Service) apiRead(c *keyCall) error {
	msg, err := s.Read(c.r.Context(), c.caller, c.r.PathValue("id"), c.r.PathValue("mid"))
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, msg)
}

// apiAttachment serves an attachment as a download. Whatever type the sender
// claimed, it never renders on this origin.
func (s *Service) apiAttachment(c *keyCall) error {
	index, err := strconv.Atoi(c.r.PathValue("index"))
	if err != nil || index < 0 {
		return httpserver.New(http.StatusNotFound, "ATTACHMENT_NOT_FOUND", "This attachment does not exist.")
	}
	info, content, err := s.Attachment(c.r.Context(), c.caller, c.r.PathValue("id"), c.r.PathValue("mid"), index)
	if err != nil {
		return err
	}
	header := c.w.Header()
	contentType := info.ContentType
	if _, _, err := mime.ParseMediaType(contentType); err != nil {
		contentType = "application/octet-stream"
	}
	header.Set("Content-Type", contentType)
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": info.Filename}))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "sandbox")
	header.Set("Content-Length", strconv.Itoa(len(content)))
	c.w.WriteHeader(http.StatusOK)
	_, _ = c.w.Write(content)
	return nil
}

func (s *Service) apiSend(c *keyCall) error {
	var out Outgoing
	if !s.readBody(c, &out) {
		return nil
	}
	result, err := s.Send(c.r.Context(), c.caller, c.r.PathValue("id"), out)
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, result)
}

func (s *Service) apiReply(c *keyCall) error {
	var in ReplyInput
	if !s.readBody(c, &in) {
		return nil
	}
	result, err := s.Reply(c.r.Context(), c.caller, c.r.PathValue("id"), c.r.PathValue("mid"), in)
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, result)
}

func (s *Service) apiUpdate(c *keyCall) error {
	var in UpdateInput
	if !s.readBody(c, &in) {
		return nil
	}
	result, err := s.UpdateMessage(c.r.Context(), c.caller, c.r.PathValue("id"), c.r.PathValue("mid"), in)
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, result)
}

func (s *Service) apiDraft(c *keyCall) error {
	var out Outgoing
	if !s.readBody(c, &out) {
		return nil
	}
	result, err := s.SaveDraft(c.r.Context(), c.caller, c.r.PathValue("id"), out)
	if err != nil {
		return err
	}
	return c.json(http.StatusCreated, result)
}

func (s *Service) apiDelete(c *keyCall) error {
	result, err := s.DeleteMessage(c.r.Context(), c.caller, c.r.PathValue("id"), c.r.PathValue("mid"),
		parseBool(c.r.URL.Query().Get("permanent")))
	if err != nil {
		return err
	}
	return c.json(http.StatusOK, result)
}
