package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/git"
	"github.com/kilocode/agentic/internal/session"
)

const gitPollInterval = 15 * time.Second

type gitDashboard struct {
	sessionID     string
	dir           string
	ctx           context.Context
	cancel        context.CancelFunc
	inspector     *git.Inspector
	snap          *git.Snapshot
	err           error
	loading       bool
	inflight      bool
	pending       bool
	reqSeq        uint64
	inspectCancel context.CancelFunc
	polling       bool
	pendingPoll   bool
	pollStarts    int
	refreshStarts int
	scroll        int
	maxScroll     int
	openedAt      float64
	updatedAt     float64
	lastChanges   int
	highlight     float64
	returnDialog  *dialog
}

type gitInspectMsg struct {
	dashboard *gitDashboard
	seq       uint64
	snap      *git.Snapshot
	err       error
}

type gitPollMsg struct {
	dashboard *gitDashboard
	canceled  bool
}

type gitTextMsg struct {
	title, output string
	err           error
}

type gitMutationMsg struct {
	sessionID string
	summary   string
	err       error
	neutral   bool
}

type gitConfirmMsg struct {
	title, review string
	highRisk      bool
	action        func() tea.Cmd
}

func (m *Model) gitFocused() (*session.Session, error) {
	s := m.current()
	if m.Active == "" || s == nil {
		return nil, errors.New("no focused session · open a session first")
	}
	return s, nil
}

func (m *Model) openGitDashboard() tea.Cmd {
	s, err := m.gitFocused()
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	if m.git != nil {
		m.closeGitDashboard()
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &gitDashboard{
		sessionID: s.ID, dir: s.CWD, ctx: ctx, cancel: cancel,
		inspector: &git.Inspector{}, openedAt: m.motion.t, updatedAt: m.motion.t,
		lastChanges: -1, returnDialog: m.dialog,
	}
	m.git = d
	m.dialog = nil
	m.menu = nil
	m.notice = ""
	m.neutralNotice = ""
	d.pendingPoll = true
	return m.gitRefresh(false)
}

func (m *Model) closeGitDashboard() {
	d := m.git
	if d == nil {
		return
	}
	if d.cancel != nil {
		d.cancel()
	}
	if d.inspectCancel != nil {
		d.inspectCancel()
		d.inspectCancel = nil
	}
	d.inflight = false
	d.polling = false
	d.pendingPoll = false
	m.git = nil
	if d.returnDialog != nil {
		m.dialog = d.returnDialog
	}
}

func (m *Model) gitRefresh(manual bool) tea.Cmd {
	d := m.git
	if d == nil {
		return nil
	}
	if d.inflight {
		if manual {
			d.pending = true
		}
		return nil
	}
	d.reqSeq++
	d.refreshStarts++
	seq := d.reqSeq
	d.inflight = true
	d.loading = true
	d.pending = false
	ctx, cancel := context.WithTimeout(d.ctx, 12*time.Second)
	d.inspectCancel = cancel
	sessionID, dir, insp := d.sessionID, d.dir, d.inspector
	return func() tea.Msg {
		defer cancel()
		c, err := git.Resolve(sessionID, dir)
		if err != nil {
			return gitInspectMsg{dashboard: d, seq: seq, err: err}
		}
		snap, err := insp.Inspect(ctx, c)
		return gitInspectMsg{dashboard: d, seq: seq, snap: snap, err: err}
	}
}

func (m *Model) gitDashboardInvalidate() tea.Cmd {
	d := m.git
	if d == nil {
		return nil
	}
	d.inspector.Invalidate()
	if d.inflight {
		if d.inspectCancel != nil {
			d.inspectCancel()
			d.inspectCancel = nil
		}
		d.inflight = false
		d.reqSeq++
	}
	return m.gitRefresh(false)
}

func (m *Model) gitSchedulePoll() tea.Cmd {
	d := m.git
	if d == nil || d.polling {
		return nil
	}
	d.polling = true
	d.pollStarts++
	ctx := d.ctx
	return func() tea.Msg {
		timer := time.NewTimer(gitPollInterval)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return gitPollMsg{dashboard: d, canceled: true}
		case <-timer.C:
			return gitPollMsg{dashboard: d}
		}
	}
}

