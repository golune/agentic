package supervisor

import (
	"context"

	"github.com/kilocode/agentic/internal/adapters"
)

// capturePTYSession extracts a native agent's resumable session identifier.
// Deterministic parsing runs first. Only a configured utility model and only
// output with a resume hint can trigger the inference fallback. The result is
// validated; launch later builds argv with the registered executable and
// supported resume arguments, never a model-generated shell command.
func (s *hub) capturePTYSession(p *process, transcript string) {
	if !adapters.ResumeSupported(p.AgentID) || transcript == "" {
		return
	}
	if id := adapters.ParseSessionID(p.AgentID, transcript); id != "" {
		p.setPTYSession(id)
		return
	}
	if !s.hasUtility || !adapters.HasResumeHint(transcript) {
		return
	}
	cfg, cwd, agentID := s.utility, p.CWD, p.AgentID
	target := p
	go func() {
		id, err := s.inference.ExtractSession(context.Background(), cfg, transcript, cwd)
		if err != nil || !adapters.ValidSessionID(id) || !adapters.ResumeSupported(agentID) {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if target.PID != 0 {
			return
		}
		target.setPTYSession(id)
	}()
}
