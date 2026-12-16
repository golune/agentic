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

func TestChatRestoreAndDelegate(t *testing.T) {
	dir := t.TempDir()
	h := newHub(10, dir)
	p := &process{hub: h, Session: session.Session{ID: "source", Title: "Chat", AgentID: "codex-rpc", Executable: "/bin/true", CWD: dir, Desk: session.Workspace{Chat: true, Accent: "Pink", Pinned: true}}, rpc: &conversation{}}
	b := &process{hub: h, Session: session.Session{ID: "target", AgentID: "codex-rpc", Executable: "/bin/true", CWD: dir, PID: 4, Status: "running"}, rpc: &conversation{thread: "t"}, in: make(chan string, 3)}
	h.sessions = []*process{p, b}
	h.save()
	c := &client{active: p.ID}
	if err := h.handle(c, session.Request{ID: p.ID, Op: "access", Text: "full"}); err == nil {
		t.Fatal("unconfirmed")
	}
	if err := h.handle(c, session.Request{ID: p.ID, Op: "access", Text: "scoped"}); err != nil {
		t.Fatal(err)
	}
	p.add("You", "plan", false)
	p.add("Assistant", "api_key=do-not-retain", false)
	r := session.Request{Op: "delegate", ID: p.ID, Target: b.ID, Text: "Please inspect"}
	b.DispatchID = "live"
	r.Token = "live"
	b.Desk.Access = "full"
	if h.handle(c, r) == nil {
		t.Fatal("policy changed")
	}
	b.Desk.Access = ""
	if err := h.handle(c, r); err != nil || len(b.in) != 1 {
		t.Fatal(err)
	}
	if h.handle(c, r) == nil {
		t.Fatal("replayed task")
	}
	r.Token = b.DispatchID
	r.Prefix = "after-success"
	if err := h.handle(c, r); err != nil || b.QueuedBy != p.ID {
		t.Fatal(err)
	}
	r.Op = "unschedule"
	if err := h.handle(c, r); err != nil || b.planned != "" {
		t.Fatal(err)
	}
	r.Op = "delegate"
	r.Token = b.DispatchID
	if err := h.handle(c, r); err != nil {
		t.Fatal(err)
	}
	b.Busy = false
	b.Phase = "completed"
	b.finishRequests()
	if len(b.in) != 2 || b.planned != "" {
		t.Fatal("next turn")
	}
	h.close()
	h = newHub(10, dir)
	defer h.close()
	if h.storeErr != nil || len(h.sessions) != 2 {
		t.Fatal(h.storeErr)
	}
	p = h.sessions[0]
	h.ensureHistory(p)
	if !p.Desk.Chat || !p.Desk.Pinned || p.Desk.Accent != "Pink" || p.Desk.Access != "scoped" || len(h.decisions) < 3 || len(p.rpc.history) != 2 || p.rpc.history[0].Text != "plan" || strings.Contains(p.rpc.history[1].Text, "do-not-retain") {
		t.Fatal("lost preferences, audit or transcript redaction")
	}
}