func (m *Model) gitKey(k tea.KeyPressMsg) tea.Cmd {
	d := m.git
	if d == nil {
		return nil
	}
	switch k.String() {
	case "esc", "ctrl+c":
		m.closeGitDashboard()
		return nil
	case "r":
		return m.gitRefresh(true)
	case "up", "k":
		m.gitScroll(-1)
	case "down", "j":
		m.gitScroll(1)
	case "pgup":
		m.gitScroll(-max(1, m.gitContentHeight()))
	case "pgdown":
		m.gitScroll(max(1, m.gitContentHeight()))
	case "home", "g":
		d.scroll = 0
	case "end", "G":
		d.scroll = d.maxScroll
	}
	return nil
}

func (m *Model) gitScroll(delta int) {
	if m.git == nil {
		return
	}
	m.git.scroll = max(0, m.git.scroll+delta)
}

func (m *Model) gitContentHeight() int {
	h := m.layout.modal.Dy() - 5
	if h < 1 {
		return 1
	}
	return h
}

func (m *Model) gitNoticeError(err error) {
	m.neutralNotice = ""
	if errors.Is(err, git.ErrNotRepository) {
		m.notice = "Not a Git repository · /git init"
		return
	}
	m.notice = gitOneLine(err.Error())
}

func gitOneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\n", " · ")
	return strings.TrimSpace(s)
}

func gitOutputText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\t':
			return r
		}
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if strings.TrimSpace(s) == "" {
		return "(no output)"
	}
	return strings.TrimRight(s, "\n")
}

func gitSummary(out, fallback string) string {
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return gitOneLine(line)
		}
	}
	return fallback
}

func (m *Model) gitInfoCmd(title string, run func(context.Context, git.Context) (string, error)) tea.Cmd {
	s, err := m.gitFocused()
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	sessionID, dir := s.ID, s.CWD
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		c, err := git.Resolve(sessionID, dir)
		if err != nil {
			return gitTextMsg{title: title, err: err}
		}
		out, err := run(ctx, c)
		return gitTextMsg{title: title, output: out, err: err}
	}
}

func (m *Model) gitRepoAction(fallback string, action func(context.Context, git.Context) (string, error)) tea.Cmd {
	s, err := m.gitFocused()
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	sessionID, dir := s.ID, s.CWD
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		c, err := git.Resolve(sessionID, dir)
		if err != nil {
			return gitMutationMsg{sessionID: sessionID, err: err}
		}
		out, err := action(ctx, c)
		if err != nil {
			return gitMutationMsg{sessionID: sessionID, err: err}
		}
		return gitMutationMsg{sessionID: sessionID, summary: gitSummary(out, fallback)}
	}
}

func (m *Model) gitPreviewConfirm(
	title string,
	highRisk func(context.Context, git.Context) bool,
	preview func(context.Context, git.Context) (string, error),
	fallback string,
	action func(context.Context, git.Context) (string, error),
) tea.Cmd {
	s, err := m.gitFocused()
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	sessionID, dir := s.ID, s.CWD
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		c, err := git.Resolve(sessionID, dir)
		if err != nil {
			return gitMutationMsg{sessionID: sessionID, err: err}
		}
		review := ""
		if preview != nil {
			review, err = preview(ctx, c)
			if err != nil {
				return gitMutationMsg{sessionID: sessionID, err: err}
			}
		}
		hr := false
		if highRisk != nil {
			hr = highRisk(ctx, c)
		}
		runAction := func() tea.Cmd {
			return func() tea.Msg {
				opCtx, opCancel := context.WithTimeout(context.Background(), 120*time.Second)
				defer opCancel()
				out, err := action(opCtx, c)
				if err != nil {
					return gitMutationMsg{sessionID: sessionID, err: err}
				}
				return gitMutationMsg{sessionID: sessionID, summary: gitSummary(out, fallback)}
			}
		}
		return gitConfirmMsg{title: title, review: review, highRisk: hr, action: runAction}
	}
}

