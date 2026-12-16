package supervisor

import (
	"strings"
	"testing"

	"github.com/golune/agentic/internal/session"
)

func TestRoomRPCToNative(t *testing.T) {
	r, a, b := studio(t)
	a.AgentID = "codex-rpc"
	a.profile.Permission = "deny"
	b.AgentID, b.rpc = "freebuff", nil
	b.terminal = newTerminal(80, 20, 10)
	defer func() { _ = b.vt.Close() }()
	if err := r.start(session.Request{Text: "review"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(<-a.in, "turn/start") {
		t.Fatal("missing RPC turn")
	}
	a.receive([]byte(`{"id":3,"result":{"turn":{"id":"one"}}}`))
	a.receive([]byte(`{"id":5,"method":"item/commandExecution/requestApproval","params":{"turnId":"one"}}`))
	if a.Permission != "" || !strings.Contains(<-a.in, "decline") {
		t.Fatal("permission policy")
	}
	for _, event := range []string{
		`{"method":"item/agentMessage/delta","params":{"itemId":"m","delta":"proposal"}}`,
		`{"method":"item/completed","params":{"item":{"id":"m","type":"agentMessage","text":"proposal"}}}`,
		`{"method":"turn/completed","params":{"turn":{"id":"old"}}}`,
	} {
		a.receive([]byte(event))
		r.advance(a)
	}
	if !a.Busy || a.answer != "proposal" {
		t.Fatal("duplicate or stale RPC event")
	}
	a.receive([]byte(`{"method":"turn/completed","params":{"turn":{"id":"one","status":"completed"}}}`))
	r.advance(a)
	c := &client{active: b.ID}
	frame := r.hub.snapshot(c)
	if frame.Terminal == nil || !strings.Contains(frame.PendingPrompt, "proposal") || frame.TurnToken == "" || len(b.in) > 0 {
		t.Fatal("expected staged PTY handoff")
	}
	q := session.Request{ID: b.ID, Op: "reply", Token: frame.TurnToken, Text: "reply"}
	if r.hub.handle(c, q) == nil {
		t.Fatal("published before delivery")
	}
	if err := r.cancel("interrupted"); err != nil || r.busy() || b.Busy || b.ticket != "" {
		t.Fatal("staged cancellation")
	}
}

func TestRoomNativeReply(t *testing.T) {
	r, a, b := studio(t)
	a.AgentID, a.rpc = "codex", nil
	a.terminal = newTerminal(80, 20, 10)
	defer func() { _ = a.vt.Close() }()
	r.Policy.Tokens = 1
	if r.start(session.Request{Text: "review"}) == nil {
		t.Fatal("metered PTY admitted")
	}
	r.Policy.Tokens = 0
	if err := r.start(session.Request{Text: "review"}); err != nil {
		t.Fatal(err)
	}
	c := &client{active: a.ID}
	done := make(chan struct{})
	defer close(done)
	go terminalInput(a.vt, a.in, done)
	q := session.Request{ID: a.ID, Op: "deliver", Token: a.ticket, Text: a.preview()}
	if err := r.hub.handle(c, q); err != nil {
		t.Fatal(err)
	}
	q.Op, q.Text = "reply", "approved text"
	if r.hub.handle(c, q) == nil {
		t.Fatal("replayed delivery token")
	}
	q.Token = a.ticket
	if err := r.hub.handle(c, q); err != nil {
		t.Fatal(err)
	}
	if c.active != r.ID || !b.Busy || !strings.Contains(b.lastContext, "approved text") || r.hub.handle(c, q) == nil {
		t.Fatal("reply must advance once")
	}
}
