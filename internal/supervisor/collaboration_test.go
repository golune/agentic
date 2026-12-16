package supervisor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golune/agentic/internal/collab"
	"github.com/golune/agentic/internal/session"
)

func TestMixedJournal(t *testing.T) {
	r, a, b := studio(t)
	r.CWD = t.TempDir()
	a.AgentID = "codex-rpc"
	b.profile.Role = "Reviewer"
	c := &process{room: r, Session: session.Session{ID: "c", Title: "Shell", AgentID: "freebuff", PID: 100, Status: "running"}, in: make(chan string, 4)}
	c.terminal = newTerminal(80, 24, 10)
	defer func() { _ = c.vt.Close() }()
	r.members = append(r.members, c)
	q := session.Request{Text: "private request", Prefix: "secret prefix", Token: "cycle_one"}
	if err := r.start(q); err != nil {
		t.Fatal(err)
	}
	if data := <-a.in; !strings.Contains(data, "turn/start") || !strings.Contains(data, "AGENTS.md") {
		t.Fatal(data)
	}
	complete(a, "ROOM {\"kind\":\"help\",\"to\":\"B\"}\nROOM {\"kind\":\"human\"}\nPlease inspect")
	if data := <-b.in; !strings.Contains(data, "session/prompt") || !strings.Contains(data, "Please inspect") {
		t.Fatal(data)
	}
	complete(b, "Reviewed")
	if c.pending == "" || len(c.in) != 0 || !strings.Contains(c.pending, "Reviewed") {
		t.Fatal("unsafe terminal handoff")
	}
	if err := r.cancel("interrupted"); err != nil {
		t.Fatal(err)
	}
	if err := r.start(q); !errors.Is(err, collab.ErrDuplicate) {
		t.Fatal(err)
	}
	j, err := r.journal().Read()
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, e := range j.Events {
		kinds = append(kinds, e.Kind)
	}
	if strings.Join(kinds, ",") != "request,assignment,submitted,help,complete,assignment,submitted,complete,assignment,review,cancelled" {
		t.Fatal(kinds)
	}
	for _, name := range []string{"AGENTS.md", "protocol.json"} {
		data, err := os.ReadFile(filepath.Join(r.CWD, filepath.Dir(r.journal().Path()), name))
		if err != nil || strings.Contains(string(data), "private request") || strings.Contains(string(data), "secret prefix") || !strings.Contains(string(data), "Reviewer") {
			t.Fatal(name, err)
		}
	}
	text, err := r.journal().Timeline("help")
	if err != nil || !strings.Contains(text, "@A → @B") || strings.Contains(text, "complete") {
		t.Fatal(text, err)
	}
}
func TestJournalRestored(t *testing.T) {
	r, a, _ := studio(t)
	r.CWD = t.TempDir()
	if err := r.start(session.Request{Text: "hello", Target: "A"}); err != nil {
		t.Fatal(err)
	}
	if a.timer != nil {
		a.timer.Stop()
	}
	offline, err := r.hub.offline(recipeOf(r))
	if err != nil {
		t.Fatal(err)
	}
	if err := offline.configure(); err != nil {
		t.Fatal(err)
	}
	j, err := offline.journal().Read()
	if err != nil || j.Events[len(j.Events)-1].Kind != "interrupted" || offline.busy() {
		t.Fatal(j, err)
	}
}

func TestFullWriterPreservesReview(t *testing.T) {
	r, a, _ := studio(t)
	a.AgentID, a.rpc = "freebuff", nil
	a.terminal = newTerminal(80, 24, 10)
	defer func() { _ = a.vt.Close() }()
	a.in = make(chan string, 1)
	a.in <- "busy"
	if err := r.start(session.Request{Target: "A", Text: "review"}); err != nil {
		t.Fatal(err)
	}
	c := &client{active: a.ID}
	q := session.Request{Op: "deliver", Token: a.ticket, Text: a.preview()}
	if r.nativeRequest(c, a, q) == nil || a.pending == "" || a.ticket != q.Token {
		t.Fatal("lost pending review")
	}
	<-a.in
	if err := r.nativeRequest(c, a, q); err != nil {
		t.Fatal(err)
	}
	if got := <-a.in; got != q.Text+"\r" {
		t.Fatal("incomplete delivery")
	}
	if r.nativeRequest(c, a, q) == nil {
		t.Fatal("duplicate delivery")
	}
}

func TestFullStructuredWriter(t *testing.T) {
	for _, id := range []string{"kilo-acp", "codex-rpc"} {
		p := &process{Session: session.Session{AgentID: id, Initializing: true}, rpc: &conversation{}, in: make(chan string)}
		p.initialize()
		if p.Initializing || p.Status != "error" || p.rpc.seq != 0 || len(p.rpc.history) == 0 {
			t.Fatal("missing transport failure", id)
		}
	}
}
