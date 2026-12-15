package supervisor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kilocode/agentic/internal/session"
)

func toolTestProcess(id, thread string) *process {
	return &process{
		Session: session.Session{ID: id, AgentID: "kilo-acp", CWD: "/work"},
		rpc:     &conversation{thread: thread},
		in:      make(chan string, 64),
	}
}

func acpSend(p *process, update string) {
	b := fmt.Sprintf(`{"method":"session/update","params":{"sessionId":%q,"update":%s}}`, p.rpc.thread, update)
	p.receive([]byte(b))
}

func acpText(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestACPToolCallLifecycleSingleEntry(t *testing.T) {
	p := toolTestProcess("agent", "session")
	title := acpText("Locate stub lines")
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call","toolCallId":"call-1","title":%s,"kind":"search","status":"pending"}`, title))
	if len(p.rpc.history) != 1 {
		t.Fatalf("created %d entries", len(p.rpc.history))
	}
	id := p.rpc.history[0].ID
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":%s}}]}`, acpText("running output")))
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","status":"completed","content":[{"type":"content","content":{"type":"text","text":%s}}]}`, acpText("found 2 matches")))
	if len(p.rpc.history) != 1 {
		t.Fatalf("lifecycle produced %d entries", len(p.rpc.history))
	}
	m := p.rpc.history[0]
	if m.ID != id || m.Role != "Tool" || m.ToolStatus != "completed" || m.ToolTitle != "Locate stub lines" || m.ToolKind != "search" {
		t.Fatalf("bad entry: %+v", m)
	}
	if m.ToolOutput != "found 2 matches" {
		t.Fatalf("bad output %q", m.ToolOutput)
	}
	if m.ToolStartedMs == 0 || m.ToolEndedMs < m.ToolStartedMs {
		t.Fatalf("bad timing: %d %d", m.ToolStartedMs, m.ToolEndedMs)
	}
}

func TestACPToolRepeatedUpdatesAndSnapshots(t *testing.T) {
	p := toolTestProcess("agent", "session")
	content := `[{"type":"content","content":{"type":"text","text":"line one\nline two\n"}}]`
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call","toolCallId":"call-1","title":"Run command","status":"in_progress","content":%s}`, content))
	for range 3 {
		acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","status":"in_progress","content":%s}`, content))
	}
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","status":"completed","content":%s}`, content))
	if len(p.rpc.history) != 1 {
		t.Fatalf("duplicate entries: %d", len(p.rpc.history))
	}
	if got := p.rpc.history[0].ToolOutput; got != "line one\nline two\n" {
		t.Fatalf("output duplicated: %q", got)
	}

	// Growing complete snapshots reconcile to the newest snapshot.
	q := toolTestProcess("agent", "session")
	acpSend(q, `{"sessionUpdate":"tool_call","toolCallId":"c","title":"Stream","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":"a\n"}}]}`)
	acpSend(q, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":"a\nb\n"}}]}`)
	acpSend(q, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"completed","content":[{"type":"content","content":{"type":"text","text":"a\nb\n"}}]}`)
	if len(q.rpc.history) != 1 || q.rpc.history[0].ToolOutput != "a\nb\n" {
		t.Fatalf("snapshot growth: %+v", q.rpc.history)
	}
}

func TestACPToolLegitimateRepeatedOutput(t *testing.T) {
	p := toolTestProcess("agent", "session")
	text := "same line\nsame line\nsame line\n"
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call","toolCallId":"c","title":"Repeat","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":%s}}]}`, acpText(text)))
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"completed","content":[{"type":"content","content":{"type":"text","text":%s}}]}`, acpText(text)))
	if strings.Count(p.rpc.history[0].ToolOutput, "same line") != 3 {
		t.Fatalf("legitimate repeated lines lost: %q", p.rpc.history[0].ToolOutput)
	}
}

func TestACPToolDistinctCallsRemainSeparate(t *testing.T) {
	p := toolTestProcess("agent", "session")
	same := `[{"type":"content","content":{"type":"text","text":"ok\n"}}]`
	for _, id := range []string{"call-a", "call-b"} {
		acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call","toolCallId":%q,"title":"Run ls","kind":"execute","status":"in_progress","rawInput":{"command":"ls -la"},"content":%s}`, id, same))
		acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":%q,"status":"completed"}`, id))
	}
	if len(p.rpc.history) != 2 {
		t.Fatalf("distinct calls merged: %d", len(p.rpc.history))
	}
	if p.rpc.history[0].ToolCallID != "call-a" || p.rpc.history[1].ToolCallID != "call-b" {
		t.Fatalf("ids lost: %+v", p.rpc.history)
	}
	for _, m := range p.rpc.history {
		if m.ToolOutput != "ok\n" {
			t.Fatalf("separate output lost: %q", m.ToolOutput)
		}
	}
}

