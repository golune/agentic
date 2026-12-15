package supervisor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/utility"
)

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before deadline")
}

func waitStopped(t *testing.T, h *hub, p *process) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		h.mu.Lock()
		pid := p.PID
		h.mu.Unlock()
		if pid == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("process %s did not stop", p.ID)
}

func chatBody(t *testing.T, content string) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"choices": []map[string]any{{
			"message":       map[string]string{"content": content},
			"finish_reason": "stop",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInferredPTYResumeConfirmationAndLearnedReuse(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "fixture")
	dir := t.TempDir()
	script := filepath.Join(dir, "agent")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec sleep 30\n"), 0700); err != nil {
		t.Fatal(err)
	}
	h := newHub(10, filepath.Join(dir, "state"))
	defer h.close()
	var calls atomic.Int32
	plan := `{"session_id":"flagid-1234","resume_args":["--resume","{session}"],"extract_pattern":"(flagid-[a-z0-9]+)"}`
	h.inference = utility.Service{Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			return httpResponse(r, ""), nil
		}
		calls.Add(1)
		return httpResponse(r, chatBody(t, plan)), nil
	})}}
	h.utility = utility.Config{Provider: "openai", Model: "gpt-4o-mini", AllowPaid: true, Timeout: 5}
	h.hasUtility = true

	p := &process{hub: h, Session: session.Session{ID: "s1", UUID: "uuid-s1", Title: "t", AgentID: "codex", Executable: script, CWD: dir, Model: "org/m"}, w: 80, h: 24}
	h.sessions = []*process{p}
	h.capturePTYSession(p, "To continue this chat, note flagid-1234\n")
	waitFor(t, func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return p.ptySession != ""
	})
	if p.ptySession != "flagid-1234" || p.ptyProposal == nil || !p.ptyInferred {
		t.Fatalf("inference proposal missing: session=%q proposal=%+v inferred=%v", p.ptySession, p.ptyProposal, p.ptyInferred)
	}
	if calls.Load() != 1 {
		t.Fatalf("inference calls = %d", calls.Load())
	}

	h.mu.Lock()
	err := h.launch(p)
	h.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		h.mu.Lock()
		if p.PID != 0 {
			p.restart = false
			h.terminate(p)
		}
		h.mu.Unlock()
		waitStopped(t, h, p)
	}()
	h.mu.Lock()
	pending := p.resumeConfirm != nil
	h.mu.Unlock()
	if !pending {
		t.Fatal("first inferred resume did not request confirmation")
	}
	snap := h.snapshot(&client{active: p.ID})
	found := false
	for _, s := range snap.Sessions {
		if s.ID == p.ID && s.ResumeProposal != nil {
			found = true
		}
	}
	if !found {
		t.Fatal("confirmation proposal missing from snapshot")
	}

	h.mu.Lock()
	err = h.handle(&client{}, session.Request{Op: "resume_confirm", ID: p.ID, Text: "yes"})
	h.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if p.resumeConfirm != nil || p.ptyInferred || p.ptyProposal == nil {
		t.Fatalf("confirmation state: confirm=%v inferred=%v proposal=%v", p.resumeConfirm, p.ptyInferred, p.ptyProposal)
	}
	if len(h.learned) != 1 || h.learned[0].Pattern != `(flagid-[a-z0-9]+)` || !slices.Equal(h.learned[0].Args, []string{"--resume", "{session}"}) {
		t.Fatalf("learned template: %+v", h.learned)
	}
	for _, arg := range h.learned[0].Args {
		if strings.Contains(arg, "flagid-1234") {
			t.Fatal("literal session identifier stored in learned template")
		}
	}

	before := calls.Load()
	p2 := &process{hub: h, Session: session.Session{ID: "s2", UUID: "uuid-s2", Title: "t2", AgentID: "codex", Executable: script, CWD: dir, Model: "org/m"}, w: 80, h: 24}
	h.sessions = append(h.sessions, p2)
	h.capturePTYSession(p2, "To continue this chat, note flagid-5678\n")
	if p2.ptySession != "flagid-5678" || p2.ptyInferred || p2.ptyProposal == nil {
		t.Fatalf("learned extraction: session=%q inferred=%v proposal=%+v", p2.ptySession, p2.ptyInferred, p2.ptyProposal)
	}
	if calls.Load() != before {
		t.Fatal("inference called for a compatible learned session")
	}
	h.mu.Lock()
	args, tpl, inferred, ok := h.resumeArgsFor(p2)
	h.mu.Unlock()
	if !ok || inferred || tpl == nil || !slices.Equal(args, []string{"--resume", "flagid-5678"}) {
		t.Fatalf("learned resume args = %v tpl=%+v inferred=%v ok=%v", args, tpl, inferred, ok)
	}

	p3 := &process{hub: h, Session: session.Session{ID: "s3", UUID: "uuid-s3", Title: "t3", AgentID: "codex", Executable: script, CWD: dir, Model: "org/m"}, w: 80, h: 24}
	h.sessions = append(h.sessions, p3)
	h.capturePTYSession(p3, "To continue this chat, the notice changed\n")
	waitFor(t, func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return p3.ptySession != ""
	})
	if calls.Load() != before+1 {
		t.Fatalf("failed learned pattern did not fall back to inference: calls=%d", calls.Load())
	}
	if p3.ptySession != "flagid-1234" || !p3.ptyInferred || p3.ptyProposal == nil {
		t.Fatalf("fallback proposal: session=%q inferred=%v proposal=%+v", p3.ptySession, p3.ptyInferred, p3.ptyProposal)
	}
	h.mu.Lock()
	err = h.launch(p3)
	h.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		h.mu.Lock()
		if p3.PID != 0 {
			p3.restart = false
			h.terminate(p3)
		}
		h.mu.Unlock()
		waitStopped(t, h, p3)
	}()
	if p3.resumeConfirm == nil {
		t.Fatal("fallback inference did not request confirmation again")
	}
}

