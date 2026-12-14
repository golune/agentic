// Package tui contains the Bubble Tea user interface. Slash commands are
// defined here as the primary control surface, modeled on the Codex-style
// command palette.
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
)

// Command is a slash command handled by the TUI.
type Command struct {
	Name        string
	Description string
	// Usage shows the argument syntax, e.g. "<agent> <cwd>".
	Usage string
	// Handler runs the command. args is the raw text after the command name.
	// It returns a tea.Cmd for side effects and an optional status message.
	Handler func(m *Model, args string) (tea.Cmd, string)
}

// Commands is the full slash command registry.
var Commands map[string]Command

func init() {
	Commands = map[string]Command{
		"agents": {
			Name:        "agents",
			Description: "Display discovered agents and their capabilities.",
			Handler:     cmdAgents,
		},
		"new": {
			Name:        "new",
			Description: "Launch a new agent session.",
			Usage:       "<agent> [cwd]",
			Handler:     cmdNew,
		},
		"switch": {
			Name:        "switch",
			Description: "Switch to an active session.",
			Handler:     cmdSwitch,
		},
		"sessions": {
			Name:        "sessions",
			Description: "Display all sessions.",
			Handler:     cmdSessions,
		},
		"model": {
			Name:        "model",
			Description: "Select the current agent's model.",
			Usage:       "<model>",
			Handler:     cmdModel,
		},
		"cwd": {
			Name:        "cwd",
			Description: "Select a working directory for the current session.",
			Usage:       "<path>",
			Handler:     cmdCwd,
		},
		"rename": {
			Name:        "rename",
			Description: "Rename the current session.",
			Usage:       "<name>",
			Handler:     cmdRename,
		},
		"stop": {
			Name:        "stop",
			Description: "Stop an agent session.",
			Usage:       "[session]",
			Handler:     cmdStop,
		},
		"restart": {
			Name:        "restart",
			Description: "Restart an agent session.",
			Usage:       "[session]",
			Handler:     cmdRestart,
		},
		"detach": {
			Name:        "detach",
			Description: "Detach from the current session (session keeps running).",
			Handler:     cmdDetach,
		},
		"resume": {
			Name:        "resume",
			Description: "Resume an existing (stopped) session.",
			Usage:       "<session>",
			Handler:     cmdResume,
		},
		"status": {
			Name:        "status",
			Description: "Display agent activity across sessions.",
			Handler:     cmdStatus,
		},
		"resources": {
			Name:        "resources",
			Description: "Display CPU and memory consumption per agent.",
			Handler:     cmdResources,
		},
		"broadcast": {
			Name:        "broadcast",
			Description: "Send a prompt to selected agents.",
			Usage:       "<prompt>",
			Handler:     cmdBroadcast,
		},
		"refresh": {
			Name:        "refresh",
			Description: "Rediscover installed agents.",
			Handler:     cmdRefresh,
		},
		"theme": {
			Name:        "theme",
			Description: "Change the interface theme.",
			Usage:       "<dark|light|charm>",
			Handler:     cmdTheme,
		},
		"settings": {
			Name:        "settings",
			Description: "Open settings.",
			Handler:     cmdSettings,
		},
		"clear": {
			Name:        "clear",
			Description: "Clear the current display.",
			Handler:     cmdClear,
		},
		"help": {
			Name:        "help",
			Description: "Display available commands.",
			Handler:     cmdHelp,
		},
		"quit": {
			Name:        "quit",
			Description: "Close the dashboard without stopping agents.",
			Handler:     cmdQuit,
		},
	}
}

