package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeAuth struct {
	row *routerkeys.Row
}

func (f fakeAuth) Require(next http.Handler) http.Handler { return next }
func (f fakeAuth) Key(*http.Request) (*routerkeys.Row, bool) {
	return f.row, f.row != nil
}

func TestSharedMCPAggregatesToolProvidersPerKey(t *testing.T) {
	svc := New(nil)
	auth := &fakeAuth{row: &routerkeys.Row{ID: "k1", UserID: "u1", Name: "alpha"}}
	svc.KeyAuth = auth

	svc.Register(ProviderFunc{
		ProviderName: "alpha",
		Fn: func(server *sdk.Server, key *routerkeys.Row) (string, int) {
			if key.Name != "alpha" && key.Name != "both" {
				return "", 0
			}
			sdk.AddTool(server, &sdk.Tool{Name: "alpha_ping", Description: "Ping alpha."},
				func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, any, error) {
					return nil, map[string]any{"ok": "alpha"}, nil
				})
			return "Alpha tools enabled.", 1
		},
	})
	svc.Register(ProviderFunc{
		ProviderName: "beta",
		Fn: func(server *sdk.Server, key *routerkeys.Row) (string, int) {
			if key.Name != "beta" && key.Name != "both" {
				return "", 0
			}
			sdk.AddTool(server, &sdk.Tool{Name: "beta_ping", Description: "Ping beta."},
				func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, any, error) {
					return nil, map[string]any{"ok": "beta"}, nil
				})
			return "Beta tools enabled.", 1
		},
	})

	mux := http.NewServeMux()
	svc.Routes(mux)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	listTools := func(keyName string) []string {
		t.Helper()
		auth.row = &routerkeys.Row{ID: "k-" + keyName, UserID: "u1", Name: keyName}
		client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
		session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: ts.URL + "/v1/mcp"}, nil)
		if err != nil {
			t.Fatalf("connect (%s): %v", keyName, err)
		}
		defer session.Close()
		res, err := session.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatalf("list (%s): %v", keyName, err)
		}
		var names []string
		for _, tool := range res.Tools {
			names = append(names, tool.Name)
		}
		sort.Strings(names)
		return names
	}

	if got := strings.Join(listTools("alpha"), ","); got != "alpha_ping" {
		t.Fatalf("alpha tools = %q", got)
	}
	if got := strings.Join(listTools("beta"), ","); got != "beta_ping" {
		t.Fatalf("beta tools = %q", got)
	}
	if got := strings.Join(listTools("both"), ","); got != "alpha_ping,beta_ping" {
		t.Fatalf("both tools = %q", got)
	}
	if got := strings.Join(listTools("none"), ","); got != "" {
		t.Fatalf("none tools = %q", got)
	}
}
