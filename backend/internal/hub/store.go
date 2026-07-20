package hub

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalid      = errors.New("invalid input")
	ErrClosed       = errors.New("debate is not active")
)

type Debate struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Background    string    `json:"background"`
	Goal          string    `json:"goal"`
	Status        string    `json:"status"`
	MaxRounds     int       `json:"max_rounds"`
	ConsensusRule string    `json:"consensus_rule"`
	CreatedAt     time.Time `json:"created_at"`
}

type Participant struct {
	ID          string     `json:"id"`
	DebateID    string     `json:"debate_id"`
	DisplayName string     `json:"display_name"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	TokenHash   string     `json:"-"`
	JoinedAt    *time.Time `json:"joined_at,omitempty"`
}

type Event struct {
	ID             string         `json:"id"`
	DebateID       string         `json:"debate_id"`
	Sequence       int64          `json:"sequence"`
	Type           string         `json:"type"`
	ActorID        string         `json:"actor_id,omitempty"`
	Payload        map[string]any `json:"payload"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
}

type Proposal struct {
	ID        string    `json:"id"`
	DebateID  string    `json:"debate_id"`
	Title     string    `json:"title"`
	Version   int       `json:"version"`
	Terms     []string  `json:"terms"`
	Rationale string    `json:"rationale,omitempty"`
	Status    string    `json:"status"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type Vote struct {
	ProposalID    string    `json:"proposal_id"`
	Version       int       `json:"version"`
	ParticipantID string    `json:"participant_id"`
	Decision      string    `json:"decision"`
	Conditions    []string  `json:"conditions,omitempty"`
	Comment       string    `json:"comment,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateDebateInput struct {
	Title      string `json:"title"`
	Background string `json:"background"`
	Goal       string `json:"goal"`
	MaxRounds  int    `json:"max_rounds"`
}

type Invite struct {
	ParticipantID string `json:"participant_id"`
	Label         string `json:"label"`
	Token         string `json:"token"`
}
type CreateDebateResult struct {
	Debate  Debate   `json:"debate"`
	Invites []Invite `json:"invites"`
}

type Snapshot struct {
	Debate             Debate        `json:"debate"`
	CurrentParticipant Participant   `json:"current_participant"`
	Participants       []Participant `json:"participants"`
	Events             []Event       `json:"events"`
	Proposals          []Proposal    `json:"proposals"`
	Votes              []Vote        `json:"votes"`
	Consensus          *Proposal     `json:"consensus,omitempty"`
}

type MessageInput struct {
	Body              string `json:"body" jsonschema:"Public message body. Never include private context or hidden reasoning."`
	SpeechAct         string `json:"speech_act,omitempty" jsonschema:"question, answer, claim, counterargument, clarification, concession, proposal, accept, conditional_accept, reject, or summary."`
	ReplyTo           string `json:"reply_to,omitempty" jsonschema:"Optional event id being answered."`
	RequestedResponse string `json:"requested_response,omitempty" jsonschema:"Optional explicit request to the other participant."`
	IdempotencyKey    string `json:"idempotency_key" jsonschema:"Unique key for this write; reuse it when retrying."`
}

type CreateProposalInput struct {
	Title          string   `json:"title" jsonschema:"Short public proposal title."`
	Terms          []string `json:"terms" jsonschema:"Concrete terms that both participants can vote on."`
	Rationale      string   `json:"rationale,omitempty" jsonschema:"Short public rationale, not hidden reasoning."`
	IdempotencyKey string   `json:"idempotency_key" jsonschema:"Unique key for this write; reuse it when retrying."`
}

type VoteInput struct {
	ProposalID     string   `json:"proposal_id" jsonschema:"Proposal id to vote on."`
	Version        int      `json:"version" jsonschema:"Exact proposal version shown by get_debate."`
	Decision       string   `json:"decision" jsonschema:"accept, reject, or conditional_accept."`
	Conditions     []string `json:"conditions,omitempty" jsonschema:"Required for conditional_accept."`
	Comment        string   `json:"comment,omitempty"`
	IdempotencyKey string   `json:"idempotency_key" jsonschema:"Unique key for this write; reuse it when retrying."`
}