func TestRejectedResumeAndIncompatibleLearnedTemplateFallBack(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "fixture")
	h := newHub(10, t.TempDir())
	defer h.close()
	tpl := adapters.ResumeTemplate{
		Executable: "/bin/custom", AgentID: "custom",
		Args: []string{"--resume", adapters.SessionPlaceholder}, Pattern: `(sess-[a-z0-9]+)`,
	}
	if !tpl.Validate() {
		t.Fatal("fixture template invalid")
	}
	var calls atomic.Int32
	plan := `{"session_id":"sess-9999","resume_args":["--resume","{session}"],"extract_pattern":"(sess-[a-z0-9]+)"}`
	h.inference = utility.Service{Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			return httpResponse(r, ""), nil
		}
		calls.Add(1)
		return httpResponse(r, chatBody(t, plan)), nil
	})}}
	h.utility = utility.Config{Provider: "openai", Model: "gpt-4o-mini", AllowPaid: true, Timeout: 5}
	h.hasUtility = true
	p := &process{
		hub: h, ptySession: "sess-1234", ptyProposal: &tpl, ptyInferred: true, resumeConfirm: &tpl,
		ptyTranscript: "To continue this chat use sess-1234\n",
		Session:       session.Session{ID: "s1", UUID: "uuid-s1", AgentID: "custom", Executable: "/bin/custom"},
	}
	h.sessions = []*process{p}
	if err := h.handle(&client{}, session.Request{Op: "resume_confirm", ID: "s1", Text: "no"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return p.ptySession == "sess-9999"
	})
	if p.resumeConfirm != nil || !p.ptyInferred || p.ptyProposal == nil || len(h.learned) != 0 || calls.Load() != 1 {
		t.Fatalf("reject did not fall back to inference: %+v calls=%d learned=%+v", p, calls.Load(), h.learned)
	}

	broken := tpl
	broken.Pattern = "no-group"
	h.learned = []adapters.ResumeTemplate{broken}
	p2 := &process{hub: h, Session: session.Session{ID: "s2", UUID: "uuid-s2", AgentID: "custom", Executable: "/bin/custom", CWD: "/tmp"}}
	h.sessions = append(h.sessions, p2)
	h.capturePTYSession(p2, "To continue this chat use something\n")
	waitFor(t, func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return p2.ptySession != ""
	})
	if calls.Load() != 2 || p2.ptySession != "sess-9999" || !p2.ptyInferred {
		t.Fatalf("incompatible learned template did not fall back to inference: calls=%d session=%q", calls.Load(), p2.ptySession)
	}
}
