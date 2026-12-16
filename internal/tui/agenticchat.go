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
	m.choose("AgenticChat   /   Choose integration", opts, func(id string) {
		for _, a := range m.agents {
			if a.ID == id {
				f := &creation{chat: true, seed: seed, agent: a}
				if source != nil {
					f.path = source.CWD
					f.origin = source.ID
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
		if !s.Desk.Chat {
			m.notice = "Open AgenticChat to coordinate"
			return
		}
		var opts []choice
		targets := map[string]session.Session{}
		for _, v := range m.Sessions {
			if v.ID != id && v.Structured() && v.PID > 0 && !v.Busy && !v.Initializing && v.Permission == "" {
				targets[v.ID] = v
				opts = append(opts, choice{v.ID, clean(session.Short(v.Title) + "   ·   " + v.AgentName + "   /   " + accessLabel(v))})
			}
		}
		if len(opts) == 0 {
			m.notice = "No other idle ACP or RPC sessions"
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
				m.show("confirmTurn", "Submit task to "+clean(session.Short(v.Title))+"?", nil)
				m.dialog.review = cleanLines(v.CWD + "   ·   " + accessLabel(v) + "\n\n" + text)
				m.dialog.accept = func(string) {
					m.request(session.Request{ID: id, Op: "delegate", Token: v.Desk.Access, Target: key, Text: text})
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
			m.editor.SetValue(m.editor.Value() + "\n\nFile " + path + "\n" + text)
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
			m.editor.SetValue(text)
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