// List returns all commands sorted by name.
func List() []Command {
	out := make([]Command, 0, len(Commands))
	for _, c := range Commands {
		out = append(out, c)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Name < out[i].Name {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// Find returns the command by name, or nil.
func Find(name string) *Command {
	c, ok := Commands[name]
	if !ok {
		return nil
	}
	return &c
}

// ---- command handlers ----

func cmdAgents(m *Model, args string) (tea.Cmd, string) {
	agents, err := m.discovery.Discover()
	if err != nil {
		return nil, err.Error()
	}
	if len(agents) == 0 {
		return nil, "No agents discovered. Run /refresh to scan again."
	}
	var b strings.Builder
	b.WriteString("Discovered agents:\n\n")
	for _, a := range agents {
		b.WriteString(fmt.Sprintf("  %s (%s)", a.Name, a.ID))
		if a.Version != "" {
			b.WriteString(fmt.Sprintf(" v%s", a.Version))
		}
		b.WriteString("\n")
		caps := capsLabel(a.Capabilities)
		if caps != "" {
			b.WriteString(fmt.Sprintf("    capabilities: %s\n", caps))
		}
		b.WriteString(fmt.Sprintf("    executable: %s\n\n", a.Executable))
	}
	return nil, b.String()
}

func cmdNew(m *Model, args string) (tea.Cmd, string) {
	parts := strings.Fields(args)
	if len(parts) == 0 {
		return nil, "Usage: /new <agent> [cwd]"
	}
	agentID := parts[0]
	cwd := "."
	if len(parts) > 1 {
		cwd = parts[1]
	}
	agent := m.discovery.FindByID(agentID)
	if agent == nil {
		// Try discovery to surface it.
		agents, err := m.discovery.Discover()
		if err != nil {
			return nil, err.Error()
		}
		for _, a := range agents {
			if a.ID == agentID || a.Basename == agentID {
				c := a
				agent = &c
				break
			}
		}
	}
	if agent == nil {
		return nil, fmt.Sprintf("Agent %q not found. Run /agents to list discovered agents.", agentID)
	}
	if cwd == "" {
		cwd = "."
	}
	absCwd, err := resolveCwd(cwd)
	if err != nil {
		absCwd = cwd
	}
	sess := session.FromAgent(*agent, absCwd, m.selectedModel)
	if err := m.service.CreateSession(sess); err != nil {
		return nil, fmt.Sprintf("Failed to create session: %v", err)
	}
	adapter := m.registry.ForAgent(*agent)
	cmdArgs := adapter.BuildArgs(sess)
	if err := m.sup.Launch(m.ctx, sess, *agent, cmdArgs); err != nil {
		return nil, err.Error()
	}
	m.selectSession(sess.ID)
	return nil, fmt.Sprintf("Launched %s session (%s)", agent.Name, shortID(sess.ID))
}

func cmdSwitch(m *Model, args string) (tea.Cmd, string) {
	sessions := m.service.List()
	if len(sessions) == 0 {
		return nil, "No sessions."
	}
	name := strings.TrimSpace(args)
	if name == "" {
		// List sessions for selection.
		var b strings.Builder
		b.WriteString("Active sessions:\n")
		for _, s := range sessions {
			mark := " "
			if s.ID == m.currentSessionID {
				mark = ">"
			}
			b.WriteString(fmt.Sprintf("  %s %s [%s] %s\n", mark, shortID(s.ID), s.Status, s.Title))
		}
		return nil, b.String()
	}
	for _, s := range sessions {
		if shortID(s.ID) == name || s.ID == name || s.Title == name {
			m.selectSession(s.ID)
			return nil, fmt.Sprintf("Switched to %s", s.Title)
		}
	}
	return nil, fmt.Sprintf("Session %q not found.", name)
}

func cmdSessions(m *Model, args string) (tea.Cmd, string) {
	sessions := m.service.List()
	if len(sessions) == 0 {
		return nil, "No sessions."
	}
	var b strings.Builder
	b.WriteString("Sessions:\n")
	for _, s := range sessions {
		mark := " "
		if s.ID == m.currentSessionID {
			mark = ">"
		}
		b.WriteString(fmt.Sprintf("  %s %s [%s] %s · %s · %s\n", mark, shortID(s.ID), s.Status, s.AgentName, s.Model, s.CWD))
	}
	return nil, b.String()
}

func cmdModel(m *Model, args string) (tea.Cmd, string) {
	model := strings.TrimSpace(args)
	if model == "" {
		return nil, "Usage: /model <model>"
	}
	if m.currentSessionID == "" {
		return nil, "No active session."
	}
	if err := m.service.SetModel(m.currentSessionID, model); err != nil {
		return nil, err.Error()
	}
	m.selectedModel = model
	return nil, fmt.Sprintf("Model set to %s for session %s", model, shortID(m.currentSessionID))
}

func cmdCwd(m *Model, args string) (tea.Cmd, string) {
	cwd := strings.TrimSpace(args)
	if cwd == "" {
		return nil, "Usage: /cwd <path>"
	}
	if m.currentSessionID == "" {
		return nil, "No active session."
	}
	abs, err := resolveCwd(cwd)
	if err != nil {
		abs = cwd
	}
	if err := m.service.SetCWD(m.currentSessionID, abs); err != nil {
		return nil, err.Error()
	}
	return nil, fmt.Sprintf("Working directory set to %s", abs)
}

func cmdRename(m *Model, args string) (tea.Cmd, string) {
	title := strings.TrimSpace(args)
	if title == "" {
		return nil, "Usage: /rename <name>"
	}
	if m.currentSessionID == "" {
		return nil, "No active session."
	}
	if err := m.service.Rename(m.currentSessionID, title); err != nil {
		return nil, err.Error()
	}
	return nil, fmt.Sprintf("Renamed to %s", title)
}

func cmdStop(m *Model, args string) (tea.Cmd, string) {
	id := m.resolveSession(args)
	if id == "" {
		return nil, "No session specified."
	}
	if err := m.sup.Stop(id); err != nil {
		return nil, err.Error()
	}
	return nil, fmt.Sprintf("Stopping session %s", shortID(id))
}

func cmdRestart(m *Model, args string) (tea.Cmd, string) {
	id := m.resolveSession(args)
	if id == "" {
		return nil, "No session specified."
	}
	sess, err := m.service.Get(id)
	if err != nil {
		return nil, err.Error()
	}
	if err := m.sup.Stop(id); err != nil {
		return nil, err.Error()
	}
	agent := discovery.Agent{ID: sess.AgentID, Name: sess.AgentName, Executable: sess.Executable}
	adapter := m.registry.ForAgent(agent)
	if err := m.sup.Stop(id); err != nil {
		return nil, err.Error()
	}
	if err := m.sup.Launch(m.ctx, sess, agent, adapter.BuildArgs(sess)); err != nil {
		return nil, err.Error()
	}
	return nil, fmt.Sprintf("Restarting session %s", shortID(id))
}

func cmdDetach(m *Model, args string) (tea.Cmd, string) {
	return nil, "Detached. Sessions keep running in the background. Reopen Agentic to reconnect."
}

func cmdResume(m *Model, args string) (tea.Cmd, string) {
	id := m.resolveSession(args)
	if id == "" {
		return nil, "No session specified."
	}
	sess, err := m.service.Get(id)
	if err != nil {
		return nil, err.Error()
	}
	agent := discovery.Agent{ID: sess.AgentID, Name: sess.AgentName, Executable: sess.Executable}
	adapter := m.registry.ForAgent(agent)
	if err := m.sup.Launch(m.ctx, sess, agent, adapter.BuildArgs(sess)); err != nil {
		return nil, err.Error()
	}
	m.selectSession(id)
	return nil, fmt.Sprintf("Resumed session %s", shortID(id))
}

func cmdStatus(m *Model, args string) (tea.Cmd, string) {
	sessions := m.service.List()
	var b strings.Builder
	b.WriteString("Agent activity:\n")
	for _, s := range sessions {
		b.WriteString(fmt.Sprintf("  %s [%s] %s · %s\n", shortID(s.ID), s.Status, s.AgentName, s.Title))
		if s.PermissionsPending {
			b.WriteString("     awaiting permission\n")
		}
	}
	return nil, b.String()
}

func cmdResources(m *Model, args string) (tea.Cmd, string) {
	sessions := m.service.List()
	var b strings.Builder
	b.WriteString("Resource consumption:\n")
	for _, s := range sessions {
		b.WriteString(fmt.Sprintf("  %s %s: CPU %.1f%%  Mem %d KB\n", shortID(s.ID), s.AgentName, s.Resources.CPUPerc, s.Resources.MemKB))
	}
	return nil, b.String()
}

func cmdBroadcast(m *Model, args string) (tea.Cmd, string) {
	prompt := strings.TrimSpace(args)
	if prompt == "" {
		return nil, "Usage: /broadcast <prompt>"
	}
	sessions := m.service.List()
	count := 0
	for _, s := range sessions {
		if s.Status == session.StatusRunning || s.Status == session.StatusIdle {
			_ = m.sup.SendInput(s.ID, prompt+"\n")
			count++
		}
	}
	return nil, fmt.Sprintf("Broadcast to %d session(s).", count)
}

func cmdRefresh(m *Model, args string) (tea.Cmd, string) {
	return m.refreshAgents(), "Refreshing agents..."
}

func cmdTheme(m *Model, args string) (tea.Cmd, string) {
	theme := strings.TrimSpace(args)
	if theme == "" {
		return nil, "Usage: /theme <dark|light|charm>"
	}
	if err := m.config.SetTheme(config.Theme(theme)); err != nil {
		return nil, err.Error()
	}
	m.rebuildStyles()
	return nil, fmt.Sprintf("Theme set to %s", theme)
}

func cmdSettings(m *Model, args string) (tea.Cmd, string) {
	return nil, "Settings: use /theme, /resources. Config stored at " + m.config.Path()
}

func cmdClear(m *Model, args string) (tea.Cmd, string) {
	if m.currentSessionID == "" {
		return nil, "No active session."
	}
	m.service.ClearOutput(m.currentSessionID)
	return nil, "Display cleared."
}

func cmdHelp(m *Model, args string) (tea.Cmd, string) {
	names := make([]string, 0, len(Commands))
	for n := range Commands {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("Slash commands:\n\n")
	for _, n := range names {
		c := Commands[n]
		line := fmt.Sprintf("  /%s", c.Name)
		if c.Usage != "" {
			line += fmt.Sprintf(" %s", c.Usage)
		}
		b.WriteString(line + "\n")
		b.WriteString(fmt.Sprintf("      %s\n", c.Description))
	}
	b.WriteString("\nOrdinary text is sent to the selected agent. / opens the command menu.")
	return nil, b.String()
}

func cmdQuit(m *Model, args string) (tea.Cmd, string) {
	return tea.Quit, ""
}

func capsLabel(caps []discovery.Capability) string {
	if len(caps) == 0 {
		return "-"
	}
	out := make([]string, 0, len(caps))
	for _, c := range caps {
		out = append(out, string(c))
	}
	return strings.Join(out, ", ")
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// resolveCwd expands a user-supplied working directory to an absolute path.
func resolveCwd(cwd string) (string, error) {
	cwd = strings.TrimSpace(cwd)
	if cwd == "" {
		cwd = "."
	}
	if strings.HasPrefix(cwd, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return cwd, err
		}
		cwd = strings.Replace(cwd, "~", home, 1)
	}
	return filepath.Abs(cwd)
}
