package supervisor

import (
	"context"
	"slices"
	"strings"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/utility"
)

// uniqueUUID never repeats a UUID that a known session or room already holds.
func (s *hub) uniqueUUID() string {
	used := func(id string) bool {
		if slices.ContainsFunc(s.sessions, func(p *process) bool { return p.UUID == id }) {
			return true
		}
		return slices.ContainsFunc(s.rooms, func(r *room) bool {
			return r.UUID == id || slices.ContainsFunc(r.members, func(p *process) bool { return p.UUID == id })
		})
	}
	for {
		id := session.NewUUID()
		if !used(id) {
			return id
		}
	}
}

// named composes the generated name and keeps the session UUID stable.
func (s *hub) named(p *process, name string) string {
	if p.UUID == "" {
		p.UUID = s.uniqueUUID()
	}
	return session.Name(name, string(adapters.For(p.AgentID).Protocol), p.UUID)
}

// namedRoom composes the generated room name and keeps its UUID stable.
func (s *hub) namedRoom(r *room, name string) string {
	if r.UUID == "" {
		r.UUID = s.uniqueUUID()
	}
	return session.Name(name, "ROOM", r.UUID)
}

// sameRoomName compares room names by their readable part.
func sameRoomName(a, b string) bool {
	return strings.EqualFold(session.Slug(a), session.Slug(session.Short(b)))
}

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
	p.Title = s.named(p, fallback)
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
			p.Title = s.named(p, title)
			s.save()
		}
		s.notify()
	}()
}
