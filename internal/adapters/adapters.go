// Package adapters is the integration catalog shared by discovery, launch
// and presentation. A native terminal is the fallback for unlisted CLIs.
package adapters

import (
	"fmt"
	"sync"

	"github.com/kilocode/agentic/internal/discovery"
)

type Protocol = discovery.Protocol

const (
	Native = discovery.Native
	ACP    = discovery.ACP
	RPC    = discovery.RPC
)

type Profile struct {
	Base      string
	Protocol  Protocol
	Model     bool
	ModelFlag string
	Args      []string
	// Builtin and Custom distinguish the two integration categories.
	Builtin bool
	Custom  bool
	// Companion marks a profile backed by a separate bridge executable.
	Companion bool
}

var (
	registryMu      sync.RWMutex
	builtinProfiles = map[string]Profile{}
	customProfiles  = map[string]Profile{}
	customAgents    []CustomAgent
)

func init() {
	for _, b := range discovery.BuiltinList {
		base := b.Base
		if base == "" {
			base = b.ID
		}
		for _, m := range b.Modes {
			flag := m.ModelFlag
			if flag == "" {
				flag = "--model"
			}
			builtinProfiles[m.ID] = Profile{
				Base:      base,
				Protocol:  m.Protocol,
				Model:     m.Model,
				ModelFlag: flag,
				Args:      append([]string(nil), m.Args...),
				Builtin:   true,
				Companion: b.Base != "",
			}
		}
	}
}

func lookupProfile(id string) (Profile, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if p, ok := builtinProfiles[id]; ok {
		return cloneProfile(p), true
	}
	p, ok := customProfiles[id]
	return cloneProfile(p), ok
}

func cloneProfile(p Profile) Profile {
	p.Args = append([]string(nil), p.Args...)
	return p
}

func For(id string) Profile {
	if p, ok := lookupProfile(id); ok {
		return p
	}
	return Profile{Base: id, Protocol: Native}
}

// IsBuiltin reports whether an integration or protocol mode is built in.
func IsBuiltin(id string) bool {
	p, ok := lookupProfile(id)
	return ok && p.Builtin
}

// IsCustom reports whether an integration or protocol mode is user registered.
func IsCustom(id string) bool {
	p, ok := lookupProfile(id)
	return ok && p.Custom
}

// KindLabel returns the user-visible integration category.
func KindLabel(id string) string {
	if IsBuiltin(id) {
		return "Built-in"
	}
	if IsCustom(id) {
		return "Custom"
	}
	return "Unregistered"
}

func isKnown(id string) bool {
	_, ok := lookupProfile(id)
	return ok
}

// Modes expands discovered installed agents into their selectable protocol
// modes. Extra modes for built-in and custom integrations are included only
// when their executable was discovered; companion binaries are discovered as
// their own agents and are never synthesized from another executable.
func Modes(agents []discovery.Agent) []discovery.Agent {
	seen := make(map[string]bool, len(agents))
	out := make([]discovery.Agent, 0, len(agents))
	for _, a := range agents {
		if seen[a.ID] {
			continue
		}
		seen[a.ID] = true
		out = append(out, a)
	}
	registryMu.RLock()
	defer registryMu.RUnlock()
	// Built-in extra protocol modes share the primary executable.
	for _, b := range discovery.BuiltinList {
		if b.Base != "" {
			continue
		}
		var primary *discovery.Agent
		for i := range agents {
			if agents[i].ID == b.ID {
				primary = &agents[i]
				break
			}
		}
		if primary == nil {
			continue
		}
		for _, m := range b.Modes {
			if m.ID == b.ID || seen[m.ID] {
				continue
			}
			p, ok := builtinProfiles[m.ID]
			if !ok || p.Companion {
				continue
			}
			v := *primary
			v.ID = m.ID
			v.Custom = false
			seen[m.ID] = true
			out = append(out, v)
		}
	}
	// Custom integration modes are synthesized from their discovered executable.
	for _, c := range customAgents {
		modes := CustomAgentModes(c)
		var primary *discovery.Agent
		for i := range agents {
			if !agents[i].Custom {
				continue
			}
			for _, id := range modes {
				if agents[i].ID == id {
					primary = &agents[i]
					break
				}
			}
			if primary != nil {
				break
			}
		}
		if primary == nil {
			continue
		}
		for _, id := range modes {
			if id == primary.ID || seen[id] {
				continue
			}
			v := *primary
			v.ID = id
			seen[id] = true
			out = append(out, v)
		}
	}
	return out
}

func Args(id, model string) ([]string, error) {
	p := For(id)
	if p.Protocol == ACP || p.Protocol == RPC {
		return append([]string(nil), p.Args...), nil
	}
	out := append([]string(nil), p.Args...)
	if model == "" {
		return out, nil
	}
	if !p.Model {
		return nil, fmt.Errorf("use %s's native model selector", id)
	}
	flag := p.ModelFlag
	if flag == "" {
		flag = "--model"
	}
	return append(out, flag, model), nil
}

// RoomCapable limits persistent room recipes to registered agents.
func RoomCapable(id string) bool {
	return isKnown(id)
}

// CustomAgents returns a copy of the currently registered custom integrations.
func CustomAgents() []CustomAgent {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]CustomAgent, len(customAgents))
	for i, c := range customAgents {
		out[i] = CloneCustomAgent(c)
	}
	return out
}

// SetCustomAgents replaces the custom integration registry. Invalid entries
// are ignored so a malformed config cannot poison launch resolution.
func SetCustomAgents(list []CustomAgent) {
	profiles, agents := buildCustomRegistry(list)
	registryMu.Lock()
	defer registryMu.Unlock()
	customProfiles = profiles
	customAgents = agents
}

func buildCustomRegistry(list []CustomAgent) (map[string]Profile, []CustomAgent) {
	profiles := map[string]Profile{}
	var agents []CustomAgent
	reserved := map[string]bool{}
	for id := range builtinProfiles {
		reserved[id] = true
	}
	for _, c := range list {
		c = CloneCustomAgent(c)
		ids := CustomAgentModes(c)
		if len(ids) == 0 {
			continue
		}
		duplicate := false
		for _, id := range append(append([]string(nil), ids...), c.ID) {
			if reserved[id] {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		for _, id := range append(append([]string(nil), ids...), c.ID) {
			reserved[id] = true
		}
		for _, cp := range c.Protocols {
			id := customModeID(c.ID, cp.Protocol)
			args := EffectiveArgs(c, cp)
			model := false
			flag := ""
			if cp.Protocol == ACP || cp.Protocol == RPC {
				model = true
			}
			if cp.Protocol == Native && c.Model {
				model, flag = true, c.ModelFlag
			}
			profiles[id] = Profile{
				Base:      c.ID,
				Protocol:  cp.Protocol,
				Model:     model,
				ModelFlag: flag,
				Args:      append([]string(nil), args...),
				Custom:    true,
			}
		}
		agents = append(agents, c)
	}
	return profiles, agents
}
