package discovery

import (
	"sort"
	"testing"
)

func TestDiscoverSortedAndDeterministic(t *testing.T) {
	d := NewDiscovery()
	agents, err := d.Discover()
	if err != nil {
		t.Fatalf("unexpected discovery error: %v", err)
	}
	names := make([]string, 0, len(agents))
	for _, a := range agents {
		names = append(names, a.Name)
	}
	sorted := append([]string{}, names...)
	sort.Strings(sorted)
	for i := range names {
		if names[i] != sorted[i] {
			t.Fatalf("agents not sorted by name: %v", names)
		}
	}
	// No duplicate IDs.
	seen := map[string]bool{}
	for _, a := range agents {
		if seen[a.ID] {
			t.Fatalf("duplicate agent id: %s", a.ID)
		}
		seen[a.ID] = true
	}
}

func TestKnownAgents(t *testing.T) {
	expected := []string{"codex", "claude-code", "gemini", "aider", "crush", "kilo", "goose", "opencode"}
	for _, id := range expected {
		a := KnownAgents[id]
		if a.Basename != id {
			t.Fatalf("expected known agent %s, got %+v", id, a)
		}
	}
}

func TestFindByID(t *testing.T) {
	d := NewDiscovery()
	a := d.FindByID("claude-code")
	if a == nil || a.ID != "claude-code" {
		t.Fatal("expected claude-code agent")
	}
	if d.FindByID("does-not-exist") != nil {
		t.Fatal("expected nil for unknown agent")
	}
}

func TestHasCapability(t *testing.T) {
	a := KnownAgents["claude-code"]
	if !a.HasCapability(CapChat) || !a.HasCapability(CapPTY) {
		t.Fatal("claude-code should support chat and pty")
	}
	if a.HasCapability("nope") {
		t.Fatal("should not support unknown capability")
	}
}
