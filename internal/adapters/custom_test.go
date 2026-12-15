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
