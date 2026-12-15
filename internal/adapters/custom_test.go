package adapters

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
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
