package supervisor

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
)

// A room owns dedicated agent processes. A user message is the only way to start a
// finite queue. Agent text is data and never passes through command routing.
type room struct {
	cancelName context.CancelFunc
	configured bool
	requestID  string
	session.Session
	hub              *hub
	active           map[*process]bool
	cycle, issued    int
	mode, stopReason string
	relay            bool
	lead             *process
	votes            map[string]string
	members, queue   []*process
	history          []session.Message
	historyLoaded    bool
	toolIndex        transcriptIndex
	prefix, question string
}

func (p *process) modelName() string {
	if p.Model != "" {
		return p.Model
	}
	if p.reportedModel != "" {
		return p.reportedModel
	}
	return "default"
}
func (p *process) identity() string {
	provider := p.profile.Provider
	if provider == "" {
		if v, _, ok := strings.Cut(p.modelName(), "/"); ok {
			provider = v
		} else {
			provider = "unknown provider"
		}
	}
	return strings.Join([]string{p.Title, p.AgentName, provider, p.modelName()}, " · ")
}

func (r *room) snapshot() session.Session {
	v := r.Session
	if r.mode != "" {
		v.Policy.Mode = r.mode
	}
	for _, p := range r.queue {
		v.Pending = append(v.Pending, p.Title)
	}
	v.Busy = r.busy()
	for _, p := range r.members {
		member := session.Member{Limits: p.Limits, ID: p.ID, AgentID: p.AgentID, Name: p.Title, Agent: p.AgentName, Model: p.modelName(), State: p.State(), CWD: p.CWD, Profile: p.profile, Tokens: p.Tokens, Used: p.Used, Window: p.Window, PID: p.PID, Models: p.Models}
		if p.PID != 0 && p.resumeConfirm != nil {
			cp := adapters.CloneResumeTemplate(*p.resumeConfirm)
			member.ResumeProposal = &cp
		}
		if r.active[p] || slices.Contains(r.queue, p) {
			member.Assignment = clip(r.question, 80)
		}
		v.Members = append(v.Members, member)
		if r.active[p] {
			v.Running = append(v.Running, p.Title)
			v.Speaker = strings.Join(v.Running, ", ")
			v.Phase = p.Phase
			v.Tokens += p.Tokens
			v.Used += p.Used
			v.Window += p.Window
		}
		if !v.Busy && !p.profile.Muted && (p.PID == 0 || p.Status == "error") {
			v.Phase = p.State()
		}
		if p.Initializing && !p.profile.Muted {
			v.Initializing = true
		}
		if p.Permission != "" && v.Permission == "" {
			v.RequestID = p.RequestID
			v.Permission = p.identity() + "\n" + p.Permission
		}
	}
	return v
}
func (s *hub) newRoom(c *client, q session.Request) error {
	auto := strings.TrimSpace(q.Text) == ""
	if auto {
		for i := 1; ; i++ {
			q.Text = fmt.Sprintf("Room %d", i)
			if !slices.ContainsFunc(s.rooms, func(r *room) bool { return sameRoomName(q.Text, r.Title) }) {
				break
			}
		}
	}
	if len(s.rooms) >= 16 || len(q.Text) > 128 || strings.TrimSpace(q.Text) == "" {
		return errors.New("name required · maximum 16 rooms")
	}
	if q.CWD != "" && !filepath.IsAbs(q.CWD) {
		return errors.New("room directory must be an absolute path")
	}
	for _, r := range s.rooms {
		if sameRoomName(q.Text, r.Title) {
			return errors.New("room name already taken")
		}
	}
	policy := session.DefaultPolicy()
	if q.Defaults != nil {
		policy = *q.Defaults
	}
	if err := policy.Validate(); err != nil {
		return err
	}
	r := &room{hub: s, Session: session.Session{Policy: policy, ID: rand.Text()[:10], CWD: q.CWD, Shared: true, Status: "running"}}
	r.Desk = s.newDesk()
	r.Untitled = auto
	r.Title = s.namedRoom(r, q.Text)
	if err := r.configure(); err != nil {
		return err
	}
	s.rooms = append(s.rooms, r)
	c.active = r.ID
	return nil
}