func (m *Model) gitConfirm(title, review string, highRisk bool, action func() tea.Cmd) {
	m.show("gitConfirm", title, nil)
	m.dialog.review = review
	m.dialog.hint = "Enter confirm   Esc cancel"
	m.dialog.run = func(string) tea.Cmd {
		if highRisk {
			m.show("gitConfirm", title, nil)
			m.dialog.review = "Additional confirmation required\nThis operation discards uncommitted changes or rewrites published history.\n\n" + review
			m.dialog.hint = "Enter confirm again   Esc cancel"
			m.dialog.run = func(string) tea.Cmd { return action() }
			return nil
		}
		return action()
	}
}

func (m *Model) gitInit() tea.Cmd {
	s, err := m.gitFocused()
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	sessionID, dir := s.ID, s.CWD
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c, created, err := git.Initialize(ctx, sessionID, dir)
		if err != nil {
			return gitMutationMsg{sessionID: sessionID, err: err}
		}
		summary := "Git repository already initialized · " + c.Root
		if created {
			summary = "Git repository initialized · " + c.Root
		}
		return gitMutationMsg{sessionID: sessionID, summary: summary, neutral: true}
	}
}

func (m *Model) gitCommit(message string) tea.Cmd {
	if strings.TrimSpace(message) == "" {
		m.notice = "Commit message is required"
		return nil
	}
	return m.gitRepoAction("Committed", func(ctx context.Context, c git.Context) (string, error) {
		return c.Commit(ctx, message, false)
	})
}

func (m *Model) gitCommandUsage() string {
	return strings.Join([]string{
		"Git commands are bound to the focused session's working directory.",
		"",
		"Inspect",
		"  /git status                  Open animated dashboard",
		"  /git init                    Initialize a repository",
		"  /git log                     Recent commits",
		"  /git show <commit>           Inspect a commit",
		"  /git diff [staged]           Working tree / staged diff",
		"  /git branch                  List local branches",
		"  /git remote                  List configured remotes",
		"  /git tag                     List tags",
		"  /git stash list              List stashes",
		"  /git count                   Reachable commit counts",
		"  /git root                    Resolved repository root",
		"  /git contributors            Contributor statistics",
		"  /git blame <file>            File attribution",
		"",
		"Stage, commit and restore",
		"  /git add <path>              Stage a path          /git add all",
		"  /git reset <path>            Unstage a path        /git reset all",
		"  /git commit [message]        Create a commit",
		"  /git amend [message]         Amend latest commit (confirmed)",
		"  /git restore <path>          Discard changes (confirmed)",
		"  /git restore staged <path>   Restore index entry to HEAD",
		"",
		"Branches and history",
		"  /git branch create <name>    Create branch",
		"  /git branch delete <name>    Delete branch (confirmed)",
		"  /git switch <name>           Switch branch",
		"  /git switch create <name>    Create and switch",
		"  /git merge <branch>          Merge branch (confirmed)",
		"  /git rebase <branch>         Rebase onto branch (confirmed)",
		"  /git cherry-pick <commit>    Cherry-pick (confirmed)",
		"  /git revert <commit>         Revert commit (confirmed)",
		"",
		"Remotes",
		"  /git fetch                   Fetch remote changes",
		"  /git pull                    Pull remote changes",
		"  /git push                    Push local changes (never forced)",
		"  /git remote add <name> <url>",
		"  /git remote remove <name>    Remove remote (confirmed)",
		"  /git remote rename <old> <new>",
		"  /git remote set-url <name> <url>",
		"",
		"Stash and tags",
		"  /git stash [list|apply|pop|drop]",
		"  /git tag create <name> [commit]",
		"  /git tag delete <name>       Delete tag (confirmed)",
		"",
		"Dashboard keys: ↑↓ scroll   r refresh   Esc close   15s refresh while open",
	}, "\n")
}

