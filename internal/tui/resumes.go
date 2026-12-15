package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
)

func (m *Model) resumePromptTarget() (string, *adapters.ResumeTemplate) {
	s := m.current()
	if s == nil {
		return "", nil
	}
	if s.ResumeProposal != nil {
		return s.ID, s.ResumeProposal
	}
	if m.Terminal != nil && m.Terminal.ResumeProposal != nil {
		return m.Terminal.ID, m.Terminal.ResumeProposal
	}
	if s.Shared {
		for i := range s.Members {
			if s.Members[i].ResumeProposal != nil {
				return s.Members[i].ID, s.Members[i].ResumeProposal
			}
		}
	}
	return "", nil
}

func (m *Model) promptResume() {
	if m.resumeDefer {
		m.resumeDefer = false
		return
	}
	if m.dialog != nil || m.menu != nil || m.Active == "" {
		return
	}
	id, prop := m.resumePromptTarget()
	if id == "" || prop == nil {
		return
	}
	key := id + "\x00" + prop.Executable + "\x00" + strings.Join(prop.Args, " ") + "\x00" + prop.Pattern
	if m.resumeAsked == key {
		return
	}
	m.resumeAsked = key
	tpl := adapters.CloneResumeTemplate(*prop)
	sid := id
	m.show("resumeConfirm", "Confirm PTY resume", []choice{
		{"yes", "Yes · the correct conversation was restored"},
		{"no", "No · reject and infer the resume again"},
	})
	m.dialog.hint = "Enter choose · learned resume is stored for " + filepath.Base(tpl.Executable)
	m.dialog.run = func(v string) tea.Cmd {
		if v == "yes" {
			if err := m.learnResume(tpl); err != nil {
				m.notice = "Resume preference not saved · " + err.Error()
				return nil
			}
			m.request(session.Request{Op: "resume_confirm", ID: sid, Text: "yes"})
			m.notice = "Learned resume template saved for " + filepath.Base(tpl.Executable)
			return nil
		}
		m.request(session.Request{Op: "resume_confirm", ID: sid, Text: "no"})
		m.notice = "Resume rejected · inference will run again"
		return nil
	}
}

func (m *Model) learnResume(tpl adapters.ResumeTemplate) error {
	if !tpl.Validate() {
		return errors.New("invalid resume template")
	}
	old := m.cfg.Config().LearnedResumes
	list := adapters.CloneResumeTemplates(old)
	replaced := false
	for i := range list {
		if list[i].SameTarget(tpl.Executable, tpl.AgentID, tpl.Invocation) {
			list[i] = adapters.CloneResumeTemplate(tpl)
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, adapters.CloneResumeTemplate(tpl))
	}
	m.cfg.Config().LearnedResumes = list
	if err := m.cfg.Save(); err != nil {
		m.cfg.Config().LearnedResumes = old
		return err
	}
	return nil
}

func (m *Model) saveResumes(old []adapters.ResumeTemplate) bool {
	if err := m.cfg.Save(); err != nil {
		m.cfg.Config().LearnedResumes = old
		m.notice = "Preferences not saved · " + err.Error()
		return false
	}
	m.request(session.Request{Op: "resume_templates"})
	return true
}

func (m *Model) resumeCommand(arg string) {
	arg = strings.TrimSpace(arg)
	if arg == "" || arg == "list" {
		m.resumeList()
		return
	}
	fields := strings.Fields(arg)
	switch fields[0] {
	case "inspect":
		if len(fields) != 2 {
			m.notice = "Use /resumes inspect N"
			return
		}
		n, err := strconv.Atoi(fields[1])
		if err != nil {
			m.notice = "Use /resumes inspect N"
			return
		}
		m.resumeDetail(n - 1)
	case "remove":
		if len(fields) != 2 {
			m.notice = "Use /resumes remove N"
			return
		}
		n, err := strconv.Atoi(fields[1])
		list := m.cfg.Config().LearnedResumes
		if err != nil || n < 1 || n > len(list) {
			m.notice = "Use /resumes remove N"
			return
		}
		m.choose(fmt.Sprintf("Remove learned resume template #%d?", n), []choice{{"keep", "Keep"}, {"remove", "Remove"}}, func(v string) {
			if v == "remove" {
				m.resumeRemove(n - 1)
			}
		})
	case "reset":
		m.resumeReset()
	default:
		m.notice = "Use /resumes, /resumes inspect N, /resumes remove N or /resumes reset"
	}
}

func (m *Model) resumeList() {
	list := m.cfg.Config().LearnedResumes
	if len(list) == 0 {
		m.notice = "No learned resume templates"
		return
	}
	opts := make([]choice, 0, len(list)+1)
	for i, t := range list {
		opts = append(opts, choice{
			fmt.Sprintf("inspect:%d", i),
			fmt.Sprintf("#%d %s · %s · %s", i+1, filepath.Base(t.Executable), strings.Join(t.Args, " "), t.Pattern),
		})
	}
	opts = append(opts, choice{"reset", "Reset all learned resume templates"})
	m.show("resumes", "Learned PTY resumes · Enter inspect or reset", opts)
	m.dialog.hint = "Enter inspect or reset   Esc close"
	m.dialog.run = func(v string) tea.Cmd {
		if v == "reset" {
			m.resumeReset()
			return nil
		}
		if raw, ok := strings.CutPrefix(v, "inspect:"); ok {
			if n, err := strconv.Atoi(raw); err == nil {
				m.resumeDetail(n)
			}
		}
		return nil
	}
}

func (m *Model) resumeDetail(i int) {
	list := m.cfg.Config().LearnedResumes
	if i < 0 || i >= len(list) {
		m.notice = "Resume template not found"
		return
	}
	t := list[i]
	inv := "(none)"
	if len(t.Invocation) > 0 {
		inv = strings.Join(t.Invocation, " ")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Learned PTY resume template #%d\n\nExecutable: %s\nAgent: %s\nInvocation: %s\nResume args: %s\nExtraction pattern: %s\n\n",
		i+1, t.Executable, t.AgentID, inv, strings.Join(t.Args, " "), t.Pattern)
	b.WriteString("Session identifiers are substituted at resume time. No literal session ID is stored.\n\nUse /resumes remove N to remove this template, or /resumes reset to clear all.")
	m.inspect(b.String())
}

func (m *Model) resumeRemove(i int) {
	old := m.cfg.Config().LearnedResumes
	if i < 0 || i >= len(old) {
		return
	}
	list := make([]adapters.ResumeTemplate, 0, len(old)-1)
	for j, t := range old {
		if j != i {
			list = append(list, t)
		}
	}
	m.cfg.Config().LearnedResumes = list
	if m.saveResumes(old) {
		m.notice = fmt.Sprintf("Removed learned resume template #%d", i+1)
	}
}

func (m *Model) resumeReset() {
	old := m.cfg.Config().LearnedResumes
	if len(old) == 0 {
		m.notice = "No learned resume templates"
		return
	}
	m.choose("Reset all learned resume templates?", []choice{{"keep", "Keep"}, {"reset", "Reset all"}}, func(v string) {
		if v != "reset" {
			return
		}
		current := m.cfg.Config().LearnedResumes
		m.cfg.Config().LearnedResumes = nil
		if m.saveResumes(current) {
			m.notice = "Learned resume templates reset"
		}
	})
}
