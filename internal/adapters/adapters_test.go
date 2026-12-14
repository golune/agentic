package adapters

import (
	"testing"

	"github.com/kilocode/agentic/internal/discovery"
)

func TestBuiltinRegistry(t *testing.T) {
	r := Builtin()
	ids := []string{"codex", "claude-code", "gemini", "aider", "crush", "kilo", "goose", "opencode"}
	for _, id := range ids {
		if a := r.Get(id); a == nil {
			t.Fatalf("expected adapter for %s", id)
		}
	}
	if len(r.All()) < len(ids) {
		t.Fatalf("expected at least %d adapters, got %d", len(ids), len(r.All()))
	}
}

func TestForAgentFallback(t *testing.T) {
	r := Builtin()
	a := discovery.Agent{ID: "unknown-agent", Name: "Unknown", Executable: "unknown"}
	ad := r.ForAgent(a)
	if ad == nil || ad.ID() != "unknown-agent" {
		t.Fatal("expected a default adapter fallback")
	}
}
