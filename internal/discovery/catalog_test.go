package discovery

import (
	"strings"
	"testing"
)

func TestCatalogCoversRequestedAgents(t *testing.T) {
	want := map[string]string{
		"capy": "capy", "crush": "crush", "goose": "goose", "pi": "pi", "aider": "aider",
		"cline": "cline", "qwen-code": "qwen", "kimi-cli": "kimi", "gemini-cli": "gemini",
		"claude-code": "claude", "opencode": "opencode", "openhands": "openhands",
		"continue": "cn", "mistral-vibe": "vibe", "codebuff": "codebuff", "amp": "amp",
		"auggie": "auggie", "cursor-cli": "agent", "github-copilot": "copilot",
		"factory-droid": "droid", "codewhale": "codewhale", "reasonix": "reasonix",
		"jcode": "jcode", "forgecode": "forge", "kiro-cli": "kiro-cli",
		"codex": "codex", "kilo": "kilo", "freebuff": "freebuff", "free-pi-cli": "free-pi-cli",
	}
	for id, exe := range want {
		b, ok := Builtins[id]
		if !ok {
			t.Fatalf("missing built-in %s", id)
		}
		found := false
		for _, e := range b.Executables {
			if e == exe {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s executables %v missing %s", id, b.Executables, exe)
		}
		if len(b.Modes) == 0 {
			t.Fatalf("%s has no protocol modes", id)
		}
		if b.Install == "" || b.Docs == "" {
			t.Fatalf("%s missing install guidance", id)
		}
	}
}

func TestCatalogProtocolModesAndResumeTemplates(t *testing.T) {
	seenIDs := map[string]string{}
	seenExe := map[string]string{}
	for _, b := range BuiltinList {
		if b.ID == "" {
			t.Fatal("empty built-in ID")
		}
		for _, exe := range b.Executables {
			if other, ok := seenExe[exe]; ok && other != b.ID {
				t.Fatalf("executable %s mapped to %s and %s", exe, other, b.ID)
			}
			seenExe[exe] = b.ID
		}
		protocols := map[Protocol]bool{}
		for _, m := range b.Modes {
			if m.ID == "" {
				t.Fatalf("%s has empty mode ID", b.ID)
			}
			if other, ok := seenIDs[m.ID]; ok {
				t.Fatalf("mode ID %s shared by %s and %s", m.ID, other, b.ID)
			}
			seenIDs[m.ID] = b.ID
			if protocols[m.Protocol] {
				t.Fatalf("%s lists protocol %s twice", b.ID, m.Protocol)
			}
			protocols[m.Protocol] = true
			switch m.Protocol {
			case Native:
			case ACP, RPC:
				if !m.Model {
					t.Fatalf("%s mode %s should use protocol model selection", b.ID, m.ID)
				}
			default:
				t.Fatalf("%s has unknown protocol %q", b.ID, m.Protocol)
			}
		}
		if b.Resume != nil {
			if len(b.Resume.Args) == 0 {
				t.Fatalf("%s has empty resume template", b.ID)
			}
			sessions := 0
			for _, arg := range b.Resume.Args {
				if arg == "" || strings.ContainsAny(arg, "\r\n\x00;") {
					t.Fatalf("%s resume arg %q is unsafe", b.ID, arg)
				}
				sessions += strings.Count(arg, "{session}")
				if strings.Contains(arg, "{session}") && strings.Contains(arg, "{model}") {
					t.Fatalf("%s combines session and model placeholders", b.ID)
				}
			}
			if sessions != 1 {
				t.Fatalf("%s resume template has %d session placeholders", b.ID, sessions)
			}
		}
	}
	// Primary integrations must expose PTY; agents with documented structured
	// interfaces must not be restricted to PTY only.
	for _, id := range []string{"goose", "cline", "qwen-code", "kimi-cli", "gemini-cli", "openhands", "auggie", "cursor-cli", "github-copilot", "factory-droid", "codewhale", "reasonix", "jcode", "kiro-cli"} {
		hasACP := false
		for _, m := range Builtins[id].Modes {
			if m.Protocol == ACP {
				hasACP = true
			}
		}
		if !hasACP {
			t.Fatalf("%s missing documented ACP mode", id)
		}
	}
	if _, ok := Builtins["claude-code-acp"]; !ok {
		t.Fatal("missing official Claude Code ACP companion")
	}
	if _, ok := Builtins["mistral-vibe-acp"]; !ok {
		t.Fatal("missing Mistral Vibe ACP companion")
	}
	if _, ok := Builtins["amp-acp"]; !ok {
		t.Fatal("missing Amp ACP companion")
	}
}
