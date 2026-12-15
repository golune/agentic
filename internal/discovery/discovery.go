// Package discovery locates installed AI coding agents on the system by
// searching PATH and common executable installation directories. It never executes candidates.
package discovery

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
)

// Capability describes a feature an agent may support.
type Capability string

const (
	// CapChat means the agent accepts prompts and produces text output.
	CapChat Capability = "chat"
	// CapPTY means the agent runs best inside a pseudo-terminal.
	CapPTY Capability = "pty"
	// CapSockets means the agent can be reconnected to via a Unix domain
	// socket after its controller detaches.
	CapSockets Capability = "sockets"
	// CapModels means the agent supports model selection.
	CapModels Capability = "models"
	// CapPermissions means the agent surfaces interactive permission requests.
	CapPermissions Capability = "permissions"
	// CapProjects means the agent accepts an explicit working directory.
	CapProjects Capability = "projects"
)

// AllCapabilities lists every known capability in a stable order.
var AllCapabilities = []Capability{
	CapChat, CapPTY, CapSockets, CapModels, CapPermissions, CapProjects,
}

// Agent is a discovered coding agent.
type Agent struct {
	// ID is a stable, machine-friendly identifier (e.g. "claude-code").
	ID string
	// Custom is true for user-registered integrations.
	Custom bool
	// Name is the human-readable name (e.g. "Claude Code").
	Name string
	// Executable is the resolved absolute path to the agent binary.
	Executable string
	// Basename is the executable's file name as found on disk.
	Basename string
	// Description is a short summary of the agent.
	Description string
	// Capabilities are the features this agent is known to support.
	Capabilities []Capability
	// Source is the directory the executable was found in.
	Source string
	// Installed reports whether a usable executable was located.
	Installed bool
	// Version is the agent's reported version string, if detectable.
	Version string
}

// HasCapability reports whether the agent supports the given capability.
func (a Agent) HasCapability(c Capability) bool {
	for _, cap := range a.Capabilities {
		if cap == c {
			return true
		}
	}
	return false
}

// KnownAgents maps executable base names to their agent definitions.
// These are used to identify agents found on PATH and assign capabilities
// without requiring network access or executing unknown binaries.
var KnownAgents = map[string]Agent{
	"codex": {
		ID:           "codex",
		Name:         "OpenAI Codex",
		Description:  "OpenAI's terminal AI coding agent.",
		Executable:   "codex",
		Basename:     "codex",
		Capabilities: []Capability{CapChat, CapPTY, CapPermissions, CapProjects},
		Source:       "",
	},
	"kilo": {
		ID:           "kilo",
		Name:         "Kilo Code",
		Description:  "Kilo Code autonomous coding agent.",
		Executable:   "kilo",
		Basename:     "kilo",
		Capabilities: []Capability{CapChat, CapPTY, CapProjects},
		Source:       "",
	},
	"freebuff": {
		ID:           "freebuff",
		Name:         "Freebuff",
		Description:  "Freebuff AI coding assistant.",
		Executable:   "freebuff",
		Basename:     "freebuff",
		Capabilities: []Capability{CapChat, CapProjects},
		Source:       "",
	},
	"free-pi-cli": {
		ID:           "free-pi-cli",
		Name:         "Free-Pi-CLI",
		Description:  "Free-Pi command-line coding agent.",
		Executable:   "free-pi-cli",
		Basename:     "free-pi-cli",
		Capabilities: []Capability{CapChat, CapProjects},
		Source:       "",
	},
	"free_pi_cli": {
		ID:           "free-pi-cli",
		Name:         "Free-Pi-CLI",
		Description:  "Free-Pi command-line coding agent.",
		Executable:   "free_pi_cli",
		Basename:     "free_pi_cli",
		Capabilities: []Capability{CapChat, CapProjects},
		Source:       "",
	},
	"crush": {
		ID:           "crush",
		Name:         "Crush",
		Description:  "Charm's terminal AI coding assistant.",
		Executable:   "crush",
		Basename:     "crush",
		Capabilities: []Capability{CapChat, CapPTY, CapSockets, CapModels, CapPermissions, CapProjects},
		Source:       "",
	},
	"opencode": {
		ID:           "opencode",
		Name:         "OpenCode",
		Description:  "OpenCode terminal coding agent.",
		Executable:   "opencode",
		Basename:     "opencode",
		Capabilities: []Capability{CapChat, CapPTY, CapProjects},
		Source:       "",
	},
	"claude": {
		ID:           "claude-code",
		Name:         "Claude Code",
		Description:  "Anthropic's Claude Code terminal agent.",
		Executable:   "claude",
		Basename:     "claude",
		Capabilities: []Capability{CapChat, CapPTY, CapSockets, CapModels, CapPermissions, CapProjects},
		Source:       "",
	},
	"claude-code": {
		ID:           "claude-code",
		Name:         "Claude Code",
		Description:  "Anthropic's Claude Code terminal agent.",
		Executable:   "claude-code",
		Basename:     "claude-code",
		Capabilities: []Capability{CapChat, CapPTY, CapSockets, CapModels, CapPermissions, CapProjects},
		Source:       "",
	},
	"gemini": {
		ID:           "gemini-cli",
		Name:         "Gemini CLI",
		Description:  "Google's Gemini command-line interface.",
		Executable:   "gemini",
		Basename:     "gemini",
		Capabilities: []Capability{CapChat, CapModels, CapProjects},
		Source:       "",
	},
	"aider": {
		ID:           "aider",
		Name:         "Aider",
		Description:  "Aider AI pair programming in the terminal.",
		Executable:   "aider",
		Basename:     "aider",
		Capabilities: []Capability{CapChat, CapPTY, CapModels, CapPermissions, CapProjects},
		Source:       "",
	},
	"goose": {
		ID:           "goose",
		Name:         "Goose",
		Description:  "Block's Goose autonomous coding agent.",
		Executable:   "goose",
		Basename:     "goose",
		Capabilities: []Capability{CapChat, CapPTY, CapProjects},
		Source:       "",
	},
	"pi": {
		ID:           "pi",
		Name:         "Pi",
		Description:  "Pi AI coding assistant.",
		Executable:   "pi",
		Basename:     "pi",
		Capabilities: []Capability{CapChat, CapProjects},
		Source:       "",
	},
}

