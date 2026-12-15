package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstructionFiles(t *testing.T) {
	for id, path := range map[string]string{"freebuff": "AGENTS.md", "kilo-acp": "AGENTS.md", "codex-rpc": "AGENTS.md", "claude-code": "CLAUDE.md", "gemini-cli": "GEMINI.md"} {
		f, err := Instructions(id, "use rtk")
		if err != nil || f.Path != path {
			t.Fatal(id, err, f.Path)
		}
		dir := t.TempDir()
		if err = f.Create(dir); err != nil {
			t.Fatal(err)
		}
		f.Content = "replacement"
		if f.Create(dir) == nil {
			t.Fatal("overwrote project file")
		}
		b, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || string(b) != "use rtk\n" {
			t.Fatal(err, string(b))
		}
	}
	if _, err := Instructions("other", "secret"); err == nil {
		t.Fatal("unknown agent")
	}
	if _, err := Instructions("freebuff", "\x1b[2J"); err == nil {
		t.Fatal("unsafe preview")
	}
	dir := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, ".pi")); err != nil {
		t.Fatal(err)
	}
	if (ProjectFile{".pi/extensions/rtk.ts", "test"}).Create(dir) == nil {
		t.Fatal("followed symlink")
	}
}

func TestRTKStaging(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	for _, env := range []string{"CODEX_HOME", "CLAUDE_CONFIG_DIR", "PI_CODING_AGENT_DIR"} {
		t.Setenv(env, "")
	}
	// Emulate the installer without depending on RTK or touching the user's home.
	if os.Getenv("AGENTIC_TEST_RTK") == "" {
		script := `#!/bin/sh
set -eu
test "$PWD" = "$HOME"
test "$1" = init
test "$2" = --no-trust-filters
case "$*" in
 *--codex) mkdir .codex; echo 'rtk hook codex' > .codex/hooks.json ;;
 *claude*) mkdir .claude; echo 'rtk hook claude' > .claude/settings.json ;;
 *kilocode) mkdir -p .kilocode/rules; echo 'rtk git' > .kilocode/rules/rtk-rules.md ;;
 *pi) mkdir -p .pi/extensions; echo 'rtk' > .pi/extensions/rtk.ts ;;
 *) exit 1 ;;
esac
`
		if err := os.WriteFile(filepath.Join(dir, "rtk"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	}
	for id, path := range map[string]string{"codex-rpc": ".codex/hooks.json", "kilo": ".kilocode/rules/rtk-rules.md", "pi": ".pi/extensions/rtk.ts", "freebuff": "RTK.md", "claude-code": ".claude/settings.json"} {
		project := t.TempDir()
		plan, err := PlanRTK(t.Context(), id, project, t.TempDir(), "")
		if err != nil {
			t.Fatal(err)
		}
		if err = plan.Apply(); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(project, path))
		if err != nil || !strings.Contains(string(data), "rtk") {
			t.Fatal(id, err, path)
		}
	}
}
