package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/flyfy1/mcp-debate-hub/backend/internal/hub"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	store   *hub.Store
	origins map[string]bool
	logger  *slog.Logger
}

type actorKey struct{}

func New(store *hub.Store, origins []string, logger *slog.Logger) http.Handler {
	s := &Server{store: store, origins: map[string]bool{}, logger: logger}
	for _, origin := range origins {
		if v := strings.TrimSpace(origin); v != "" {
			s.origins[v] = true
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/debates", s.createDebate)
	mux.HandleFunc("POST /api/debates/{debate}/join", s.withActor(s.join))
	mux.HandleFunc("GET /api/debates/{debate}", s.withActor(s.snapshot))
	mux.HandleFunc("GET /api/debates/{debate}/events", s.withActor(s.events))
	mux.HandleFunc("POST /api/debates/{debate}/messages", s.withActor(s.sendMessage))
	mux.HandleFunc("POST /api/debates/{debate}/proposals", s.withActor(s.createProposal))
	mux.HandleFunc("POST /api/debates/{debate}/proposals/{proposal}/votes", s.withActor(s.voteProposal))
	mux.HandleFunc("POST /api/debates/{debate}/status", s.withActor(s.setStatus))
	mux.HandleFunc("GET /api/debates/{debate}/report.md", s.withActor(s.report))
	mcpHandler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		actor, ok := r.Context().Value(actorKey{}).(hub.Participant)
		if !ok {
			return nil
		}
		return s.mcpServer(actor)
	}, &mcp.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true, SessionTimeout: 30 * time.Minute,
		DisableLocalhostProtection: true, // Caddy is the trusted localhost proxy; outer middleware enforces Origin and Bearer auth.
	})
	mux.Handle("/mcp", s.withActorHandler(mcpHandler))
	return s.logging(s.cors(mux))
}

