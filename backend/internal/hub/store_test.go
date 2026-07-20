package hub

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestTwoParticipantConsensusAndAudit(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	created, err := store.CreateDebate(CreateDebateInput{Title: "六周版本范围", Goal: "形成可执行范围", MaxRounds: 4})
	if err != nil {
		t.Fatal(err)
	}
	a, err := store.Authenticate(created.Invites[0].Token)
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.Authenticate(created.Invites[1].Token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Join(a, "Product Codex", "产品范围"); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Join(b, "Engineering Claude", "研发可行性"); err != nil {
		t.Fatal(err)
	}

	message, err := store.SendMessage(a, MessageInput{Body: "建议六周交付三个核心功能。", SpeechAct: "proposal", IdempotencyKey: "a-msg-1"})
	if err != nil {
		t.Fatal(err)
	}
	retry, err := store.SendMessage(a, MessageInput{Body: "建议六周交付三个核心功能。", SpeechAct: "proposal", IdempotencyKey: "a-msg-1"})
	if err != nil || retry.ID != message.ID {
		t.Fatalf("idempotent retry = %#v, %v", retry, err)
	}

	proposal, err := store.CreateProposal(a, CreateProposalInput{Title: "三功能六周版", Terms: []string{"六周内上线三个核心功能", "期间不增加核心范围"}, IdempotencyKey: "a-prop-1"})
	if err != nil {
		t.Fatal(err)
	}
	proposal, err = store.VoteProposal(a, VoteInput{ProposalID: proposal.ID, Version: 1, Decision: "accept", IdempotencyKey: "a-vote-1"})
	if err != nil || proposal.Status == "accepted" {
		t.Fatalf("first vote status = %s, %v", proposal.Status, err)
	}
	proposal, err = store.VoteProposal(b, VoteInput{ProposalID: proposal.ID, Version: 1, Decision: "accept", IdempotencyKey: "b-vote-1"})
	if err != nil || proposal.Status != "accepted" {
		t.Fatalf("second vote status = %s, %v", proposal.Status, err)
	}

	snap, err := store.Snapshot(a)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Consensus == nil || len(snap.Events) != 8 {
		t.Fatalf("consensus=%#v events=%d", snap.Consensus, len(snap.Events))
	}
	for i, e := range snap.Events {
		if e.Sequence != int64(i+1) {
			t.Fatalf("event %d sequence=%d", i, e.Sequence)
		}
	}

	other, err := store.CreateDebate(CreateDebateInput{Title: "其他讨论", Goal: "隔离测试"})
	if err != nil {
		t.Fatal(err)
	}
	otherActor, _ := store.Authenticate(other.Invites[0].Token)
	otherActor.DebateID = created.Debate.ID
	if _, err = store.Snapshot(otherActor); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("cross-debate access error = %v", err)
	}
}
