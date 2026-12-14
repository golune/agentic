// Package discovery locates installed AI coding agents on the system by
// searching PATH and common executable installation directories. It detects
// actual executable names and advertised capabilities rather than assuming
// them.
package discovery

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// Discover searches PATH and common directories for installed agents. It
// does not execute unknown binaries; capabilities come from the known
// registry and version output is collected best-effort.
func (d *Discovery) Discover() ([]Agent, error) {
	seen := make(map[string]struct{})
	var agents []Agent

	candidates := d.candidateExecutables()
	for _, cand := range candidates {
		exe, err := d.resolve(cand)
		if err != nil || exe == "" {
			continue
		}
		basename := filepath.Base(exe)
		tmpl, ok := d.Known[basename]
		if !ok {
			// Unknown executable: skip rather than guess.
			continue
		}
		if _, dup := seen[basename]; dup {
			// Keep the first (earliest in search order) match.
			continue
		}
		seen[basename] = struct{}{}

		a := tmpl
		a.Executable = exe
		a.Basename = basename
		a.Source = filepath.Dir(exe)
		a.Installed = true
		if ver, err := agentVersion(exe); err == nil && ver != "" {
			a.Version = ver
		}
		agents = append(agents, a)
	}

	sortAgents(agents)
	return agents, nil
}

// FindByID returns the known agent with the given ID, or nil.
func (d *Discovery) FindByID(id string) *Agent {
	for _, a := range KnownAgents {
		if a.ID == id {
			c := a
			return &c
		}
	}
	return nil
}

// candidateExecutables returns executable base names to look for, ordered
// so preferred install locations are checked first.
func (d *Discovery) candidateExecutables() []string {
	// Build an ordered list of (dir, basename) pairs to probe.
	type probe struct{ dir, base string }
	var probes []probe

	// PATH entries first.
	if path := os.Getenv("PATH"); path != "" {
		for _, entry := range filepath.SplitList(path) {
			if entry == "" {
				entry = "."
			}
			probes = append(probes, probe{dir: entry})
		}
	}
	// Then common dirs.
	for _, dir := range DefaultDirs() {
		probes = append(probes, probe{dir: dir})
	}
	for _, dir := range d.ExtraDirs {
		probes = append(probes, probe{dir: dir})
	}

	// Expand each probe into (dir, basename) pairs for every known agent.
	var out []probe
	for _, p := range probes {
		for base := range d.Known {
			out = append(out, probe{dir: p.dir, base: base})
		}
	}
	// We only need basenames for resolution; dedupe by base.
	seen := make(map[string]struct{})
	var bases []string
	for _, p := range out {
		if _, ok := seen[p.base]; ok {
			continue
		}
		seen[p.base] = struct{}{}
		bases = append(bases, p.base)
	}
	return bases
}

// resolve locates the executable, searching the given dir implicitly via
// exec.LookPath semantics when dir is a PATH entry, and directly otherwise.
func (d *Discovery) resolve(base string) (string, error) {
	// If the base name contains a path separator, treat it as a path.
	if strings.Contains(base, string(filepath.Separator)) {
		if info, err := os.Stat(base); err == nil && !info.IsDir() && executable(info) {
			return base, nil
		}
		return "", nil
	}
	return exec.LookPath(base)
}

// executable reports whether the file info describes an executable file.
func executable(info os.FileInfo) bool {
	m := info.Mode()
	return !m.IsDir() && (m&0o111 != 0)
}

// agentVersion attempts to read the agent's version via --version or -v,
// returning best-effort output without failing discovery.
func agentVersion(exe string) (string, error) {
	for _, args := range [][]string{{"--version"}, {"-v"}, {"version"}} {
		out, err := exec.Command(exe, args...).CombinedOutput()
		if err != nil {
			continue
		}
		s := strings.TrimSpace(string(out))
		if s != "" {
			// Take the first non-empty line.
			for _, line := range strings.Split(s, "\n") {
				line = strings.TrimSpace(line)
				if line != "" {
					return line, nil
				}
			}
		}
	}
	return "", fmt.Errorf("no version output")
}

// sortAgents orders agents deterministically by name.
func sortAgents(agents []Agent) {
	for i := 0; i < len(agents); i++ {
		for j := i + 1; j < len(agents); j++ {
			if agents[j].Name < agents[i].Name {
				agents[i], agents[j] = agents[j], agents[i]
			}
		}
	}
}
