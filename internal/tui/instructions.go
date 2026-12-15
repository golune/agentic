package tui

import (
	"context"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/adapters"
)

type setupResult struct {
	dialog  *dialog
	id, dir string
	file    adapters.ProjectFile
	err     error
}

func (m *Model) projectSetup(kind string) tea.Cmd {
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
	agent := s.AgentID
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		result.file, result.err = adapters.RTK(ctx, agent)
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
