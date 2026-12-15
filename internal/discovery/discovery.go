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
// It is populated from the centralized catalog in catalog.go.
var KnownAgents map[string]Agent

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
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
