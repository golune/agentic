package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/discovery"
)

type agentDraft struct {
	editing    string
	step       int
	name       string
	executable string
	args       []string
	protocols  []adapters.CustomProtocol
}

func executableAvailable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}

// customDiscovered turns available custom integrations into discovery records.
// adapters.Modes expands the record into all selectable protocol modes.
func (m *Model) customDiscovered() []discovery.Agent {
	var out []discovery.Agent
	for _, c := range m.cfg.Config().CustomAgents {
		if !executableAvailable(c.Executable) {
			continue
		}
		modes := adapters.CustomAgentModes(c)
		if len(modes) == 0 {
			continue
		}
		caps := []discovery.Capability{discovery.CapChat, discovery.CapProjects}
		for _, p := range c.Protocols {
			if p.Protocol == adapters.ACP || p.Protocol == adapters.RPC {
				caps = append(caps, discovery.CapModels)
				break
			}
		}
		out = append(out, discovery.Agent{
			ID:           modes[0],
			Name:         c.Name,
			Description:  "Custom agent integration.",
			Executable:   c.Executable,
			Basename:     filepath.Base(c.Executable),
			Capabilities: caps,
			Custom:       true,
		})
	}
	return out
}

func (m *Model) rebuildAgents() {
	adapters.SetCustomAgents(m.cfg.Config().CustomAgents)
	raw := append([]discovery.Agent(nil), m.rawAgents...)
	custom := m.customDiscovered()
	raw = append(raw, custom...)
	m.installed = len(raw)
	m.agents = adapters.Modes(raw)
	m.dashboard.cursor[startTab] = 0
}

func (m *Model) applyCustomAgents() {
	m.rebuildAgents()
	m.chat = chatCache{}
}

func findCustom(list []adapters.CustomAgent, query string) (adapters.CustomAgent, bool) {
	q := strings.TrimSpace(query)
	if q == "" {
		return adapters.CustomAgent{}, false
	}
	for _, c := range list {
		if strings.EqualFold(c.ID, q) || strings.EqualFold(c.Name, q) {
			return c, true
		}
	}
	for _, c := range list {
		if strings.Contains(strings.ToLower(c.ID), strings.ToLower(q)) || strings.Contains(strings.ToLower(c.Name), strings.ToLower(q)) {
			return c, true
		}
	}
	return adapters.CustomAgent{}, false
}

func findBuiltin(query string) (discovery.Builtin, bool) {
	q := strings.TrimSpace(query)
	if q == "" {
		return discovery.Builtin{}, false
	}
	if b, ok := discovery.Builtins[q]; ok {
		return b, true
	}
	for _, b := range discovery.BuiltinList {
		if strings.EqualFold(b.ID, q) || strings.EqualFold(b.Name, q) {
			return b, true
		}
		for _, mode := range b.Modes {
			if strings.EqualFold(mode.ID, q) {
				return b, true
			}
		}
	}
	for alias, a := range discovery.KnownAgents {
		if strings.EqualFold(alias, q) {
			if b, ok := discovery.Builtins[a.ID]; ok {
				return b, true
			}
		}
	}
	return discovery.Builtin{}, false
}