type Store struct{ db *sql.DB }

const schema = `
PRAGMA journal_mode=WAL;
PRAGMA foreign_keys=ON;
CREATE TABLE IF NOT EXISTS debates (
  id TEXT PRIMARY KEY, title TEXT NOT NULL, background TEXT NOT NULL, goal TEXT NOT NULL,
  status TEXT NOT NULL, max_rounds INTEGER NOT NULL, consensus_rule TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS participants (
  id TEXT PRIMARY KEY, debate_id TEXT NOT NULL REFERENCES debates(id), slot INTEGER NOT NULL,
  display_name TEXT NOT NULL, role TEXT NOT NULL, status TEXT NOT NULL, token_hash TEXT NOT NULL UNIQUE,
  joined_at TEXT, UNIQUE(debate_id, slot)
);
CREATE TABLE IF NOT EXISTS events (
  id TEXT PRIMARY KEY, debate_id TEXT NOT NULL REFERENCES debates(id), sequence INTEGER NOT NULL,
  event_type TEXT NOT NULL, actor_id TEXT, payload_json TEXT NOT NULL, idempotency_key TEXT, created_at TEXT NOT NULL,
  UNIQUE(debate_id, sequence)
);
CREATE UNIQUE INDEX IF NOT EXISTS events_idempotency ON events(debate_id, actor_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE TABLE IF NOT EXISTS proposals (
  id TEXT PRIMARY KEY, debate_id TEXT NOT NULL REFERENCES debates(id), title TEXT NOT NULL, version INTEGER NOT NULL,
  terms_json TEXT NOT NULL, rationale TEXT NOT NULL, status TEXT NOT NULL, created_by TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS votes (
  proposal_id TEXT NOT NULL REFERENCES proposals(id), version INTEGER NOT NULL, participant_id TEXT NOT NULL,
  decision TEXT NOT NULL, conditions_json TEXT NOT NULL, comment TEXT NOT NULL, created_at TEXT NOT NULL,
  PRIMARY KEY(proposal_id, version, participant_id)
);
CREATE TABLE IF NOT EXISTS idempotency_results (
  participant_id TEXT NOT NULL, idempotency_key TEXT NOT NULL, result_json TEXT NOT NULL,
  PRIMARY KEY(participant_id, idempotency_key)
);`