func TestACPToolSameIDDifferentAgents(t *testing.T) {
	r := &room{}
	makeProcess := func(id, thread, title string) *process {
		return &process{
			room:    r,
			Session: session.Session{ID: id, Title: title, AgentID: "kilo-acp", AgentName: "Kilo", CWD: "/work"},
			rpc:     &conversation{thread: thread},
			in:      make(chan string, 16),
		}
	}
	a := makeProcess("agent-a", "thread-a", "A")
	b := makeProcess("agent-b", "thread-b", "B")
	c := makeProcess("agent-c", "thread-c", "C")
	for _, p := range []*process{a, b, c} {
		acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call","toolCallId":"shared-id","title":"Run %s","status":"pending"}`, p.Title))
	}
	if len(r.history) != 3 {
		t.Fatalf("agents merged: %d", len(r.history))
	}
	acpSend(a, `{"sessionUpdate":"tool_call_update","toolCallId":"shared-id","status":"completed","content":[{"type":"content","content":{"type":"text","text":"A only"}}]}`)
	if len(r.history) != 3 {
		t.Fatalf("update added entry: %d", len(r.history))
	}
	for _, m := range r.history {
		if m.ToolOwner == "agent-a" && (m.ToolStatus != "completed" || m.ToolOutput != "A only") {
			t.Fatalf("wrong A entry: %+v", m)
		}
		if m.ToolOwner != "agent-a" && (m.ToolStatus != "pending" || m.ToolOutput != "") {
			t.Fatalf("wrong other entry: %+v", m)
		}
	}
	// Same agent identity with a different ACP session also stays separate.
	d := makeProcess("agent-a", "thread-other", "A")
	acpSend(d, `{"sessionUpdate":"tool_call","toolCallId":"shared-id","title":"Other session","status":"pending"}`)
	if len(r.history) != 4 {
		t.Fatalf("sessions merged: %d", len(r.history))
	}
}

func TestACPToolUpdateBeforeCreateAndStatusOrdering(t *testing.T) {
	p := toolTestProcess("agent", "session")
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","title":"Provisional","kind":"execute","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":"partial\n"}}]}`)
	if len(p.rpc.history) != 1 || p.rpc.history[0].ToolStatus != "in_progress" {
		t.Fatalf("provisional: %+v", p.rpc.history)
	}
	acpSend(p, `{"sessionUpdate":"tool_call","toolCallId":"c","title":"Created","status":"pending"}`)
	if len(p.rpc.history) != 1 {
		t.Fatalf("creation duplicated: %d", len(p.rpc.history))
	}
	m := p.rpc.history[0]
	if m.ToolTitle != "Created" || m.ToolStatus != "in_progress" || m.ToolOutput != "partial\n" {
		t.Fatalf("late creation regressed state: %+v", m)
	}
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"completed"}`)
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","title":"Stale","status":"in_progress","rawInput":{"command":"old"},"content":[{"type":"content","content":{"type":"text","text":"partial\nlate\n"}}]}`)
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"pending"}`)
	m = p.rpc.history[0]
	if m.ToolStatus != "completed" || m.ToolTitle != "Created" || strings.Contains(m.ToolInput, "old") {
		t.Fatalf("terminal state or metadata reverted: %+v", m)
	}
	if m.ToolOutput != "partial\nlate\n" {
		t.Fatalf("late output discarded: %q", m.ToolOutput)
	}
}

func TestACPToolLateOutputAfterCompletion(t *testing.T) {
	p := toolTestProcess("agent", "session")
	acpSend(p, `{"sessionUpdate":"tool_call","toolCallId":"c","title":"bash","kind":"execute","status":"pending"}`)
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"completed"}`)
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":"final output\n"}}]}`)
	if len(p.rpc.history) != 1 {
		t.Fatalf("late output created an entry: %d", len(p.rpc.history))
	}
	m := p.rpc.history[0]
	if m.ToolStatus != "completed" || m.ToolOutput != "final output\n" {
		t.Fatalf("late output not reconciled: %+v", m)
	}
}

