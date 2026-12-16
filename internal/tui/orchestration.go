package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
)

var collaboration = []choice{
	{"terminal", "Open member PTY or return · F7"},
	{"deliver", "Review a queued PTY prompt · F8"},
	{"reply", "Share a reviewed PTY answer · F8"},
	{"participation", "PTY review hints · assisted or manual"},
	{"manage", "Dashboard controls · F5"},
	{"mode", "Choose room strategy"},
	{"mention", "Address a member · @name"},
	{"delegate", "Assign one task"},
	{"debate", "Start a bounded critique"},
	{"consensus", "Seek a common conclusion"},
	{"supervisor", "Choose the coordinator"},
	{"mute", "Exclude a speaker"},
	{"unmute", "Include a speaker"},
	{"role", "Set member role"},
	{"permissions", "Review or deny member tools"},
	{"queue", "Inspect active and queued turns"},
	{"pause", "Pause new turns"},
	{"context", "Inspect latest peer handoffs"},
	{"budget", "Room limits and retention"},
	{"defaults", "New room defaults"},
	{"globals", "Edit global instructions"},
	{"prompts", "Inspect persistent prompts"},
	{"roomprompt", "Room instructions"},
	{"agentprompt", "Member instructions"},
	{"profile", "Edit a room member"},
	{"provider", "Provider label"},
	{"nickname", "Member display name"},
	{"avatar", "Member glyph"},
	{"color", "Member #RRGGBB"},
	{"rate", "USD per million tokens"},
	{"limit", "Member handoff bytes"},
	{"duplicate", "Copy room settings offline"},
	{"archive", "Archive and stop members"},
	{"restore", "Start offline members"},
	{"delete", "Delete shared session"},
	{"compact", "Toggle compact chat"},
	{"groups", "Fold discussion cycles"},
	{"worktree", "Create Git worktree for a new member"},
}

func (m *Model) choose(title string, opts []choice, fn func(string)) {
	m.show("choose", title, opts)
	m.dialog.accept = fn
}
func (m *Model) inputValue(title, initial string, fn func(string)) {
	m.choose(title, nil, fn)
	m.dialog.field.SetValue(initial)
	m.dialog.field.CursorEnd()
	m.dialog.hint = "Enter apply   Esc cancel"
}
func (m *Model) inspect(text string) {
	m.show("inspect", "Inspector   /   ↑↓ scroll   Esc close", nil)
	m.dialog.review = text
}
func modeChoices() []choice {
	descriptions := []string{"Build on earlier replies", "Ordered, independent answers", "Concurrent, independent answers", "Challenge proposals", "Delegate and review", "Vote on a conclusion", "Only respond to mentions"}
	var opts []choice
	for i, name := range session.Modes {
		opts = append(opts, choice{name, fmt.Sprintf("%-16s %s", name, descriptions[i])})
	}
	return opts
}

func (m *Model) manage() {
	opts := []choice{{"new", "Launch  ·  available agents"}, {"sessions", "Activity  ·  sessions and rooms"}, {"room", "Create shared session"}, {"rooms", "Browse shared sessions"}, {"status", "Usage  ·  tokens and limits"}, {"resources", "CPU and memory  ·  live processes"}, {"globals", "Global prompt"}, {"defaults", "Default orchestration policy"}, {"settings", "Display and behavior"}}
	if r := m.selectedRoom(); r != nil {
		opts = append([]choice{{"profile", "Members  ·  provider / model / roles"}, {"mode", "Orchestration  ·  " + r.Policy.Mode}, {"budget", "Limits and context"}, {"rename", "Rename " + session.Short(r.Title)}, {"duplicate", "Duplicate settings"}, {"archive", "Archive and stop"}, {"restore", "Restore offline members"}, {"delete", "Delete " + session.Short(r.Title)}}, opts...)
	}
	if s := m.current(); s != nil && s.Shared {
		opts = append([]choice{{"activity", "Timeline  ·  requests and handoffs"}, {"members", "Address a participant  ·  F9"}}, opts...)
	}
	opts = append(opts, choice{"agent", "Integrations  ·  inspect installed and custom agents"}, choice{"utility", "Inference  ·  providers and models"}, choice{"about", "About Agentic  ·  licenses and credits"})
	m.show("manage", "Workspace   /   F5", opts)
}
func (m *Model) selectedRoom() *session.Session {
	if r := m.current(); r != nil && r.Shared {
		return r
	}
	i := m.dashboard.cursor[sharedTab] - 1
	if m.Active == "" && m.dashboard.tab == sharedTab && i >= 0 && i < len(m.Rooms) {
		return &m.Rooms[i]
	}
	return nil
}

