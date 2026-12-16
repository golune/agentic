package supervisor

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/utility"
)

func drain(t *testing.T, in chan string, want string) string {
	t.Helper()
	select {
	case got := <-in:
		if !strings.Contains(got, want) {
			t.Fatalf("want %s, got %s", want, got)
		}
		return got
	default:
		t.Fatalf("missing %s", want)
		return ""
	}
}

func TestACPResumeReplaysIgnoredAndFallback(t *testing.T) {
	h := newHub(10, t.TempDir())
	defer h.close()
	newProcess := func(id, resume string) *process {
		p := &process{
			hub:          h,
			agentSession: resume,
			Session:      session.Session{ID: id, UUID: "uuid-" + id, Title: "t", AgentID: "kilo-acp", CWD: "/tmp", Initializing: true},
			rpc:          &conversation{resume: resume, resuming: true, history: []session.Message{{ID: 1, Role: "You", Text: "kept"}}},
			in:           make(chan string, 16),
		}
		h.sessions = append(h.sessions, p)
		h.save()
		return p
	}

	p := newProcess("s1", "acp-old")
	p.Model = "model-one"
	p.initialize()
	drain(t, p.in, "initialize")
	p.receive([]byte(`{"id":1,"result":{"protocolVersion":1}}`))
	raw := drain(t, p.in, `"method":"session/load"`)
	if !strings.Contains(raw, `"sessionId":"acp-old"`) || !strings.Contains(raw, `"mcpServers":[]`) {
		t.Fatal(raw)
	}
	// Replay updates before session/load completes must not alter visible history.
	p.receive([]byte(`{"method":"session/update","params":{"sessionId":"acp-old","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"replayed"}}}}`))
	if len(p.rpc.history) != 1 || p.rpc.history[0].Text != "kept" {
		t.Fatalf("replay changed history: %+v", p.rpc.history)
	}
	p.receive([]byte(`{"id":2,"result":{"sessionId":"acp-old"}}`))
	if p.rpc.loading || p.rpc.resuming || p.rpc.thread != "acp-old" || p.agentSession != "acp-old" {
		t.Fatal("resume state", p.rpc, p.agentSession)
	}
	drain(t, p.in, `"method":"session/set_config_option"`)
	if !p.Initializing {
		t.Fatal("initialization ended before model configuration response")
	}
	p.receive([]byte(`{"id":3,"result":{}}`))
	if p.Initializing || p.Busy {
		t.Fatal("initialization did not complete after model configuration")
	}
	records, err := h.store.LoadSessions(20)
	if err != nil || len(records) == 0 || records[0].AgentSession != "acp-old" || records[0].UUID != "uuid-s1" {
		t.Fatalf("persisted resume state: %v %+v", err, records)
	}

	p2 := newProcess("s2", "acp-missing")
	p2.initialize()
	drain(t, p2.in, "initialize")
	p2.receive([]byte(`{"id":1,"result":{"protocolVersion":1}}`))
	drain(t, p2.in, `"method":"session/load"`)
	p2.receive([]byte(`{"id":2,"error":{"message":"unknown session"}}`))
	raw = drain(t, p2.in, `"method":"session/new"`)
	if strings.Contains(raw, "acp-missing") || p2.agentSession != "" {
		t.Fatal("fallback reused missing session", raw, p2.agentSession)
	}
	p2.receive([]byte(`{"id":3,"result":{"sessionId":"acp-new"}}`))
	if p2.rpc.thread != "acp-new" || p2.agentSession != "acp-new" || p2.Initializing {
		t.Fatal("fallback state", p2.rpc.thread, p2.agentSession, p2.Initializing)
	}
}

func TestCodexResumeAndFallback(t *testing.T) {
	h := newHub(10, t.TempDir())
	defer h.close()
	newProcess := func(id, resume string) *process {
		p := &process{
			hub:          h,
			agentSession: resume,
			Session:      session.Session{ID: id, UUID: "uuid-" + id, Title: "t", AgentID: "codex-rpc", CWD: "/tmp", Initializing: true},
			rpc:          &conversation{resume: resume, resuming: true, history: []session.Message{{ID: 1, Role: "You", Text: "kept"}}},
			in:           make(chan string, 16),
		}
		h.sessions = append(h.sessions, p)
		h.save()
		return p
	}

	p := newProcess("s1", "thread-old")
	p.Model = "model-one"
	p.initialize()
	drain(t, p.in, "initialize")
	p.receive([]byte(`{"id":1,"result":{}}`))
	drain(t, p.in, `"method":"initialized"`)
	raw := drain(t, p.in, `"method":"thread/resume"`)
	if !strings.Contains(raw, `"threadId":"thread-old"`) || !strings.Contains(raw, `"model":"model-one"`) {
		t.Fatal(raw)
	}
	p.receive([]byte(`{"id":2,"result":{"thread":{"id":"thread-old"}}}`))
	if p.rpc.thread != "thread-old" || p.rpc.resuming || p.agentSession != "thread-old" || p.Initializing {
		t.Fatal("resume state", p.rpc.thread, p.agentSession, p.Initializing)
	}
	records, err := h.store.LoadSessions(20)
	if err != nil || len(records) == 0 || records[0].AgentSession != "thread-old" {
		t.Fatalf("persisted resume state: %v %+v", err, records)
	}

	p2 := newProcess("s2", "thread-missing")
	p2.initialize()
	drain(t, p2.in, "initialize")
	p2.receive([]byte(`{"id":1,"result":{}}`))
	drain(t, p2.in, "initialized")
	drain(t, p2.in, `"method":"thread/resume"`)
	p2.receive([]byte(`{"id":2,"error":{"message":"unknown thread"}}`))
	raw = drain(t, p2.in, `"method":"thread/start"`)
	if strings.Contains(raw, "thread-missing") || p2.agentSession != "" {
		t.Fatal("fallback reused missing thread", raw, p2.agentSession)
	}
	p2.receive([]byte(`{"id":3,"result":{"thread":{"id":"thread-new"}}}`))
	if p2.rpc.thread != "thread-new" || p2.agentSession != "thread-new" {
		t.Fatal("fallback state", p2.rpc.thread, p2.agentSession)
	}
}

