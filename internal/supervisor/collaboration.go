package supervisor

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/collab"
	"github.com/golune/agentic/internal/session"
)

func (r *room) journal() collab.Store { return collab.Store{Dir: r.CWD, Room: r.ID} }
func (r *room) configure() error {
	// Legacy rooms may have no designated project.
	if r.CWD == "" {
		return nil
	}
	var team []collab.Participant
	for _, p := range r.members {
		role := strings.Join(strings.Fields(p.profile.Role), " ")
		if credential.MatchString(p.Title + " " + role) {
			return errors.New("remove credentials from shared names and roles")
		}
		team = append(team, collab.Participant{Name: p.Title, Role: role})
	}
	if err := r.journal().Configure(team, !r.configured); err != nil {
		return fmt.Errorf("room journal: %w", err)
	}
	r.configured = true
	return nil
}
func (r *room) beginRequest(q session.Request) error {
	if r.CWD == "" {
		return nil
	}
	if !r.configured {
		if err := r.configure(); err != nil {
			return err
		}
	}
	id := q.Token
	if id == "" {
		id = rand.Text()
	}
	to := "room"
	if q.Target != "" {
		to = "@" + r.member(q.Target).Title
	}
	if credential.MatchString(id) {
		return errors.New("invalid request identifier")
	}
	if err := r.journal().Append(collab.Event{Kind: "request", ID: id, From: "user", To: to}); err != nil {
		return err
	}
	r.requestID = id
	return nil
}
func (r *room) record(kind string, p *process, from, to string) error {
	if r.requestID == "" {
		return nil
	}
	e := collab.Event{Kind: kind, Reply: r.requestID, From: from, To: to}
	if p != nil {
		e.Payload = collab.Payload{Turn: p.turn, Transport: string(adapters.For(p.AgentID).Protocol)}
	}
	err := r.journal().Append(e)
	if err != nil {
		r.history = appendMessage(r.history, session.Message{Role: "Error", Text: "Room journal write failed · " + err.Error()}, false)
		r.hub.saveRoomHistory(r)
	}
	return err
}

// A reply may report one status. Its identity comes from the transport.
// A signal is data only. It cannot enqueue work or alter permissions.
func (r *room) signal(p *process) {
	if r.requestID == "" {
		return
	}
	for line := range strings.SplitSeq(p.answer, "\n") {
		raw, ok := strings.CutPrefix(line, "ROOM ")
		if !ok || len(raw) > 512 {
			continue
		}
		var v struct{ Kind, To string }
		if json.Unmarshal([]byte(raw), &v) != nil || !slices.Contains([]string{"ack", "progress", "finding", "question", "response", "help", "human", "handoff"}, v.Kind) {
			continue
		}
		to := "room"
		if v.To != "" {
			dst := r.member(strings.TrimPrefix(v.To, "@"))
			if dst == nil || dst == p {
				continue
			}
			to = "@" + dst.Title
		}
		if v.Kind == "human" {
			to = "user"
		}
		from := "@" + p.Title
		_ = r.record(v.Kind, p, from, to)
		role := "Transfer"
		if v.Kind == "human" || v.Kind == "help" {
			role = "Attention"
		}
		r.history = appendMessage(r.history, session.Message{Role: role, Cycle: r.cycle, Turn: p.turn, Text: from + " → " + to + " · " + v.Kind}, false)
		r.hub.saveRoomHistory(r)
		return
	}
}

func (r *room) deliver(p *process) error {
	if err := r.record("assignment", p, "host", "@"+p.Title); err != nil {
		return err
	}
	prompt := r.prompt(p)
	if !p.Structured() {
		if err := p.stage(prompt); err != nil {
			return err
		}
		_ = r.record("review", p, "host", "user")
		return nil
	}
	if err := p.submit("", prompt); err != nil {
		return err
	}
	// The bounded writer accepted this. The transport has not acknowledged it.
	_ = r.record("submitted", p, "host", "@"+p.Title)
	return nil
}
