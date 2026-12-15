package adapters

import (
	"slices"
	"testing"
)

func TestValidSessionID(t *testing.T) {
	valid := []string{"abcd", "Session_123-abc:def.xyz", "123e4567-e89b-12d3-a456-426614174000"}
	for _, id := range valid {
		if !ValidSessionID(id) {
			t.Fatalf("rejected valid ID %q", id)
		}
	}
	invalid := []string{"", "abc", "-abcd", ".abcd", "abc def", "abc;rm", "abc$(x)", "abc\n", "abc/def", "abc`def", "abc&def"}
	for _, id := range invalid {
		if ValidSessionID(id) {
			t.Fatalf("accepted invalid ID %q", id)
		}
	}
}

func TestResumeArgsUsesRegistryAndRejectsUnsafeID(t *testing.T) {
	cases := []struct {
		id, model string
		want      []string
	}{
		{"codex", "org/m", []string{"resume", "--model", "org/m", "sess-123"}},
		{"kilo", "org/m", []string{"--session", "sess-123", "--model", "org/m"}},
		{"opencode", "", []string{"--session", "sess-123"}},
		{"freebuff", "", []string{"--continue", "sess-123"}},
		{"free-pi-cli", "org/m", []string{"--session", "sess-123", "--model", "org/m"}},
		{"claude-code", "org/m", []string{"--resume", "sess-123", "--model", "org/m"}},
		{"gemini-cli", "", []string{"--resume", "sess-123"}},
		{"crush", "ignored/model", []string{"--session", "sess-123"}},
	}
	for _, tc := range cases {
		got, ok := ResumeArgs(tc.id, "sess-123", tc.model)
		if !ok || !slices.Equal(got, tc.want) {
			t.Fatalf("%s: ok=%v args=%v want %v", tc.id, ok, got, tc.want)
		}
		if _, ok := ResumeArgs(tc.id, "bad;id", tc.model); ok {
			t.Fatalf("%s accepted unsafe ID", tc.id)
		}
	}
	if _, ok := ResumeArgs("sh", "sess-123", ""); ok {
		t.Fatal("unknown agent got resume args")
	}
	if ResumeSupported("sh") || !ResumeSupported("codex") {
		t.Fatal("unexpected resume support")
	}
}

func TestParseSessionIDDeterministic(t *testing.T) {
	cases := []struct {
		agent, transcript, want string
	}{
		{"codex", "starting\ncodex resume 12345678-abcd-4abc-9def-1234567890ab\n", "12345678-abcd-4abc-9def-1234567890ab"},
		{"freebuff", "Created session\nfreebuff --continue sess_abc123\n", "sess_abc123"},
		{"kilo", "kilo --session ses_12345 --model m\n", "ses_12345"},
		{"opencode", "/usr/bin/opencode --session=ses-9876\n", "ses-9876"},
		{"claude-code", "claude --resume claude-session-42\n", "claude-session-42"},
		{"gemini-cli", "gemini -r gemini-1234\n", "gemini-1234"},
		{"codex", "Session ID: 123e4567-e89b-12d3-a456-426614174000\n", "123e4567-e89b-12d3-a456-426614174000"},
		{"codex", "Conversation ID: conv_987654\n", "conv_987654"},
		{"codex", "codex resume bad;rm -rf /\n", ""},
		{"codex", "evil resume 12345678\n", ""},
		{"codex", "codex resume supported\n", ""},
		{"codex", "Session ID: abc; rm -rf /\n", ""},
		{"sh", "Session ID: valid-session-1\n", ""},
		{"codex", "", ""},
	}
	for _, tc := range cases {
		if got := ParseSessionID(tc.agent, tc.transcript); got != tc.want {
			t.Fatalf("%s %q: want %q got %q", tc.agent, tc.transcript, tc.want, got)
		}
	}
	if ParseSessionID("codex", "codex resume old-1111\ncodex resume new-2222\n") != "new-2222" {
		t.Fatal("most recent report was not preferred")
	}
	if !HasResumeHint("To continue this conversation run codex resume ...") || HasResumeHint("plain output") {
		t.Fatal("resume hint mismatch")
	}
}
