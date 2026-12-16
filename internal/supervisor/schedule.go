package supervisor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/golune/agentic/internal/session"
)

func (r *room) busy() bool { return len(r.queue)+len(r.active) > 0 }
func (r *room) member(name string) *process {
	for _, p := range r.members {
		if strings.EqualFold(name, p.Title) {
			return p
		}
	}
	return nil
}
func (p *process) detach() {
	p.clearTurn()
	if p.room != nil && p.room.hub != nil {
		for c := range p.room.hub.clients {
			if c.active == p.ID {
				c.active = p.room.ID
			}
		}
	}
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	p.room = nil
}

func (r *room) start(q session.Request) error {
	if r.busy() || r.Archived || strings.TrimSpace(q.Text) == "" {
		return errors.New("room busy, archived or prompt empty")
	}
	mode := r.Policy.Mode
	if q.Mode != "" {
		mode = q.Mode
	}
	if !slices.Contains(session.Modes, mode) {
		return errors.New("invalid mode")
	}
	if mode == "manual" && q.Target == "" {
		return errors.New("manual mode · use @name or /mention")
	}
	if q.Target != "" {
		mode = "manual"
	}
	var team []*process
	for _, p := range r.members {
		if p.profile.Muted || q.Target != "" && !strings.EqualFold(q.Target, p.Title) {
			continue
		}
		if p.PID == 0 || p.Status != "running" || p.Initializing || p.Busy || p.Permission != "" {
			return fmt.Errorf("%s unavailable · /members", p.Title)
		}
		if !p.Structured() && (r.Policy.Tokens > 0 || r.Policy.Cents > 0) {
			return fmt.Errorf("%s cannot report PTY usage · mute or use a structured member", p.Title)
		}
		if r.Policy.Cents > 0 && p.profile.Rate == 0 {
			return fmt.Errorf("set /rate for %s before using cost limits", p.Title)
		}
		team = append(team, p)
	}
	if len(team) == 0 {
		return errors.New("no matching unmuted member · /members")
	}
	if q.Relay && (q.Target == "" || !slices.ContainsFunc(r.history, func(m session.Message) bool { return m.Role == "Assistant" })) {
		return errors.New("relay requires a previous answer and a recipient")
	}
	rounds := min(r.Policy.Iterations, max(1, q.Rounds))

	if mode == "consensus" || mode == "adversarial" {
		rounds = min(r.Policy.Iterations, max(rounds, 2))
	}
	if len(team) == 1 || q.Mode == "sequential" {
		rounds = 1
	}
	r.lead = nil
	if mode == "supervisor" {
		r.lead = r.member(r.Policy.Supervisor)
		if !slices.Contains(team, r.lead) || len(team) < 2 {
			return errors.New("choose /supervisor and at least one unmuted worker")
		}
		team = slices.DeleteFunc(team, func(p *process) bool { return p == r.lead })
		team = append([]*process{r.lead}, team...)
		team = append(team, r.lead)
		if len(team) > r.Policy.Turns {
			return errors.New("raise turn budget to fit delegation and review")
		}
		rounds = min(rounds, r.Policy.Turns/len(team))
	}
	if err := r.beginRequest(q); err != nil {
		return err
	}
	for range rounds {
		r.queue = append(r.queue, team...)
	}
	r.queue = r.queue[:min(len(r.queue), r.Policy.Turns)]
	r.cycle++
	r.votes = map[string]string{}
	r.issued, r.Spent, r.Cost = 0, 0, 0
	r.active = map[*process]bool{}
	r.mode, r.prefix, r.question, r.relay = mode, q.Prefix, q.Text, q.Relay
	r.Phase = "queued"
	visible := q.Text
	if q.Target != "" {
		visible = "@" + q.Target + " " + visible
	}
	if q.Relay {
		visible = "↪ " + visible
	}
	r.history = appendMessage(r.history, session.Message{Role: "You", Text: visible, Cycle: r.cycle}, false)
	r.hub.saveRoomHistory(r)
	return r.dispatch()
}

func overlap(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return a == b || strings.HasPrefix(a+"/", b+"/") || strings.HasPrefix(b+"/", a+"/") || a == "/" || b == "/"
}
func (r *room) conflict(p *process) bool {
	for other := range r.active {
		if overlap(p.workspace, other.workspace) {
			return true
		}
	}
	if r.hub != nil {
		for _, room := range r.hub.rooms {
			if room != r {
				for other := range room.active {
					if overlap(p.workspace, other.workspace) {
						return true
					}
				}
			}
		}
	}
	return false
}

