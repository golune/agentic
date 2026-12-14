// Package adapters provides a modular integration layer for AI coding
// agents. Each adapter knows how to launch, configure, and communicate with
// a specific agent while Agentic retains ownership of the process, session,
// and UI.
package adapters

import (
	"context"
	"fmt"
	"sync"

	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
)

// Adapter integrates a single coding agent with Agentic.
type Adapter interface {
	// ID returns the stable agent identifier (e.g. "claude-code").
	ID() string
	// Name returns the human-readable agent name.
	Name() string
	// Capabilities returns the capabilities this adapter relies on.
	Capabilities() []discovery.Capability
	// BuildArgs constructs the command-line arguments to launch the agent
	// for the given session. The prompt is not included here; it is sent
	// through the PTY after launch via SendInput.
	BuildArgs(sess *session.Session) []string
	// ModelFlag returns the CLI flag(s) used to select a model, or nil if
	// the agent does not support model selection on the command line.
	ModelFlag(model string) []string
	// Launch starts the agent process through the supervisor.
	Launch(ctx context.Context, sup Supervisor, svc *session.Service, sess *session.Session, args []string) error
	// HandlePermission responds to an interactive permission request. It
	// returns whether the request was granted and any descriptive detail.
	HandlePermission(prompt string) (granted bool, detail string, err error)
}

// Supervisor is the subset of the supervisor API used by adapters.
type Supervisor interface {
	Launch(ctx context.Context, sess *session.Session, agent discovery.Agent, args []string) error
	SendInput(sessionID, text string) error
}

// defaultAdapter is the generic PTY-based adapter used for most agents.
type defaultAdapter struct {
	id         string
	name       string
	caps       []discovery.Capability
	executable string
}

// Default returns a generic adapter for the given agent.
func Default(id, name, executable string, caps ...discovery.Capability) Adapter {
	return &defaultAdapter{id: id, name: name, executable: executable, caps: caps}
}

func (a *defaultAdapter) ID() string                           { return a.id }
func (a *defaultAdapter) Name() string                         { return a.name }
func (a *defaultAdapter) Capabilities() []discovery.Capability { return a.caps }

func (a *defaultAdapter) BuildArgs(sess *session.Session) []string {
	args := []string{}
	if sess.CWD != "" {
		args = append(args, "--cwd", sess.CWD)
	}
	if sess.Model != "" {
		args = append(args, a.ModelFlag(sess.Model)...)
	}
	return args
}

func (a *defaultAdapter) ModelFlag(model string) []string {
	if model == "" {
		return nil
	}
	return []string{"--model", model}
}

func (a *defaultAdapter) Launch(ctx context.Context, sup Supervisor, svc *session.Service, sess *session.Session, args []string) error {
	agent := discovery.Agent{
		ID:           a.id,
		Name:         a.name,
		Executable:   a.executable,
		Capabilities: a.caps,
	}
	if err := sup.Launch(ctx, sess, agent, args); err != nil {
		svc.SetStatus(sess.ID, session.StatusError)
		return fmt.Errorf("launching %s: %w", a.name, err)
	}
	return nil
}

func (a *defaultAdapter) HandlePermission(prompt string) (bool, string, error) {
	return false, "", fmt.Errorf("permission request not handled: %s", prompt)
}

// Registry manages registered adapters by agent ID.
type Registry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
}

// NewRegistry creates an empty adapter registry.
func NewRegistry() *Registry {
	return &Registry{adapters: make(map[string]Adapter)}
}

// Register adds an adapter to the registry.
func (r *Registry) Register(a Adapter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters[a.ID()] = a
}

// Get returns the adapter for the given agent ID, or nil.
func (r *Registry) Get(id string) Adapter {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.adapters[id]
}

// All returns every registered adapter.
func (r *Registry) All() []Adapter {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Adapter, 0, len(r.adapters))
	for _, a := range r.adapters {
		out = append(out, a)
	}
	return out
}

// ForAgent returns the best adapter for a discovered agent, falling back to
// the default adapter.
func (r *Registry) ForAgent(a discovery.Agent) Adapter {
	if ad := r.Get(a.ID); ad != nil {
		return ad
	}
	return Default(a.ID, a.Name, a.Executable, a.Capabilities...)
}

// Builtin returns a registry pre-populated with adapters for every known
// agent.
func Builtin() *Registry {
	r := NewRegistry()
	for id, a := range discovery.KnownAgents {
		r.Register(Default(id, a.Name, a.Executable, a.Capabilities...))
	}
	return r
}