func (m *Model) budget(r *session.Session, arg string) {
	p := m.cfg.Config().Defaults
	if r != nil {
		p = r.Policy
	}
	keys := []string{"turns", "iterations", "concurrent", "timeout", "context", "retain", "summary", "tokens", "cents"}
	values := []int{p.Turns, p.Iterations, p.Concurrent, p.Timeout, p.Context, p.Retain, p.Summary, p.Tokens, p.Cents}
	desc := []string{"requests per cycle", "passes per cycle", "parallel slots", "seconds per request", "handoff bytes", "earlier replies", "extract bytes per reply", "reported tokens", "estimated US cents"}
	if arg == "" {
		var opts []choice
		if r == nil {
			opts = append(opts, choice{"mode", "Mode     " + p.Mode})
		}
		for i, key := range keys {
			opts = append(opts, choice{key, fmt.Sprintf("%-12s %8d   %s", key, values[i], desc[i])})
		}
		title := "Defaults   /   new rooms"
		if r != nil {
			title = fmt.Sprintf("Limits   /   %d tokens  ·  $%.4f estimated", r.Spent, float64(r.Cost)/1e6)
		}
		m.choose(title, opts, func(k string) { m.budget(r, k) })
		return
	}
	key, v, _ := strings.Cut(arg, " ")
	if v == "" {
		if key == "mode" && r == nil {
			m.choose("Default strategy", modeChoices(), func(s string) { m.budget(nil, "mode "+s) })
			return
		}
		i := slices.Index(keys, key)
		if i < 0 {
			m.notice = "Unknown limit"
			return
		}
		b := session.Limits[key]
		m.inputValue(fmt.Sprintf("%s · %d–%d", desc[i], b[0], b[1]), strconv.Itoa(values[i]), func(val string) {
			if val != "" {
				m.budget(r, key+" "+val)
			}
		})
		return
	}
	if err := p.Set(key, v); err != nil {
		m.notice = err.Error()
		return
	}
	if r == nil {
		m.cfg.Config().Defaults = p
		m.notice = "Defaults updated"
		return
	}
	m.request(session.Request{Op: "policy", ID: r.ID, Target: key, Text: v})
}

var memberFields = []string{"participation", "mute", "unmute", "role", "agentprompt", "provider", "nickname", "avatar", "color", "permissions", "rate", "limit", "model", "supervisor", "profile"}