// DefaultDirs returns common executable installation directories, in search
// order. Only directories that exist are used.
func DefaultDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	dirs := []string{
		"/usr/local/bin",
		"/usr/bin",
		"/bin",
		"/opt/homebrew/bin",
		"/usr/local/node/bin",
	}
	if home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".cargo", "bin"),
			filepath.Join(home, ".bun", "bin"), filepath.Join(home, ".kilo", "bin"),
			filepath.Join(home, ".npm", "bin"),
			filepath.Join(home, "go", "bin"),
			filepath.Join(home, ".config", "npm", "bin"),
		)
	}
	if runtime.GOOS == "darwin" {
		dirs = append(dirs, "/opt/local/bin")
	}
	return dirs
}

// Discovery finds installed agents.
type Discovery struct {
	// ExtraDirs are additional directories to search beyond the defaults.
	ExtraDirs []string
	// Known is the agent registry. If nil, KnownAgents is used.
	Known map[string]Agent
}

// NewDiscovery returns a Discovery configured with default search paths.
func NewDiscovery() *Discovery {
	return &Discovery{
		Known: KnownAgents,
	}
}

// Discover gives PATH precedence, resolving aliases once per logical agent.
func (d *Discovery) Discover() ([]Agent, error) {
	known := d.Known
	if known == nil {
		known = KnownAgents
	}
	var names []string
	for name := range known {
		names = append(names, name)
	}
	slices.Sort(names)
	seen := map[string]bool{}
	var out []Agent
	dirs := append(filepath.SplitList(os.Getenv("PATH")), DefaultDirs()...)
	for _, dir := range append(dirs, d.ExtraDirs...) {
		if !filepath.IsAbs(dir) {
			continue
		}
		for _, name := range names {
			a := known[name]
			if seen[a.ID] {
				continue
			}
			path, err := exec.LookPath(filepath.Join(dir, name))
			if err != nil {
				continue
			}
			seen[a.ID] = true
			a.Executable, a.Basename, a.Source, a.Installed = path, name, dir, true
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
