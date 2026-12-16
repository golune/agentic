package supervisor

import (
	"context"
	"slices"
	"strings"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/utility"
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
	if p.room != nil {
		return
	}
	s.titleRequest(&p.Session, &p.cancelName, r, func(title string) {
		if title != "" {
			p.Title = s.named(p, title)
		}
		s.save()
	})
}

func (s *hub) nameRoom(r *room, q session.Request) {
	s.titleRequest(&r.Session, &r.cancelName, q, func(title string) {
		if title != "" {
			for _, other := range s.rooms {
				if other != r && sameRoomName(title, other.Title) {
					title = ""
					r.NameNote = "Title already in use · kept current room name"
					break
				}
			}
			if title != "" {
				r.Title = s.namedRoom(r, title)
			}
		}
		if err := s.saveRooms(); err != nil {
			r.NameNote = "Could not persist room name"
		}
	})
}

// The first accepted user prompt consumes eligibility, including on failure.
// Commit a local fallback before dispatch so a restart never resends the prompt.
func (s *hub) titleRequest(v *session.Session, stop *context.CancelFunc, r session.Request, save func(string)) {
	if !v.Untitled {
		return
	}
	fallback := utility.Fallback(r.Text)
	if fallback == "" {
		return
	}
	v.Untitled = false
	if r.Utility == nil || !r.Utility.Name || credential.MatchString(r.Text) {
		save("")
		return
	}
	save(fallback)
	if s.naming >= 4 {
		v.NameNote = "Local title · naming queue full"
		return
	}
	s.naming++
	cfg, dir, prompt := *r.Utility, v.CWD, r.Text
	ctx, cancel := context.WithCancel(context.Background())
	*stop = cancel
	v.Naming = true
	go func() {
		defer cancel()
		title, err := s.inference.Run(ctx, cfg, utility.Name, prompt, dir)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.naming--
		if ctx.Err() != nil {
			return
		}
		v.Naming = false
		*stop = nil
		if err != nil || credential.MatchString(title) || session.Slug(title) == "" {
			v.NameNote = "Local title · inference unavailable or unsafe response · check /utility"
		} else {
			v.NameNote = "Title generated with " + cfg.Model
			if cfg.Auto {
				v.NameNote = "Title generated with automatic utility selection"
			}
			save(title)
		}
		s.notify()
	}()
}
