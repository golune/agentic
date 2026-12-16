package supervisor

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
)

func (p *process) ownerSession() *session.Session {
	if p.room != nil {
		return &p.room.Session
	}
	return &p.Session
}
func (p *process) record(kind, outcome string) {
	h := p.owner()
	if h == nil {
		return
	}
	v := p.ownerSession()
	d := session.Decision{SessionID: v.ID, Title: session.Short(v.Title), Kind: kind, Outcome: outcome, At: time.Now().UnixMilli()}
	h.decisions = append([]session.Decision{d}, h.decisions[:min(len(h.decisions), 255)]...)
	if h.store != nil {
		if err := h.store.RecordDecision(d); err != nil {
			h.storeErr = err
		}
		if p.room == nil {
			if err := h.persistDesk(p); err != nil {
				h.storeErr = err
			}
		} else if err := h.saveRooms(); err != nil {
			h.roomErr = err
		}
	}
}
func (p *process) projectInbox(f *session.Snapshot) {
	if p.rpc == nil || p.PID == 0 {
		return
	}
	for _, q := range p.rpc.approvals {
		f.Inbox = append(f.Inbox, session.Attention{CanGrant: p.room == nil && p.Desk.Access == "scoped" && q.kind != "question" && p.fingerprint(q) != "", ID: q.token, SessionID: p.ownerSession().ID, Member: p.Title, Directory: p.CWD, Transport: string(adapters.For(p.AgentID).Protocol), Kind: q.kind, Description: q.text, Created: q.created, Questions: q.questions})
	}
}

