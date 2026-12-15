package supervisor

import (
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
	"strings"
	"testing"
	"time"
)

func TestSocketProtocolVersion(t *testing.T) {
	if got := socketPath("/tmp/agentic"); !strings.HasSuffix(got, "agentic-v3.sock") {
		t.Fatalf("old supervisor socket could be reused: %s", got)
	}
}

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
		for i := 0; i < 400; i++ {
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
	p := process{rpc: &conversation{}, in: make(chan string, 1)}
	p.receive([]byte(`{"id":7,"method":"item/commandExecution/requestApproval","params":{"command":"test"}}`))
	if p.Permission == "" || len(p.in) != 0 || p.decide("8", true) == nil {
		t.Fatal("unsafe approval")
	}
	if err := p.decide(p.RequestID, false); err != nil || !strings.Contains(<-p.in, "decline") {
		t.Fatal(err)
	}
}

func TestStructuredProtocols(t *testing.T) {
	for _, id := range []string{"codex-rpc", "kilo-acp"} {
		t.Run(id, func(t *testing.T) {
			p := process{Session: session.Session{AgentID: id, Initializing: true}, rpc: &conversation{}, in: make(chan string, 16)}
			expect := func(want string) {
				t.Helper()
				select {
				case b := <-p.in:
					if !strings.Contains(b, want) {
						t.Fatalf("want %s, got %s", want, b)
					}
				default:
					t.Fatalf("missing %s", want)
				}
			}
			p.initialize()
			expect("initialize")
			p.receive([]byte(`{"id":1,"result":{"protocolVersion":1}}`))
			if p.ACP() {
				expect("session/new")
			} else {
				expect("initialized")
				expect("thread/start")
			}
			p.receive([]byte(`{"id":2,"result":{"thread":{"id":"t"},"sessionId":"t","configOptions":[{"id":"model","options":[{"value":"example"}]}]}}`))
			if !p.ACP() {
				expect("model/list")
				p.receive([]byte(`{"id":"catalog","result":{"data":[{"model":"example"}]}}`))
			}
			if len(p.Models) != 1 || p.Models[0] != "example" {
				t.Fatal(p.Models)
			}
			if p.ACP() {
				p.receive([]byte(`{"method":"session/update","params":{"sessionId":"t","update":{"sessionUpdate":"usage_update","used":32,"size":1024}}}`))
			} else {
				p.receive([]byte(`{"method":"thread/tokenUsage/updated","params":{"tokenUsage":{"last":{"totalTokens":32},"modelContextWindow":1024}}}`))
			}
			if p.Used != 32 || p.Window != 1024 {
				t.Fatal(p.Used, p.Window)
			}
			if err := p.submit("hello", prefixed("hidden", "hello")); err != nil {
				t.Fatal(err)
			}
			expect("hidden\\n\\nhello")
			if !p.Busy {
				t.Fatal("expected busy")
			}
			if p.ACP() {
				p.receive([]byte(`{"method":"session/update","params":{"sessionId":"t","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"answer"}}}}`))
				p.receive([]byte(`{"id":"a","method":"session/request_permission","params":{"sessionId":"t","toolCall":{"title":"test"},"options":[{"kind":"allow_always","optionId":"persistent"},{"kind":"allow_once","optionId":"once"}]}}`))
				if err := p.decide(p.RequestID, true); err != nil {
					t.Fatal(err)
				}
				expect(`"optionId":"once"`)
				p.receive([]byte(`{"id":3,"result":{"stopReason":"end_turn"}}`))
			} else {
				p.receive([]byte(`{"method":"item/agentMessage/delta","params":{"delta":"ans"}}`))
				p.receive([]byte(`{"method":"item/agentMessage/delta","params":{"delta":"wer"}}`))
				p.receive([]byte(`{"method":"turn/completed","params":{}}`))
			}
			if p.Phase != "completed" || p.Busy || len(p.rpc.history) != 2 || p.rpc.history[0].Text != "hello" || p.rpc.history[1].Text != "answer" {
				t.Fatal(p.rpc.history)
			}
			for range 200 {
				p.add("Output", strings.Repeat("猫", 1024), false)
			}
			if len(p.rpc.history) > 90 {
				t.Fatal("unbounded history")
			}
		})
	}
}
