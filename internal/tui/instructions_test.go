package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestPrefixInsertAndInstructions(t *testing.T) {
	m, out := model(t)
	s := active()
	a := &s.Sessions[0]
	a.AgentID = "freebuff"
	a.CWD = t.TempDir()
	m.cfg.Config().GlobalPrompt = "rtk proxy"
	m.Update(s)
	for len(out) > 0 {
		<-out
	}
	press(m, tea.KeyF8)
	if m.dialog == nil || m.dialog.review != "rtk proxy " || len(out) > 0 {
		t.Fatal("expected unsent preview")
	}
	press(m, tea.KeyEsc)
	typeText(m, "/q")
	for _, k := range "/q" {
		if len(out) == 0 {
			t.Fatal("key swallowed")
		}
		if q := <-out; q.Op != "key" || q.Key.Code != k {
			t.Fatal(q)
		}
	}
	press(m, tea.KeyF8)
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatalf("expected one insert, got %d", len(out))
	}
	if q := <-out; q.Op != "insert" || q.Text != "rtk proxy " || q.Target != "1" {
		t.Fatal(q)
	}
	m.command("instructions", "")
	press(m, tea.KeyEsc)
	files, _ := os.ReadDir(a.CWD)
	if len(files) != 0 {
		t.Fatal("cancel wrote instructions")
	}
	m.command("instructions", "")
	press(m, tea.KeyEnter)
	data, err := os.ReadFile(filepath.Join(a.CWD, "AGENTS.md"))
	if err != nil || string(data) != "rtk proxy\n" {
		t.Fatal(err, string(data))
	}
}

func TestNativeBroadcastConfirmation(t *testing.T) {
	m, out := model(t)
	s := active()
	s.Sessions[0].AgentID = "freebuff"
	m.cfg.Config().GlobalPrompt = "use rtk"
	m.Update(s)
	for len(out) > 0 {
		<-out
	}
	m.command("broadcast", "check")
	if len(out) > 0 || m.dialog == nil || m.dialog.review != "use rtk\n\ncheck" {
		t.Fatal("missing broadcast confirmation")
	}
	press(m, tea.KeyEsc)
	if len(out) > 0 {
		t.Fatal("cancelled broadcast was sent")
	}
	m.command("broadcast", "check")
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal("expected one broadcast")
	}
	if q := <-out; q.Op != "broadcast" || q.Prefix != "use rtk" || q.Text != "check" {
		t.Fatal(q)
	}
}

func TestRTKSetupCancel(t *testing.T) {
	m, _ := model(t)
	s := active()
	s.Sessions[0].CWD = t.TempDir()
	s.Sessions[0].AgentID = "freebuff"
	m.Update(s)
	cmd := m.command("rtk", "")
	press(m, tea.KeyEsc)
	m.Update(cmd())
	if m.dialog != nil {
		t.Fatal("cancelled setup reopened")
	}
}

func TestRTKPreviewAndRemoval(t *testing.T) {
	m, _ := model(t)
	s := active()
	dir := t.TempDir()
	s.Sessions[0].CWD = dir
	s.Sessions[0].AgentID = "freebuff"
	m.cfg.Config().SocketDir = t.TempDir()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	m.Update(s)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "rtk"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	run := func(arg string) {
		t.Helper()
		cmd := m.command("rtk", arg)
		if cmd == nil {
			t.Fatal("missing preview command")
		}
		m.Update(cmd())
		if m.dialog == nil {
			t.Fatal(m.notice)
		}
	}
	run("")
	frame(t, m)
	press(m, tea.KeyEsc)
	entry := filepath.Join(dir, "AGENTS.md")
	if _, err := os.Stat(entry); !os.IsNotExist(err) {
		t.Fatal("preview wrote project files")
	}
	run("install")
	press(m, tea.KeyEnter)
	if _, err := os.Stat(entry); err != nil {
		t.Fatal(err)
	}
	run("status")
	if m.dialog.name != "inspect" {
		t.Fatal("status must be read-only")
	}
	press(m, tea.KeyEsc)
	run("remove")
	press(m, tea.KeyEnter)
	if _, err := os.Stat(entry); !os.IsNotExist(err) {
		t.Fatal("managed reference still exists")
	}
}