func (m *Model) agentCommand(arg string) {
	action, rest := "list", ""
	trimmed := strings.TrimSpace(arg)
	if trimmed != "" {
		if i := strings.IndexFunc(trimmed, func(r rune) bool { return r == ' ' || r == '\t' }); i >= 0 {
			action, rest = strings.ToLower(trimmed[:i]), strings.TrimSpace(trimmed[i:])
		} else {
			action = strings.ToLower(trimmed)
		}
	}
	switch action {
	case "", "list":
		m.agentList()
	case "add":
		m.startAgentForm(nil, rest)
	case "edit":
		cfg := m.cfg.Config().CustomAgents
		if rest == "" {
			if len(cfg) == 0 {
				m.notice = "No custom agents to edit · use /agent add"
				return
			}
			opts := make([]choice, 0, len(cfg))
			for _, c := range cfg {
				opts = append(opts, choice{c.ID, fmt.Sprintf("%-20s Custom   %s", c.Name, c.Executable)})
			}
			m.show("agentEditPick", "Edit custom agent", opts)
			m.dialog.run = func(value string) tea.Cmd {
				if c, ok := findCustom(m.cfg.Config().CustomAgents, value); ok {
					m.startAgentForm(&c, "")
				}
				return nil
			}
			return
		}
		if c, ok := findCustom(cfg, rest); ok {
			m.startAgentForm(&c, "")
			return
		}
		if _, ok := findBuiltin(rest); ok {
			m.notice = "Built-in agents cannot be edited · use /agent add for a custom integration"
			return
		}
		m.notice = "Unknown agent · /agent list"
	case "remove":
		if rest == "" {
			cfg := m.cfg.Config().CustomAgents
			if len(cfg) == 0 {
				m.notice = "No custom agents to remove"
				return
			}
			opts := make([]choice, 0, len(cfg))
			for _, c := range cfg {
				opts = append(opts, choice{c.ID, fmt.Sprintf("%-20s Custom   %s", c.Name, c.Executable)})
			}
			m.show("agentRemovePick", "Remove custom agent", opts)
			m.dialog.run = func(value string) tea.Cmd {
				if c, ok := findCustom(m.cfg.Config().CustomAgents, value); ok {
					m.confirmRemoveCustom(c)
				}
				return nil
			}
			return
		}
		if c, ok := findCustom(m.cfg.Config().CustomAgents, rest); ok {
			m.confirmRemoveCustom(c)
			return
		}
		if _, ok := findBuiltin(rest); ok {
			m.notice = "Built-in agents cannot be removed"
			return
		}
		m.notice = "Unknown custom agent · /agent list"
	case "inspect":
		if rest == "" {
			m.agentList()
			return
		}
		m.showAgentDetail(rest)
	default:
		// Accept /agent <id-or-name> as an inspect shortcut.
		m.showAgentDetail(action)
	}
}

func (m *Model) agentList() {
	opts := []choice{}
	for _, c := range m.cfg.Config().CustomAgents {
		state := "installed"
		if !executableAvailable(c.Executable) {
			state = "unavailable"
		}
		opts = append(opts, choice{"custom:" + c.ID, fmt.Sprintf("%-18s %-11s %-7s %-16s %s", c.Name, state, "Custom", c.ID, adapters.FormatProtocols(c.Protocols))})
	}
	for _, b := range discovery.BuiltinList {
		state := "not installed"
		if len(m.installedModesFor(b)) > 0 {
			state = "installed"
		}
		kind := "Built-in"
		label := fmt.Sprintf("%-18s %-11s %-7s %-20s %s", b.Name, state, kind, b.ID, strings.Join(b.Executables, ", "))
		opts = append(opts, choice{"builtin:" + b.ID, label})
	}
	m.show("agentList", "Agents · Built-in and Custom", opts)
	m.dialog.hint = "Enter inspect   Esc close"
	m.dialog.run = func(value string) tea.Cmd {
		m.showAgentDetail(value)
		return nil
	}
}

func modeList(b discovery.Builtin) string {
	var lines []string
	for _, m := range b.Modes {
		proto := string(m.Protocol)
		args := strings.TrimSpace(adapters.FormatArgs(m.Args))
		if args == "" {
			args = "(none)"
		}
		model := "native model selector"
		if m.Model {
			if m.Protocol == adapters.Native {
				flag := m.ModelFlag
				if flag == "" {
					flag = "--model"
				}
				model = "explicit model via " + flag
			} else {
				model = "protocol model selection"
			}
		}
		lines = append(lines, fmt.Sprintf("  %-4s %-20s args: %s · %s", proto, m.ID, args, model))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) showAgentDetail(key string) {
	key = strings.TrimSpace(key)
	if strings.HasPrefix(key, "custom:") {
		id := strings.TrimPrefix(key, "custom:")
		if c, ok := findCustom(m.cfg.Config().CustomAgents, id); ok {
			m.showCustomDetail(c)
			return
		}
	}
	if c, ok := findCustom(m.cfg.Config().CustomAgents, key); ok {
		m.showCustomDetail(c)
		return
	}
	if id, ok := strings.CutPrefix(key, "builtin:"); ok {
		key = id
	}
	if b, ok := findBuiltin(key); ok {
		m.showBuiltinDetail(b)
		return
	}
	m.notice = "Unknown agent · /agent list"
}

func (m *Model) showCustomDetail(c adapters.CustomAgent) {
	var b strings.Builder
	fmt.Fprintf(&b, "Custom agent\n\nName: %s\nID: %s\nExecutable: %s\n", c.Name, c.ID, c.Executable)
	if executableAvailable(c.Executable) {
		b.WriteString("Availability: available\n")
	} else {
		b.WriteString("Availability: unavailable · executable missing or not executable\n")
	}
	b.WriteString("Category: Custom\nProtocols:\n")
	for _, p := range c.Protocols {
		args := adapters.EffectiveArgs(c, p)
		fmt.Fprintf(&b, "  %-4s mode %s · args: %s\n", p.Protocol, adapters.CustomAgentModes(adapters.CustomAgent{ID: c.ID, Protocols: []adapters.CustomProtocol{p}})[0], valueOrNone(adapters.FormatArgs(args)))
	}
	b.WriteString("\nSession continuation: structured ACP/RPC session restoration when supported by the agent; PTY uses learned or inferred resume templates.\n")
	b.WriteString("\nActions:\n  /agent edit " + c.ID + "\n  /agent remove " + c.ID + "\n")
	m.inspect(b.String())
}

func valueOrNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none)"
	}
	return s
}

