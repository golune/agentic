package adapters

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kilocode/agentic/internal/discovery"
)

func script(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "custom-agent")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseArgsRoundTrip(t *testing.T) {
	args, err := ParseArgs(`--flag "two words" --key='a b' path\ with\ space`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"--flag", "two words", "--key=a b", "path with space"}
	if !slices.Equal(args, want) {
		t.Fatalf("ParseArgs = %v, want %v", args, want)
	}
	round, err := ParseArgs(FormatArgs(args))
	if err != nil || !slices.Equal(round, args) {
		t.Fatalf("round trip = %v %v", round, err)
	}
	for _, bad := range []string{`"unterminated`, `trailing\`} {
		if _, err := ParseArgs(bad); err == nil {
			t.Fatalf("accepted malformed args %q", bad)
		}
	}
}

func TestParseAndFormatProtocols(t *testing.T) {
	protocols, err := ParseProtocols("PTY, ACP=--acp --verbose, RPC=app-server")
	if err != nil {
		t.Fatal(err)
	}
	if len(protocols) != 3 || protocols[0].Protocol != Native || protocols[0].Args != nil {
		t.Fatalf("unexpected protocols: %+v", protocols)
	}
	if !slices.Equal(protocols[1].Args, []string{"--acp", "--verbose"}) || !slices.Equal(protocols[2].Args, []string{"app-server"}) {
		t.Fatalf("protocol args lost: %+v", protocols)
	}
	text := FormatProtocols(protocols)
	again, err := ParseProtocols(text)
	if err != nil || len(again) != 3 || !slices.Equal(again[1].Args, protocols[1].Args) {
		t.Fatalf("protocol format round trip: %q -> %+v %v", text, again, err)
	}
	for _, bad := range []string{"", "PTY, PTY", "gopher", "ACP=unterminated\""} {
		if _, err := ParseProtocols(bad); err == nil {
			t.Fatalf("accepted protocols %q", bad)
		}
	}
}

func TestResolveExecutableAndValidation(t *testing.T) {
	path := script(t)
	resolved, err := ResolveExecutable(path)
	if err != nil || resolved != path {
		t.Fatalf("ResolveExecutable = %q %v", resolved, err)
	}
	if _, err := ResolveExecutable(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("accepted missing executable")
	}
	plain := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(plain, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveExecutable(plain); err == nil {
		t.Fatal("accepted non-executable file")
	}

	custom := CustomAgent{ID: "local-agent", Name: "Local Agent", Executable: path, Args: []string{"--flag"}, Protocols: []CustomProtocol{{Protocol: Native}, {Protocol: ACP, Args: []string{"--acp"}}}}
	if err := ValidateCustomAgent(custom, nil, ""); err != nil {
		t.Fatal(err)
	}
	// Built-in IDs, aliases and mode IDs are reserved.
	for _, id := range []string{"codex", "claude", "kilo-acp", "claude-code-acp"} {
		c := custom
		c.ID = id
		if err := ValidateCustomAgent(c, nil, ""); err == nil {
			t.Fatalf("accepted reserved ID %s", id)
		}
	}
	if err := ValidateCustomAgent(custom, []CustomAgent{custom}, ""); err == nil {
		t.Fatal("accepted duplicate custom ID")
	}
	if customID := CustomID("Local Agent", []CustomAgent{custom}); customID != "local-agent-2" {
		t.Fatalf("CustomID collision = %q", customID)
	}
	if got := CustomID("Codex", nil); got == "codex" {
		t.Fatalf("CustomID reused built-in: %q", got)
	}
	missing := custom
	missing.Executable = filepath.Join(t.TempDir(), "missing")
	if err := ValidateCustomAgent(missing, nil, ""); err == nil {
		t.Fatal("validation accepted unavailable executable")
	}
	if err := ValidateStoredCustomAgent(missing, nil, ""); err != nil {
		t.Fatalf("stored shape rejected unavailable executable: %v", err)
	}
}

func TestCustomRegistryProfilesAndModes(t *testing.T) {
	defer SetCustomAgents(nil)
	path := script(t)
	agents := []CustomAgent{{
		ID:         "my-agent",
		Name:       "My Agent",
		Executable: path,
		Args:       []string{"--base"},
		Protocols:  []CustomProtocol{{Protocol: Native}, {Protocol: ACP, Args: []string{"--acp"}}, {Protocol: RPC}},
	}}
	if err := ValidateCustomAgent(agents[0], nil, ""); err != nil {
		t.Fatal(err)
	}
	SetCustomAgents(agents)
	if !IsCustom("my-agent") || !IsCustom("my-agent-acp") || len(CustomAgents()) != 1 || !slices.Equal(CustomAgents()[0].Protocols[1].Args, []string{"--acp"}) {
		t.Fatal("custom registry not active")
	}
	if IsBuiltin("my-agent") || KindLabel("my-agent") != "Custom" || !RoomCapable("my-agent-acp") {
		t.Fatal("custom kind or room capability mismatch")
	}
	if args, err := Args("my-agent-acp", "ignored"); err != nil || !slices.Equal(args, []string{"--acp"}) {
		t.Fatalf("custom ACP args = %v %v", args, err)
	}
	if args, err := Args("my-agent-rpc", ""); err != nil || !slices.Equal(args, []string{"--base"}) {
		t.Fatalf("custom RPC args = %v %v", args, err)
	}
	if _, err := Args("my-agent", "model"); err == nil {
		t.Fatal("PTY custom accepted model without model metadata")
	}
	disc := []discovery.Agent{{ID: "my-agent", Name: "My Agent", Executable: path, Custom: true}}
	modes := Modes(disc)
	ids := make([]string, len(modes))
	for i, m := range modes {
		ids[i] = m.ID
		if !m.Custom {
			t.Fatalf("mode %s lost custom flag", m.ID)
		}
	}
	for _, want := range []string{"my-agent", "my-agent-acp", "my-agent-rpc"} {
		if !slices.Contains(ids, want) {
			t.Fatalf("missing mode %s in %v", want, ids)
		}
	}
	// ACP-only custom integration still yields its actual mode ID.
	only := []CustomAgent{{ID: "acp-only", Name: "ACP Only", Executable: path, Protocols: []CustomProtocol{{Protocol: ACP}}}}
	SetCustomAgents(only)
	modes = Modes([]discovery.Agent{{ID: "acp-only-acp", Name: "ACP Only", Executable: path, Custom: true}})
	if len(modes) != 1 || modes[0].ID != "acp-only-acp" {
		t.Fatalf("ACP-only modes = %+v", modes)
	}
}

func TestBuiltInModesAndExtendedResumeAdapters(t *testing.T) {
	for _, id := range []string{"kilo-acp", "opencode-acp", "goose-acp", "cline-acp", "qwen-code-acp", "kimi-cli-acp", "gemini-cli-acp", "openhands-acp", "auggie-acp", "cursor-cli-acp", "github-copilot-acp", "factory-droid-acp", "codewhale-acp", "reasonix-acp", "jcode-acp", "kiro-cli-acp", "claude-code-acp", "mistral-vibe-acp", "amp-acp"} {
		p := For(id)
		if p.Protocol != ACP || !p.Model || !p.Builtin {
			t.Fatalf("%s profile = %+v", id, p)
		}
		if args, err := Args(id, "ignored/model"); err != nil || slices.Contains(args, "ignored/model") {
			t.Fatalf("%s args = %v %v", id, args, err)
		}
	}
	if args, err := Args("gemini-cli-acp", ""); err != nil || !slices.Equal(args, []string{"--acp"}) {
		t.Fatalf("gemini ACP args = %v %v", args, err)
	}
	if args, err := Args("factory-droid-acp", ""); err != nil || !slices.Equal(args, []string{"exec", "--output-format", "acp"}) {
		t.Fatalf("droid ACP args = %v %v", args, err)
	}
	// Structured modes are synthesized from the primary executable.
	modes := Modes([]discovery.Agent{{ID: "goose", Name: "Goose", Executable: "/bin/goose"}})
	seen := map[string]bool{}
	for _, m := range modes {
		seen[m.ID] = true
	}
	if !seen["goose"] || !seen["goose-acp"] {
		t.Fatalf("goose modes = %+v", modes)
	}
	// Companion ACP executables are never synthesized from the primary binary.
	modes = Modes([]discovery.Agent{{ID: "claude-code", Name: "Claude Code", Executable: "/bin/claude"}})
	for _, m := range modes {
		if m.ID == "claude-code-acp" {
			t.Fatal("synthesized claude-code-acp from wrong executable")
		}
	}

	cases := []struct {
		id, session, model string
		want               []string
	}{
		{"goose", "sess-1234", "", []string{"session", "--resume", "--session-id", "sess-1234"}},
		{"cline", "sess-1234", "m", []string{"--id", "sess-1234", "--model", "m"}},
		{"github-copilot", "sess-1234", "", []string{"--resume=sess-1234"}},
		{"forgecode", "sess-1234", "", []string{"--conversation-id", "sess-1234"}},
		{"kiro-cli", "sess-1234", "", []string{"chat", "--resume-id", "sess-1234"}},
		{"amp", "sess-1234", "", []string{"threads", "continue", "sess-1234"}},
	}
	for _, tc := range cases {
		got, ok := ResumeArgs(tc.id, tc.session, tc.model)
		if !ok || !slices.Equal(got, tc.want) {
			t.Fatalf("%s resume = %v %v, want %v", tc.id, ok, got, tc.want)
		}
	}
	if ResumeSupported("codebuff") || ResumeSupported("aider") || ResumeSupported("pi") || ResumeSupported("continue") {
		t.Fatal("claimed deterministic resume for agent without verified mechanism")
	}
	extract := []struct{ id, text, want string }{
		{"goose", "goose session --resume --session-id 20251108_2\n", "20251108_2"},
		{"cline", "cline --id 12345678-abcd\n", "12345678-abcd"},
		{"github-copilot", "copilot --resume=abc-1234\n", "abc-1234"},
		{"forgecode", "forge conversation resume conv-9876\n", "conv-9876"},
		{"kiro-cli", "kiro-cli chat --resume-id kiro-1234\n", "kiro-1234"},
		{"amp", "amp threads continue T-123456\n", "T-123456"},
	}
	for _, tc := range extract {
		if got := ParseSessionID(tc.id, tc.text); got != tc.want {
			t.Fatalf("%s parse = %q, want %q", tc.id, got, tc.want)
		}
	}
}