func (m *Model) gitCommand(arg string) tea.Cmd {
	if s, err := m.gitFocused(); err != nil || s == nil {
		m.notice = "No focused session · open a session first"
		return nil
	}
	rest := strings.TrimSpace(arg)
	if rest == "" || rest == "help" {
		m.show("inspect", "Git commands", nil)
		m.dialog.review = m.gitCommandUsage()
		return nil
	}
	sub, tail, _ := strings.Cut(rest, " ")
	tail = strings.TrimSpace(tail)
	usage := func(text string) tea.Cmd {
		m.notice = text
		return nil
	}
	switch sub {
	case "status":
		if tail != "" {
			return usage("Usage: /git status")
		}
		return m.openGitDashboard()
	case "init":
		if tail != "" {
			return usage("Usage: /git init")
		}
		return m.gitInit()
	case "log":
		if tail != "" {
			return usage("Usage: /git log")
		}
		return m.gitInfoCmd("Log", func(ctx context.Context, c git.Context) (string, error) {
			return c.Log(ctx, 30)
		})
	case "show":
		if tail == "" {
			return usage("Usage: /git show <commit>")
		}
		return m.gitInfoCmd("Show", func(ctx context.Context, c git.Context) (string, error) {
			return c.Show(ctx, tail)
		})
	case "diff":
		staged := false
		if tail == "staged" {
			staged = true
		} else if tail != "" {
			return usage("Usage: /git diff [staged]")
		}
		return m.gitInfoCmd("Diff", func(ctx context.Context, c git.Context) (string, error) {
			return c.Diff(ctx, staged)
		})
	case "branch":
		if tail == "" {
			return m.gitInfoCmd("Branches", func(ctx context.Context, c git.Context) (string, error) {
				return c.BranchList(ctx)
			})
		}
		op, name, _ := strings.Cut(tail, " ")
		name = strings.TrimSpace(name)
		if name == "" {
			return usage("Usage: /git branch [create <name> | delete <name>]")
		}
		if strings.ContainsAny(name, " \t\n\r") {
			return usage("Branch names cannot contain spaces")
		}
		switch op {
		case "create":
			return m.gitRepoAction("Branch created · "+name, func(ctx context.Context, c git.Context) (string, error) {
				return c.CreateBranch(ctx, name)
			})
		case "delete":
			return m.gitPreviewConfirm("Delete branch · "+name, nil,
				func(ctx context.Context, c git.Context) (string, error) {
					merged, preview, err := c.BranchDeletePreview(ctx, name)
					if err != nil {
						return "", err
					}
					note := "Branch is merged into HEAD; deletion is safe."
					if !merged {
						note = "WARNING: branch contains unmerged work. Git's safe -d check will refuse deletion; Agentic never force-deletes."
					}
					if strings.TrimSpace(preview) == "" {
						preview = "(no tip commit)"
					}
					return fmt.Sprintf("Delete local branch %s?\n%s\n\n%s", name, note, preview), nil
				},
				"Branch deleted · "+name,
				func(ctx context.Context, c git.Context) (string, error) {
					return c.DeleteBranch(ctx, name)
				})
		default:
			return usage("Usage: /git branch [create <name> | delete <name>]")
		}
	case "switch":
		if tail == "" {
			return usage("Usage: /git switch [create] <name>")
		}
		op, name, _ := strings.Cut(tail, " ")
		name = strings.TrimSpace(name)
		if op == "create" {
			if name == "" || strings.ContainsAny(name, " \t\n\r") {
				return usage("Usage: /git switch create <name>")
			}
			return m.gitRepoAction("Switched to new branch · "+name, func(ctx context.Context, c git.Context) (string, error) {
				return c.SwitchCreate(ctx, name)
			})
		}
		if strings.ContainsAny(tail, " \t\n\r") {
			return usage("Usage: /git switch [create] <name>")
		}
		return m.gitRepoAction("Switched to · "+tail, func(ctx context.Context, c git.Context) (string, error) {
			return c.SwitchBranch(ctx, tail)
		})
	case "merge":
		if tail == "" || strings.ContainsAny(tail, " \t\n\r") {
			return usage("Usage: /git merge <branch>")
		}
		return m.gitPreviewConfirm("Merge branch · "+tail, nil,
			func(ctx context.Context, c git.Context) (string, error) {
				st, _ := c.Status(ctx)
				state := "clean"
				if !st.Clean {
					state = fmt.Sprintf("%d staged, %d unstaged, %d untracked, %d conflicted", st.Staged, st.Unstaged, st.Untracked, st.Conflicted)
				}
				return fmt.Sprintf("Merge %s into %s?\nWorking tree: %s\nConflicts will be reported and left for you to resolve.", tail, firstNonEmpty(st.Branch, "current branch"), state), nil
			},
			"Merged · "+tail,
			func(ctx context.Context, c git.Context) (string, error) { return c.Merge(ctx, tail) })
	case "rebase":
		if tail == "" || strings.ContainsAny(tail, " \t\n\r") {
			return usage("Usage: /git rebase <branch>")
		}
		return m.gitPreviewConfirm("Rebase onto · "+tail,
			func(ctx context.Context, c git.Context) bool { return c.IsPublished(ctx) },
			func(ctx context.Context, c git.Context) (string, error) {
				st, _ := c.Status(ctx)
				note := "Rebase rewrites the current branch's commits and does not auto-stash local changes."
				if c.IsPublished(ctx) {
					note += "\nPublished history: HEAD is already on its upstream. Rewriting it requires force-pushing, which Agentic never does."
				}
				if !st.Clean {
					note += fmt.Sprintf("\nWorking tree is not clean (%d staged, %d unstaged); Git may refuse the rebase.", st.Staged, st.Unstaged)
				}
				return fmt.Sprintf("Rebase %s onto %s?\n%s", firstNonEmpty(st.Branch, "current branch"), tail, note), nil
			},
			"Rebased · "+tail,
			func(ctx context.Context, c git.Context) (string, error) { return c.Rebase(ctx, tail) })
	case "cherry-pick":
		if tail == "" || strings.ContainsAny(tail, " \t\n\r") {
			return usage("Usage: /git cherry-pick <commit>")
		}
		return m.gitPreviewConfirm("Cherry-pick · "+tail, nil,
			func(ctx context.Context, c git.Context) (string, error) {
				preview, err := c.CommitPreview(ctx, tail)
				if err != nil {
					return "", err
				}
				st, _ := c.Status(ctx)
				return fmt.Sprintf("Cherry-pick %s onto %s?\n\n%s", tail, firstNonEmpty(st.Branch, "current branch"), preview), nil
			},
			"Cherry-picked · "+tail,
			func(ctx context.Context, c git.Context) (string, error) { return c.CherryPick(ctx, tail) })
	case "revert":
		if tail == "" || strings.ContainsAny(tail, " \t\n\r") {
			return usage("Usage: /git revert <commit>")
		}
		return m.gitPreviewConfirm("Revert commit · "+tail, nil,
			func(ctx context.Context, c git.Context) (string, error) {
				preview, err := c.CommitPreview(ctx, tail)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("Create a revert commit for %s?\n\n%s", tail, preview), nil
			},
			"Reverted · "+tail,
			func(ctx context.Context, c git.Context) (string, error) { return c.Revert(ctx, tail) })
	case "fetch":
		if tail != "" {
			return usage("Usage: /git fetch")
		}
		return m.gitRepoAction("Fetched remotes", func(ctx context.Context, c git.Context) (string, error) { return c.Fetch(ctx) })
	case "pull":
		if tail != "" {
			return usage("Usage: /git pull")
		}
		return m.gitRepoAction("Pulled changes", func(ctx context.Context, c git.Context) (string, error) { return c.Pull(ctx) })
	case "push":
		if tail != "" {
			return usage("Usage: /git push")
		}
		return m.gitRepoAction("Pushed changes", func(ctx context.Context, c git.Context) (string, error) { return c.Push(ctx) })
	case "remote":
		if tail == "" {
			return m.gitInfoCmd("Remotes", func(ctx context.Context, c git.Context) (string, error) { return c.RemoteList(ctx) })
		}
		fields := strings.Fields(tail)
		op := fields[0]
		switch op {
		case "add":
			if len(fields) != 3 {
				return usage("Usage: /git remote add <name> <url>")
			}
			name, url := fields[1], fields[2]
			return m.gitRepoAction("Remote added · "+name, func(ctx context.Context, c git.Context) (string, error) {
				return c.RemoteAdd(ctx, name, url)
			})
		case "remove", "rename", "set-url":
			switch {
			case op == "remove" && len(fields) != 2:
				return usage("Usage: /git remote remove <name>")
			case op == "rename" && len(fields) != 3:
				return usage("Usage: /git remote rename <old> <new>")
			case op == "set-url" && len(fields) != 3:
				return usage("Usage: /git remote set-url <name> <url>")
			}
			name := fields[1]
			preview := fmt.Sprintf("Remove remote %s and its remote-tracking branches?", name)
			fallback := "Remote removed · " + name
			var action func(context.Context, git.Context) (string, error)
			switch op {
			case "rename":
				preview = fmt.Sprintf("Rename remote %s to %s?", name, fields[2])
				fallback = "Remote renamed · " + name + " → " + fields[2]
				action = func(ctx context.Context, c git.Context) (string, error) {
					return c.RemoteRename(ctx, name, fields[2])
				}
			case "set-url":
				preview = fmt.Sprintf("Change URL for remote %s to %s?", name, git.RedactURL(fields[2]))
				fallback = "Remote URL updated · " + name
				action = func(ctx context.Context, c git.Context) (string, error) {
					return c.RemoteSetURL(ctx, name, fields[2])
				}
			default:
				action = func(ctx context.Context, c git.Context) (string, error) {
					return c.RemoteRemove(ctx, name)
				}
			}
			return m.gitPreviewConfirm("Change remote · "+name, nil,
				func(context.Context, git.Context) (string, error) { return preview, nil },
				fallback, action)
		default:
			return usage("Usage: /git remote [add|remove|rename|set-url] …")
		}
	case "tag":
		if tail == "" {
			return m.gitInfoCmd("Tags", func(ctx context.Context, c git.Context) (string, error) { return c.TagList(ctx) })
		}
		fields := strings.Fields(tail)
		switch fields[0] {
		case "create":
			if len(fields) < 2 || len(fields) > 3 {
				return usage("Usage: /git tag create <name> [commit]")
			}
			name, commit := fields[1], ""
			if len(fields) == 3 {
				commit = fields[2]
			}
			return m.gitRepoAction("Tag created · "+name, func(ctx context.Context, c git.Context) (string, error) {
				return c.TagCreate(ctx, name, commit)
			})
		case "delete":
			if len(fields) != 2 {
				return usage("Usage: /git tag delete <name>")
			}
			name := fields[1]
			return m.gitPreviewConfirm("Delete tag · "+name, nil,
				func(context.Context, git.Context) (string, error) {
					return fmt.Sprintf("Delete tag %s? This does not delete any commits.", name), nil
				},
				"Tag deleted · "+name,
				func(ctx context.Context, c git.Context) (string, error) { return c.TagDelete(ctx, name) })
		default:
			return usage("Usage: /git tag [create|delete] …")
		}
	case "stash":
		if tail == "" {
			return m.gitRepoAction("Stashed changes", func(ctx context.Context, c git.Context) (string, error) { return c.Stash(ctx) })
		}
		fields := strings.Fields(tail)
		if len(fields) > 2 {
			return usage("Usage: /git stash [list|apply|pop|drop] [stash@{n}]")
		}
		ref := ""
		if len(fields) == 2 {
			ref = fields[1]
		}
		switch fields[0] {
		case "list":
			if ref != "" {
				return usage("Usage: /git stash list")
			}
			return m.gitInfoCmd("Stashes", func(ctx context.Context, c git.Context) (string, error) { return c.StashList(ctx) })
		case "apply":
			return m.gitRepoAction("Stash applied", func(ctx context.Context, c git.Context) (string, error) { return c.StashApply(ctx, ref) })
		case "pop":
			return m.gitRepoAction("Stash popped", func(ctx context.Context, c git.Context) (string, error) { return c.StashPop(ctx, ref) })
		case "drop":
			return m.gitPreviewConfirm("Drop stash", nil,
				func(ctx context.Context, c git.Context) (string, error) {
					list, _ := c.StashList(ctx)
					return fmt.Sprintf("Drop stash %s?\n%s", firstNonEmpty(ref, "stash@{0}"), list), nil
				},
				"Stash dropped",
				func(ctx context.Context, c git.Context) (string, error) { return c.StashDrop(ctx, ref) })
		default:
			return usage("Usage: /git stash [list|apply|pop|drop] [stash@{n}]")
		}
	case "add":
		if tail == "" {
			return usage("Usage: /git add <path> | /git add all")
		}
		if tail == "all" {
			return m.gitRepoAction("Staged all changes", func(ctx context.Context, c git.Context) (string, error) {
				return c.Add(ctx, "", true)
			})
		}
		return m.gitRepoAction("Staged · "+tail, func(ctx context.Context, c git.Context) (string, error) {
			return c.Add(ctx, tail, false)
		})
	case "reset":
		if tail == "" {
			return usage("Usage: /git reset <path> | /git reset all")
		}
		if tail == "all" {
			return m.gitRepoAction("Unstaged all changes", func(ctx context.Context, c git.Context) (string, error) {
				return c.Reset(ctx, "", true)
			})
		}
		return m.gitRepoAction("Unstaged · "+tail, func(ctx context.Context, c git.Context) (string, error) {
			return c.Reset(ctx, tail, false)
		})
	case "commit":
		if tail == "" {
			m.show("gitCommit", "Commit · message", nil)
			m.dialog.field.Placeholder = "Describe this change…"
			m.dialog.hint = "Enter commit   Esc cancel"
			m.dialog.run = func(value string) tea.Cmd { return m.gitCommit(value) }
			return nil
		}
		return m.gitCommit(tail)
	case "amend":
		return m.gitPreviewConfirm("Amend latest commit",
			func(ctx context.Context, c git.Context) bool { return c.IsPublished(ctx) },
			func(ctx context.Context, c git.Context) (string, error) {
				preview, err := c.LatestCommitPreview(ctx)
				if err != nil {
					return "", err
				}
				note := "Amending rewrites the latest commit."
				if c.IsPublished(ctx) {
					note += " HEAD is already on its upstream; this rewrites published history."
				}
				if strings.TrimSpace(tail) != "" {
					note += fmt.Sprintf("\nNew message: %s", tail)
				} else {
					note += "\nExisting commit message will be kept (--no-edit)."
				}
				return note + "\n\n" + preview, nil
			},
			"Amended latest commit",
			func(ctx context.Context, c git.Context) (string, error) {
				return c.Commit(ctx, tail, true)
			})
	case "restore":
		if tail == "" {
			return usage("Usage: /git restore <path> | /git restore staged <path>")
		}
		if strings.HasPrefix(tail, "staged ") {
			path := strings.TrimSpace(strings.TrimPrefix(tail, "staged "))
			if path == "" {
				return usage("Usage: /git restore staged <path>")
			}
			return m.gitRepoAction("Restored staged · "+path, func(ctx context.Context, c git.Context) (string, error) {
				return c.Restore(ctx, path, true)
			})
		}
		path := tail
		return m.gitPreviewConfirm("Discard changes · "+path,
			func(context.Context, git.Context) bool { return true },
			func(ctx context.Context, c git.Context) (string, error) {
				stat, err := c.DiffStat(ctx, path)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("Discard uncommitted working-tree changes to %s?\nThis cannot be undone.\n\n%s", path, stat), nil
			},
			"Restored · "+path,
			func(ctx context.Context, c git.Context) (string, error) { return c.Restore(ctx, path, false) })
	case "count":
		if tail != "" {
			return usage("Usage: /git count")
		}
		return m.gitInfoCmd("Count", func(ctx context.Context, c git.Context) (string, error) { return c.Count(ctx) })
	case "root":
		if tail != "" {
			return usage("Usage: /git root")
		}
		return m.gitInfoCmd("Root", func(ctx context.Context, c git.Context) (string, error) {
			return c.RootDisplay(), nil
		})
	case "contributors":
		if tail != "" {
			return usage("Usage: /git contributors")
		}
		return m.gitInfoCmd("Contributors", func(ctx context.Context, c git.Context) (string, error) {
			return c.Contributors(ctx)
		})
	case "blame":
		if tail == "" {
			return usage("Usage: /git blame <file>")
		}
		return m.gitInfoCmd("Blame", func(ctx context.Context, c git.Context) (string, error) {
			return c.Blame(ctx, tail)
		})
	default:
		return usage("Unknown Git command · /git help")
	}
}

