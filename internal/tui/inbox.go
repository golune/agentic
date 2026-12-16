package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/golune/agentic/internal/session"
)

func mark(b bool) string {
	if b {
		return "✓  "
	}
	return "   "
}
func accessLabel(s session.Session) string {
	if !s.Structured() {
		return "Native controls"
	}
	if s.Shared {
		return "Member policies"
	}
	switch s.Desk.Access {
	case "full":
		return "Full-Access"
	case "scoped":
		return "Approve for Me"
	}
	return "Manual Approval"
}
func (m *Model) access(s session.Session) {
	if !s.Structured() || s.Shared {
		m.notice = "Only standalone structured agents expose session approvals · PTYs use native controls"
		return
	}
	m.choose("Permission requests   /   "+accessLabel(s), []choice{{"manual", "Manual Approval    Revoke any grant"}, {"scoped", "Approve for Me    Reset and learn one exact operation"}, {"full", "Full-Access    Automatically accept all supported requests…"}}, func(mode string) {
		r := session.Request{Op: "access", ID: s.ID, Text: mode}
		if mode != "full" {
			m.request(r)
			return
		}
		m.show("confirmTurn", "Enable Full-Access for "+session.Short(s.Title)+"?", nil)
		m.dialog.review = "All future supported permission requests from this session will be accepted automatically, including commands and file changes. This persists across restarts. External restrictions remain in force.\n\nEnter confirms   ·   Esc cancels"
		m.dialog.accept = func(string) { r.Token = "confirm-full:" + s.ID; m.request(r) }
	})
}
func (m *Model) inbox() {
	m.inboxGroup("")
}
func (m *Model) inboxGroup(group string) {
	var opts []choice
	groups := map[string]int{}
	for i, q := range m.Inbox {
		if group != "" && q.SessionID != group {
			continue
		}
		groups[q.SessionID]++
		opts = append(opts, choice{strconv.Itoa(i), clean(fmt.Sprintf("%s   ·   %s   /   %s    %s", dateOf(q.Created/1e6), q.Member, q.Kind, q.Transport))})
	}
	if group == "" && len(groups) > 1 {
		opts = append(opts, choice{"group", "Filter by session…"})
	}
	count := len(m.Inbox)
	if group != "" {
		count = groups[group]
	}
	opts = append(opts, choice{"history", fmt.Sprintf("Decision history    %d", len(m.Decisions))})
	rows := m.Inbox
	m.choose(fmt.Sprintf("Inbox   /   %d pending", count), opts, func(id string) {
		if id == "group" {
			var list []choice
			for _, s := range m.sideRows() {
				if n := groups[s.ID]; n > 0 {
					list = append(list, choice{s.ID, fmt.Sprintf("%s   %d pending", session.Short(s.Title), n)})
				}
			}
			m.choose("Pending by session", list, m.inboxGroup)
			return
		}
		if id == "history" {
			var b strings.Builder
			for _, v := range m.Decisions {
				fmt.Fprintf(&b, "%s   %s   /   %s   ·   %s\n", dateOf(v.At), v.Title, v.Kind, v.Outcome)
			}
			if b.Len() == 0 {
				b.WriteString("No recorded decisions")
			}
			m.inspect(cleanLines(b.String()))
			return
		}
		i, _ := strconv.Atoi(id)
		m.openRequest(rows[i])
	})
}
func (m *Model) openRequest(q session.Attention) {
	var s session.Session
	for _, v := range m.sideRows() {
		if v.ID == q.SessionID {
			s = v
			break
		}
	}
	m.show("confirmTurn", clean(q.Member+"   /   "+q.Transport+"   ·   "+q.Kind), nil)
	details := q.Description
	if len(q.Questions) > 0 {
		details = ""
		for _, v := range q.Questions {
			details += v.Header + "   " + v.Question + "\n"
			for _, o := range v.Options {
				details += "  " + o.Label + "   " + o.Description + "\n"
			}
		}
	}
	m.dialog.review = cleanLines(session.Short(s.Title) + "   ·   " + q.Directory + "\n\n" + details)
	m.dialog.hint = "↑↓ inspect   Enter responses   Esc defer"
	m.dialog.accept = func(string) {
		opts := []choice{{"defer", "Later    Keep pending"}}
		if len(q.Questions) > 0 {
			opts = append(opts, choice{"answer", "Answer…"}, choice{"deny", "Dismiss question"})
		} else {
			opts = append(opts, choice{"approve", "Approve once"}, choice{"deny", "Deny"})
			if !s.Shared {
				opts = append(opts, choice{"instead", "Deny and send instructions after successful turn…"})
			}
			if q.CanGrant && s.Desk.Access == "scoped" {
				opts = append(opts, choice{"grant", "Approve and remember this exact operation"})
			}
		}
		opts = append(opts, choice{"open", "Go to session"})
		m.choose("Respond   /   "+clean(q.Member), opts, func(op string) {
			r := session.Request{Op: op, ID: q.SessionID, Token: q.ID}
			switch op {
			case "defer":
				return
			case "open":
				m.selectSession(q.SessionID)
			case "instead":
				m.inputValue("Deny with alternative instructions", "", func(v string) { r.Op = "deny"; r.Text = v; m.request(r) })
			case "answer":
				r.Answers = map[string]string{}
				m.answer(r, q.Questions)
			default:
				m.request(r)
			}
		})
	}
}
func (m *Model) answer(r session.Request, qs []session.Question) {
	if len(qs) == 0 {
		m.request(r)
		return
	}
	q := qs[0]
	next := func(v string) { r.Answers[q.ID] = v; m.answer(r, qs[1:]) }
	if len(q.Options) == 0 {
		m.inputValue(clean(q.Question), "", next)
		return
	}
	var opts []choice
	for _, o := range q.Options {
		opts = append(opts, choice{o.Label, clean(o.Label + "   " + o.Description)})
	}
	m.choose(clean(q.Question), opts, next)
}