func (s *hub) handleRoom(c *client, i int, q session.Request) error {
	r := s.rooms[i]
	s.ensureRoomHistory(r)
	switch q.Op {
	case "select":
		c.active = r.ID
		r.Desk.Opened = time.Now().UnixMilli()
		if err := s.saveRooms(); err != nil {
			return err
		}
		if !r.configured && r.CWD != "" {
			if err := r.configure(); err != nil {
				c.notice = err.Error()
			}
		}
	case "draft":
		r.Draft = q.Text
	case "approve", "deny":
		for _, p := range r.members {
			if q.Token != "" && q.Token == p.RequestID && p.PID > 0 {
				return p.decide(q.Token, q.Op == "approve")
			}
		}
		return errors.New("approval expired")
	case "interrupt":
		return r.cancel("interrupted")
	case "pause":
		r.Paused = true
		r.note("Scheduling paused")
	case "resume":
		r.Paused = false
		return r.dispatch()
	case "activity":
		if r.CWD == "" {
			return errors.New("legacy room without session directory")
		}
		if !r.configured {
			if err := r.configure(); err != nil {
				return err
			}
		}
		text, err := r.journal().Timeline(q.Text)
		c.inspection = text
		return err
	case "inspect":
		c.inspection = r.inspect(q)
		return nil
	case "drop":
		if len(r.queue) == 0 {
			return errors.New("queue empty")
		}
		r.note("Skipped " + r.queue[0].Title)
		r.queue = r.queue[1:]
		return r.dispatch()
	case "send":
		if err := r.start(q); err != nil {
			return err
		}
		s.nameRoom(r, q)
		if p := r.member(q.Target); q.Attach && p != nil && !p.Structured() && p.pending != "" {
			return s.handle(c, session.Request{Op: "select", ID: p.ID, Width: q.Width, Height: q.Height})
		}
		return nil
	default:
		if r.busy() && q.Op != "disband" {
			return errors.New("finish or cancel the discussion first")
		}
		switch q.Op {
		case "policy", "profile", "rename", "duplicate", "archive", "restore":
			return s.editRoom(c, r, q)
		case "clear":
			r.history = nil
			r.toolIndex.reset()
			for _, p := range r.members {
				p.lastContext = ""
				p.answer = ""
			}
			s.deleteHistory("room", r.ID)
		case "add":
			if r.Archived {
				return errors.New("restore the room first")
			}
			if len(r.members) >= 6 {
				return errors.New("maximum six agents per room")
			}
			p := &process{hub: s, room: r, Session: session.Session{ID: rand.Text()[:10], Title: q.Title, AgentID: q.Agent.ID, AgentName: q.Agent.Name, Executable: q.Agent.Executable, Model: q.Model, CWD: q.Text}}
			if !adapters.RoomCapable(p.AgentID) || !filepath.IsAbs(p.Executable) || !filepath.IsAbs(p.CWD) {
				return errors.New("choose a registered agent and a working directory")
			}
			if p.Title == "" {
				for n := 1; ; n++ {
					p.Title = fmt.Sprintf("agent%d", n)
					if !slices.ContainsFunc(r.members, func(o *process) bool { return strings.EqualFold(o.Title, p.Title) }) {
						break
					}
				}
			}
			if !session.ValidName(p.Title) {
				return errors.New("use a one-word nickname")
			}
			for _, other := range r.members {
				if strings.EqualFold(p.Title, other.Title) {
					return errors.New("nickname already taken")
				}
			}
			p.w, p.h = c.w, c.h
			if err := s.launch(p); err != nil {
				return err
			}
			r.members = append(r.members, p)
			r.note(p.Title + " · " + p.AgentName + " joined")
		case "remove", "lead":
			for j, p := range r.members {
				if strings.EqualFold(p.Title, q.Text) {
					if q.Op == "lead" {
						copy(r.members[1:j+1], r.members[:j])
						r.members[0] = p
						r.note(p.Title + " now goes first")
						return nil
					}
					r.members = slices.Delete(r.members, j, j+1)
					r.note(p.Title + " left")
					p.restart = false
					p.detach()
					s.terminate(p)
					return nil
				}
			}
			return errors.New("unknown member · /members")
		case "disband":
			if r.cancelName != nil {
				r.cancelName()
			}
			if r.busy() {
				_ = r.cancel("interrupted")
			}
			for _, p := range r.members {
				p.restart = false
				p.detach()
				s.terminate(p)
			}
			s.rooms = slices.Delete(s.rooms, i, i+1)
			s.deleteHistory("room", r.ID)
			for v := range s.clients {
				if v.active == r.ID {
					v.active = ""
				}
			}
			if c.active == r.ID {
				c.active = ""
			}
		default:
			return errors.New("use /members, /remove or /disband in a shared session")
		}
	}
	return nil
}

func (r *room) note(text string) {
	r.history = appendMessage(r.history, session.Message{Role: "Room", Text: text}, false)
	r.hub.saveRoomHistory(r)
}
