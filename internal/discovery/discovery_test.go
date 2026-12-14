package discovery

import (
	"os"
	"path/filepath"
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

func TestHasCapability(t *testing.T) {
	a := KnownAgents["claude-code"]
	if !a.HasCapability(CapChat) || !a.HasCapability(CapPTY) {
		t.Fatal("claude-code should support chat and pty")
	}
	if a.HasCapability("nope") {
		t.Fatal("should not support unknown capability")
	}
}
func TestExtraDirsAndAliases(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", "")
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 1"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	d := Discovery{ExtraDirs: []string{dir}, Known: map[string]Agent{"a": {ID: "shared"}, "b": {ID: "shared"}}}
	agents, err := d.Discover()
	if err != nil || len(agents) != 1 || agents[0].Executable != filepath.Join(dir, "a") {
		t.Fatal(agents, err)
	}
}
