package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupProject(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, ".pi", "agent"))
	if err := os.WriteFile(filepath.Join(home, "rtk"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", home)
	return t.TempDir(), t.TempDir()
}
func plan(t *testing.T, dir, state, id, action string) *RTKPlan {
	t.Helper()
	p, err := PlanRTK(t.Context(), id, dir, state, action)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func apply(t *testing.T, p *RTKPlan) {
	t.Helper()
	if !p.Changed() {
		t.Fatal("expected changes", p.Preview())
	}
	if err := p.Apply(); err != nil {
		t.Fatal(err)
	}
}
func get(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0640); err != nil {
		t.Fatal(err)
	}
}
func TestRTKLifecycle(t *testing.T) {
	for _, base := range []string{"", "# team", "# rules\n", "# team\r\n"} {
		dir, state := setupProject(t)
		entry := filepath.Join(dir, "AGENTS.md")
		put(t, entry, base)
		old, _ := os.Stat(entry)
		p := plan(t, dir, state, "freebuff", "")
		if get(t, entry) != base {
			t.Fatal("preview wrote to project")
		}
		apply(t, p)
		info, _ := os.Stat(entry)
		if info.Mode() != old.Mode() {
			t.Fatal("permissions changed")
		}
		current := get(t, entry)
		if !strings.HasPrefix(current, base) || strings.Count(current, "@RTK.md") != 1 {
			t.Fatal(current)
		}
		if plan(t, dir, state, "freebuff", "install").Changed() {
			t.Fatal("duplicate")
		}
		apply(t, plan(t, dir, state, "gemini-cli", "install"))
		if plan(t, dir, state, "freebuff", "status").Changed() {
			t.Fatal("status writes")
		}
		put(t, entry, current+"User additions\n")
		apply(t, plan(t, dir, state, "freebuff", "remove"))
		if get(t, entry) != base+"User additions\n" {
			t.Fatal("unrelated changes lost")
		}
		for _, path := range []string{"GEMINI.md", "RTK.md"} {
			if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
				t.Fatal(path, err)
			}
		}
	}
}
func TestRTKDetectExisting(t *testing.T) {
	dir, state := setupProject(t)
	put(t, filepath.Join(dir, "AGENTS.md"), "@RTK.md\n")
	put(t, filepath.Join(dir, "RTK.md"), "Custom rules")
	if err := os.Mkdir(os.Getenv("CODEX_HOME"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(os.Getenv("CODEX_HOME"), "hooks.json"), `{"command":"rtk hook codex"}`)
	p := plan(t, dir, state, "codex-rpc", "")
	if p.Changed() || !strings.Contains(p.Preview(), "Existing user integration") {
		t.Fatal(p.Preview())
	}
	if plan(t, dir, state, "codex", "remove").Changed() {
		t.Fatal("adopted existing files")
	}
}
func TestRTKConflict(t *testing.T) {
	dir, state := setupProject(t)
	entry := filepath.Join(dir, "AGENTS.md")
	p := plan(t, dir, state, "freebuff", "")
	put(t, entry, "user")
	if err := p.Apply(); err == nil {
		t.Fatal("overwrote concurrent changes")
	}
	if _, err := os.Stat(filepath.Join(dir, "RTK.md")); !os.IsNotExist(err) {
		t.Fatal("partial setup")
	}
	if get(t, entry) != "user" {
		t.Fatal("lost edits")
	}
	another := plan(t, dir, state, "freebuff", "")
	apply(t, plan(t, dir, state, "freebuff", ""))
	if another.Apply() == nil {
		t.Fatal("stale receipt")
	}
	put(t, filepath.Join(dir, "RTK.md"), "customized")
	apply(t, plan(t, dir, state, "freebuff", "remove"))
	if get(t, entry) != "user" || get(t, filepath.Join(dir, "RTK.md")) != "customized" {
		t.Fatal("failed to preserve edits")
	}
}
func TestRTKSymlink(t *testing.T) {
	dir, state := setupProject(t)
	if err := os.Symlink("missing", filepath.Join(dir, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := PlanRTK(t.Context(), "freebuff", dir, state, ""); err == nil {
		t.Fatal("accepted symlink")
	}
}

func TestLegacyTrackingMigration(t *testing.T) {
	dir, state := setupProject(t)
	entry := filepath.Join(dir, "AGENTS.md")
	put(t, entry, legacyRule)
	apply(t, plan(t, dir, state, "freebuff", ""))
	if get(t, entry) != reference {
		t.Fatal("legacy tracking rule retained")
	}
	apply(t, plan(t, dir, state, "freebuff", "remove"))
	if get(t, entry) != legacyRule {
		t.Fatal("legacy rule was not restored")
	}
	put(t, entry, "# custom\n"+legacyRule)
	if plan(t, dir, state, "freebuff", "").Changed() {
		t.Fatal("replaced custom guidance")
	}
}

func TestRTKKeepLiveReferences(t *testing.T) {
	dir, state := setupProject(t)
	apply(t, plan(t, dir, state, "freebuff", ""))
	put(t, filepath.Join(dir, "CLAUDE.md"), "Also see RTK.md.")
	apply(t, plan(t, dir, state, "freebuff", "remove"))
	if get(t, filepath.Join(dir, "RTK.md")) != guide {
		t.Fatal("removed a referenced guide")
	}
}
func TestRTKRollback(t *testing.T) {
	dir, state := setupProject(t)
	p := plan(t, dir, state, "freebuff", "")
	// Force an error after creating the guide, during the second edit.
	p.changes[1].before = projectSnapshot{exists: true, text: "changed"}
	if p.Apply() == nil {
		t.Fatal("expected conflict")
	}
	if _, err := os.Stat(filepath.Join(dir, "RTK.md")); !os.IsNotExist(err) {
		t.Fatal("guide not rolled back")
	}
}
