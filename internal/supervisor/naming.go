package supervisor

import (
	"context"

	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/utility"
)

// Called under the hub lock only after an explicit prompt was accepted.
// A manual rename always wins, including after a detach or process restart.
func (s *hub) nameFirst(p *process, r session.Request) {
	if !p.Untitled || p.room != nil {
		return
	}
	fallback := utility.Fallback(r.Text)
	if fallback == "" {
		return
	}
	p.Untitled = false
	if r.Utility == nil || !r.Utility.Name || credential.MatchString(r.Text) {
		s.save()
		return
	}
	p.Title = fallback
	s.save()
	// A large broadcast should never fan out unbounded catalog requests.
	// Additional sessions already have a persistent local title.
	if s.naming >= 4 {
		return
	}
	s.naming++
	cfg, dir, prompt := *r.Utility, p.CWD, r.Text
	ctx, cancel := context.WithCancel(context.Background())
	p.cancelName = cancel
	p.Naming = true
	go func() {
		defer cancel()
		title, err := s.inference.Run(ctx, cfg, utility.Name, prompt, dir)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.naming--
		if ctx.Err() != nil {
			return
		}
		p.Naming = false
		p.cancelName = nil
		if err == nil && !credential.MatchString(title) {
			p.Title = title
			s.save()
		}
		s.notify()
	}()
}
