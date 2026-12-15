package supervisor

import (
	"context"
	"errors"
	"strings"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
)

func (s *hub) processByID(id string) *process {
	for _, p := range s.sessions {
		if p.ID == id {
			return p
		}
	}
	for _, r := range s.rooms {
		for _, p := range r.members {
			if p.ID == id {
				return p
			}
		}
	}
	return nil
}

// matchLearned returns a template associated with the process executable and
// invocation structure. The found flag is true even when validation fails so
// callers can fall back to inference instead of reusing a broken template.
func (s *hub) matchLearned(p *process) (tpl adapters.ResumeTemplate, found, valid bool) {
	inv := adapters.Invocation(p.AgentID, p.Model)
	for _, t := range s.learned {
		if !t.SameTarget(p.Executable, p.AgentID, inv) {
			continue
		}
		found = true
		if t.Validate() {
			return adapters.CloneResumeTemplate(t), true, true
		}
	}
	return adapters.ResumeTemplate{}, found, false
}

func (s *hub) learnTemplate(tpl adapters.ResumeTemplate) {
	for i := range s.learned {
		if s.learned[i].SameTarget(tpl.Executable, tpl.AgentID, tpl.Invocation) {
			s.learned[i] = adapters.CloneResumeTemplate(tpl)
			return
		}
	}
	s.learned = append(s.learned, adapters.CloneResumeTemplate(tpl))
}

// resumeArgsFor builds the safe argv for a PTY resume. An inferred proposal
// takes priority until the user confirms or rejects it. A learned template is
// used next, then the built-in registry.
func (s *hub) resumeArgsFor(p *process) (args []string, tpl *adapters.ResumeTemplate, inferred, ok bool) {
	if p.Structured() || p.ptySession == "" {
		return nil, nil, false, false
	}
	if p.ptyProposal != nil && p.ptyInferred {
		if expanded, valid := adapters.ExpandTemplate(*p.ptyProposal, p.ptySession, p.Model); valid {
			cp := adapters.CloneResumeTemplate(*p.ptyProposal)
			return expanded, &cp, true, true
		}
	}
	if learned, found, valid := s.matchLearned(p); found {
		if valid {
			if expanded, ok := adapters.ExpandTemplate(learned, p.ptySession, p.Model); ok {
				cp := adapters.CloneResumeTemplate(learned)
				return expanded, &cp, false, true
			}
		}
	}
	if native, ok := adapters.ResumeArgs(p.AgentID, p.ptySession, p.Model); ok {
		return native, nil, false, true
	}
	return nil, nil, false, false
}

func (s *hub) inferPTYSession(p *process, transcript string) {
	if !s.hasUtility || !adapters.HasResumeHint(transcript) {
		return
	}
	cfg, cwd, agentID := s.utility, p.CWD, p.AgentID
	executable, model := p.Executable, p.Model
	invocation := adapters.Invocation(agentID, model)
	target := p
	go func() {
		plan, err := s.inference.ExtractSessionPlan(context.Background(), cfg, transcript, cwd)
		if err != nil || !adapters.ValidSessionID(plan.SessionID) {
			return
		}
		var proposal *adapters.ResumeTemplate
		if len(plan.ResumeArgs) > 0 && plan.ExtractPattern != "" {
			t := adapters.ResumeTemplate{
				Executable: executable, Invocation: invocation, AgentID: agentID,
				Args: append([]string(nil), plan.ResumeArgs...), Pattern: plan.ExtractPattern,
			}
			if t.Validate() && !templateHasLiteral(t, plan.SessionID) {
				if _, ok := adapters.ExpandTemplate(t, plan.SessionID, model); ok {
					cp := adapters.CloneResumeTemplate(t)
					proposal = &cp
				}
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if target.PID != 0 {
			return
		}
		target.setPTYSession(plan.SessionID)
		target.ptyProposal = proposal
		target.ptyInferred = proposal != nil
		target.resumeConfirm = nil
	}()
}

func templateHasLiteral(t adapters.ResumeTemplate, value string) bool {
	if value == "" {
		return false
	}
	if strings.Contains(t.Pattern, value) {
		return true
	}
	for _, arg := range t.Args {
		if strings.Contains(arg, value) {
			return true
		}
	}
	return false
}

// capturePTYSession extracts a native agent's resumable session identifier.
// A learned template is used deterministically first. If its pattern fails or
// its template is incompatible, only the configured utility model is used and
// its result must be confirmed before it is learned. The result is validated;
// launch later builds argv with the registered executable and supported resume
// arguments, never a model-generated shell command.
func (s *hub) capturePTYSession(p *process, transcript string) {
	if p.Structured() || transcript == "" {
		return
	}
	if learned, found, valid := s.matchLearned(p); found {
		if valid {
			if id, ok := adapters.ExtractWithPattern(learned.Pattern, transcript); ok {
				if _, ok := adapters.ExpandTemplate(learned, id, p.Model); ok {
					p.setPTYSession(id)
					cp := adapters.CloneResumeTemplate(learned)
					p.ptyProposal = &cp
					p.ptyInferred = false
					p.ptyTranscript = ""
					return
				}
			}
		}
	} else if adapters.ResumeSupported(p.AgentID) {
		if id := adapters.ParseSessionID(p.AgentID, transcript); id != "" {
			p.setPTYSession(id)
			p.ptyProposal = nil
			p.ptyInferred = false
			p.ptyTranscript = ""
			return
		}
	}
	p.ptyTranscript = transcript
	s.inferPTYSession(p, transcript)
}

func (s *hub) confirmResume(r session.Request) error {
	p := s.processByID(r.ID)
	if p == nil {
		return errors.New("session not found")
	}
	if p.resumeConfirm == nil {
		return errors.New("no pending resume confirmation")
	}
	switch r.Text {
	case "yes":
		tpl := adapters.CloneResumeTemplate(*p.resumeConfirm)
		if !tpl.Validate() {
			return errors.New("invalid resume template")
		}
		s.learnTemplate(tpl)
		cp := adapters.CloneResumeTemplate(tpl)
		p.ptyProposal = &cp
		p.ptyInferred = false
		p.ptyTranscript = ""
		p.resumeConfirm = nil
		return nil
	case "no":
		transcript := p.ptyTranscript
		p.resumeConfirm = nil
		p.ptyProposal = nil
		p.ptyInferred = false
		p.setPTYSession("")
		stopped := p.PID == 0
		if p.PID != 0 && !p.Structured() {
			p.restart = false
			s.terminate(p)
		}
		p.ptyTranscript = transcript
		if stopped {
			s.inferPTYSession(p, transcript)
		}
		return nil
	default:
		return errors.New("invalid resume confirmation")
	}
}