// installedModesFor returns the discovered modes belonging to b. Companion
// executables are matched only by their own integration ID.
func (m *Model) installedModesFor(b discovery.Builtin) []discovery.Agent {
	var out []discovery.Agent
	for _, a := range m.agents {
		if a.ID == b.ID {
			out = append(out, a)
			continue
		}
		if b.Base != "" {
			continue
		}
		for _, mode := range b.Modes {
			if mode.ID == a.ID {
				out = append(out, a)
				break
			}
		}
	}
	return out
}

func (m *Model) showBuiltinDetail(b discovery.Builtin) {
	var bld strings.Builder
	fmt.Fprintf(&bld, "Built-in agent\n\nName: %s\nID: %s\nDescription: %s\nCategory: Built-in\n", b.Name, b.ID, b.Description)
	installed := "not installed"
	if modes := m.installedModesFor(b); len(modes) > 0 {
		installed = "installed · " + modes[0].Executable
	}
	if installed == "not installed" {
		for _, exe := range b.Executables {
			if path, err := lookExecutable(exe); err == nil {
				installed = "installed · " + path
				break
			}
		}
	}
	fmt.Fprintf(&bld, "Availability: %s\nExecutables: %s\nProtocols:\n%s\n", installed, strings.Join(b.Executables, ", "), modeList(b))
	if b.Resume != nil && len(b.Resume.Args) > 0 {
		fmt.Fprintf(&bld, "Deterministic PTY resume: %s\n", adapters.FormatArgs(b.Resume.Args))
	} else {
		bld.WriteString("Deterministic PTY resume: none documented · learned PTY resume templates remain available\n")
	}
	if len(b.Capabilities) > 0 {
		caps := make([]string, len(b.Capabilities))
		for i, c := range b.Capabilities {
			caps[i] = string(c)
		}
		fmt.Fprintf(&bld, "Capabilities: %s\n", strings.Join(caps, ", "))
	}
	if installed == "not installed" {
		bld.WriteString("\nInstall only when you choose to:\n")
		if b.Install != "" {
			bld.WriteString("  " + b.Install + "\n")
		}
		if b.Docs != "" {
			bld.WriteString("  Docs: " + b.Docs + "\n")
		}
	} else if b.Docs != "" {
		bld.WriteString("\nDocs: " + b.Docs + "\n")
	}
	bld.WriteString("\nBuilt-in agents cannot be edited or removed.\n")
	m.inspect(bld.String())
}

func lookExecutable(name string) (string, error) {
	return adapters.ResolveExecutable(name)
}

func (m *Model) confirmRemoveCustom(c adapters.CustomAgent) {
	m.show("agentRemove", "Remove custom agent · "+c.Name, []choice{{"confirm", "Remove custom integration"}, {"cancel", "Keep integration"}})
	m.dialog.hint = "Enter select   Esc cancel"
	m.dialog.run = func(value string) tea.Cmd {
		if value == "confirm" {
			m.removeCustomAgent(c.ID)
		}
		return nil
	}
}

func (m *Model) removeCustomAgent(id string) {
	cfg := m.cfg.Config()
	old := adapters.CloneCustomAgents(cfg.CustomAgents)
	var next []adapters.CustomAgent
	removed := false
	for _, c := range old {
		if c.ID == id {
			removed = true
			continue
		}
		next = append(next, c)
	}
	if !removed {
		m.notice = "Custom agent not found · /agent list"
		return
	}
	cfg.CustomAgents = next
	if err := m.cfg.Save(); err != nil {
		cfg.CustomAgents = old
		adapters.SetCustomAgents(old)
		m.notice = "Cannot save config · " + err.Error()
		return
	}
	m.applyCustomAgents()
	m.notice = "Removed custom agent · " + id
}

