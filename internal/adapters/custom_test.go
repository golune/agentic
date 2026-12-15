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
