package adapters

// CustomProtocol is one protocol selected for a custom integration. Args, when
// non-nil (including an explicit empty slice), overrides the integration's
// shared launch arguments for this protocol.
type CustomProtocol struct {
	Protocol Protocol `json:"protocol"`
	Args     []string `json:"args,omitempty"`
	// ArgsSet records an explicit (possibly empty) protocol-specific override.
	ArgsSet bool `json:"args_set,omitempty"`
}

// CustomAgent is a user-registered integration persisted in config.
type CustomAgent struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Executable string           `json:"executable"`
	Args       []string         `json:"args,omitempty"`
	Protocols  []CustomProtocol `json:"protocols"`
	// Model advertises explicit model selection for the PTY mode. The model
	// flag defaults to --model.
	Model     bool   `json:"model,omitempty"`
	ModelFlag string `json:"model_flag,omitempty"`
}

// CloneCustomAgent copies slice fields.
func CloneCustomAgent(c CustomAgent) CustomAgent {
	c.Args = append([]string(nil), c.Args...)
	out := make([]CustomProtocol, len(c.Protocols))
	for i, p := range c.Protocols {
		out[i] = p
		if p.Args != nil {
			out[i].Args = append([]string{}, p.Args...)
		} else if p.ArgsSet {
			out[i].Args = []string{}
		}
	}
	c.Protocols = out
	return c
}

// EffectiveArgs returns the launch arguments for one selected protocol.
func EffectiveArgs(c CustomAgent, p CustomProtocol) []string {
	if p.ArgsSet || p.Args != nil {
		return append([]string(nil), p.Args...)
	}
	return append([]string(nil), c.Args...)
}

// CloneCustomAgents copies a custom integration list.
func CloneCustomAgents(list []CustomAgent) []CustomAgent {
	if list == nil {
		return nil
	}
	out := make([]CustomAgent, len(list))
	for i, c := range list {
		out[i] = CloneCustomAgent(c)
	}
	return out
}

func customModeID(base string, protocol Protocol) string {
	switch protocol {
	case ACP:
		return base + "-acp"
	case RPC:
		return base + "-rpc"
	default:
		return base
	}
}

// CustomAgentModes returns the selectable mode IDs for a custom integration.
func CustomAgentModes(c CustomAgent) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range c.Protocols {
		id := customModeID(c.ID, p.Protocol)
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
