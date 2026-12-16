package tui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
)

func (m *Model) newChat(source *session.Session) { m.chatWithDraft(source, "") }
func (m *Model) chatWithDraft(source *session.Session, seed string) {
	if source != nil {
		m.structuredDraft(source, seed, "linked")
		return
	}
	m.choose("AgenticChat   /   Context", []choice{{"standalone", "Standalone   ·   Fresh directory, normal agent permissions"}, {"project", "Project   ·   Choose a directory"}}, func(mode string) { m.structuredDraft(nil, seed, mode) })
}
func (m *Model) structuredDraft(source *session.Session, seed, mode string) {
	var opts []choice
	for _, a := range m.agents {
		p := adapters.For(a.ID).Protocol
		if p == adapters.ACP || p == adapters.RPC {
			opts = append(opts, choice{a.ID, a.Name + "   /   " + string(p)})
		}
	}
	if len(opts) == 0 {
		m.notice = "AgenticChat requires a configured ACP or Codex RPC agent"
		return
	}
	title := "AgenticChat   /   Choose integration"
	if mode == "session" {
		title = "Create session   /   Choose integration"
	}
	m.choose(title, opts, func(id string) {
		for _, a := range m.agents {
			if a.ID == id {
				f := &creation{chat: mode != "session", seed: seed, agent: a, standalone: mode == "standalone"}
				if f.standalone {
					m.createStep(f, "title")
					return
				}
				if source != nil {
					f.path = source.CWD
					if f.chat {
						f.origin = source.ID
					}
				}
				m.createStep(f, "directory")
				return
			}
		}
	})
}

func (m *Model) lastText(role string) string {
	for i := len(m.Messages) - 1; i >= 0; i-- {
		if m.Messages[i].Role == role {
			return m.Messages[i].Text
		}
	}
	return ""
}
func (m *Model) chatAction(name, arg string) {
	s := m.current()
	if s == nil || !s.Structured() || s.Shared {
		m.notice = "Open a standalone structured conversation first"
		return
	}
	id := s.ID
	switch name {
	case "coordinate":
		m.coordinate(*s)
	case "delegate":
		if !s.Desk.Chat {
			m.notice = "Open AgenticChat to coordinate"
			return
		}
		var opts []choice
		targets := map[string]session.Session{}
		for _, v := range m.Sessions {
			if v.ID != id && v.Structured() && v.PID > 0 && v.QueuedBy == "" && v.Status == "running" && !v.Initializing && v.Permission == "" {
				targets[v.ID] = v
				opts = append(opts, choice{v.ID, clean(session.Short(v.Title) + "   ·   " + v.AgentName + "   ·   " + v.State() + "   /   " + accessLabel(v))})
			}
		}
		if len(opts) == 0 {
			m.notice = "No available ACP or RPC sessions"
			return
		}
		draft := m.lastText("Assistant")
		if len(draft) > 4096 || session.Credential.MatchString(draft) {
			draft = ""
		}
		m.choose("Delegate   /   Choose one target", opts, func(key string) {
			v := targets[key]
			m.inputValue("Edit task   /   Only this text will be sent", draft, func(text string) {
				if text == "" {
					return
				}
				title, when := "Submit task to ", ""
				if v.Busy {
					title, when = "Queue after successful turn in ", "after-success"
				}
				m.show("confirmTurn", title+clean(session.Short(v.Title))+"?", nil)
				m.dialog.review = cleanLines(v.CWD + "   ·   " + accessLabel(v) + "\n\n" + text)
				m.dialog.accept = func(string) {
					m.request(session.Request{ID: id, Op: "delegate", Token: v.DispatchID, Mode: v.Desk.Access, Prefix: when, Target: key, Text: text})
				}
			})
		})
	case "code":
		var opts []choice
		for i := len(m.Messages) - 1; i >= 0; i-- {
			msg := m.Messages[i]
			if msg.Role != "Assistant" {
				continue
			}
			parts := strings.Split(msg.Text, "\x60\x60\x60")
			for j := 1; j+1 < len(parts); j += 2 {
				lang, code, ok := strings.Cut(parts[j], "\n")
				if ok && code != "" {
					opts = append(opts, choice{code, clean(fmt.Sprintf("%d   %s   %s", len(opts)+1, lang, strings.SplitN(code, "\n", 2)[0]))})
				}
			}
		}
		if len(opts) == 0 {
			m.notice = "No fenced code blocks"
			return
		}
		m.show("choose", "Copy code", opts)
		m.dialog.run = m.copyText
	case "attach":
		add := func(path string) {
			if m.Active != id {
				return
			}
			text, err := attachment(s.CWD, path)
			if err != nil {
				m.notice = "Choose a local text file without credentials (16 KiB max)"
				return
			}
			v := m.editor.Value() + "\n\nFile " + path + "\n" + text
			if utf8.RuneCountInString(v) > m.editor.CharLimit {
				m.notice = "Attachment exceeds composer capacity"
				return
			}
			m.editor.SetValue(v)
			m.sidebar = false
			m.notice = "Attached to draft · review before sending"
		}
		if arg == "" {
			m.inputValue("Attach to draft   /   Project-relative path", "", add)
		} else {
			add(arg)
		}
	default:
		text := m.lastText("You")
		if text == "" {
			m.notice = "No previous request"
			return
		}
		if name == "edit" {
			if m.editor.Value() != "" {
				m.notice = "Clear the current draft first"
				return
			}
			m.editor.SetValue(literalDraft(text))
			m.sidebar = false
			return
		}
		m.show("confirmTurn", "Send again as a new turn?", nil)
		m.dialog.review = cleanLines(text)
		m.dialog.accept = func(string) {
			if id == m.Active {
				m.request(session.Request{ID: id, Op: "send", Text: text})
			}
		}
	}
}
func attachment(dir, path string) (string, error) {
	if !filepath.IsLocal(path) || clean(path) != path {
		return "", os.ErrInvalid
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	st, err := root.Stat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 16384 {
		return "", os.ErrInvalid
	}
	f, err := root.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, 16385))
	if err != nil || len(b) > 16384 || !utf8.Valid(b) || strings.ContainsAny(string(b), "\x00\x1b") || session.Credential.Match(b) {
		return "", os.ErrInvalid
	}
	return string(b), nil
}