func TestACPToolMissingIDStaysSeparate(t *testing.T) {
	p := toolTestProcess("agent", "session")
	acpSend(p, `{"sessionUpdate":"tool_call","title":"bash","status":"pending"}`)
	acpSend(p, `{"sessionUpdate":"tool_call_update","title":"bash","status":"completed"}`)
	if len(p.rpc.history) != 2 {
		t.Fatalf("missing IDs merged: %+v", p.rpc.history)
	}
	if p.rpc.history[0].ToolCallID == p.rpc.history[1].ToolCallID {
		t.Fatalf("missing IDs reused: %+v", p.rpc.history)
	}
}

func TestACPToolPartialUpdatePreservesMetadata(t *testing.T) {
	p := toolTestProcess("agent", "session")
	acpSend(p, `{"sessionUpdate":"tool_call","toolCallId":"c","title":"Inspect","kind":"read","status":"in_progress","rawInput":{"command":"sed -n '1,20p' a.go","cwd":"/work/sub"},"locations":[{"path":"a.go","line":1}],"content":[{"type":"content","content":{"type":"text","text":"code\n"}}]}`)
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"c","status":"completed"}`)
	m := p.rpc.history[0]
	if m.ToolTitle != "Inspect" || m.ToolKind != "read" || m.ToolCWD != "/work/sub" || !strings.Contains(m.ToolInput, "sed -n") || !strings.Contains(m.ToolLocations, "a.go") || m.ToolOutput != "code\n" || m.ToolStatus != "completed" {
		t.Fatalf("partial update lost fields: %+v", m)
	}
}

func TestACPToolDisconnectKeepsAvailableState(t *testing.T) {
	r := &room{}
	p := &process{room: r, Session: session.Session{ID: "a", Title: "A", AgentID: "kilo-acp", AgentName: "Kilo", CWD: "/work"}, rpc: &conversation{thread: "t"}, in: make(chan string, 8)}
	acpSend(p, `{"sessionUpdate":"tool_call","toolCallId":"c","title":"Build","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":"step 1\n"}}]}`)
	// The process stops before a terminal tool update arrives.
	p.PID, p.Busy, p.Phase = 0, false, "failed"
	if len(r.history) != 1 {
		t.Fatalf("entries: %d", len(r.history))
	}
	m := r.history[0]
	if m.ToolStatus != "in_progress" || m.ToolOutput != "step 1\n" || m.ToolEndedMs != 0 {
		t.Fatalf("disconnect fabricated or lost state: %+v", m)
	}
}

func TestACPToolConcurrentInterleavedUpdates(t *testing.T) {
	r := &room{}
	p := &process{room: r, Session: session.Session{ID: "a", Title: "A", AgentID: "kilo-acp", AgentName: "Kilo", CWD: "/work"}, rpc: &conversation{thread: "t"}, in: make(chan string, 8)}
	var mu sync.Mutex
	var wg sync.WaitGroup
	const calls = 8
	for i := range calls {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("call-%d", i)
			for _, status := range []string{"pending", "in_progress", "completed"} {
				update := fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":%q,"title":"Tool %d","status":%q,"content":[{"type":"content","content":{"type":"text","text":%q}}]}`, id, i, status, fmt.Sprintf("output-%d\n", i))
				mu.Lock()
				acpSend(p, update)
				_ = r.snapshot()
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if len(r.history) != calls {
		t.Fatalf("want %d entries, got %d", calls, len(r.history))
	}
	seen := map[string]bool{}
	for _, m := range r.history {
		if seen[m.ToolCallID] || m.ToolStatus != "completed" || !strings.Contains(m.ToolOutput, "output-") {
			t.Fatalf("bad entry: %+v", m)
		}
		seen[m.ToolCallID] = true
	}
}