func (r *room) dispatch() error {
	if !r.busy() {
		if r.mode == "" {
			return nil
		}
		r.finish("completed")
		return nil
	}
	if r.Paused || r.stopReason != "" {
		return nil
	}
	limit := 1
	if r.mode == "parallel" {
		limit = r.Policy.Concurrent
	}
	// With metered budgets, wait for usage before admitting another turn.
	if r.Policy.Tokens > 0 || r.Policy.Cents > 0 {
		limit = 1
	}
	for len(r.queue) > 0 && len(r.active) < limit {
		p := r.queue[0]
		if r.active[p] {
			break
		}
		p.workspace = p.CWD
		if p.CWD != "" {
			path, err := filepath.EvalSymlinks(p.CWD)
			if err != nil {
				return r.fail("working directory no longer accessible")
			}
			p.workspace = filepath.Clean(path)
			for dir := p.workspace; dir != "/"; dir = filepath.Dir(dir) {
				if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
					p.workspace = dir
					break
				}
			}
		}
		if r.conflict(p) {
			if len(r.active) == 0 {
				return r.fail("workspace occupied by another room")
			}
			if r.Phase != "workspace wait" {
				r.note("Workspace overlap · serializing " + p.Title)
				r.Phase = "workspace wait"
			}
			break
		}
		if p.PID == 0 || p.Status != "running" || p.Permission != "" {
			return r.fail(p.Title + " unavailable")
		}
		r.queue = r.queue[1:]
		r.issued++
		p.turn, p.usage, p.answer = r.issued, 0, ""
		p.lastContext = r.context(p)
		if r.relay && p.lastContext == "" {
			return r.fail("relay blocked · sensitive or oversized content")
		}
		if p.lastContext != "" {
			r.history = appendMessage(r.history, session.Message{Role: "Transfer", Cycle: r.cycle, Text: fmt.Sprintf("→ %s  ·  %d B peer context", p.Title, len(p.lastContext))}, false)
			r.hub.saveRoomHistory(r)
		}

		if err := r.deliver(p); err != nil {
			return r.fail(err.Error())
		}
		r.active[p] = true
		r.arm(p, time.Duration(r.Policy.Timeout)*time.Second, false)
	}
	return nil
}

func (r *room) arm(p *process, d time.Duration, kill bool) {
	if p.timer != nil {
		p.timer.Stop()
	}
	if r.hub == nil || p.cmd == nil {
		return
	}
	turn := p.turn
	var timer *time.Timer
	timer = time.AfterFunc(d, func() {
		h := r.hub
		h.mu.Lock()
		defer h.mu.Unlock()
		if p.timer != timer || p.room != r || !r.active[p] || p.turn != turn {
			return
		}
		if kill {
			h.terminate(p)
		} else {
			_ = r.cancel("timeout")
		}
		h.notify()
	})
	p.timer = timer
}
func (r *room) fail(why string) error {
	r.history = appendMessage(r.history, session.Message{Role: "Error", Text: why, Cycle: r.cycle}, false)
	r.hub.saveRoomHistory(r)
	_ = r.cancel("failed")
	return errors.New(why)
}
func (r *room) cancel(reason string) error {
	if !r.busy() && r.mode == "" {
		return errors.New("room idle")
	}
	r.queue = nil
	if r.stopReason != "" {
		return nil
	}
	r.stopReason = reason
	for p := range r.active {
		if !p.Structured() {
			staged := p.pending != ""
			p.clearTurn()
			p.Phase = "stopping"
			if staged {
				if p.timer != nil {
					p.timer.Stop()
					p.timer = nil
				}
				p.Phase = "interrupted"
				p.Busy = false
				delete(r.active, p)
				continue
			}
			p.vt.SendText("\x03")
		} else if err := p.interrupt(); err != nil {
			r.note(err.Error())
		}
		r.arm(p, 2*time.Second, true)
	}
	if len(r.active) == 0 {
		r.finish(reason)
	}
	return nil
}
func (r *room) finish(phase string) {
	kind := "closed"
	switch phase {
	case "completed", "consensus":
	case "failed":
		kind = "failed"
	default:
		kind = "cancelled"
	}
	_ = r.record(kind, nil, "host", "room")
	r.requestID = ""
	r.queue = nil
	r.Phase = phase
	if phase == "consensus" {
		r.note("Consensus reached")
	} else if phase != "completed" {
		r.note("Cycle stopped · " + phase)
	} else if r.mode == "consensus" {
		r.note("Round limit reached without unanimous agreement")
	}
	r.prefix, r.question, r.mode, r.stopReason = "", "", "", ""
	r.lead = nil
	r.votes = nil
}
func (r *room) advance(p *process) {
	if !r.active[p] || p.Busy {
		return
	}
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	delete(r.active, p)
	r.Spent += p.usage
	r.Cost += p.usage * int64(p.profile.Rate)
	if r.stopReason != "" {
		if len(r.active) == 0 {
			r.finish(r.stopReason)
		}
		return
	}
	if p.Phase != "completed" || p.PID == 0 {
		_ = r.cancel("failed")
		return
	}
	r.signal(p)
	_ = r.record("complete", p, "@"+p.Title, "room")
	if (r.Policy.Tokens > 0 || r.Policy.Cents > 0) && p.usage == 0 {
		_ = r.cancel("usage unavailable")
		return
	}
	if r.Policy.Tokens > 0 && r.Spent >= int64(r.Policy.Tokens) || r.Policy.Cents > 0 && r.Cost >= int64(r.Policy.Cents)*10000 {
		_ = r.cancel("budget reached")
		return
	}
	if r.mode == "consensus" {
		lines := strings.Split(strings.TrimSpace(p.answer), "\n")
		vote, ok := strings.CutPrefix(lines[len(lines)-1], "AGREE: ")
		vote = strings.TrimSpace(vote)
		if !ok {
			vote = ""
		}
		r.votes[p.ID+p.Title] = vote
		agreed := vote != ""
		for _, m := range r.members {
			if !m.profile.Muted && r.votes[m.ID+m.Title] != vote {
				agreed = false
			}
		}
		if agreed {
			r.note("Unanimous agreement · " + vote)
			r.finish("consensus")
			return
		}
	}
	if r.lead == p {
		if len(r.queue) > 0 && r.queue[0] != p {
			r.history = appendMessage(r.history, session.Message{Role: "Decision", Cycle: r.cycle, Text: "Delegation · " + p.Title + " → team"}, false)
		} else {
			r.history = appendMessage(r.history, session.Message{Role: "Decision", Cycle: r.cycle, Text: "Review · " + p.Title}, false)
		}
		r.hub.saveRoomHistory(r)
	}
	_ = r.dispatch()
}