func (m *Model) memberAction(r *session.Session, op, arg string) {
	if len(r.Members) == 0 {
		m.notice = "No members · /add"
		return
	}
	if arg == "" {
		var opts []choice
		for _, a := range r.Members {
			opts = append(opts, choice{a.Name, a.Name + "   " + a.Agent + "   " + a.Model + "   " + a.State})
		}
		m.choose("Member   /   "+op, opts, func(name string) { m.memberAction(r, op, name) })
		return
	}
	name, v, has := strings.Cut(arg, " ")
	i := slices.IndexFunc(r.Members, func(a session.Member) bool { return strings.EqualFold(a.Name, name) })
	if i < 0 {
		m.notice = "Unknown member · /members"
		return
	}
	a := r.Members[i]
	f := a.Profile
	apply := func(value string) {
		if value == "-" {
			value = ""
		}
		m.request(session.Request{ID: r.ID, Op: "profile", Title: op, Target: name, Text: value})
	}
	if op == "supervisor" {
		m.request(session.Request{ID: r.ID, Op: "policy", Target: "supervisor", Text: a.Name})
		return
	}
	if op == "mute" || op == "unmute" || has {
		apply(v)
		return
	}
	values := map[string]string{"participation": f.Participation, "nickname": a.Name, "provider": f.Provider, "role": f.Role, "agentprompt": f.Prompt, "avatar": f.Avatar, "color": f.Color, "permissions": f.Permission, "rate": strconv.Itoa(f.Rate), "limit": strconv.Itoa(f.Context), "model": a.Model}
	switch op {
	case "profile":
		var opts []choice
		for _, k := range memberFields {
			if k == "participation" && !nativeMember(a) || nativeMember(a) && (k == "permissions" || k == "rate") {
				continue
			}
			if k == "profile" || k == "unmute" && !f.Muted || k == "mute" && f.Muted {
				continue
			}
			label := values[k]
			if k == "participation" && label == "" {
				label = "assisted"
			}
			if k == "agentprompt" && label != "" {
				label = "configured"
			}
			opts = append(opts, choice{k, fmt.Sprintf("%-16s %s", k, label)})
		}
		m.choose(a.Name+"   /   "+a.Agent, opts, func(field string) { m.memberAction(r, field, name) })
	case "participation":
		m.choose("PTY turns   /   "+name, []choice{{"assisted", "Suggest review when output goes quiet"}, {"manual", "No review reminders"}}, apply)
	case "permissions":
		m.choose("Tool requests   /   "+name, []choice{{"ask", "Review one-shot requests"}, {"deny", "Deny structured approval requests"}}, apply)
	case "model":
		if len(a.Models) > 0 {
			opts := []choice{}
			for _, id := range a.Models {
				opts = append(opts, choice{id, id})
			}
			m.choose("Choose model · restarts member", opts, apply)
		} else {
			m.inputValue("Model ID · restarts member", "", apply)
		}
	default:
		m.inputValue(name+"   /   "+op, values[op], apply)
	}
}

func (m *Model) orchestrate(r *session.Session, op, arg string) tea.Cmd {
	if r == nil {
		m.notice = "Select a shared room first · /rooms"
		return nil
	}
	req := func(action, target, text string) {
		m.request(session.Request{ID: r.ID, Op: action, Target: target, Text: text})
	}
	if slices.Contains(memberFields, op) {
		m.memberAction(r, op, arg)
		return nil
	}
	switch op {
	case "mode":
		if arg == "" {
			m.choose("Mode   /   "+r.Policy.Mode, modeChoices(), func(val string) { req("policy", "mode", val) })
		} else {
			req("policy", "mode", arg)
		}
	case "roomprompt":
		if arg == "" {
			m.inputValue("Room instructions", r.Policy.Prompt, func(val string) { req("policy", "roomprompt", val) })
		} else {
			if arg == "-" {
				arg = ""
			}
			req("policy", "roomprompt", arg)
		}
	case "context", "prompts":
		m.request(session.Request{Op: "inspect", ID: r.ID, Target: arg, Text: op, Prefix: m.cfg.Config().GlobalPrompt})
	case "budget":
		m.budget(r, arg)
	case "queue":
		opts := []choice{}
		for _, a := range r.Running {
			opts = append(opts, choice{"view", "▶  " + a + "   ·   running"})
		}
		for i, a := range r.Pending {
			opts = append(opts, choice{"view", fmt.Sprintf("%02d  %s   ·   queued", i+1, a)})
		}
		action := "pause"
		if r.Paused {
			action = "resume"
		}
		opts = append(opts, choice{action, "Scheduling   /   " + action}, choice{"drop", "Skip first pending turn"}, choice{"interrupt", "Cancel cycle"})
		m.choose("Queue   /   "+r.Policy.Mode, opts, func(v string) {
			if v != "view" {
				req(v, "", "")
			}
		})
	case "pause", "resume", "restore":
		req(op, "", "")
	case "stop":
		req("interrupt", "", "")
	case "rename", "duplicate":
		if arg == "" {
			initial := ""
			if op == "rename" {
				initial = session.Short(r.Title)
			}
			m.inputValue(op+"   /   "+session.Short(r.Title), initial, func(v string) { req(op, "", v) })
		} else {
			req(op, "", arg)
		}
	case "archive", "delete":
		action := op
		if action == "delete" {
			action = "disband"
		}
		m.choose("Stop members and "+op+" "+session.Short(r.Title)+"?", []choice{{"no", "Cancel"}, {"yes", "Confirm " + op}}, func(v string) {
			if v == "yes" {
				req(action, "", "")
			}
		})
	case "debate", "consensus", "broadcast":
		if arg == "" {
			m.inputValue(op+"   /   "+session.Short(r.Title), "", func(v string) {
				if v != "" {
					m.orchestrate(r, op, v)
				}
			})
			return nil
		}
		mode := map[string]string{"debate": "adversarial", "consensus": "consensus", "broadcast": "sequential"}[op]
		m.request(session.Request{Op: "send", ID: r.ID, Mode: mode, Text: arg})
	case "mention", "delegate":
		if arg == "" {
			m.roomCommand("ask", "")
			return nil
		}
		who, task, _ := strings.Cut(arg, " ")
		if task == "" {
			m.inputValue(op+"   /   "+who, "", func(v string) {
				if v != "" {
					m.orchestrate(r, op, who+" "+v)
				}
			})
			return nil
		}
		if op == "delegate" {
			task = "Assigned task: " + task
		}
		m.roomCommand("ask", who+" "+task)
	}
	return nil
}

