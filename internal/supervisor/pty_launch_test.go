package supervisor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kilocode/agentic/internal/session"
)

func TestLaunchUsesRegisteredExecutableAndResumeArgs(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "args")
	script := filepath.Join(dir, "agent")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + out + "\n"
	if err := os.WriteFile(script, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	h := newHub(10, filepath.Join(dir, "state"))
	defer h.close()
	p := &process{
		hub:        h,
		ptySession: "sess-1234",
		Session:    session.Session{ID: "s1", UUID: "uuid-s1", Title: "t", AgentID: "codex", Executable: script, CWD: dir, Model: "org/m"},
		w:          80, h: 24,
	}
	h.sessions = []*process{p}
	h.save()
	h.mu.Lock()
	if err := h.launch(p); err != nil {
		h.mu.Unlock()
		t.Fatal(err)
	}
	h.mu.Unlock()
	deadline := time.Now().Add(3 * time.Second)
	for {
		h.mu.Lock()
		pid := p.PID
		h.mu.Unlock()
		if pid == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("script did not exit")
		}
		time.Sleep(10 * time.Millisecond)
	}
	args, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Fields(string(args))
	want := []string{"resume", "--model", "org/m", "sess-1234"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("want %v got %v", want, got)
	}
}
