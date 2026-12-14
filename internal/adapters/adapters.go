// Package adapters translates dashboard settings to native agent arguments.
// The working directory always belongs to exec.Cmd.Dir.
package adapters

import "fmt"

func Args(id, model string) ([]string, error) {
	if id == "kilo-acp" || id == "opencode-acp" {
		return []string{"acp"}, nil
	}
	if id == "codex-rpc" {
		return []string{"app-server"}, nil
	}
	if model == "" {
		return nil, nil
	}
	switch id {
	case "codex", "kilo", "free-pi-cli", "opencode", "claude-code", "gemini-cli", "aider", "pi":
		return []string{"--model", model}, nil
	}
	return nil, fmt.Errorf("use %s's native model selector", id)
}
