package supervisor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golune/agentic/internal/session"
)

func studio(t *testing.T) (*room, *process, *process) {
	t.Helper()
	h := newHub(10, "")
	if err := h.newRoom(&client{}, session.Request{Text: "lab"}); err != nil {
		t.Fatal(err)
	}
	r := h.rooms[0]
	for _, name := range []string{"A", "B"} {
		r.members = append(r.members, &process{room: r, Session: session.Session{ID: name, Title: name, AgentName: "Mock", AgentID: "kilo-acp", CWD: t.TempDir(), Executable: "/mock", PID: 123, Status: "running", Model: "org/model"}, rpc: &conversation{thread: name, seq: 2}, in: make(chan string, 64)})
	}
	// Distinct repositories even when TMPDIR is inside the worktree.
	for _, p := range r.members {
		if err := os.Mkdir(filepath.Join(p.CWD, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return r, r.members[0], r.members[1]
}
func complete(p *process, text string) {
	p.add("Assistant", text, true)
	p.Busy = false
	p.Phase = "completed"
	p.room.advance(p)
}
func TestModesAndLimits(t *testing.T) {
	for _, mode := range session.Modes {
		t.Run(mode, func(t *testing.T) {
			r, a, b := studio(t)
			r.Policy.Mode = mode
			r.Policy.Supervisor = "A"
			q := session.Request{Text: "solve"}
			if mode == "manual" {
				if r.start(q) == nil {
					t.Fatal("manual launched")
				}
				q.Target = "A"
			}
			if err := r.start(q); err != nil {
				t.Fatal(err)
			}
			if (mode == "parallel") != b.Busy {
				t.Fatal("parallelism")
			}
			complete(a, "idea")
			if mode != "manual" && !b.Busy {
				t.Fatal("no handoff")
			}
			if strings.Contains(b.lastContext, "idea") != (mode != "sequential" && mode != "parallel" && mode != "manual") {
				t.Fatal("wrong context", b.lastContext)
			}
			for i := 0; r.busy() && i < 9; i++ {
				if b.Busy {
					complete(b, "AGREE: yes")
				} else if a.Busy {
					complete(a, "AGREE: yes")
				}
			}
			if r.busy() || mode == "consensus" && r.Phase != "consensus" || mode == "supervisor" && r.issued != 3 {
				t.Fatal("did not finish", r.Phase, r.issued)
			}
			before := len(r.history)
			if err := r.hub.editRoom(&client{}, r, session.Request{Op: "policy", Target: "mode", Text: "parallel"}); err != nil || len(r.history) < before {
				t.Fatal("failed mode switch")
			}
		})
	}
}
func TestParallelCancelConflictAndPause(t *testing.T) {
	r, a, b := studio(t)
	r.Policy.Mode = "parallel"
	dir := b.CWD
	b.CWD = filepath.Join(dir, "alias")
	if err := os.Symlink(a.CWD, b.CWD); err != nil {
		t.Fatal(err)
	}
	q := session.Request{Text: "work"}
	if err := r.start(q); err != nil || b.Busy {
		t.Fatal("overlap", err)
	}
	r.Paused = true
	complete(a, "answer")
	if b.Busy || !r.busy() {
		t.Fatal("ignored pause")
	}
	r.Paused = false
	if err := r.dispatch(); err != nil {
		t.Fatal(err)
	}
	complete(b, "done")
	b.CWD = dir
	if err := r.start(q); err != nil {
		t.Fatal(err)
	}
	a.add("Assistant", "a", true)
	b.add("Assistant", "b", true)
	a.add("Assistant", "c", true)
	if r.history[len(r.history)-2].Text != "ac" {
		t.Fatal("interleaved chunks")
	}
	if err := r.cancel("interrupted"); err != nil {
		t.Fatal(err)
	}
	for _, p := range r.members {
		found := false
		for len(p.in) > 0 {
			if strings.Contains(<-p.in, "session/cancel") {
				found = true
			}
		}
		if !found {
			t.Fatal("no cancellation")
		}
		complete(p, "")
	}
	if r.busy() || r.Phase != "interrupted" {
		t.Fatal(r.Phase)
	}
}
func TestContextAndRoles(t *testing.T) {
	r, a, b := studio(t)
	b.profile = session.Profile{Role: "reviewer", Prompt: "personal", Context: 180}
	r.Policy.Prompt = "shared"
	if err := r.start(session.Request{Text: "question", Prefix: "global"}); err != nil {
		t.Fatal(err)
	}
	a.add("Assistant", "password=private", true)
	a.add("Tool", "sensitive", false)
	complete(a, strings.Repeat("猫", 500))
	if len(b.lastContext) > 180 || !strings.Contains(b.lastContext, "org/model") || strings.Contains(b.lastContext, "private") || strings.Contains(b.lastContext, "sensitive") {
		t.Fatal(b.lastContext)
	}
	if raw := <-b.in; !strings.Contains(raw, `global\n\nshared\n\nRole: reviewer\n\npersonal`) {
		t.Fatal(raw)
	}
	b.profile.Permission = "deny"
	b.receive([]byte(`{"id":"p","method":"session/request_permission","params":{"sessionId":"B","toolCall":{},"options":[{"kind":"allow_once","optionId":"allow"}]}}`))
	if b.Permission != "" || !strings.Contains(<-b.in, "cancelled") {
		t.Fatal("denial")
	}
}
func TestRoomPersistence(t *testing.T) {
	dir := t.TempDir()
	h := newHub(10, dir)
	if err := h.newRoom(&client{}, session.Request{Text: "lab"}); err != nil {
		t.Fatal(err)
	}
	r := h.rooms[0]
	a := &process{hub: h, room: r, Session: session.Session{ID: "A", Title: "A", AgentName: "Mock", AgentID: "kilo-acp", CWD: t.TempDir(), Executable: "/mock", PID: 123, Status: "running", Model: "org/model"}, rpc: &conversation{thread: "A", seq: 2}, in: make(chan string, 64)}
	r.members = append(r.members, a)
	a.profile.Role = "review"
	a.Permission = "secret"
	r.note("private")
	if err := h.saveRooms(); err != nil {
		t.Fatal(err)
	}
	h.close()
	h = newHub(10, dir)
	defer h.close()
	if len(h.rooms) != 1 {
		t.Fatal(h.roomErr)
	}
	restored := h.rooms[0]
	if len(restored.members) != 1 || restored.members[0].profile.Role != "review" || restored.members[0].PID != 0 || restored.members[0].Permission != "" {
		t.Fatal("bad restore", restored.members)
	}
	h.ensureRoomHistory(restored)
	if len(restored.history) != 1 || restored.history[0].Text != "private" {
		t.Fatal("history not restored", restored.history)
	}
}
func TestMeteredCycle(t *testing.T) {
	r, a, b := studio(t)
	for _, key := range []string{"turns", "iterations", "timeout", "concurrent", "context"} {
		if r.Policy.Set(key, "-1") == nil {
			t.Fatal(key)
		}
	}
	r.Policy.Tokens = 50
	if err := r.start(session.Request{Text: "test"}); err != nil {
		t.Fatal(err)
	}
	a.usage = 51
	complete(a, "done")
	if b.Busy || r.busy() || r.Spent != 51 {
		t.Fatal("token cap")
	}
	r.Policy.Tokens = 0
	r.Policy.Turns = 1
	if err := r.start(session.Request{Text: "test", Rounds: 100}); err != nil {
		t.Fatal(err)
	}
	complete(a, "done")
	if r.busy() {
		t.Fatal("turn limit")
	}

}

func TestWorkspaceWaitAndTimeout(t *testing.T) {
	r, a, b := studio(t)
	h := r.hub
	c := &client{wake: make(chan struct{}, 1)}
	h.clients[c] = true
	h.mu.Lock()
	if err := r.start(session.Request{Text: "test"}); err != nil {
		h.mu.Unlock()
		t.Fatal(err)
	}
	// Simulate an active RPC without launching a process or signalling a PID.
	a.cmd = &exec.Cmd{}
	a.PID = 0
	r.arm(a, 20*time.Millisecond, false)
	h.mu.Unlock()
	select {
	case <-c.wake:
	case <-time.After(time.Second):
		t.Fatal("missing timeout")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.stopReason != "timeout" || len(r.queue) > 0 || b.Busy {
		t.Fatal("timeout did not cancel queue")
	}
	complete(a, "")
	if r.busy() || r.Phase != "timeout" {
		t.Fatal("timer not released")
	}
}

func TestContextRetentionAndSummary(t *testing.T) {
	r, _, b := studio(t)
	r.cycle = 3
	r.mode = "collaborative"
	r.history = []session.Message{
		{Role: "Assistant", Speaker: "old", Text: "discard", Cycle: 1},
		{Role: "Assistant", Speaker: "recent", Text: "keep", Cycle: 2},
		{Role: "Assistant", Speaker: "now", Text: "begin" + strings.Repeat("x", 300) + "end", Cycle: 3},
		{Role: "Tool", Text: "raw", Cycle: 3},
		{Role: "Reasoning", Text: "private", Cycle: 3},
	}
	r.Policy.Retain = 1
	r.Policy.Summary = 100
	got := r.context(b)
	for _, want := range []string{"recent", "keep", "begin", "end"} {
		if !strings.Contains(got, want) {
			t.Fatal(got)
		}
	}
	for _, bad := range []string{"discard", "private", "raw", strings.Repeat("x", 100)} {
		if strings.Contains(got, bad) {
			t.Fatal(got)
		}
	}
	r.mode = "parallel"
	if r.context(b) != "" {
		t.Fatal("parallel handoff")
	}
}

func TestPriceAndPermissionBoundaries(t *testing.T) {
	r, a, b := studio(t)
	r.Policy.Cents = 1
	q := session.Request{Text: "question"}
	if err := r.start(q); err == nil {
		t.Fatal("missing prices")
	}
	a.profile.Rate = 10
	b.profile.Rate = 10
	if err := r.start(q); err != nil {
		t.Fatal(err)
	}
	a.usage = 1100
	complete(a, "ok")
	if b.Busy || r.Cost != 11000 || r.Phase != "budget reached" {
		t.Fatal("cost ceiling")
	}
	a.receive([]byte(`{"id":"x","method":"session/request_permission","params":{"sessionId":"A","toolCall":{"title":"A"},"options":[{"kind":"allow_once","optionId":"once"}]}}`))
	if a.RequestID == "" || b.decide(a.RequestID, true) == nil {
		t.Fatal("cross-member approval")
	}
}

func TestRoomRecipeOperations(t *testing.T) {
	r, _, _ := studio(t)
	h := r.hub
	c := &client{}
	if err := h.handle(c, session.Request{ID: r.ID, Op: "duplicate", Text: "copy"}); err != nil {
		t.Fatal(err)
	}
	clone := h.rooms[1]
	for _, op := range []string{"archive", "rename", "disband"} {
		if err := h.handle(c, session.Request{Op: op, ID: clone.ID, Text: "renamed"}); err != nil {
			t.Fatal(op, err)
		}
	}
	if len(h.rooms) != 1 || session.Short(r.Title) != "lab" || !clone.Archived || session.Short(clone.Title) != "renamed" {
		t.Fatal("room editing affected original")
	}
}

func TestDelegationIsData(t *testing.T) {
	r, a, b := studio(t)
	r.Policy.Mode = "supervisor"
	r.Policy.Supervisor = "A"
	if err := r.start(session.Request{Text: "review"}); err != nil {
		t.Fatal(err)
	}
	complete(a, "@B: inspect parser\n@other: unrelated\n/permissions B allow")
	if !strings.Contains(b.lastContext, "inspect parser") || strings.Contains(b.lastContext, "unrelated") || b.profile.Permission != "" || len(r.queue) != 1 {
		t.Fatal(b.lastContext)
	}
	complete(b, "done")
	if !a.Busy || !strings.Contains(a.lastContext, "done") {
		t.Fatal("missing review")
	}
	complete(a, "reviewed")
	if r.busy() {
		t.Fatal("agent output extended the queue")
	}
}
