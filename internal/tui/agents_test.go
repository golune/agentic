package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
)

func TestAgentAddEditRemoveWorkflow(t *testing.T) {
	m, out := model(t)
	defer adapters.SetCustomAgents(nil)
	dir := t.TempDir()
	executable := filepath.Join(dir, "local-agent")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	// Add workflow: name, executable, launch args, protocols.
	m.command("agent", "add")
	if m.dialog == nil || m.dialog.name != "agentForm" || m.dialog.agent == nil || m.dialog.agent.step != 0 {
		t.Fatal("agent add did not open form")
	}
	typeText(m, "Local Echo")
	press(m, tea.KeyEnter)
	typeText(m, executable)
	press(m, tea.KeyEnter)
	typeText(m, `--flag "two words"`)
	press(m, tea.KeyEnter)
	typeText(m, "PTY, ACP=--acp")
	press(m, tea.KeyEnter)
	if m.dialog != nil || !strings.Contains(m.notice, "Added custom agent") {
		t.Fatalf("add did not finish: dialog=%+v notice=%q", m.dialog, m.notice)
	}
	cfg := m.cfg.Config().CustomAgents
	if len(cfg) != 1 {
		t.Fatalf("custom agents = %+v", cfg)
	}
	c := cfg[0]
	if c.ID != "local-echo" || c.Name != "Local Echo" || c.Executable != executable || len(c.Args) != 2 || c.Args[1] != "two words" || len(c.Protocols) != 2 {
		t.Fatalf("stored custom agent = %+v", c)
	}
	if c.Protocols[1].Protocol != adapters.ACP || len(c.Protocols[1].Args) != 1 || c.Protocols[1].Args[0] != "--acp" {
		t.Fatalf("protocol config = %+v", c.Protocols)
	}
	if !adapters.IsCustom("local-echo") || !adapters.IsCustom("local-echo-acp") {
		t.Fatal("custom registry not updated after add")
	}
	ids := map[string]bool{}
	for _, a := range m.agents {
		ids[a.ID] = a.Custom
	}
	if custom, ok := ids["local-echo"]; !ok || !custom {
		t.Fatalf("custom PTY missing from agent selection: %+v", m.agents)
	}
	if custom, ok := ids["local-echo-acp"]; !ok || !custom {
		t.Fatalf("custom ACP missing from agent selection: %+v", m.agents)
	}

	// The selection picker labels the custom integration and includes both modes.
	m.command("new", "")
	if m.dialog == nil || m.dialog.name != "new" {
		t.Fatal("new picker missing")
	}
	var labels []string
	for _, item := range m.dialog.items.FilteredItems() {
		labels = append(labels, item.(*CompletionItem).Text())
	}
	m.dialog = nil
	joined := strings.Join(labels, "\n")
	if !strings.Contains(joined, "Custom") || !strings.Contains(joined, "Local Echo") || strings.Count(joined, "Local Echo") < 2 {
		t.Fatalf("new picker lacks custom distinction/modes: %s", joined)
	}

	// Requests carry custom integrations to the supervisor.
	m.request(session.Request{Op: "select", ID: "x"})
	if req := <-out; req.CustomAgents == nil || len(*req.CustomAgents) != 1 {
		t.Fatalf("request missing custom agents: %+v", req.CustomAgents)
	}
	for len(out) > 0 {
		<-out
	}

	// Edit workflow preserves the ID and updates all fields.
	m.command("agent", "edit local-echo")
	if m.dialog == nil || m.dialog.agent == nil || m.dialog.agent.editing != "local-echo" || m.dialog.field.Value() != "Local Echo" {
		t.Fatalf("edit form not prefilled: %+v", m.dialog)
	}
	m.dialog.field.SetValue("Local Echo Two")
	press(m, tea.KeyEnter)
	if m.dialog.field.Value() != executable {
		t.Fatalf("edit executable = %q", m.dialog.field.Value())
	}
	press(m, tea.KeyEnter)
	press(m, tea.KeyEnter)
	m.dialog.field.SetValue("ACP=--acp-2")
	press(m, tea.KeyEnter)
	if m.dialog != nil || !strings.Contains(m.notice, "Updated custom agent") {
		t.Fatalf("edit did not finish: dialog=%+v notice=%q", m.dialog, m.notice)
	}
	cfg = m.cfg.Config().CustomAgents
	if len(cfg) != 1 || cfg[0].ID != "local-echo" || cfg[0].Name != "Local Echo Two" || len(cfg[0].Protocols) != 1 || cfg[0].Protocols[0].Args[0] != "--acp-2" {
		t.Fatalf("edited custom agent = %+v", cfg)
	}

	// Built-in agents cannot be edited or removed.
	m.command("agent", "remove codex")
	if m.dialog != nil || !strings.Contains(m.notice, "cannot be removed") {
		t.Fatalf("built-in remove response: dialog=%+v notice=%q", m.dialog, m.notice)
	}
	m.command("agent", "remove kilo-acp")
	if m.dialog != nil || !strings.Contains(m.notice, "cannot be removed") {
		t.Fatalf("built-in mode remove response: dialog=%+v notice=%q", m.dialog, m.notice)
	}
	m.command("agent", "edit codex")
	if m.dialog != nil || !strings.Contains(m.notice, "cannot be edited") {
		t.Fatalf("built-in edit response: dialog=%+v notice=%q", m.dialog, m.notice)
	}
	if len(m.cfg.Config().CustomAgents) != 1 {
		t.Fatal("built-in rejection changed custom config")
	}

	// Inspect shows category, protocol modes, and availability.
	m.command("agent", "inspect local-echo")
	if m.dialog == nil || m.dialog.name != "inspect" || !strings.Contains(m.dialog.review, "Custom agent") || !strings.Contains(m.dialog.review, "ACP") {
		t.Fatalf("custom inspection = %+v", m.dialog)
	}
	m.dialog = nil
	m.command("agent", "inspect goose")
	if m.dialog == nil || m.dialog.name != "inspect" || !strings.Contains(m.dialog.review, "Built-in agent") || !strings.Contains(m.dialog.review, "Install") || !strings.Contains(m.dialog.review, "goose-acp") {
		t.Fatalf("built-in inspection = %+v", m.dialog)
	}
	m.dialog = nil

	// Remove requires confirmation; Enter accepts the first action.
	m.command("agent", "remove local-echo")
	if m.dialog == nil || m.dialog.name != "agentRemove" {
		t.Fatalf("remove confirmation missing: %+v", m.dialog)
	}
	press(m, tea.KeyEnter)
	if len(m.cfg.Config().CustomAgents) != 0 {
		t.Fatalf("custom agent not removed: %+v", m.cfg.Config().CustomAgents)
	}
	if adapters.IsCustom("local-echo") || adapters.IsCustom("local-echo-acp") {
		t.Fatal("custom registry not cleared after remove")
	}
	for _, a := range m.agents {
		if a.ID == "local-echo" || a.ID == "local-echo-acp" {
			t.Fatal("removed custom agent remained in selection")
		}
	}
}

func TestAgentAddValidatesExecutableAndProtocols(t *testing.T) {
	m, _ := model(t)
	defer adapters.SetCustomAgents(nil)
	m.command("agent", "add")
	typeText(m, "Bad Agent")
	press(m, tea.KeyEnter)
	typeText(m, filepath.Join(t.TempDir(), "missing"))
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.agent == nil || m.dialog.agent.step != 1 || m.dialog.problem == "" {
		t.Fatalf("bad executable not rejected: %+v", m.dialog)
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "tool")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	m.dialog.field.SetValue(exe)
	press(m, tea.KeyEnter)
	m.dialog.field.SetValue("--ok")
	press(m, tea.KeyEnter)
	m.dialog.field.SetValue("BOGUS")
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.agent.step != 3 || m.dialog.problem == "" {
		t.Fatalf("bad protocol not rejected: %+v", m.dialog)
	}
	if len(m.cfg.Config().CustomAgents) != 0 {
		t.Fatal("invalid integration was registered")
	}
}
