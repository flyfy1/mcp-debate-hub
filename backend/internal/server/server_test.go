package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/flyfy1/mcp-debate-hub/backend/internal/hub"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearerTransport struct {
	token string
	host  string
}

func (b bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", "Bearer "+b.token)
	clone.Host = b.host
	return http.DefaultTransport.RoundTrip(clone)
}

func TestRemoteMCPTools(t *testing.T) {
	store, err := hub.NewStore(filepath.Join(t.TempDir(), "mcp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	created, err := store.CreateDebate(hub.CreateDebateInput{Title: "MCP smoke", Goal: "prove remote tools"})
	if err != nil {
		t.Fatal(err)
	}
	actor, err := store.Authenticate(created.Invites[0].Token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Join(actor, "Codex", "technical reviewer"); err != nil {
		t.Fatal(err)
	}

	httpServer := httptest.NewServer(New(store, nil, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer httpServer.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "integration-test", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   httpServer.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearerTransport{token: created.Invites[0].Token, host: "debate-api.integ.life"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Tools) != 7 {
		t.Fatalf("tools=%d", len(listed.Tools))
	}
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "send_message", Arguments: map[string]any{
		"body": "MCP message", "speech_act": "claim", "idempotency_key": "mcp-test-1",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("tool error: %#v", result.Content)
	}
	events, _, err := store.ReadInbox(actor, 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if got := events[len(events)-1].Payload["body"]; got != "MCP message" {
		t.Fatalf("message=%v", got)
	}
}
