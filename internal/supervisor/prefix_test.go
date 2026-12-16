package supervisor

import (
	"strings"
	"testing"
	"time"

	"github.com/golune/agentic/internal/session"
)

func TestNativeGlobalPrompt(t *testing.T) {
	p := &process{Session: session.Session{AgentID: "freebuff", PID: 123, ID: "p", Status: "running"}, terminal: newTerminal(80, 20, 10), in: make(chan string, 32), done: make(chan struct{})}
	defer func() { _ = p.vt.Close() }()
	defer close(p.done)
	go terminalInput(p.vt, p.in, p.done)
	h := hub{sessions: []*process{p}}
	c := client{active: p.ID}
	expect := func(want string) {
		t.Helper()
		select {
		case v := <-p.in:
			if v != want {
				t.Fatalf("expected %q got %q", want, v)
			}
		case <-time.After(time.Second):
			t.Fatal("no input")
		}
	}
	q := session.Request{ID: "p", Target: "123", Op: "insert", Text: "use rtk "}
	for _, bad := range []string{"x\n", "x\r", "x\x1b[201~", "\t", strings.Repeat("a", 128*1024+1)} {
		invalid := q
		invalid.Text = bad
		if h.handle(&c, invalid) == nil {
			t.Fatal("unsafe insert")
		}
	}
	c.position(p.ID).offset = 1
	if h.handle(&c, q) == nil {
		t.Fatal("insert during scrollback")
	}
	c.position(p.ID).offset = 0
	p.Busy = true
	if h.handle(&c, q) == nil {
		t.Fatal("insert during a room turn")
	}
	p.Busy = false
	p.PID++
	if h.handle(&c, q) == nil {
		t.Fatal("stale insert after restart")
	}
	p.PID--
	if err := h.handle(&c, q); err != nil {
		t.Fatal(err)
	}
	expect("use rtk ")
	broadcast := func(text string) {
		if err := h.handle(&c, session.Request{Op: "broadcast", Prefix: "use rtk", Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	broadcast("hello")
	expect("use rtk  hello\r")
	broadcast("/help")
	expect("/help\r")
	if _, err := p.vt.WriteString("\x1b[?2004h"); err != nil {
		t.Fatal(err)
	}
	broadcast("hello")
	expect("\x1b[200~use rtk\n\nhello\x1b[201~\r")
}