func gitCompletion(text string) (argument string, opts []choice, query string) {
	if !strings.Contains(text, " ") {
		return "/git ", []choice{
			{"status", "status · animated repository dashboard"},
			{"init", "init · initialize a repository"},
			{"log", "log · recent commits"},
			{"show", "show <commit> · inspect a commit"},
			{"diff", "diff [staged] · working tree differences"},
			{"branch", "branch · list or manage branches"},
			{"switch", "switch [create] <name> · switch branches"},
			{"merge", "merge <branch> · merge a branch"},
			{"rebase", "rebase <branch> · rebase onto a branch"},
			{"cherry-pick", "cherry-pick <commit> · apply a commit"},
			{"revert", "revert <commit> · revert a commit"},
			{"remote", "remote · list or manage remotes"},
			{"fetch", "fetch · fetch remotes"},
			{"pull", "pull · pull remote changes"},
			{"push", "push · push changes"},
			{"tag", "tag · list or manage tags"},
			{"stash", "stash [list|apply|pop|drop]"},
			{"add", "add <path|all> · stage changes"},
			{"reset", "reset <path|all> · unstage changes"},
			{"commit", "commit [message] · create a commit"},
			{"amend", "amend [message] · amend latest commit"},
			{"restore", "restore [staged] <path> · restore a path"},
			{"count", "count · reachable commit counts"},
			{"root", "root · resolved repository root"},
			{"contributors", "contributors · contributor statistics"},
			{"blame", "blame <file> · file attribution"},
		}, text
	}
	head, tail, _ := strings.Cut(text, " ")
	if strings.Contains(tail, " ") {
		return "", nil, ""
	}
	switch head {
	case "branch":
		opts = []choice{{"create", "create <name> · create a branch"}, {"delete", "delete <name> · delete a branch"}}
	case "switch":
		opts = []choice{{"create", "create <name> · create and switch"}}
	case "remote":
		opts = []choice{{"add", "add <name> <url>"}, {"remove", "remove <name>"}, {"rename", "rename <old> <new>"}, {"set-url", "set-url <name> <url>"}}
	case "tag":
		opts = []choice{{"create", "create <name> [commit]"}, {"delete", "delete <name>"}}
	case "stash":
		opts = []choice{{"list", "list · list stashes"}, {"apply", "apply [stash] · apply stash"}, {"pop", "pop [stash] · apply and remove"}, {"drop", "drop [stash] · remove stash"}}
	case "diff":
		opts = []choice{{"staged", "staged · staged differences"}}
	case "restore":
		opts = []choice{{"staged", "staged <path> · restore index entry to HEAD"}}
	default:
		return "", nil, ""
	}
	return "/git " + head + " ", opts, tail
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