// Keep operation fields byte-exact. Ignore only transport correlation IDs.
func (p *process) fingerprint(q approval) string {
	payload := q.text
	var fields map[string]json.RawMessage
	if !p.ACP() {
		_, payload, _ = strings.Cut(payload, "\n")
	}
	if json.Unmarshal([]byte(payload), &fields) != nil {
		return ""
	}
	if p.ACP() {
		var input map[string]json.RawMessage
		if json.Unmarshal(fields["rawInput"], &input) != nil || len(input) == 0 {
			return ""
		}
		delete(fields, "toolCallId")
	} else {
		var cmd string
		if q.kind != "item/commandExecution/requestApproval" || json.Unmarshal(fields["command"], &cmd) != nil || strings.TrimSpace(cmd) == "" {
			return ""
		}
		for _, k := range []string{"threadId", "turnId", "itemId", "approvalId"} {
			delete(fields, k)
		}
	}
	raw, err := json.Marshal(fields)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join([]string{p.ID, p.AgentID, p.Executable, p.CWD, p.Model, q.kind, string(raw)}, "\x00"))))
}
func (p *process) enqueue(q approval) {
	if len(q.id) == 0 || string(q.id) == "null" {
		return
	}
	for _, old := range p.rpc.approvals {
		if string(old.id) == string(q.id) {
			return
		}
	}
	q.created = time.Now().UnixNano()
	p.rpc.approvals = append(p.rpc.approvals, q)
	p.nextApproval()
	if p.room != nil || q.kind == "question" || !p.Busy || p.PID == 0 || p.Status != "running" || p.Initializing {
		return
	}
	if p.Desk.Access == "full" || p.Desk.Access == "scoped" && p.Desk.Grant != "" && p.Desk.Grant == p.fingerprint(q) {
		if err := p.resolve(session.Request{Op: "approve", Token: q.token}); err != nil {
			p.transportFailure(err)
		}
	}
}
func (p *process) expireAll() {
	p.cancelPlanned()
	if p.rpc == nil {
		return
	}
	for _, q := range p.rpc.approvals {
		p.record(q.kind, "expired")
	}
	p.rpc.approvals = nil
	p.nextApproval()
	p.alternative = ""
}
func (p *process) resolve(r session.Request) error {
	if p.rpc == nil || r.Token == "" {
		return errors.New("request expired")
	}
	i := slices.IndexFunc(p.rpc.approvals, func(q approval) bool { return q.token == r.Token })
	if i < 0 {
		return errors.New("request expired")
	}
	q := p.rpc.approvals[i]
	allow := r.Op == "approve" || r.Op == "grant"
	result := "denied"
	var err error
	if q.kind == "question" {
		if allow {
			return errors.New("question requires an answer")
		}
		answers := map[string]any{}
		if r.Op == "answer" {
			for _, question := range q.questions {
				a := strings.TrimSpace(r.Answers[question.ID])
				if a == "" || len(a) > 4096 || credential.MatchString(a) {
					return errors.New("missing, oversized or sensitive answer")
				}
				if len(question.Options) > 0 && !slices.ContainsFunc(question.Options, func(o struct{ Label, Description string }) bool { return o.Label == a }) {
					return errors.New("select an offered answer")
				}
				answers[question.ID] = object{"answers": []string{a}}
			}
			result = "answered"
		} else {
			result = "dismissed"
		}
		err = p.writeRPC(object{"id": q.id, "result": object{"answers": answers}})
	} else {
		if r.Op == "answer" {
			return errors.New("permission requires an explicit decision")
		}
		if r.Op == "grant" && (p.room != nil || p.Desk.Access != "scoped" || p.fingerprint(q) == "") {
			return errors.New("grant unavailable")
		}
		if r.Text != "" && (p.room != nil || allow || len(r.Text) > 4096 || credential.MatchString(r.Text) || p.alternative != "") {
			return errors.New("alternative unavailable or unsafe")
		}
		if allow {
			result = "approved"
		}
		if p.ACP() {
			opt := q.deny
			if allow {
				opt = q.allow
			}
			err = p.acpReply(q.id, opt)
		} else {
			decision := "decline"
			if allow {
				decision = "accept"
			}
			err = p.writeRPC(object{"id": q.id, "result": object{"decision": decision}})
		}
	}
	if err != nil {
		return err
	}
	p.rpc.approvals = slices.Delete(p.rpc.approvals, i, i+1)
	p.nextApproval()
	if q.kind != "question" {
		v := &p.ownerSession().Desk
		if allow {
			v.Approved++
		} else {
			v.Denied++
		}
		if r.Op == "grant" {
			p.cancelPlanned()
			p.DispatchID = rand.Text()
			v.Grant = p.fingerprint(q)
			result = "approved · exact grant"
		}
		if !allow && r.Text != "" {
			p.alternative = r.Text
			result = "denied · follow-up queued"
		}
	}
	p.record(q.kind, result)
	return nil
}
func (p *process) finishRequests() {
	follow := p.alternative
	if follow == "" && p.planned != "" && p.Phase == "completed" && p.Status == "running" && len(p.rpc.approvals) == 0 {
		follow = p.planned
		p.planned, p.QueuedBy = "", ""
	}
	p.DispatchID = rand.Text()
	p.expireAll()
	if follow != "" && p.Phase == "completed" && p.room == nil && p.Status == "running" {
		if err := p.submit(follow, follow); err != nil {
			p.add("Error", "Follow-up failed · "+err.Error(), false)
		} else {
			p.record("follow-up", "submitted")
		}
	} else if follow != "" {
		p.record("follow-up", "cancelled")
	}
}
func (s *hub) routeDecision(q session.Request) error {
	for _, p := range s.sessions {
		if p.ID == q.ID && p.PID > 0 && p.Status == "running" {
			return p.resolve(q)
		}
	}
	for _, r := range s.rooms {
		if r.ID != q.ID {
			continue
		}
		for _, p := range r.members {
			if p.rpc != nil && p.PID > 0 && p.Status == "running" && slices.ContainsFunc(p.rpc.approvals, func(v approval) bool { return v.token == q.Token }) {
				return p.resolve(q)
			}
		}
	}
	return errors.New("request expired")
}
func (p *process) question(id json.RawMessage, qs []session.Question, token string) {
	valid := len(qs) > 0 && len(qs) <= 8 && len(p.rpc.approvals) < 16
	seen := map[string]bool{}
	size := 0
	for _, v := range qs {
		size += len(v.ID) + len(v.Question) + len(v.Header)
		for _, o := range v.Options {
			size += len(o.Label) + len(o.Description)
		}
		if v.IsSecret || v.ID == "" || seen[v.ID] || v.Question == "" || len(v.Options) > 32 {
			valid = false
		}
		seen[v.ID] = true
	}
	if !valid || size > 8192 {
		if err := p.writeRPC(object{"id": id, "result": object{"answers": object{}}}); err != nil {
			p.transportFailure(err)
		}
		p.add("Error", "Sensitive, malformed or excessive question · use native integration", false)
		return
	}
	p.enqueue(approval{id: id, token: token, kind: "question", questions: qs, text: qs[0].Question})
}