func (m *Model) startAgentForm(editing *adapters.CustomAgent, prefillName string) {
	draft := &agentDraft{}
	if editing != nil {
		draft.editing = editing.ID
		draft.name = editing.Name
		draft.executable = editing.Executable
		draft.args = append([]string(nil), editing.Args...)
		draft.protocols = append([]adapters.CustomProtocol(nil), editing.Protocols...)
	} else if strings.TrimSpace(prefillName) != "" {
		draft.name = strings.TrimSpace(prefillName)
	}
	m.show("agentForm", "", nil)
	m.dialog.agent = draft
	m.agentFill(0)
}

func (m *Model) agentFill(step int) {
	d := m.dialog
	a := d.agent
	if a == nil {
		return
	}
	a.step = step
	d.problem = ""
	prefix := "Add custom agent"
	if a.editing != "" {
		prefix = "Edit custom agent · " + a.editing
	}
	labels := []string{"1 Name", "2 Executable", "3 Launch arguments", "4 Protocols"}
	d.title = prefix + "   /   " + labels[step]
	switch step {
	case 0:
		d.field.Placeholder = "Display name"
		d.field.SetValue(a.name)
		d.hint = "Enter next   Esc cancel"
	case 1:
		d.field.Placeholder = "Command on PATH or absolute path"
		d.field.SetValue(a.executable)
		d.hint = "Enter validate executable   Esc back"
	case 2:
		d.field.Placeholder = "--flag value   (blank allowed)"
		d.field.SetValue(adapters.FormatArgs(a.args))
		d.hint = "Enter next   Esc back"
	case 3:
		d.field.Placeholder = "PTY, ACP=--acp, RPC=--rpc"
		d.field.SetValue(adapters.FormatProtocols(a.protocols))
		d.hint = "Enter save   Esc back"
	}
	d.field.CursorEnd()
}

func (m *Model) agentKey(k tea.KeyPressMsg) {
	d := m.dialog
	a := d.agent
	if a == nil {
		return
	}
	switch k.String() {
	case "esc", "ctrl+c":
		if a.step > 0 {
			// Save the current field text only for navigation, then restore the
			// previous step's stored value.
			m.agentFill(a.step - 1)
		} else {
			m.dialog = nil
		}
		return
	case "enter":
		m.agentAdvance()
		return
	}
	d.problem = ""
	d.edit(k)
}

func (m *Model) agentAdvance() {
	d := m.dialog
	a := d.agent
	if a == nil {
		return
	}
	value := strings.TrimSpace(d.field.Value())
	switch a.step {
	case 0:
		if value == "" || len(value) > 80 {
			d.problem = "Name is required and must be at most 80 characters"
			return
		}
		a.name = value
		m.agentFill(1)
	case 1:
		path, err := adapters.ResolveExecutable(value)
		if err != nil {
			d.problem = err.Error()
			return
		}
		a.executable = path
		m.agentFill(2)
	case 2:
		args, err := adapters.ParseArgs(value)
		if err != nil {
			d.problem = err.Error()
			return
		}
		a.args = args
		m.agentFill(3)
	case 3:
		protocols, err := adapters.ParseProtocols(value)
		if err != nil {
			d.problem = err.Error()
			return
		}
		a.protocols = protocols
		cfg := m.cfg.Config()
		id := a.editing
		if id == "" {
			id = adapters.CustomID(a.name, cfg.CustomAgents)
		}
		agent := adapters.CustomAgent{
			ID:         id,
			Name:       strings.TrimSpace(a.name),
			Executable: a.executable,
			Args:       append([]string(nil), a.args...),
			Protocols:  append([]adapters.CustomProtocol(nil), a.protocols...),
		}
		if err := adapters.ValidateCustomAgent(agent, cfg.CustomAgents, a.editing); err != nil {
			d.problem = err.Error()
			return
		}
		old := adapters.CloneCustomAgents(cfg.CustomAgents)
		if a.editing != "" {
			replaced := false
			for i := range cfg.CustomAgents {
				if cfg.CustomAgents[i].ID == a.editing {
					cfg.CustomAgents[i] = agent
					replaced = true
					break
				}
			}
			if !replaced {
				cfg.CustomAgents = append(cfg.CustomAgents, agent)
			}
		} else {
			cfg.CustomAgents = append(cfg.CustomAgents, agent)
		}
		if err := m.cfg.Save(); err != nil {
			cfg.CustomAgents = old
			adapters.SetCustomAgents(old)
			d.problem = "Cannot save config · " + err.Error()
			return
		}
		m.applyCustomAgents()
		m.dialog = nil
		action := "Added"
		if a.editing != "" {
			action = "Updated"
		}
		m.notice = action + " custom agent · " + agent.Name + " (" + agent.ID + ")"
	}
}
