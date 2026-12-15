package supervisor

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kilocode/agentic/internal/session"
)

func TestRoomGeneratedName(t *testing.T) {
	h := newHub(10, filepath.Join(t.TempDir(), "recent.json"))
	c := &client{}
	if err := h.newRoom(c, session.Request{Text: "Studio"}); err != nil {
		t.Fatal(err)
	}
	r := h.rooms[0]
	if r.UUID == "" || r.Title != session.Name("Studio", "ROOM", r.UUID) || session.Short(r.Title) != "studio" {
		t.Fatal(r.Title, r.UUID)
	}
	if err := h.newRoom(c, session.Request{Text: "studio"}); err == nil {
		t.Fatal("duplicate room name accepted")
	}
	uuid := r.UUID
	if err := h.handle(c, session.Request{ID: r.ID, Op: "rename", Text: "My Lab"}); err != nil {
		t.Fatal(err)
	}
	if r.UUID != uuid || r.Title != session.Name("My Lab", "ROOM", uuid) {
		t.Fatal(r.Title, r.UUID)
	}
	if err := h.saveRooms(); err != nil {
		t.Fatal(err)
	}
	again := newHub(10, h.recent)
	again.loadRooms()
	if len(again.rooms) != 1 || again.rooms[0].Title != r.Title || again.rooms[0].UUID != uuid {
		t.Fatal("persistence", again.rooms)
	}
}

func TestRoomTurns(t *testing.T) {
	h := newHub(100, "")
	c := &client{}
	if err := h.newRoom(c, session.Request{Text: "studio"}); err != nil {
		t.Fatal(err)
	}
	r := h.rooms[0]
	if err := h.handle(c, session.Request{ID: r.ID, Op: "add"}); err == nil {
		t.Fatal("non ACP accepted")
	}
	for _, name := range []string{"a", "b"} {
		r.members = append(r.members, &process{Session: session.Session{AgentID: "kilo-acp", Title: name, Status: "running", PID: 123}, rpc: &conversation{thread: "t", seq: 2}, room: r, in: make(chan string, 16)})
	}
	a, b := r.members[0], r.members[1]
	receive := func(p *process, data string) { p.receive([]byte(data)); r.advance(p) }
	finish := func(p *process, reason string) {
		receive(p, fmt.Sprintf(`{"id":%d,"result":{"stopReason":"%s"}}`, p.rpc.seq, reason))
	}
	if err := r.start(session.Request{Text: "debate", Prefix: "hidden", Rounds: 2}); err != nil {
		t.Fatal(err)
	}
	if len(a.in) != 1 || !strings.Contains(<-a.in, "hidden") || len(b.in) != 0 {
		t.Fatal("ordering")
	}
	a.add("Tool", "private", false)
	a.add("Assistant", "first", true)
	a.add("Assistant", " reply", true)
	receive(a, `{"id":2,"result":{"stopReason":"end_turn"}}`)
	if len(b.in) > 0 {
		t.Fatal("stale response advanced queue")
	}
	receive(a, `{"id":"req","method":"session/request_permission","params":{"sessionId":"t","toolCall":{"title":"test"},"options":[{"kind":"allow_once","optionId":"yes"}]}}`)
	v := h.snapshot(c)
	if v.Rooms[0].State() != "approval" || strings.Contains(fmt.Sprint(v.Messages), "hidden") {
		t.Fatal(v)
	}
	if err := h.handle(c, session.Request{ID: r.ID, Op: "deny", Token: v.Rooms[0].RequestID}); err != nil {
		t.Fatal(err)
	}
	<-a.in
	finish(a, "end_turn")
	if len(b.in) != 1 {
		t.Fatal("missing handoff")
	}
	if msg := <-b.in; !strings.Contains(msg, "first reply") || strings.Contains(msg, "private") || strings.Count(msg, "hidden") != 1 {
		t.Fatal(msg)
	}
	finish(b, "end_turn")
	finish(a, "end_turn")
	finish(b, "end_turn")
	if r.snapshot().Busy || len(a.in) != 1 || len(b.in) != 1 || r.prefix != "" {
		t.Fatal("round limit")
	}
	if err := r.start(session.Request{Text: "again", Rounds: 3}); err != nil {
		t.Fatal(err)
	}
	if err := h.handle(c, session.Request{ID: r.ID, Op: "interrupt"}); err != nil {
		t.Fatal(err)
	}
	finish(a, "cancelled")
	if len(b.in) != 1 || r.snapshot().Busy {
		t.Fatal("cancel did not stop queue")
	}
	if err := r.start(session.Request{Text: "solo", Target: "b"}); err != nil || len(b.in) != 2 {
		t.Fatal("target", err)
	}
	b.add("Assistant", "last public answer", false)
	finish(b, "end_turn")
	if err := h.handle(c, session.Request{ID: r.ID, Op: "lead", Text: "b"}); err != nil || r.members[0] != b {
		t.Fatal("reorder", err)
	}
	for len(a.in) > 0 {
		<-a.in
	}
	if err := r.start(session.Request{Text: "review", Relay: true, Target: "a"}); err != nil || len(a.in) != 1 || !strings.Contains(<-a.in, "last public answer") {
		t.Fatal("relay", err)
	}
	finish(a, "end_turn")
	if r.snapshot().Busy {
		t.Fatal("unexpected continuation")
	}
}
