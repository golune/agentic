// Package adapters is the integration catalog shared by discovery, launch
// and presentation. A native terminal is the fallback for unlisted CLIs.
package adapters

import (
	"fmt"
	"github.com/kilocode/agentic/internal/discovery"
)

type Protocol = discovery.Protocol

const (
	Native = discovery.Native
	ACP    = discovery.ACP
	RPC    = discovery.RPC
)

type Profile struct {
	Base     string
	Protocol Protocol
	Model    bool
}

var profiles = map[string]Profile{
	"codex-rpc":    {"codex", RPC, true},
	"kilo-acp":     {"kilo", ACP, true},
	"opencode-acp": {"opencode", ACP, true},
}

func For(id string) Profile {
	if p, ok := profiles[id]; ok {
		return p
	}
	p := Profile{Base: id, Protocol: Native}
	switch id {
	case "codex", "kilo", "free-pi-cli", "opencode", "claude-code", "gemini-cli", "aider", "pi":
		p.Model = true
	}
	return p
}

func Modes(agents []discovery.Agent) []discovery.Agent {
	var out []discovery.Agent
	for _, a := range agents {
		out = append(out, a)
		for id, p := range profiles {
			if p.Base == a.ID {
				v := a
				v.ID = id
				out = append(out, v)
			}
		}
	}
	return out
}

func Args(id, model string) ([]string, error) {
	p := For(id)
	switch p.Protocol {
	case ACP:
		return []string{"acp"}, nil
	case RPC:
		return []string{"app-server"}, nil
	}
	if model == "" {
		return nil, nil
	}
	if p.Model {
		return []string{"--model", model}, nil
	}
	return nil, fmt.Errorf("use %s's native model selector", id)
}

// RoomCapable limits persistent room recipes to registered agents.
func RoomCapable(id string) bool {
	base := For(id).Base
	for _, a := range discovery.KnownAgents {
		if a.ID == base && base != "" {
			return true
		}
	}
	return false
}
