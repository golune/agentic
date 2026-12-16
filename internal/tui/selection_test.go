package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func selectModel(t *testing.T, msgs ...session.Message) *Model {
	t.Helper()
	m, _ := model(t)
	m.cfg.Config().Animations = "off"
	m.cfg.Config().Selection.AutoCopy = false
	m.expanded["1"] = true
	s := active()
	s.Messages = msgs
	m.Update(s)
	frame(t, m)
	return m
}
func TestSelectWrappedUnicodeAndStreaming(t *testing.T) {
	text := "猫 é 👩‍💻 " + strings.Repeat("some words ", 12) + "end"
	m := selectModel(t, session.Message{ID: 101, Role: "Assistant", Text: text})
	r := m.chatArea()
	if m.chat.blocks[0].text != text {
		t.Fatal(m.chat.blocks[0].text)
	}
	first := image.Pt(r.Min.X+3, r.Min.Y+1)
	last := image.Pt(r.Max.X-1, r.Min.Y+len(m.chat.rows)-2)
	for _, pts := range [][2]image.Point{{first, last}, {last, first}} {
		m.clearSelection()
		m.beginSelection(pts[0])
		m.dragTo(pts[1])
		m.endSelection(pts[1])
		if got := m.selectedText(); got != text {
			t.Fatalf("want %q got %q", text, got)
		}
		frame(t, m)
	}
	s := active()
	s.Messages = []session.Message{{ID: 99, Role: "You", Text: "earlier"}, {ID: 101, Role: "Assistant", Text: text + " streamed"}}
	m.Update(s)
	frame(t, m)
	if got := m.selectedText(); got != text {
		t.Fatalf("stream drift %q", got)
	}
	m.Update(tea.WindowSizeMsg{Width: 43, Height: 16})
	frame(t, m)
	if got := m.selectedText(); got != text {
		t.Fatalf("resize drift %q", got)
	}
	press(m, tea.KeyEsc)
	if m.sel.valid {
		t.Fatal("selection remains")
	}
}
func TestSelectComponents(t *testing.T) {
	code := "func run() {\n\treturn 42\n    // indent\n}"
	m := selectModel(t, session.Message{Role: "You", Text: "request"}, session.Message{Role: "Assistant", Text: "```go\n" + code + "\n```"}, session.Message{Role: "Reasoning", Text: "thinking"}, session.Message{Role: "Output", Text: "\x1b[31mresult\x1b[0m\n  exact"})
	r := m.chatArea()
	from, to := image.Pt(r.Min.X, r.Min.Y+1), image.Pt(r.Max.X-1, r.Min.Y+len(m.chat.rows)-2)
	m.beginSelection(from)
	m.dragTo(to)
	m.endSelection(to)
	if got, want := m.selectedText(), "request\n"+code+"\nthinking\nresult\n  exact"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestCopyExactlyOnceOnRelease(t *testing.T) {
	m := selectModel(t, session.Message{Role: "You", Text: "Hello 世界"})
	m.cfg.Config().Selection.AutoCopy = true
	m.cfg.Config().Selection.Backend = "wl-copy"
	dir := t.TempDir()
	t.Setenv("LOG", filepath.Join(dir, "log"))
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "wl-copy"), []byte("#!/bin/sh\n/bin/cat >> \"$LOG\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	r := m.chatArea()
	x, y := r.Min.X+m.chat.rows[1].pad, r.Min.Y+1
	m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	for i := 1; i < 5; i++ {
		_, cmd := m.Update(tea.MouseMotionMsg{X: x + i, Y: y, Button: tea.MouseLeft})
		if cmd != nil {
			t.Fatal("command during drag")
		}
	}
	if _, err := os.Stat(os.Getenv("LOG")); !os.IsNotExist(err) {
		t.Fatal("early write")
	}
	_, cmd := m.Update(tea.MouseReleaseMsg{X: x + 4, Y: y, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("no release write")
	}
	m.Update(cmd())
	_, cmd = m.Update(tea.MouseReleaseMsg{X: x + 4, Y: y, Button: tea.MouseLeft})
	if cmd != nil {
		t.Fatal("duplicate release")
	}
	if data, err := os.ReadFile(os.Getenv("LOG")); err != nil || string(data) != "Hello" {
		t.Fatalf("%q %v %v", data, err, m.notice)
	}
	if !m.sel.valid {
		t.Fatal("selection lost")
	}
	m.cfg.Config().Selection.Backend = "xsel"
	m.Update(m.copySelection()())
	if !m.sel.valid || !strings.Contains(m.notice, "unavailable") {
		t.Fatal(m.notice)
	}
}
func TestSelectClickAndScroll(t *testing.T) {
	m := selectModel(t, session.Message{Role: "Output", Text: strings.Repeat("a line\n", 50)})
	r := m.chatArea()
	pt := image.Pt(r.Min.X+m.chat.rows[m.topRow()+2].pad+2, r.Min.Y+2)
	m.beginSelection(pt)
	if m.endSelection(pt) != nil || m.sel.valid {
		t.Fatal("empty click")
	}
	m.beginSelection(pt)
	m.endSelection(pt)
	if m.selectedText() != "line" {
		t.Fatal("word", m.selectedText())
	}
	m.beginSelection(pt)
	m.endSelection(pt)
	if m.selectedText() != "a line" {
		t.Fatal("line", m.selectedText())
	}
	m.clearSelection()
	m.beginSelection(pt)
	if m.dragTo(image.Pt(pt.X, r.Min.Y-1)) == nil || m.scroll == 0 {
		t.Fatal("no scrolling")
	}
	m.endSelection(pt)
	if !m.expanded["1"] {
		t.Fatal("drag toggled tool")
	}
	m.show("settings", "Settings", nil)
	if m.beginSelection(pt) {
		t.Fatal("selected through dialog")
	}
}

func TestStreamingMarkdownAndLink(t *testing.T) {
	m := selectModel(t, session.Message{ID: 7, Role: "Assistant", Text: "**urgent"})
	r := m.chatArea()
	a, b := image.Pt(r.Min.X+2, r.Min.Y+1), image.Pt(r.Max.X-1, r.Min.Y+1)
	m.beginSelection(a)
	m.dragTo(b)
	before := m.selectedText()
	s := active()
	s.Messages = []session.Message{{ID: 7, Role: "Assistant", Text: "**urgent** change at https://example.org/test"}}
	m.Update(s)
	frame(t, m)
	m.endSelection(b)
	if m.selectedText() != before || before == "" {
		t.Fatal(before, m.selectedText())
	}
	m.beginSelection(a)
	m.endSelection(a)
	frame(t, m)
	if !strings.Contains(m.View().Content, "\x1b]8;") {
		t.Fatal("no terminal hyperlink")
	}
}
func TestToolClickVsDrag(t *testing.T) {
	m := selectModel(t, session.Message{Role: "Output", Text: "tool data"})
	pt := m.chatArea().Min
	m.beginSelection(pt)
	m.dragTo(pt.Add(image.Pt(3, 1)))
	m.endSelection(pt.Add(image.Pt(3, 1)))
	if !m.expanded[m.Active] {
		t.Fatal("drag collapsed tool")
	}
	m.beginSelection(pt)
	m.endSelection(pt)
	if m.expanded[m.Active] {
		t.Fatal("click failed to collapse")
	}
}
