package supervisor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
)

func TestCustomAgentRequestSyncsRegistryAndLaunches(t *testing.T) {
	defer adapters.SetCustomAgents(nil)
	dir := t.TempDir()
	exe := filepath.Join(dir, "local-agent")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nprintf 'CUSTOM_ARGS:%s\\n' \"$*\"\nsleep 5\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	custom := []adapters.CustomAgent{{
		ID:         "local-agent",
		Name:       "Local Agent",
		Executable: exe,
		Args:       []string{"--base"},
		Protocols:  []adapters.CustomProtocol{{Protocol: adapters.Native}, {Protocol: adapters.ACP, Args: []string{"--acp"}}},
	}}
	h := newHub(10, "")
	defer h.close()
	c := &client{w: 80, h: 24}
	h.clients[c] = true
	h.mu.Lock()
	err := h.handle(c, session.Request{
		Op:           "new",
		Text:         dir,
		Agent:        discovery.Agent{ID: "local-agent", Name: "Local Agent", Executable: exe, Custom: true},
		CustomAgents: &custom,
	})
	if err != nil {
		h.mu.Unlock()
		t.Fatal(err)
	}
	if !adapters.IsCustom("local-agent") || !adapters.IsCustom("local-agent-acp") || !adapters.RoomCapable("local-agent") {
		h.mu.Unlock()
		t.Fatal("custom registry not synchronized by request")
	}
	done := false
	for i := 0; i < 200; i++ {
		snap := h.snapshot(c)
		if strings.Contains(strings.Join(snap.Lines, ""), "CUSTOM_ARGS:--base") {
			done = true
			break
		}
		h.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		h.mu.Lock()
	}
	if !done {
		h.mu.Unlock()
		t.Fatal("custom PTY did not launch with configured args")
	}
	for _, p := range h.sessions {
		if p.PID != 0 {
			_ = h.handle(c, session.Request{Op: "stop", ID: p.ID})
		}
	}
	h.mu.Unlock()
}
