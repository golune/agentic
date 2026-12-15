package discovery

import "testing"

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