func TestHistoryPersistsReloadsAndRestartClears(t *testing.T) {
	dir := t.TempDir()
	h := newHub(10, dir)
	p := &process{
		hub:           h,
		historyLoaded: true,
		agentSession:  "thread-1",
		ptySession:    "pty-1",
		Session:       session.Session{ID: "s1", UUID: "uuid-1", Title: "agentic-test-rpc-uuid-1", AgentID: "codex-rpc", AgentName: "Codex", Executable: "/bin/true", CWD: "/tmp"},
		rpc:           &conversation{thread: "thread-1"},
	}
	h.sessions = []*process{p}
	h.save()
	p.add("You", "hello", false)
	p.add("Assistant", "world", false)
	p.add("Assistant", "!", true)
	h.close()

	h = newHub(10, dir)
	defer h.close()
	if len(h.sessions) != 1 {
		t.Fatal(h.sessions)
	}
	restored := h.sessions[0]
	if restored.UUID != "uuid-1" || restored.agentSession != "thread-1" || restored.ptySession != "pty-1" || restored.rpc != nil {
		t.Fatalf("restored metadata/lazy state: %+v rpc=%+v", restored.Session, restored.rpc)
	}
	c := &client{active: restored.ID}
	snap := h.snapshot(c)
	if len(snap.Messages) != 2 || snap.Messages[0].Text != "hello" || snap.Messages[1].Text != "world!" {
		t.Fatalf("restored history: %+v", snap.Messages)
	}
	h.resetConversation(restored)
	if restored.agentSession != "" || restored.ptySession != "" || len(restored.rpc.history) != 0 {
		t.Fatal("reset did not clear memory")
	}
	if messages, err := h.store.LoadHistory("session", restored.ID); err != nil || len(messages) != 0 {
		t.Fatalf("reset did not clear visible history: %v %+v", err, messages)
	}
	records, err := h.store.LoadSessions(20)
	if err != nil || len(records) != 1 || records[0].AgentSession != "" || records[0].PTYSession != "" || records[0].UUID != "uuid-1" {
		t.Fatalf("reset metadata: %v %+v", err, records)
	}
}

func TestPTYSessionExtractionAndInferenceFallback(t *testing.T) {
	h := newHub(10, t.TempDir())
	defer h.close()
	p := &process{hub: h, Session: session.Session{ID: "s1", UUID: "uuid-s1", Title: "t", AgentID: "codex", Executable: "/bin/codex", CWD: "/tmp"}}
	h.sessions = []*process{p}
	h.capturePTYSession(p, "codex resume 12345678-abcd-4abc-9def-1234567890ab\n")
	if p.ptySession != "12345678-abcd-4abc-9def-1234567890ab" {
		t.Fatal(p.ptySession)
	}
	records, err := h.store.LoadSessions(20)
	if err != nil || len(records) != 1 || records[0].PTYSession != p.ptySession {
		t.Fatalf("persisted PTY ID: %v %+v", err, records)
	}

	// No hint or no configured utility means no inference call.
	var calls atomic.Int32
	h.inference = utility.Service{Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		return httpResponse(r, `{"choices":[{"message":{"content":"{\"session_id\":\"inferred-1234\"}"},"finish_reason":"stop"}]}`), nil
	})}}
	h.utility = utility.Config{Provider: "openai", Model: "gpt-4o-mini", AllowPaid: true, Timeout: 5}
	h.hasUtility = true
	h.capturePTYSession(p, "plain output without hints\n")
	time.Sleep(30 * time.Millisecond)
	if calls.Load() != 0 {
		t.Fatal("inference called without resume hint")
	}

	p2 := &process{hub: h, Session: session.Session{ID: "s2", UUID: "uuid-s2", Title: "t2", AgentID: "codex", Executable: "/bin/codex", CWD: "/tmp"}}
	h.sessions = append(h.sessions, p2)
	t.Setenv("OPENAI_API_KEY", "fixture")
	h.capturePTYSession(p2, "To continue this chat use the reported session.\n")
	deadline := time.Now().Add(2 * time.Second)
	for {
		h.mu.Lock()
		id := p2.ptySession
		h.mu.Unlock()
		if id == "inferred-1234" {
			break
		}
		if id != "" || time.Now().After(deadline) {
			t.Fatalf("inference fallback failed: %q calls=%d", id, calls.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func httpResponse(r *http.Request, body string) *http.Response {
	if strings.HasSuffix(r.URL.Path, "/models") {
		body = `{"data":[{"id":"gpt-4o-mini","pricing":{"prompt":"0","completion":"0"}}]}`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header), Request: r}
}