func TestACPToolRestoredHistoryReconciliation(t *testing.T) {
	legacy := []session.Message{
		{ID: 10, Role: "Tool", ToolOwner: "a", ToolSession: "t", ToolCallID: "c1", ToolTitle: "grep", ToolStatus: "pending", ToolOutput: "out\n"},
		{ID: 11, Role: "Tool", ToolOwner: "a", ToolSession: "t", ToolCallID: "c1", ToolTitle: "grep", ToolStatus: "completed", ToolOutput: "out\n"},
		{ID: 12, Role: "Tool", ToolOwner: "a", ToolSession: "t", ToolCallID: "c2", ToolTitle: "grep", ToolStatus: "completed", ToolOutput: "out\n"},
		{ID: 13, Role: "You", Text: "prompt"},
	}
	raw, _ := json.Marshal(legacy)
	var restored []session.Message
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	merged := reconcileStoredHistory(restored)
	if len(merged) != 3 {
		t.Fatalf("legacy duplicates not reconciled safely: %d", len(merged))
	}
	if merged[0].ToolCallID != "c1" || merged[0].ToolStatus != "completed" || merged[0].ID != 10 {
		t.Fatalf("merged entry: %+v", merged[0])
	}
	if merged[1].ToolCallID != "c2" {
		t.Fatalf("identical text merged different IDs: %+v", merged[1])
	}

	// A restored transcript rebuilds its index and updates in place.
	p := &process{Session: session.Session{ID: "a", AgentID: "kilo-acp"}, rpc: &conversation{thread: "t", history: []session.Message{{
		ID: 99, Role: "Tool", ToolOwner: "a", ToolSession: "t", ToolCallID: "restored", ToolTitle: "Old", ToolStatus: "in_progress", ToolOutput: "kept\n",
	}}}}
	acpSend(p, `{"sessionUpdate":"tool_call_update","toolCallId":"restored","status":"completed","content":[{"type":"content","content":{"type":"text","text":"kept\n"}}]}`)
	if len(p.rpc.history) != 1 || p.rpc.history[0].ID != 99 || p.rpc.history[0].ToolOutput != "kept\n" || p.rpc.history[0].ToolStatus != "completed" {
		t.Fatalf("restored update duplicated: %+v", p.rpc.history)
	}
	if p.rpc.toolIndex.pos[99] != 0 {
		t.Fatalf("index not rebuilt: %+v", p.rpc.toolIndex)
	}
}

