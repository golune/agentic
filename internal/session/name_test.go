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

func TestShortName(t *testing.T) {
	uuid := NewUUID()
	for _, c := range []struct{ title, want string }{
		{Name("Freebuff", "PTY", uuid), "freebuff"},
		{Name("My Project", "ACP", uuid), "my-project"},
		{Name("Studio", "ROOM", uuid), "studio"},
		{Name("", "RPC", uuid), "agentic-rpc-" + uuid},
		{"Studio", "Studio"},
		{"agentic-freebuff-pty-not-a-uuid", "agentic-freebuff-pty-not-a-uuid"},
	} {
		if got := Short(c.title); got != c.want {
			t.Fatal(got, c.want)
		}
	}
}
