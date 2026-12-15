package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"
)

type worktreeResult struct {
	id, path string
	err      error
}

// Creation is explicitly requested by the user and runs outside the UI and
// supervisor locks. Agentic never removes working trees containing user edits.
func (m *Model) worktree(arg string) tea.Cmd {
	if s := m.current(); s == nil || !s.Shared || s.Archived || s.Busy {
		m.notice = "Open an idle room first"
		return nil
	}
	if arg == "" {
		m.show("worktree", "Detached HEAD from "+shortPath(m.cwd)+" · new path", nil)
		return nil
	}
	dest, err := expand(m.cwd, arg)
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		m.notice = "Choose an unused directory path"
		return nil
	}
	id, base := m.Active, m.cwd
	m.notice = "Creating detached worktree…"
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		data, err := exec.CommandContext(ctx, "git", "-C", base, "-c", "core.hooksPath=/dev/null", "worktree", "add", "--detach", "--", dest, "HEAD").CombinedOutput()
		if err != nil {
			err = fmt.Errorf("worktree: %w · %s", err, data)
		}
		return worktreeResult{id, dest, err}
	}
}