func (s *Server) createDebate(w http.ResponseWriter, r *http.Request) {
	var in hub.CreateDebateInput
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.store.CreateDebate(in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusCreated, out)
}
func (s *Server) join(w http.ResponseWriter, r *http.Request, actor hub.Participant) {
	var in struct {
		DisplayName string `json:"display_name"`
		Role        string `json:"role"`
	}
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.store.Join(actor, in.DisplayName, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, out)
}
func (s *Server) snapshot(w http.ResponseWriter, _ *http.Request, actor hub.Participant) {
	out, err := s.store.Snapshot(actor)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, out)
}
func (s *Server) events(w http.ResponseWriter, r *http.Request, actor hub.Participant) {
	var after int64
	var limit int = 50
	fmt.Sscan(r.URL.Query().Get("after"), &after)
	fmt.Sscan(r.URL.Query().Get("limit"), &limit)
	events, next, err := s.store.ReadInbox(actor, after, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, map[string]any{"events": events, "next_sequence": next})
}
func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request, actor hub.Participant) {
	var in hub.MessageInput
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.store.SendMessage(actor, in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusCreated, out)
}
func (s *Server) createProposal(w http.ResponseWriter, r *http.Request, actor hub.Participant) {
	var in hub.CreateProposalInput
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.store.CreateProposal(actor, in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusCreated, out)
}
func (s *Server) voteProposal(w http.ResponseWriter, r *http.Request, actor hub.Participant) {
	var in hub.VoteInput
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	if in.ProposalID == "" {
		in.ProposalID = r.PathValue("proposal")
	}
	out, err := s.store.VoteProposal(actor, in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, out)
}
func (s *Server) setStatus(w http.ResponseWriter, r *http.Request, actor hub.Participant) {
	var in struct {
		Status         string `json:"status"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.store.SetStatus(actor, in.Status, in.IdempotencyKey)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, out)
}
func (s *Server) report(w http.ResponseWriter, _ *http.Request, actor hub.Participant) {
	out, err := s.store.Report(actor)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=debate-report.md")
	_, _ = w.Write([]byte(out))
}

func (s *Server) withActor(next func(http.ResponseWriter, *http.Request, hub.Participant)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := s.authorize(w, r)
		if !ok {
			return
		}
		if id := r.PathValue("debate"); id != "" && id != actor.DebateID {
			writeError(w, hub.ErrUnauthorized)
			return
		}
		next(w, r, actor)
	}
}
func (s *Server) withActorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := s.authorize(w, r)
		if !ok {
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), actorKey{}, actor)))
	})
}
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) (hub.Participant, bool) {
	raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	actor, err := s.store.Authenticate(raw)
	if err != nil {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeError(w, hub.ErrUnauthorized)
		return hub.Participant{}, false
	}
	return actor, true
}

type readInboxInput struct {
	AfterSequence int64 `json:"after_sequence,omitempty" jsonschema:"Last processed event sequence; use 0 initially."`
	Limit         int   `json:"limit,omitempty" jsonschema:"Maximum 1-100 events."`
}
type readInboxOutput struct {
	Events       []hub.Event `json:"events"`
	NextSequence int64       `json:"next_sequence"`
}
type debateInput struct {
	DebateID string `json:"debate_id,omitempty" jsonschema:"Optional debate id. The participant token is already scoped to one debate."`
}
type statusInput struct {
	Status         string `json:"status" jsonschema:"active, paused, or ended."`
	IdempotencyKey string `json:"idempotency_key" jsonschema:"Unique key for this write."`
}
type consensusOutput struct {
	Reached  bool          `json:"reached"`
	Proposal *hub.Proposal `json:"proposal,omitempty"`
	Status   string        `json:"debate_status"`
}

func (s *Server) mcpServer(actor hub.Participant) *mcp.Server {
	instructions := "You represent exactly one participant in a shared two-party debate. Start with get_debate, then call read_inbox with your last processed sequence. Only explicit public messages, proposals, votes, and status changes are stored. Never publish private context, secrets, hidden reasoning, or another participant's claimed position. Use a unique idempotency_key for every write. Consensus exists only when both participants accept the same proposal version."
	server := mcp.NewServer(&mcp.Implementation{Name: "mcp-debate-hub", Version: "0.1.0"}, &mcp.ServerOptions{Instructions: instructions})
	mcp.AddTool(server, &mcp.Tool{Name: "get_debate", Description: "Read the debate brief, participants, public event log, proposals, votes, and consensus."}, func(_ context.Context, _ *mcp.CallToolRequest, in debateInput) (*mcp.CallToolResult, hub.Snapshot, error) {
		if in.DebateID != "" && in.DebateID != actor.DebateID {
			return nil, hub.Snapshot{}, hub.ErrUnauthorized
		}
		out, err := s.store.Snapshot(actor)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "read_inbox", Description: "Read ordered public events after a sequence cursor. Save next_sequence locally for the next call."}, func(_ context.Context, _ *mcp.CallToolRequest, in readInboxInput) (*mcp.CallToolResult, readInboxOutput, error) {
		events, next, err := s.store.ReadInbox(actor, in.AfterSequence, in.Limit)
		return nil, readInboxOutput{events, next}, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "send_message", Description: "Publish one reviewed public message to the shared audit log."}, func(_ context.Context, _ *mcp.CallToolRequest, in hub.MessageInput) (*mcp.CallToolResult, hub.Event, error) {
		out, err := s.store.SendMessage(actor, in)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "create_proposal", Description: "Create a versioned public proposal with concrete terms for both participants to vote on."}, func(_ context.Context, _ *mcp.CallToolRequest, in hub.CreateProposalInput) (*mcp.CallToolResult, hub.Proposal, error) {
		out, err := s.store.CreateProposal(actor, in)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "vote_proposal", Description: "Vote accept, reject, or conditional_accept on the exact current proposal version."}, func(_ context.Context, _ *mcp.CallToolRequest, in hub.VoteInput) (*mcp.CallToolResult, hub.Proposal, error) {
		out, err := s.store.VoteProposal(actor, in)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "get_consensus", Description: "Read the deterministic consensus state. Models cannot declare consensus themselves."}, func(_ context.Context, _ *mcp.CallToolRequest, _ debateInput) (*mcp.CallToolResult, consensusOutput, error) {
		snap, err := s.store.Snapshot(actor)
		return nil, consensusOutput{Reached: snap.Consensus != nil, Proposal: snap.Consensus, Status: snap.Debate.Status}, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "set_debate_status", Description: "Pause, resume, or end the debate and append the action to the audit log."}, func(_ context.Context, _ *mcp.CallToolRequest, in statusInput) (*mcp.CallToolResult, hub.Debate, error) {
		out, err := s.store.SetStatus(actor, in.Status, in.IdempotencyKey)
		return nil, out, err
	})
	return server
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !s.origins[origin] {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
	})
}

func decode(r *http.Request, out any) error {
	defer r.Body.Close()
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return fmt.Errorf("%w: %v", hub.ErrInvalid, err)
	}
	return nil
}
func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, hub.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, hub.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, hub.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, hub.ErrClosed):
		status = http.StatusConflict
	}
	jsonResponse(w, status, map[string]string{"error": err.Error()})
}
