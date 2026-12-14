package supervisor

import (
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
	"strings"
	"testing"
	"time"
)

func TestTwoTerminals(t *testing.T) {
	s := newHub(3, "")
	c := &client{w: 40, h: 6}
	s.clients[c] = true
	s.mu.Lock()
	defer s.mu.Unlock()
	do := func(op, id, text string) {
		if err := s.handle(c, session.Request{Agent: discovery.Agent{ID: "sh", Executable: "/bin/sh"}, Op: op, ID: id, Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(check func() bool) {
		t.Helper()
		for i := 0; i < 200; i++ {
			if check() {
				return
			}
			s.mu.Unlock()
			time.Sleep(10 * time.Millisecond)
			s.mu.Lock()
		}
		t.Fatal("timeout", s.snapshot(c))
	}
	do("new", "", t.TempDir())
	a := c.active
	do("send", a, "printf '\\033[2J\\033[H猫\\033[31mRED\\033[0m\\n'")
	do("new", "", t.TempDir())
	b := c.active
	do("send", b, "echo SECOND")
	wait(func() bool { return strings.Contains(strings.Join(s.snapshot(c).Lines, ""), "SECOND") })
	do("select", a, "")
	wait(func() bool { return strings.Contains(strings.Join(s.snapshot(c).Lines, ""), "RED") })
	frame := strings.Join(s.snapshot(c).Lines, "")
	if !strings.Contains(frame, "猫") || strings.Contains(frame, "SECOND") || strings.Contains(frame, "\x1b[2J") {
		t.Fatal(frame)
	}
	pid := s.sessions[1].PID
	do("restart", a, "")
	wait(func() bool { return s.sessions[1].PID != pid && s.sessions[1].PID > 0 })
	do("stop", a, "")
	do("stop", b, "")
	wait(func() bool { return s.sessions[0].PID == 0 && s.sessions[1].PID == 0 })
}
func TestApprovalIsolation(t *testing.T) {
	p := process{rpc: &codex{}, in: make(chan string, 1)}
	p.receive([]byte(`{"id":7,"method":"item/commandExecution/requestApproval","params":{"command":"test"}}`))
	if p.Permission == "" || len(p.in) != 0 || p.decide("8", true) == nil {
		t.Fatal("unsafe approval")
	}
	if err := p.decide(p.RequestID, false); err != nil || !strings.Contains(<-p.in, "decline") {
		t.Fatal(err)
	}
}