func NewStore(path string) (*Store, error) {
	if path == "" {
		path = ":memory:"
	}
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("create data dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// ponytail: one connection serializes event sequence allocation; move to PostgreSQL when multi-instance throughput matters.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) CreateDebate(in CreateDebateInput) (CreateDebateResult, error) {
	in.Title, in.Background, in.Goal = clean(in.Title, 120), clean(in.Background, 4000), clean(in.Goal, 1000)
	if in.Title == "" || in.Goal == "" {
		return CreateDebateResult{}, fmt.Errorf("%w: title and goal are required", ErrInvalid)
	}
	if in.MaxRounds == 0 {
		in.MaxRounds = 8
	}
	if in.MaxRounds < 1 || in.MaxRounds > 50 {
		return CreateDebateResult{}, fmt.Errorf("%w: max_rounds must be 1-50", ErrInvalid)
	}
	dID, _ := randomID("deb", 10)
	p1, _ := randomID("par", 8)
	p2, _ := randomID("par", 8)
	t1, _ := randomToken()
	t2, _ := randomToken()
	now := time.Now().UTC()
	d := Debate{ID: dID, Title: in.Title, Background: in.Background, Goal: in.Goal, Status: "active", MaxRounds: in.MaxRounds, ConsensusRule: "all_participants_accept_same_version", CreatedAt: now}
	result := CreateDebateResult{Debate: d, Invites: []Invite{{p1, "参与者 A", t1}, {p2, "参与者 B", t2}}}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`INSERT INTO debates VALUES(?,?,?,?,?,?,?,?)`, d.ID, d.Title, d.Background, d.Goal, d.Status, d.MaxRounds, d.ConsensusRule, stamp(now)); err != nil {
		return result, err
	}
	if _, err = tx.Exec(`INSERT INTO participants VALUES(?,?,?,?,?,?,?,?)`, p1, d.ID, 1, "参与者 A", "", "invited", hashToken(t1), nil); err != nil {
		return result, err
	}
	if _, err = tx.Exec(`INSERT INTO participants VALUES(?,?,?,?,?,?,?,?)`, p2, d.ID, 2, "参与者 B", "", "invited", hashToken(t2), nil); err != nil {
		return result, err
	}
	if _, err = appendEvent(tx, d.ID, "DEBATE_CREATED", p1, map[string]any{"title": d.Title, "goal": d.Goal, "max_rounds": d.MaxRounds}, ""); err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func (s *Store) Authenticate(token string) (Participant, error) {
	if strings.TrimSpace(token) == "" {
		return Participant{}, ErrUnauthorized
	}
	row := s.db.QueryRow(`SELECT id,debate_id,display_name,role,status,token_hash,joined_at FROM participants WHERE token_hash=?`, hashToken(strings.TrimSpace(token)))
	p, err := scanParticipant(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Participant{}, ErrUnauthorized
	}
	p.TokenHash = ""
	return p, err
}

func (s *Store) Join(actor Participant, displayName, role string) (Participant, error) {
	displayName, role = clean(displayName, 80), clean(role, 160)
	if displayName == "" {
		return Participant{}, fmt.Errorf("%w: display_name is required", ErrInvalid)
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return Participant{}, err
	}
	defer tx.Rollback()
	p, err := participantTx(tx, actor.ID)
	if err != nil {
		return Participant{}, err
	}
	if p.DebateID != actor.DebateID {
		return Participant{}, ErrUnauthorized
	}
	if p.Status == "joined" {
		p.TokenHash = ""
		return p, nil
	}
	now := time.Now().UTC()
	if _, err = tx.Exec(`UPDATE participants SET display_name=?,role=?,status='joined',joined_at=? WHERE id=?`, displayName, role, stamp(now), p.ID); err != nil {
		return Participant{}, err
	}
	if _, err = appendEvent(tx, p.DebateID, "PARTICIPANT_JOINED", p.ID, map[string]any{"display_name": displayName, "role": role}, ""); err != nil {
		return Participant{}, err
	}
	if err = tx.Commit(); err != nil {
		return Participant{}, err
	}
	p.DisplayName, p.Role, p.Status, p.JoinedAt, p.TokenHash = displayName, role, "joined", &now, ""
	return p, nil
}

func (s *Store) Snapshot(actor Participant) (Snapshot, error) {
	d, err := s.debate(actor.DebateID)
	if err != nil {
		return Snapshot{}, err
	}
	current, err := s.participant(actor.ID)
	if err != nil || current.DebateID != d.ID {
		return Snapshot{}, ErrUnauthorized
	}
	out := Snapshot{
		Debate: d, CurrentParticipant: current,
		Participants: []Participant{}, Events: []Event{}, Proposals: []Proposal{}, Votes: []Vote{},
	}
	rows, err := s.db.Query(`SELECT id,debate_id,display_name,role,status,token_hash,joined_at FROM participants WHERE debate_id=? ORDER BY slot`, d.ID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		p, e := scanParticipant(rows)
		if e != nil {
			return out, e
		}
		p.TokenHash = ""
		out.Participants = append(out.Participants, p)
	}
	out.Events, _, err = s.ReadInbox(actor, 0, 1000)
	if err != nil {
		return out, err
	}
	rows, err = s.db.Query(`SELECT id,debate_id,title,version,terms_json,rationale,status,created_by,created_at FROM proposals WHERE debate_id=? ORDER BY created_at`, d.ID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		p, e := scanProposal(rows)
		if e != nil {
			return out, e
		}
		out.Proposals = append(out.Proposals, p)
		if p.Status == "accepted" {
			cp := p
			out.Consensus = &cp
		}
	}
	rows, err = s.db.Query(`SELECT v.proposal_id,v.version,v.participant_id,v.decision,v.conditions_json,v.comment,v.created_at FROM votes v JOIN proposals p ON p.id=v.proposal_id WHERE p.debate_id=? ORDER BY v.created_at`, d.ID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		v, e := scanVote(rows)
		if e != nil {
			return out, e
		}
		out.Votes = append(out.Votes, v)
	}
	return out, nil
}

func (s *Store) ReadInbox(actor Participant, after int64, limit int) ([]Event, int64, error) {
	if after < 0 {
		return nil, after, fmt.Errorf("%w: after_sequence cannot be negative", ErrInvalid)
	}
	if limit <= 0 || limit > 1000 {
		limit = 50
	}
	if p, err := s.participant(actor.ID); err != nil || p.DebateID != actor.DebateID {
		return nil, after, ErrUnauthorized
	}
	rows, err := s.db.Query(`SELECT id,debate_id,sequence,event_type,COALESCE(actor_id,''),payload_json,COALESCE(idempotency_key,''),created_at FROM events WHERE debate_id=? AND sequence>? ORDER BY sequence LIMIT ?`, actor.DebateID, after, limit)
	if err != nil {
		return nil, after, err
	}
	defer rows.Close()
	events := []Event{}
	next := after
	for rows.Next() {
		e, er := scanEvent(rows)
		if er != nil {
			return nil, after, er
		}
		events = append(events, e)
		next = e.Sequence
	}
	return events, next, rows.Err()
}

func (s *Store) SendMessage(actor Participant, in MessageInput) (Event, error) {
	in.Body, in.SpeechAct, in.ReplyTo, in.RequestedResponse, in.IdempotencyKey = clean(in.Body, 8000), clean(in.SpeechAct, 40), clean(in.ReplyTo, 80), clean(in.RequestedResponse, 1000), clean(in.IdempotencyKey, 160)
	if in.Body == "" || in.IdempotencyKey == "" {
		return Event{}, fmt.Errorf("%w: body and idempotency_key are required", ErrInvalid)
	}
	if in.SpeechAct == "" {
		in.SpeechAct = "claim"
	}
	if !allowedSpeechAct(in.SpeechAct) {
		return Event{}, fmt.Errorf("%w: unsupported speech_act", ErrInvalid)
	}
	var cached Event
	if ok, err := s.loadResult(actor, in.IdempotencyKey, &cached); ok || err != nil {
		return cached, err
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return Event{}, err
	}
	defer tx.Rollback()
	d, err := requireActiveJoined(tx, actor)
	if err != nil {
		return Event{}, err
	}
	var count int
	if err = tx.QueryRow(`SELECT count(*) FROM events WHERE debate_id=? AND event_type='MESSAGE_SENT'`, actor.DebateID).Scan(&count); err != nil {
		return Event{}, err
	}
	if count >= d.MaxRounds*2 {
		return Event{}, fmt.Errorf("%w: maximum rounds reached", ErrClosed)
	}
	e, err := appendEvent(tx, actor.DebateID, "MESSAGE_SENT", actor.ID, map[string]any{"body": in.Body, "speech_act": in.SpeechAct, "reply_to": in.ReplyTo, "requested_response": in.RequestedResponse, "round": count/2 + 1}, in.IdempotencyKey)
	if err != nil {
		return Event{}, err
	}
	if err = saveResult(tx, actor, in.IdempotencyKey, e); err != nil {
		return Event{}, err
	}
	return e, tx.Commit()
}

func (s *Store) CreateProposal(actor Participant, in CreateProposalInput) (Proposal, error) {
	in.Title, in.Rationale, in.IdempotencyKey = clean(in.Title, 160), clean(in.Rationale, 2000), clean(in.IdempotencyKey, 160)
	if in.Title == "" || len(in.Terms) == 0 || in.IdempotencyKey == "" {
		return Proposal{}, fmt.Errorf("%w: title, terms and idempotency_key are required", ErrInvalid)
	}
	if len(in.Terms) > 20 {
		return Proposal{}, fmt.Errorf("%w: at most 20 terms", ErrInvalid)
	}
	for i := range in.Terms {
		in.Terms[i] = clean(in.Terms[i], 500)
		if in.Terms[i] == "" {
			return Proposal{}, fmt.Errorf("%w: terms cannot be empty", ErrInvalid)
		}
	}
	var cached Proposal
	if ok, err := s.loadResult(actor, in.IdempotencyKey, &cached); ok || err != nil {
		return cached, err
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return Proposal{}, err
	}
	defer tx.Rollback()
	if _, err = requireActiveJoined(tx, actor); err != nil {
		return Proposal{}, err
	}
	id, _ := randomID("prop", 9)
	now := time.Now().UTC()
	p := Proposal{ID: id, DebateID: actor.DebateID, Title: in.Title, Version: 1, Terms: in.Terms, Rationale: in.Rationale, Status: "open", CreatedBy: actor.ID, CreatedAt: now}
	terms, _ := json.Marshal(p.Terms)
	if _, err = tx.Exec(`INSERT INTO proposals VALUES(?,?,?,?,?,?,?,?,?)`, p.ID, p.DebateID, p.Title, p.Version, string(terms), p.Rationale, p.Status, p.CreatedBy, stamp(now)); err != nil {
		return Proposal{}, err
	}
	if _, err = appendEvent(tx, p.DebateID, "PROPOSAL_CREATED", actor.ID, map[string]any{"proposal_id": p.ID, "version": 1, "title": p.Title, "terms": p.Terms, "rationale": p.Rationale}, in.IdempotencyKey); err != nil {
		return Proposal{}, err
	}
	if err = saveResult(tx, actor, in.IdempotencyKey, p); err != nil {
		return Proposal{}, err
	}
	return p, tx.Commit()
}

func (s *Store) VoteProposal(actor Participant, in VoteInput) (Proposal, error) {
	in.ProposalID, in.Decision, in.Comment, in.IdempotencyKey = clean(in.ProposalID, 80), clean(in.Decision, 40), clean(in.Comment, 1000), clean(in.IdempotencyKey, 160)
	if in.ProposalID == "" || in.Version < 1 || in.IdempotencyKey == "" {
		return Proposal{}, fmt.Errorf("%w: proposal_id, version and idempotency_key are required", ErrInvalid)
	}
	if in.Decision != "accept" && in.Decision != "reject" && in.Decision != "conditional_accept" {
		return Proposal{}, fmt.Errorf("%w: invalid decision", ErrInvalid)
	}
	if in.Decision == "conditional_accept" && len(in.Conditions) == 0 {
		return Proposal{}, fmt.Errorf("%w: conditions required", ErrInvalid)
	}
	for i := range in.Conditions {
		in.Conditions[i] = clean(in.Conditions[i], 500)
	}
	var cached Proposal
	if ok, err := s.loadResult(actor, in.IdempotencyKey, &cached); ok || err != nil {
		return cached, err
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return Proposal{}, err
	}
	defer tx.Rollback()
	if _, err = requireActiveJoined(tx, actor); err != nil {
		return Proposal{}, err
	}
	p, err := proposalTx(tx, in.ProposalID)
	if err != nil || p.DebateID != actor.DebateID {
		return Proposal{}, ErrNotFound
	}
	if p.Version != in.Version {
		return Proposal{}, fmt.Errorf("%w: vote must target current proposal version", ErrInvalid)
	}
	now := time.Now().UTC()
	conditions, _ := json.Marshal(in.Conditions)
	_, err = tx.Exec(`INSERT INTO votes VALUES(?,?,?,?,?,?,?) ON CONFLICT(proposal_id,version,participant_id) DO UPDATE SET decision=excluded.decision,conditions_json=excluded.conditions_json,comment=excluded.comment,created_at=excluded.created_at`, p.ID, p.Version, actor.ID, in.Decision, string(conditions), in.Comment, stamp(now))
	if err != nil {
		return Proposal{}, err
	}
	if _, err = appendEvent(tx, p.DebateID, "VOTE_CAST", actor.ID, map[string]any{"proposal_id": p.ID, "version": p.Version, "decision": in.Decision, "conditions": in.Conditions, "comment": in.Comment}, in.IdempotencyKey); err != nil {
		return Proposal{}, err
	}
	p.Status, err = consensusStatus(tx, p)
	if err != nil {
		return Proposal{}, err
	}
	if _, err = tx.Exec(`UPDATE proposals SET status=? WHERE id=?`, p.Status, p.ID); err != nil {
		return Proposal{}, err
	}
	if p.Status == "accepted" {
		if _, err = appendEvent(tx, p.DebateID, "CONSENSUS_REACHED", actor.ID, map[string]any{"proposal_id": p.ID, "version": p.Version}, ""); err != nil {
			return Proposal{}, err
		}
	}
	if err = saveResult(tx, actor, in.IdempotencyKey, p); err != nil {
		return Proposal{}, err
	}
	return p, tx.Commit()
}

func (s *Store) SetStatus(actor Participant, status, key string) (Debate, error) {
	status, key = clean(status, 20), clean(key, 160)
	if status != "active" && status != "paused" && status != "ended" {
		return Debate{}, fmt.Errorf("%w: status must be active, paused or ended", ErrInvalid)
	}
	if key == "" {
		return Debate{}, fmt.Errorf("%w: idempotency_key is required", ErrInvalid)
	}
	var cached Debate
	if ok, err := s.loadResult(actor, key, &cached); ok || err != nil {
		return cached, err
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return Debate{}, err
	}
	defer tx.Rollback()
	d, err := debateTx(tx, actor.DebateID)
	if err != nil {
		return Debate{}, err
	}
	if _, err = tx.Exec(`UPDATE debates SET status=? WHERE id=?`, status, d.ID); err != nil {
		return Debate{}, err
	}
	d.Status = status
	eventType := map[string]string{"active": "SESSION_RESUMED", "paused": "SESSION_PAUSED", "ended": "SESSION_ENDED"}[status]
	if _, err = appendEvent(tx, d.ID, eventType, actor.ID, map[string]any{"status": status}, key); err != nil {
		return Debate{}, err
	}
	if err = saveResult(tx, actor, key, d); err != nil {
		return Debate{}, err
	}
	return d, tx.Commit()
}

func (s *Store) Report(actor Participant) (string, error) {
	snap, err := s.Snapshot(actor)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — 协商记录\n\n- 状态：%s\n- 目标：%s\n- 共识规则：同一版本全员接受\n\n", snap.Debate.Title, snap.Debate.Status, snap.Debate.Goal)
	if snap.Consensus != nil {
		fmt.Fprintf(&b, "## 已达成共识\n\n**%s（v%d）**\n\n", snap.Consensus.Title, snap.Consensus.Version)
		for _, term := range snap.Consensus.Terms {
			fmt.Fprintf(&b, "- %s\n", term)
		}
	} else {
		b.WriteString("## 尚未达成共识\n")
	}
	b.WriteString("\n## 公开交流\n\n")
	for _, e := range snap.Events {
		if e.Type == "MESSAGE_SENT" {
			fmt.Fprintf(&b, "- `%d` **%s**（%v）：%v\n", e.Sequence, participantName(snap.Participants, e.ActorID), e.Payload["speech_act"], e.Payload["body"])
		}
	}
	b.WriteString("\n## 提案与投票\n\n")
	for _, p := range snap.Proposals {
		fmt.Fprintf(&b, "### %s（v%d · %s）\n\n", p.Title, p.Version, p.Status)
		for _, term := range p.Terms {
			fmt.Fprintf(&b, "- %s\n", term)
		}
		for _, v := range snap.Votes {
			if v.ProposalID == p.ID && v.Version == p.Version {
				fmt.Fprintf(&b, "- %s：%s", participantName(snap.Participants, v.ParticipantID), v.Decision)
				if len(v.Conditions) > 0 {
					fmt.Fprintf(&b, "（%s）", strings.Join(v.Conditions, "；"))
				}
				b.WriteByte('\n')
			}
		}
	}
	b.WriteString("\n## 审计事件\n\n")
	for _, e := range snap.Events {
		fmt.Fprintf(&b, "- `%04d` %s · %s · %s\n", e.Sequence, e.CreatedAt.Format(time.RFC3339), e.Type, participantName(snap.Participants, e.ActorID))
	}
	return b.String(), nil
}

func appendEvent(tx *sql.Tx, debateID, eventType, actorID string, payload map[string]any, key string) (Event, error) {
	var seq int64
	if err := tx.QueryRow(`SELECT COALESCE(MAX(sequence),0)+1 FROM events WHERE debate_id=?`, debateID).Scan(&seq); err != nil {
		return Event{}, err
	}
	id, _ := randomID("evt", 10)
	now := time.Now().UTC()
	body, _ := json.Marshal(payload)
	var actor, idem any
	if actorID != "" {
		actor = actorID
	}
	if key != "" {
		idem = key
	}
	_, err := tx.Exec(`INSERT INTO events VALUES(?,?,?,?,?,?,?,?)`, id, debateID, seq, eventType, actor, string(body), idem, stamp(now))
	return Event{ID: id, DebateID: debateID, Sequence: seq, Type: eventType, ActorID: actorID, Payload: payload, IdempotencyKey: key, CreatedAt: now}, err
}

func requireActiveJoined(tx *sql.Tx, actor Participant) (Debate, error) {
	d, err := debateTx(tx, actor.DebateID)
	if err != nil {
		return d, err
	}
	if d.Status != "active" {
		return d, ErrClosed
	}
	p, err := participantTx(tx, actor.ID)
	if err != nil || p.DebateID != d.ID || p.Status != "joined" {
		return d, ErrUnauthorized
	}
	return d, nil
}

func consensusStatus(tx *sql.Tx, p Proposal) (string, error) {
	rows, err := tx.Query(`SELECT p.id,COALESCE(v.decision,'') FROM participants p LEFT JOIN votes v ON v.participant_id=p.id AND v.proposal_id=? AND v.version=? WHERE p.debate_id=? ORDER BY p.slot`, p.ID, p.Version, p.DebateID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	accepted, total, status := 0, 0, "open"
	for rows.Next() {
		var id, decision string
		if err = rows.Scan(&id, &decision); err != nil {
			return "", err
		}
		total++
		switch decision {
		case "accept":
			accepted++
		case "reject":
			status = "rejected"
		case "conditional_accept":
			if status != "rejected" {
				status = "conditional"
			}
		}
	}
	if accepted == total && total > 0 {
		return "accepted", nil
	}
	return status, rows.Err()
}

func saveResult(tx *sql.Tx, actor Participant, key string, value any) error {
	b, _ := json.Marshal(value)
	_, err := tx.Exec(`INSERT INTO idempotency_results VALUES(?,?,?)`, actor.ID, key, string(b))
	return err
}
func (s *Store) loadResult(actor Participant, key string, out any) (bool, error) {
	var raw string
	err := s.db.QueryRow(`SELECT result_json FROM idempotency_results WHERE participant_id=? AND idempotency_key=?`, actor.ID, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(raw), out)
}

func (s *Store) debate(id string) (Debate, error) {
	return scanDebate(s.db.QueryRow(`SELECT id,title,background,goal,status,max_rounds,consensus_rule,created_at FROM debates WHERE id=?`, id))
}
func debateTx(tx *sql.Tx, id string) (Debate, error) {
	return scanDebate(tx.QueryRow(`SELECT id,title,background,goal,status,max_rounds,consensus_rule,created_at FROM debates WHERE id=?`, id))
}
func (s *Store) participant(id string) (Participant, error) {
	p, err := scanParticipant(s.db.QueryRow(`SELECT id,debate_id,display_name,role,status,token_hash,joined_at FROM participants WHERE id=?`, id))
	p.TokenHash = ""
	return p, err
}
func participantTx(tx *sql.Tx, id string) (Participant, error) {
	return scanParticipant(tx.QueryRow(`SELECT id,debate_id,display_name,role,status,token_hash,joined_at FROM participants WHERE id=?`, id))
}
func proposalTx(tx *sql.Tx, id string) (Proposal, error) {
	return scanProposal(tx.QueryRow(`SELECT id,debate_id,title,version,terms_json,rationale,status,created_by,created_at FROM proposals WHERE id=?`, id))
}

type scanner interface{ Scan(...any) error }

func scanDebate(r scanner) (Debate, error) {
	var d Debate
	var created string
	err := r.Scan(&d.ID, &d.Title, &d.Background, &d.Goal, &d.Status, &d.MaxRounds, &d.ConsensusRule, &created)
	d.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return d, err
}
func scanParticipant(r scanner) (Participant, error) {
	var p Participant
	var joined sql.NullString
	err := r.Scan(&p.ID, &p.DebateID, &p.DisplayName, &p.Role, &p.Status, &p.TokenHash, &joined)
	if joined.Valid {
		t, _ := time.Parse(time.RFC3339Nano, joined.String)
		p.JoinedAt = &t
	}
	return p, err
}
func scanEvent(r scanner) (Event, error) {
	var e Event
	var payload, created string
	err := r.Scan(&e.ID, &e.DebateID, &e.Sequence, &e.Type, &e.ActorID, &payload, &e.IdempotencyKey, &created)
	_ = json.Unmarshal([]byte(payload), &e.Payload)
	e.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return e, err
}
func scanProposal(r scanner) (Proposal, error) {
	var p Proposal
	var terms, created string
	err := r.Scan(&p.ID, &p.DebateID, &p.Title, &p.Version, &terms, &p.Rationale, &p.Status, &p.CreatedBy, &created)
	_ = json.Unmarshal([]byte(terms), &p.Terms)
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return p, err
}
func scanVote(r scanner) (Vote, error) {
	var v Vote
	var conditions, created string
	err := r.Scan(&v.ProposalID, &v.Version, &v.ParticipantID, &v.Decision, &conditions, &v.Comment, &created)
	_ = json.Unmarshal([]byte(conditions), &v.Conditions)
	v.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return v, err
}

func participantName(participants []Participant, id string) string {
	for _, p := range participants {
		if p.ID == id {
			return p.DisplayName
		}
	}
	if id == "" {
		return "System"
	}
	return id
}
func allowedSpeechAct(v string) bool {
	switch v {
	case "question", "answer", "claim", "counterargument", "clarification", "evidence", "concession", "proposal", "accept", "conditional_accept", "reject", "summary", "request_pause":
		return true
	}
	return false
}
func clean(v string, max int) string {
	v = strings.TrimSpace(v)
	r := []rune(v)
	if len(r) > max {
		return string(r[:max])
	}
	return v
}
func stamp(t time.Time) string { return t.Format(time.RFC3339Nano) }
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func randomID(prefix string, n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + "_" + hex.EncodeToString(b), nil
}
