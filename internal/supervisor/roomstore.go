package supervisor

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
)

// Persist launch recipes, never approvals, transcripts, drafts or live queues.
type recipe struct {
	ID, UUID, Title, CWD string
	Policy              session.Policy
	Archived            bool
	Members             []memberRecipe
}
type memberRecipe struct {
	Title, AgentID, AgentName, Executable, CWD, Model string
	Profile                                           session.Profile
}

func recipeOf(r *room) recipe {
	v := recipe{ID: r.ID, UUID: r.UUID, Title: r.Title, CWD: r.CWD, Policy: r.Policy, Archived: r.Archived}
	for _, p := range r.members {
		v.Members = append(v.Members, memberRecipe{p.Title, p.AgentID, p.AgentName, p.Executable, p.CWD, p.Model, p.profile})
	}
	return v
}
func (s *hub) offline(v recipe) (*room, error) {
	if v.ID == "" || v.Title == "" || len(v.Members) > 6 {
		return nil, errors.New("invalid room definition")
	}
	if err := v.Policy.Validate(); err != nil {
		return nil, err
	}
	if v.CWD != "" && !filepath.IsAbs(v.CWD) {
		return nil, errors.New("invalid room directory")
	}
	r := &room{hub: s, Session: session.Session{ID: v.ID, UUID: v.UUID, Title: v.Title, CWD: v.CWD, Policy: v.Policy, Shared: true, Status: "running", Archived: v.Archived}}
	for _, m := range v.Members {
		p := &process{room: r, profile: m.Profile, Session: session.Session{ID: rand.Text()[:10], Title: m.Title, AgentID: m.AgentID, AgentName: m.AgentName, Executable: m.Executable, CWD: m.CWD, Model: m.Model, Status: "stopped"}}
		if !adapters.RoomCapable(p.AgentID) || !session.ValidName(p.Title) || r.member(p.Title) != nil || !filepath.IsAbs(p.Executable) || !filepath.IsAbs(p.CWD) {
			return nil, errors.New("invalid agent launch recipe")
		}
		if err := p.profile.Validate(); err != nil {
			return nil, err
		}
		r.members = append(r.members, p)
	}
	return r, nil
}
func (s *hub) loadRooms() {
	if s.recent == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(s.recent), "rooms.json"))
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	var entries []recipe
	if err != nil || json.Unmarshal(data, &entries) != nil || len(entries) > 16 {
		s.roomErr = errors.New("cannot load rooms.json · check configuration")
		return
	}
	var loaded []*room
	for _, v := range entries {
		for _, other := range loaded {
			if other.ID == v.ID || strings.EqualFold(other.Title, v.Title) {
				s.roomErr = errors.New("duplicate room in rooms.json")
				return
			}
		}
		r, err := s.offline(v)
		if err != nil {
			s.roomErr = fmt.Errorf("rooms.json: %w", err)
			return
		}
		loaded = append(loaded, r)
	}
	s.rooms = loaded
}
func (s *hub) saveRooms() error {
	if s.recent == "" {
		return nil
	}
	if s.roomErr != nil {
		return s.roomErr
	}
	entries := make([]recipe, 0, len(s.rooms))
	for _, r := range s.rooms {
		entries = append(entries, recipeOf(r))
	}
	file, err := os.CreateTemp(filepath.Dir(s.recent), ".rooms-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(entries)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(filepath.Dir(s.recent), "rooms.json"))
}
func (s *hub) editRoom(c *client, r *room, q session.Request) error {
	switch q.Op {
	case "policy":
		if q.Target == "supervisor" && r.member(q.Text) == nil {
			return errors.New("choose a member")
		}
		if err := r.Policy.Set(q.Target, q.Text); err != nil {
			return err
		}
		if q.Target == "mode" {
			r.note("Mode · " + r.Policy.Mode)
		}
	case "rename", "duplicate":
		if strings.TrimSpace(q.Text) == "" || len(q.Text) > 128 {
			return errors.New("use a room name of 1–128 bytes")
		}
		for _, other := range s.rooms {
			if other != r && sameRoomName(q.Text, other.Title) {
				return errors.New("room name taken")
			}
		}
		if q.Op == "rename" {
			r.Title = s.namedRoom(r, q.Text)
			return nil
		}
		if len(s.rooms) >= 16 {
			return errors.New("maximum 16 rooms")
		}
		v := recipeOf(r)
		v.ID = rand.Text()[:10]
		v.UUID = ""
		v.Archived = false
		copy, err := s.offline(v)
		if err != nil {
			return err
		}
		copy.Title = s.namedRoom(copy, q.Text)
		s.rooms = append(s.rooms, copy)
		c.notice = "Duplicated offline · /restore to launch"
	case "archive":
		r.Archived = true
		for _, p := range r.members {
			p.restart = false
			s.terminate(p)
		}
	case "restore":
		r.Archived = false
		for _, p := range r.members {
			if p.PID == 0 {
				if err := s.launch(p); err != nil {
					r.note(p.Title + " · " + err.Error())
				}
			} else if p.Status == "stopping" {
				r.note("Still stopping · retry /restore")
			}
		}
	case "profile":
		p := r.member(q.Target)
		if p == nil {
			return errors.New("member not found")
		}
		next := p.profile
		val := q.Text
		switch q.Title {
		case "mute", "unmute":
			next.Muted = q.Title == "mute"
		case "role":
			next.Role = val
		case "agentprompt":
			next.Prompt = val
		case "provider":
			next.Provider = val
		case "avatar":
			next.Avatar = val
		case "color":
			next.Color = strings.TrimPrefix(val, "#")
		case "participation":
			if p.Structured() {
				return errors.New("participation is for PTY members")
			}
			next.Participation = val
		case "permissions":
			if !p.Structured() {
				return errors.New("manage permissions in the native terminal")
			}
			next.Permission = val
		case "rate", "limit":
			n, err := strconv.Atoi(val)
			if err != nil {
				return errors.New("expected an integer")
			}
			if q.Title == "rate" {
				next.Rate = n
			} else {
				next.Context = n
			}
		case "nickname":
			if !session.ValidName(val) || r.member(val) != nil {
				return errors.New("choose an unused nickname")
			}
			if r.member(r.Policy.Supervisor) == p {
				r.Policy.Supervisor = val
			}
			p.Title = val
		case "model":
			if _, err := adapters.Args(p.AgentID, val); err != nil {
				return err
			}
			if p.Status == "stopping" {
				return errors.New("wait for restart")
			}
			p.Model = val
			if p.PID != 0 {
				p.restart = true
				s.terminate(p)
			}
		default:
			return errors.New("unknown profile field")
		}
		if err := next.Validate(); err != nil {
			return err
		}
		p.profile = next
	}
	c.notice = "Updated · " + r.Title
	return nil
}
