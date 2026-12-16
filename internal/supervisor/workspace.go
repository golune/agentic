package supervisor

import (
	"crypto/rand"
	"errors"
	"slices"
	"time"

	"github.com/golune/agentic/internal/session"
)

func (s *hub) newDesk() session.Workspace {
	now := time.Now().UnixMilli()
	accent := ""
	if len(s.sessions) > 0 {
		accent = s.sessions[0].Desk.Accent
	}
	index := (len(s.sessions) + len(s.rooms)) % len(session.Accents)
	if session.Accents[index] == accent {
		index = (index + 1) % len(session.Accents)
	}
	return session.Workspace{Created: now, Opened: now, Accent: session.Accents[index]}
}
func (s *hub) persistDesk(p *process) error {
	if s.store == nil {
		return nil
	}
	return s.store.PutWorkspace(p.ID, p.Desk)
}
func (s *hub) workspaceRequest(c *client, q session.Request) (bool, error) {
	switch q.Op {
	case "accent", "pin", "shelve", "unarchive", "access":
	default:
		return false, nil
	}
	var v *session.Session
	var target *process
	for _, p := range s.sessions {
		if p.ID == q.ID {
			target = p
			v = &p.Session
			break
		}
	}
	if v == nil {
		for _, r := range s.rooms {
			if r.ID == q.ID {
				v = &r.Session
				break
			}
		}
	}
	if v == nil {
		return true, errors.New("session unavailable")
	}
	old := v.Desk
	switch q.Op {
	case "pin":
		v.Desk.Pinned = !old.Pinned
	case "accent":
		if !slices.Contains(session.Accents, q.Text) {
			return true, errors.New("unknown accent")
		}
		v.Desk.Accent = q.Text
	case "access":
		if target == nil || !target.Structured() {
			return true, errors.New("requires a structured standalone session")
		}
		switch q.Text {
		case "manual", "scoped":
		case "full":
			if q.Token != "confirm-full:"+v.ID {
				return true, errors.New("confirm full access first")
			}
		default:
			return true, errors.New("invalid access mode")
		}
		v.Desk.Access = q.Text
		v.Desk.Grant = ""
	case "shelve", "unarchive":
		if target == nil {
			return true, errors.New("use room archive controls")
		}
		if q.Op == "shelve" && (v.Busy || v.Permission != "") {
			return true, errors.New("finish or cancel the turn first")
		}
		v.Desk.Archived = q.Op == "shelve"
	}
	var err error
	if target != nil {
		err = s.persistDesk(target)
	} else {
		err = s.saveRooms()
	}
	if err != nil {
		v.Desk = old
		return true, err
	}
	if q.Op == "access" {
		target.cancelPlanned()
		target.DispatchID = rand.Text()
		target.record("access", q.Text+" · old grants revoked")
	}
	if q.Op == "shelve" {
		target.restart = false
		s.terminate(target)
		if c.active == v.ID {
			c.active = ""
		}
	}
	return true, nil
}

func (p *process) finishUsage() {
	if p.started.IsZero() {
		return
	}
	v := &p.Session
	if p.room != nil {
		v = &p.room.Session
	}
	v.Desk.Last = time.Now().UnixMilli()
	v.Desk.DurationMS += time.Since(p.started).Milliseconds()
	p.started = time.Time{}
	if p.Phase == "completed" {
		v.Desk.Completed++
	}
	if s := p.owner(); s != nil {
		if p.room != nil {
			if err := s.saveRooms(); err != nil {
				s.roomErr = err
			}
		} else if err := s.persistDesk(p); err != nil {
			s.storeErr = err
		}
	}
}

// Delegation is initiated only by a user-confirmed control in a focused chat.
// Never interpret model output as an operation or write to a target PTY.
func (s *hub) delegate(c *client, r session.Request) error {
	var source, target *process
	for _, p := range s.sessions {
		if p.ID == r.ID {
			source = p
		}
		if p.ID == r.Target {
			target = p
		}
	}
	if c.active != r.ID || source == nil || !source.Desk.Chat || source == target || target == nil || r.Token == "" || target.DispatchID != r.Token {
		return errors.New("target changed, review again")
	}
	if r.Op == "unschedule" && target.QueuedBy == source.ID {
		target.cancelPlanned()
		return nil
	}
	if r.Op != "delegate" || target.rpc == nil || target.PID <= 0 || target.Status != "running" || target.Initializing || !target.Structured() || target.Permission != "" || target.Desk.Archived || target.Desk.Access != r.Mode || target.planned != "" || target.alternative != "" {
		return errors.New("delegation unavailable or target policy changed")
	}
	if r.Text == "" || len(r.Text) > 16384 || credential.MatchString(r.Text) {
		return errors.New("missing, sensitive or excessive prompt")
	}
	if target.Busy {
		if r.Prefix != "after-success" {
			return errors.New("target busy")
		}
		target.planned, target.QueuedBy = r.Text, source.ID
		target.record("task", "queued after success from "+source.ID)
		source.record("delegate", "queued for "+target.ID)
		return nil
	}
	if r.Prefix != "" {
		return errors.New("turn finished, review again")
	}
	if err := target.send(r.Text, ""); err != nil {
		return err
	}
	source.record("delegate", "submitted to "+target.ID)
	target.record("task", "received from "+source.ID)
	s.nameFirst(target, r)
	return nil
}

func (p *process) cancelPlanned() {
	if p.planned == "" {
		return
	}
	p.DispatchID = rand.Text()
	p.planned, p.QueuedBy = "", ""
	p.record("task", "cancelled before submission")
}
