package session

import (
	"strings"
	"testing"
)

func TestGeneratedName(t *testing.T) {
	uuid := NewUUID()
	if got, want := Name("Freebuff", "PTY", uuid), "agentic-freebuff-pty-"+uuid; got != want {
		t.Fatal(got, want)
	}
	if got := Name("My Session!", "ACP", uuid); got != "agentic-my-session-acp-"+uuid {
		t.Fatal(got)
	}
	if got := Name("", "RPC", uuid); got != "agentic-rpc-"+uuid {
		t.Fatal(got)
	}
	if got := Name("Kilo", "PTY", uuid); got != strings.ToLower(got) {
		t.Fatal(got)
	}
	if len(uuid) != 36 || strings.ToLower(uuid) != uuid {
		t.Fatal(uuid)
	}
	seen := map[string]bool{}
	for range 1000 {
		id := NewUUID()
		if seen[id] {
			t.Fatal("repeated UUID", id)
		}
		seen[id] = true
	}
}
