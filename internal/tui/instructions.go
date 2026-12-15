package tui

import (
	"context"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/xdg"
)

type setupResult struct {
	dialog  *dialog
	id, dir string
	plan    *adapters.RTKPlan
	err     error
}

func (m *Model) projectSetup(kind, arg string) tea.Cmd {
	s := m.current()
	if s == nil || s.Shared || s.Busy || m.TurnToken != "" {
		m.notice = "Open an idle agent session or use F7 for a room terminal"
		return nil
	}
	if kind == "instructions" {
		file, err := adapters.Instructions(s.AgentID, m.cfg.Config().GlobalPrompt)
		if err != nil {
			m.notice = err.Error()
			return nil
		}
		m.previewProject(s.CWD, file)
		return nil
	}
	m.inspect("Preparing RTK integration…")
	result := setupResult{dialog: m.dialog, id: s.ID, dir: s.CWD}
	agent, state := s.AgentID, xdg.DataDir()
	legacy := []string{filepath.Join(xdg.StateDir(), "run", "rtk"), filepath.Join(m.cfg.Config().SocketDir, "rtk")}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = xdg.Ensure(state, 0o700)
		for _, src := range legacy {
			_ = adapters.MigrateRTK(filepath.Join(state, "rtk"), src)
		}
		result.plan, result.err = adapters.PlanRTK(ctx, agent, result.dir, state, arg)
		return result
	}
}
func (m *Model) previewProject(dir string, file adapters.ProjectFile) {
	m.show("confirmTurn", "Review project file · may be committed to Git", nil)
	m.dialog.review = clean(filepath.Join(dir, file.Path)) + "\n\n" + file.Content
	m.dialog.hint = "Enter create   ↑↓ inspect   Esc cancel"
	m.dialog.accept = func(string) {
		if err := file.Create(dir); err != nil {
			m.notice = err.Error()
			return
		}
		m.notice = "Created " + file.Path + " · restart the agent to load it"
	}
}

func (m *Model) reviewRTK(v setupResult) {
	if m.dialog != v.dialog || m.Active != v.id {
		return
	}
	m.dialog = nil
	if v.err != nil {
		m.notice = v.err.Error()
		return
	}
	review := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return ' '
		}
		return r
	}, v.plan.Preview())
	if !v.plan.Changed() {
		m.inspect(review)
		return
	}
	m.show("confirmTurn", "RTK · review project changes before applying", nil)
	m.dialog.review = review
	m.dialog.hint = "Enter apply   ↑↓ inspect   Esc cancel"
	m.dialog.accept = func(string) {
		s := m.current()
		if s == nil || s.ID != v.id || s.CWD != v.dir || s.Busy {
			m.notice = "Session changed · preview again"
			return
		}
		if err := v.plan.Apply(); err != nil {
			m.notice = err.Error()
			return
		}
		m.notice = "RTK files updated · restart the agent to load changes"
	}
}