func TestACPToolCollaborativePipelineEndToEnd(t *testing.T) {
	r, a, _ := studio(t)
	if err := r.start(session.Request{Text: "check the build"}); err != nil {
		t.Fatal(err)
	}
	send := func(update string) {
		acpSend(a, update)
		r.advance(a)
	}
	send(`{"sessionUpdate":"tool_call","toolCallId":"call-1","title":"bash","kind":"execute","status":"pending"}`)
	entryID := r.history[len(r.history)-1].ID
	command := `{"command":"cd /project && python3 check.py"}`
	send(fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","rawInput":%s,"status":"in_progress"}`, command))
	for range 4 {
		send(fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","rawInput":%s,"status":"in_progress"}`, command))
	}
	send(fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","title":"Retest with longer deadline","rawInput":%s,"status":"in_progress"}`, command))
	send(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","status":"completed"}`)
	send(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","content":[{"type":"content","content":{"type":"text","text":"all checks passed\n"}}]}`)
	// A repeated completion notification must not add another entry.
	send(`{"sessionUpdate":"tool_call_update","toolCallId":"call-1","status":"completed"}`)

	toolsIn := func(messages []session.Message) []session.Message {
		var out []session.Message
		for _, m := range messages {
			if isToolCallMessage(m) {
				out = append(out, m)
			}
			if m.Role == "Output" {
				t.Fatalf("unexpected standalone output: %+v", m)
			}
		}
		return out
	}
	tools := toolsIn(r.history)
	if len(tools) != 1 {
		t.Fatalf("collaborative lifecycle produced %d tool entries: %+v", len(tools), tools)
	}
	m := tools[0]
	if m.ID != entryID || m.ToolOwner != a.ID || m.ToolSession != a.rpc.thread || m.ToolCallID != "call-1" {
		t.Fatalf("identity changed: %+v", m)
	}
	if m.ToolTitle != "Retest with longer deadline" || m.ToolStatus != "completed" || m.ToolOutput != "all checks passed\n" || !strings.Contains(m.ToolInput, "python3 check.py") {
		t.Fatalf("final tool state wrong: %+v", m)
	}
	if m.Speaker == "" || m.ToolStartedMs == 0 || m.ToolEndedMs == 0 {
		t.Fatalf("missing collaborative metadata: %+v", m)
	}

	frame := r.hub.snapshot(&client{active: r.ID})
	projected := toolsIn(frame.Messages)
	if len(projected) != 1 || projected[0].ID != entryID || projected[0].ToolTitle != "Retest with longer deadline" || projected[0].ToolOutput != "all checks passed\n" {
		t.Fatalf("projection duplicated or changed entry: %+v", projected)
	}
}

func TestACPToolTraceDiagnostics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "acp.log")
	t.Setenv("AGENTIC_TRACE_ACP", path)
	r := &room{}
	p := &process{
		room:    r,
		Session: session.Session{ID: "agent1", Title: "agent1", AgentID: "kilo-acp", CWD: "/work"},
		rpc:     &conversation{thread: "acp-thread"},
		in:      make(chan string, 8),
	}
	update := `{"sessionUpdate":"tool_call","toolCallId":"call-1","title":"bash","status":"pending","rawInput":{"command":"echo TOP_SECRET_CMD"},"content":[{"type":"content","content":{"type":"text","text":"TOP_SECRET_OUTPUT"}}]}`
	acpSend(p, update)
	acpSend(p, update)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	log := string(data)
	for _, want := range []string{"seq=", "layer=acp", `event="tool_call"`, "layer=supervisor", "action=insert", "action=ignored", "layer=collaboration", "subsystem=room.history", "entry=", `call="call-1"`, "input_len=", "input_hash=", "output_len=", "output_hash="} {
		if !strings.Contains(log, want) {
			t.Fatalf("trace missing %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "TOP_SECRET") {
		t.Fatalf("trace leaked command or output content:\n%s", log)
	}
}

func TestACPToolKiloGrepSedFixture(t *testing.T) {
	p := toolTestProcess("kilo", "kilo-session")
	grep := "internal/ui/model.go:360: stub line\n"
	for range 3 {
		acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"kilo-a","title":"Locate stub lines","kind":"search","status":"in_progress","rawInput":{"command":"grep -rn stub internal/ui/model.go"},"content":[{"type":"content","content":{"type":"text","text":%s}}]}`, acpText(grep)))
	}
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"kilo-a","title":"Locate stub lines","kind":"search","status":"completed","rawInput":{"command":"grep -rn stub internal/ui/model.go"},"content":[{"type":"content","content":{"type":"text","text":%s}}],"rawOutput":{"exitCode":0}}`, acpText(grep)))

	sed := "package ui\n"
	acpSend(p, `{"sessionUpdate":"tool_call","toolCallId":"kilo-b","title":"Inspect rendering implementation","kind":"execute","status":"pending","rawInput":{"command":"sed -n '360,400p' internal/ui/model.go"}}`)
	for range 2 {
		acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"kilo-b","status":"in_progress","content":[{"type":"content","content":{"type":"text","text":%s}}]}`, acpText(sed)))
	}
	acpSend(p, fmt.Sprintf(`{"sessionUpdate":"tool_call_update","toolCallId":"kilo-b","status":"completed","content":[{"type":"content","content":{"type":"text","text":%s}}],"rawOutput":{"exitCode":0}}`, acpText(sed)))

	if len(p.rpc.history) != 2 {
		t.Fatalf("Kilo fixture produced %d entries: %+v", len(p.rpc.history), p.rpc.history)
	}
	g, s := p.rpc.history[0], p.rpc.history[1]
	if g.ToolCallID != "kilo-a" || g.ToolTitle != "Locate stub lines" || g.ToolStatus != "completed" || g.ToolOutput != grep || !g.ToolHasExit || g.ToolExitCode != 0 {
		t.Fatalf("grep entry: %+v", g)
	}
	if s.ToolCallID != "kilo-b" || s.ToolStatus != "completed" || s.ToolOutput != sed || s.ToolName != "sed" {
		t.Fatalf("sed entry: %+v", s)
	}
}