func (m *Model) suggest(text string) {
	if !strings.HasPrefix(text, "/") && !strings.HasPrefix(text, "@") {
		return
	}
	if query, ok := strings.CutPrefix(text, "/rtk "); ok && !strings.ContainsAny(query, " \n") {
		m.argument = "/rtk "
		m.menu = m.picker([]choice{{"install", "install · preview changes"}, {"status", "status · inspect existing integration"}, {"remove", "remove · undo project setup"}}, query)
		return
	}
	if rest, ok := strings.CutPrefix(text, "/git "); ok {
		arg, opts, query := gitCompletion(rest)
		if len(opts) == 0 {
			return
		}
		m.argument = arg
		m.menu = m.picker(opts, query)
		return
	}
	r := m.selectedRoom()
	if r == nil || m.Active != r.ID {
		return
	}
	var opts []choice
	prefix, query, ok := strings.Cut(text, " ")
	if strings.HasPrefix(text, "@") && !ok {
		prefix = "@"
		query = text[1:]
	} else if !ok || strings.ContainsAny(query, " \n") {
		return
	}
	if prefix == "/ask" {
		query = strings.TrimPrefix(query, "@")
	}
	switch {
	case prefix == "/mode":
		opts = modeChoices()
	case prefix == "/budget":
		for key := range session.Limits {
			opts = append(opts, choice{key, key})
		}
		slices.SortFunc(opts, func(a, b choice) int { return strings.Compare(a.value, b.value) })
	case prefix == "@" || slices.Contains(memberFields, strings.TrimPrefix(prefix, "/")) || slices.Contains([]string{"/terminal", "/mention", "/delegate", "/ask", "/relay", "/remove", "/lead", "/context"}, prefix):
		for _, a := range r.Members {
			target := a.Name
			if prefix == "/ask" {
				target = "@" + target
			}
			opts = append(opts, choice{target, target + "   " + a.Model + "   " + a.State})
		}
	default:
		return
	}
	if len(opts) == 0 {
		return
	}
	if prefix != "@" {
		prefix += " "
	}
	m.argument = prefix
	m.menu = m.picker(opts, query)
}
func (m *Model) groups() {
	if m.current() == nil || !m.current().Shared {
		m.notice = "Open a room first"
		return
	}
	id := m.Active
	if m.folded == nil {
		m.folded = map[string]map[int]bool{}
	}
	if m.folded[id] == nil {
		m.folded[id] = map[int]bool{}
	}
	var opts []choice
	for _, msg := range m.Messages {
		if msg.Role == "You" {
			marker := "▾"
			if m.folded[id][msg.Cycle] {
				marker = "▸"
			}
			opts = append(opts, choice{strconv.Itoa(msg.Cycle), fmt.Sprintf("%s  %02d   %s", marker, msg.Cycle, clean(msg.Text))})
		}
	}
	if len(opts) == 0 {
		m.notice = "No discussion cycles"
		return
	}
	m.choose("Fold or expand a discussion", opts, func(val string) {
		n, _ := strconv.Atoi(val)
		m.folded[id][n] = !m.folded[id][n]
		m.chat = chatCache{}
	})
}
