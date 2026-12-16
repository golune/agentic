package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/utility"
	"strconv"
)

type ideaResult struct {
	d    *dialog
	text string
	err  error
}

func (m *Model) ideas() {
	saved := m.cfg.Config().SavedIdeas
	opts := []choice{{"+", "Generate from an objective…"}, {"project", "Use project name and objective…"}}
	if m.current() != nil {
		opts = append(opts, choice{"recent", "Use session title and last request…"})
	}
	for i, v := range saved {
		opts = append(opts, choice{strconv.Itoa(i), clean(v)})
	}
	m.choose("Ideas   /   Saved locally", opts, func(k string) {
		switch k {
		case "+":
			m.ideaPrompt("")
		case "project":
			dir := m.cwd
			if s := m.current(); s != nil {
				dir = s.CWD
			}
			m.ideaPrompt("Project " + shortPath(dir) + " · ")
		case "recent":
			if s := m.current(); s != nil {
				m.ideaPrompt(session.Short(s.Title) + " · " + m.lastText("You"))
			}
		default:
			i, _ := strconv.Atoi(k)
			m.ideaView(saved[i], i)
		}
	})
}
func (m *Model) ideaPrompt(seed string) {
	m.inputValue("Ideas   /   Describe your goals and context", seed, func(q string) {
		if q == "" || session.Credential.MatchString(q) {
			m.notice = "Provide context without secrets"
			return
		}
		cfg := m.cfg.Config().Utility
		label := clean(cfg.Provider + " " + cfg.Model)
		if cfg.Auto {
			label = "Automatic free model selection"
		}
		m.show("confirmTurn", "Send to utility model?   "+label, nil)
		m.dialog.review = cleanLines(q)
		m.dialog.run = func(string) tea.Cmd {
			ctx, cancel := context.WithCancel(context.Background())
			m.inspect("Generating ideas…   Esc cancel")
			d := m.dialog
			m.aux.picker, m.aux.loading = cancel, d
			service := m.inference
			return func() tea.Msg {
				defer cancel()
				out, err := service.Run(ctx, cfg, utility.Ideas, q, "")
				return ideaResult{d, out, err}
			}
		}
	})
}
func (m *Model) ideaReady(v ideaResult) {
	if v.d != m.dialog {
		return
	}
	m.dialog = nil
	if v.err != nil {
		m.notice = fmt.Sprint(v.err)
		return
	}
	if session.Credential.MatchString(v.text) {
		m.notice = "Sensitive result discarded"
		return
	}
	m.ideaView(cleanLines(v.text), -1)
}
func (m *Model) ideaView(text string, index int) {
	m.show("confirmTurn", "Ideas   /   Enter actions   Esc dismiss", nil)
	m.dialog.review = text
	m.dialog.accept = func(string) {
		action := "Save locally"
		if index >= 0 {
			action = "Remove saved suggestion"
		}
		m.choose("Ideas", []choice{{"draft", "Create AgenticChat draft…"}, {"session", "Create development session…"}, {"refine", "Refine…"}, {"save", action}}, func(op string) {
			switch op {
			case "session":
				m.structuredDraft(nil, text, "session")
			case "draft":
				m.chatWithDraft(nil, text)
			case "refine":
				m.ideaPrompt(text + "\nRefine by ")
			case "save":
				cfg := m.cfg.Config()
				old := cfg.SavedIdeas
				if index < 0 {
					if len(old) >= 20 {
						m.notice = "Remove a saved suggestion first (limit 20)"
						return
					}
					cfg.SavedIdeas = append([]string{text}, old...)
				} else {
					cfg.SavedIdeas = append(old[:index:index], old[index+1:]...)
				}
				if err := m.cfg.Save(); err != nil {
					cfg.SavedIdeas = old
					m.notice = err.Error()
					return
				}
				m.ideas()
			}
		})
	}
}
