package supervisor

import (
	"crypto/rand"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/session"
)

func (p *process) clearTurn() {
	if p.quiet != nil {
		p.quiet.Stop()
		p.quiet = nil
	}
	p.pending, p.ticket = "", ""
}

func unsafeControl(r rune) bool { return r != '\n' && unicode.IsControl(r) }

func nativeText(prompt string) (string, error) {
	prompt = strings.ReplaceAll(strings.ReplaceAll(prompt, "\r\n", "\n"), "\t", "    ")
	if len(prompt) > 128*1024 || strings.IndexFunc(prompt, unsafeControl) >= 0 {
		return "", errors.New("PTY prompt exceeds 128 KiB or contains control characters")
	}
	return prompt, nil
}
func (p *process) stage(prompt string) error {
	if p.vt == nil {
		return errors.New("PTY unavailable")
	}
	prompt, err := nativeText(prompt)
	if err != nil {
		return err
	}
	p.pending, p.ticket = prompt, rand.Text()
	p.Busy, p.Phase = true, "deliver"
	return nil
}

// Without bracketed paste, embedded newlines can submit separate commands.
// Review and delivery use exactly the same representation.
func (p *process) preview() string { return p.forPaste(p.pending) }
func (p *process) forPaste(text string) string {
	if !p.modes[ansi.ModeBracketedPaste] {
		return strings.ReplaceAll(text, "\n", " ")
	}
	return text
}

func (r *room) nativeRequest(c *client, p *process, q session.Request) error {
	if c.active != p.ID || !r.active[p] || r.stopReason != "" || p.ticket == "" || q.Token != p.ticket || p.Status != "running" {
		return errors.New("open the active PTY turn with F7")
	}
	switch q.Op {
	case "deliver":
		if p.pending == "" || q.Text != p.preview() || c.position(p.ID).offset != 0 {
			return errors.New("return to live output with F4 and review again")
		}
		if err := p.send(q.Text, ""); err != nil {
			return err
		}
		p.pending, p.ticket, p.Phase = "", rand.Text(), "waiting"
		_ = r.record("paste", p, "user", "@"+p.Title)
	case "reply":
		text := strings.TrimSpace(q.Text)
		if p.pending != "" || text == "" || len(text) > 65536 || strings.IndexFunc(text, unsafeControl) >= 0 || credential.MatchString(text) {
			return errors.New("send the prompt first and share a nonempty reply without credentials or controls (64 KiB max)")
		}
		p.clearTurn()
		p.add("Assistant", text, false)
		p.Busy, p.Phase = false, "completed"
		c.active = r.ID
		r.advance(p)
	default:
		return errors.New("manage this member from the room with F7")
	}
	return nil
}

// Output silence is a review hint only. No terminal data enters the transcript.
func (p *process) observeOutput() {
	if p.room == nil || !p.Busy || p.ticket == "" || p.pending != "" || p.profile.Participation == "manual" {
		return
	}
	h := p.room.hub
	if p.Phase == "review" {
		p.Phase = "waiting"
		h.notify()
	}
	if p.quiet != nil {
		return
	}
	const interval = 1500 * time.Millisecond
	var t *time.Timer
	t = time.AfterFunc(interval, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if p.quiet != t {
			return
		}
		if left := interval - time.Since(p.Activity); left > 0 {
			t.Reset(left)
			return
		}
		p.quiet = nil
		p.Phase = "review"
		h.notify()
	})
	p.quiet = t
}