func (m *Model) coordinate(source session.Session) {
	opts := []choice{{"delegate", "Send a task now or after a successful turn…"}, {"new", "Create a session from this response…"}, {"status", "Inspect another session…"}, {"summary", "Add a session status to this draft…"}, {"busy", "View background work"}}
	queued := map[string]session.Session{}
	for _, s := range m.Sessions {
		if s.QueuedBy == source.ID {
			queued[s.ID] = s
			opts = append(opts, choice{s.ID, "Cancel queued task   /   " + session.Short(s.Title)})
		}
	}
	m.choose("AgenticChat   /   Coordinate", opts, func(op string) {
		if source.ID != m.Active {
			return
		}
		switch op {
		case "new":
			m.structuredDraft(&source, m.lastText("Assistant"), "session")
		case "busy":
			m.library("busy")
		case "delegate":
			m.chatAction(op, "")
		case "status", "summary":
			var opts []choice
			for _, s := range m.sideRows() {
				if s.ID != source.ID {
					opts = append(opts, choice{s.ID, session.Short(s.Title) + "   /   " + s.State()})
				}
			}
			if len(opts) == 0 {
				m.notice = "No other sessions"
				return
			}
			m.choose("Choose a session", opts, func(key string) {
				if op == "status" {
					m.usage(key)
					return
				}
				for _, s := range m.sideRows() {
					if s.ID == key {
						text := clean(fmt.Sprintf("%s   %s   %s   %s   %d completed turns   %s", session.Short(s.Title), s.AgentName, s.Model, s.State(), s.Desk.Completed, dateOf(s.Desk.Last)))
						m.show("confirmTurn", "Add status to draft?", nil)
						m.dialog.review = text
						m.dialog.accept = func(string) {
							if m.Active == source.ID {
								m.editor.SetValue(m.editor.Value() + "\n" + text)
							}
						}
						return
					}
				}
			})
		default:
			if target, ok := queued[op]; ok {
				m.request(session.Request{Op: "unschedule", Token: target.DispatchID, ID: source.ID, Target: op})
			}
		}
	})
}

// Imported drafts are conversation text, even if they start with a command.
func literalDraft(text string) string {
	if strings.HasPrefix(text, "/") {
		return "/" + text
	}
	return text
}
