package providers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
)

// fakeCopilotGitHub answers the Copilot sign-in's GitHub calls by URL.
type fakeCopilotGitHub struct {
	startFails bool
	poll       string
	exchange   *copilot.Response
}

func (f *fakeCopilotGitHub) Request(_ context.Context, rawURL string, _ copilot.Request) (*copilot.Response, error) {
	answer := func(status int, body string) *copilot.Response {
		return &copilot.Response{Status: status, Headers: http.Header{}, Body: []byte(body)}
	}
	switch {
	case strings.Contains(rawURL, "/login/device/code"):
		if f.startFails {
			return nil, errors.New("connection refused")
		}
		return answer(200, `{"device_code":"dc-1","user_code":"GH-1","verification_uri":"https://github.com/login/device","interval":5,"expires_in":900}`), nil
	case strings.Contains(rawURL, "/login/oauth/access_token"):
		return answer(200, f.poll), nil
	default:
		return f.exchange, nil
	}
}

func copilotHarness(t *testing.T, github *fakeCopilotGitHub) *routeHarness {
	return newRouteHarness(t, func(service *Service) {
		service.Copilot = copilot.New(github, func(string) string { return "" })
	})
}

// copilotPollOnce starts a Copilot sign-in and polls it once.
func copilotPollOnce(t *testing.T, harness *routeHarness) *httptest.ResponseRecorder {
	t.Helper()
	start := harness.do(t, http.MethodPost, "/api/v1/providers/copilot/login", "admin", nil)
	if start.Code != http.StatusOK {
		t.Fatalf("start = %d %s", start.Code, start.Body.String())
	}
	return harness.do(t, http.MethodPost, "/api/v1/providers/copilot/login/dc-1", "admin", nil)
}

func TestRoutesCopilotSignInErrorsAreWorded(t *testing.T) {
	noPlan := &copilot.Response{Status: 403, Headers: http.Header{}, Body: []byte(`{"message":"Resource not accessible by integration"}`)}
	limited := &copilot.Response{Status: 403, Headers: http.Header{"X-Ratelimit-Remaining": {"0"}}}
	cases := []struct {
		name    string
		github  *fakeCopilotGitHub
		status  int
		message string
	}{
		{"declined", &fakeCopilotGitHub{poll: `{"error":"access_denied"}`}, http.StatusBadRequest, "declined"},
		{"no plan", &fakeCopilotGitHub{poll: `{"access_token":"gh-1"}`, exchange: noPlan}, http.StatusBadRequest, "no active Copilot plan"},
		{"rate limited", &fakeCopilotGitHub{poll: `{"access_token":"gh-1"}`, exchange: limited}, http.StatusTooManyRequests, "limiting requests"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			harness := copilotHarness(t, testCase.github)
			response := copilotPollOnce(t, harness)
			if response.Code != testCase.status || errorOf(t, response) != "COPILOT_SIGN_IN_FAILED" {
				t.Fatalf("poll = %d %s", response.Code, response.Body.String())
			}
			message, _ := decodeBody(t, response)["error"].(map[string]any)["message"].(string)
			if !strings.Contains(message, testCase.message) {
				t.Fatalf("message = %q, want %q", message, testCase.message)
			}
			if gone := harness.do(t, http.MethodPost, "/api/v1/providers/copilot/login/dc-1", "admin", nil); gone.Code != http.StatusNotFound {
				t.Fatalf("a failed sign-in is gone: %d", gone.Code)
			}
		})
	}
}

func TestRoutesCopilotStartFailureIsABadGateway(t *testing.T) {
	harness := copilotHarness(t, &fakeCopilotGitHub{startFails: true})
	start := harness.do(t, http.MethodPost, "/api/v1/providers/copilot/login", "admin", nil)
	if start.Code != http.StatusBadGateway || errorOf(t, start) != "COPILOT_SIGN_IN_FAILED" {
		t.Fatalf("start = %d %s", start.Code, start.Body.String())
	}
	if strings.Contains(start.Body.String(), "connection refused") {
		t.Fatalf("the transport error leaked: %s", start.Body.String())
	}
}

func TestRoutesCopilotSlowDownSharesTheInterval(t *testing.T) {
	harness := copilotHarness(t, &fakeCopilotGitHub{poll: `{"error":"slow_down"}`})
	first := decodeBody(t, copilotPollOnce(t, harness))
	if first["status"] != "pending" || first["interval"] != float64(10) {
		t.Fatalf("first poll = %v", first)
	}
}
