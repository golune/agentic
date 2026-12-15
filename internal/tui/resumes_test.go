package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/session"
)

func resumeProposal() *adapters.ResumeTemplate {
	return &adapters.ResumeTemplate{
		Executable: "/usr/bin/custom",
		AgentID:    "custom",
		Args:       []string{"--resume", adapters.SessionPlaceholder},
		Pattern:    `(sess-[a-z0-9]+)`,
	}
}

func TestResumeConfirmationLearnsPreference(t *testing.T) {
	m, out := model(t)
	s := session.Snapshot{Active: "s1", Sessions: []session.Session{{
		ID: "s1", Title: "PTY", AgentID: "custom", Executable: "/usr/bin/custom",
		Status: "running", PID: 1, ResumeProposal: resumeProposal(),
	}}}
	m.Update(s)
	if m.dialog == nil || m.dialog.name != "resumeConfirm" {
		t.Fatalf("missing confirmation prompt: %+v", m.dialog)
	}
	press(m, tea.KeyEnter)
	if len(m.cfg.Config().LearnedResumes) != 1 {
		t.Fatalf("learned template not stored: %+v", m.cfg.Config().LearnedResumes)
	}
	learned := m.cfg.Config().LearnedResumes[0]
	if learned.Pattern != `(sess-[a-z0-9]+)` || len(learned.Args) != 2 {
		t.Fatalf("wrong learned template: %+v", learned)
	}
	for _, arg := range learned.Args {
		if strings.Contains(arg, "1234") {
			t.Fatal("literal session ID stored")
		}
	}
	reloaded, err := config.NewService(m.cfg.Path())
	if err != nil || len(reloaded.Config().LearnedResumes) != 1 {
		t.Fatalf("learned template not persisted: %v %+v", err, reloaded)
	}
	var r session.Request
	found := false
	for len(out) > 0 {
		v := <-out
		if v.Op == "resume_confirm" {
			r, found = v, true
		}
	}
	if !found || r.ID != "s1" || r.Text != "yes" || r.LearnedResumes == nil || len(*r.LearnedResumes) != 1 {
		t.Fatalf("confirmation request = %+v", r)
	}
}

func TestResumeRejectionDoesNotLearn(t *testing.T) {
	m, out := model(t)
	m.Update(session.Snapshot{Active: "s1", Sessions: []session.Session{{
		ID: "s1", Title: "PTY", AgentID: "custom", Executable: "/usr/bin/custom",
		Status: "running", PID: 1, ResumeProposal: resumeProposal(),
	}}})
	if m.dialog == nil || m.dialog.name != "resumeConfirm" {
		t.Fatal("missing confirmation prompt")
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if len(m.cfg.Config().LearnedResumes) != 0 {
		t.Fatal("rejected resume was learned")
	}
	for len(out) > 0 {
		r := <-out
		if r.Op == "resume_confirm" {
			if r.Text != "no" || r.ID != "s1" {
				t.Fatalf("reject request = %+v", r)
			}
			return
		}
	}
	t.Fatal("missing reject request")
}

func TestLearnedResumesInspectRemoveAndReset(t *testing.T) {
	m, _ := model(t)
	if err := m.learnResume(*resumeProposal()); err != nil {
		t.Fatal(err)
	}
	second := adapters.ResumeTemplate{Executable: "/usr/bin/other", Args: []string{"--continue", adapters.SessionPlaceholder}, Pattern: `(other-[0-9]+)`}
	if err := m.learnResume(second); err != nil {
		t.Fatal(err)
	}
	if len(m.cfg.Config().LearnedResumes) != 2 {
		t.Fatal("expected two learned templates")
	}
	m.command("resumes", "")
	if m.dialog == nil || m.dialog.name != "resumes" {
		t.Fatal("missing learned template list")
	}
	m.command("resumes", "inspect 1")
	if m.dialog == nil || m.dialog.name != "inspect" || !strings.Contains(m.dialog.review, `(sess-[a-z0-9]+)`) || !strings.Contains(m.dialog.review, "/usr/bin/custom") {
		t.Fatalf("inspect details missing: %+v", m.dialog)
	}
	m.command("resumes", "remove 1")
	if m.dialog == nil || m.dialog.name != "choose" {
		t.Fatal("missing removal confirmation")
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if len(m.cfg.Config().LearnedResumes) != 1 || m.cfg.Config().LearnedResumes[0].Executable != "/usr/bin/other" {
		t.Fatalf("template removal failed: %+v", m.cfg.Config().LearnedResumes)
	}
	m.command("resumes", "reset")
	if m.dialog == nil || m.dialog.name != "choose" {
		t.Fatal("missing reset confirmation")
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if len(m.cfg.Config().LearnedResumes) != 0 {
		t.Fatalf("reset failed: %+v", m.cfg.Config().LearnedResumes)
	}
	reloaded, err := config.NewService(m.cfg.Path())
	if err != nil || len(reloaded.Config().LearnedResumes) != 0 {
		t.Fatalf("reset not persisted: %v %+v", err, reloaded)
	}
}
