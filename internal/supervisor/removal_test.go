package supervisor

import (
	"errors"
	"github.com/golune/agentic/internal/session"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestRemoveLiveTerminal(t *testing.T) {
	dir := t.TempDir()
	h := newHub(10, dir)
	defer h.close()
	c := &client{active: "target"}
	h.clients[c] = true
	p := &process{Session: session.Session{ID: c.active, UUID: session.NewUUID(), Title: "target", AgentID: "freebuff", Executable: "/bin/cat", CWD: dir}}
	h.mu.Lock()
	h.sessions = []*process{p}
	h.save()
	if err := h.launch(p); err != nil {
		h.mu.Unlock()
		t.Fatal(err)
	}
	pid := p.PID
	done := p.done
	err := h.handle(c, session.Request{Op: "forget", ID: p.ID})
	h.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("still live")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.sessions) != 0 || c.active != "" || !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		t.Fatal("process or view survived", os.Getpid())
	}
	if rows, err := h.store.LoadSessions(10); err != nil || len(rows) > 0 {
		t.Fatal(rows, err)
	}
}
func TestUsageLimitEvent(t *testing.T) {
	p := &process{rpc: &conversation{}, Session: session.Session{AgentID: "codex-rpc"}}
	p.receive([]byte(`{"method":"account/rateLimits/updated","params":{"rateLimits":{"primary":{"usedPercent":20,"windowDurationMins":300}}}}`))
	if x := p.Limits.Primary; x.UsedPercent == nil || *x.UsedPercent != 20 || x.WindowDurationMins != 300 {
		t.Fatal(x)
	}
}
