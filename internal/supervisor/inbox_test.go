package supervisor

import (
	"github.com/golune/agentic/internal/session"
	"strings"
	"testing"
)

func TestQuestionPolicyIsolation(t *testing.T) {
	h := &hub{}
	newAgent := func(id string) *process {
		p := &process{hub: h, Session: session.Session{ID: id, AgentID: "codex-rpc", PID: 23, Status: "running", Busy: true}, rpc: &conversation{thread: "t", turn: "a"}, in: make(chan string, 10)}
		h.sessions = append(h.sessions, p)
		return p
	}
	p, b := newAgent("a"), newAgent("b")
	p.receive([]byte(`{"id":1,"method":"item/tool/requestUserInput","params":{"threadId":"t","turnId":"a","questions":[{"id":"q","question":"Which file?"}]}}`))
	if p.RequestID == "" {
		t.Fatal("missing question")
	}
	r := session.Request{Op: "answer", ID: b.ID, Token: p.RequestID, Answers: map[string]string{"q": "foo"}}
	if h.routeDecision(r) == nil {
		t.Fatal("cross session")
	}
	r.ID = p.ID
	if h.routeDecision(r) != nil || !strings.Contains(<-p.in, `"q":{"answers":["foo"]}`) || h.routeDecision(r) == nil {
		t.Fatal("answer or replay")
	}
	p.Desk.Access = "scoped"
	ask := func(cmd string) {
		p.receive([]byte(`{"id":2,"method":"item/commandExecution/requestApproval","params":{"threadId":"t","turnId":"a","command":"` + cmd + `"}}`))
	}
	ask("ls")
	if err := p.resolve(session.Request{Op: "grant", Token: p.RequestID}); err != nil {
		t.Fatal(err)
	}
	<-p.in
	ask("ls")
	if len(p.in) != 1 || b.Desk.Grant != "" {
		t.Fatal("grant scope")
	}
	<-p.in
	ask("pwd")
	if err := p.resolve(session.Request{Op: "deny", Token: p.RequestID, Text: "summarize"}); err != nil || !strings.Contains(<-p.in, "decline") {
		t.Fatal(err)
	}
	if len(p.in) != 0 {
		t.Fatal("early follow-up")
	}
	p.Busy = false
	p.Phase = "completed"
	p.finishRequests()
	if len(p.in) != 1 || !strings.Contains(<-p.in, "summarize") {
		t.Fatal("missing follow-up")
	}
	ask("pwd")
	tok := p.RequestID
	p.expireAll()
	if tok == "" || p.decide(tok, true) == nil {
		t.Fatal("stale approval")
	}
}
