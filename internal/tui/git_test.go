package tui

import (
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/session"
)

func tuiGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func tuiWrite(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTUIRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	tuiGit(t, dir, "init", "-q", "-b", "main")
	tuiGit(t, dir, "config", "user.name", "TUI Tester")
	tuiGit(t, dir, "config", "user.email", "tui@example.com")
	tuiGit(t, dir, "config", "commit.gpgsign", "false")
	tuiWrite(t, dir, "README.md", "initial\n")
	tuiGit(t, dir, "add", "README.md")
	tuiGit(t, dir, "commit", "-q", "-m", "initial commit")
	return dir
}

func gitTestModel(t *testing.T) (*Model, chan session.Request) {
	t.Helper()
	m, out := model(t)
	m.cfg.Config().Animations = "off"
	return m, out
}

func tuiSnapshot(id, cwd, agent string) session.Snapshot {
	return session.Snapshot{
		Active: id,
		Sessions: []session.Session{{
			ID: id, AgentID: agent, Title: "session-" + id, CWD: cwd, Status: "running", PID: 1,
		}},
		Lines: []string{"underlying terminal"},
	}
}

func setTUISnapshot(m *Model, snap session.Snapshot) {
	m.Update(snap)
}

func loadGitDashboard(t *testing.T, m *Model) *gitDashboard {
	t.Helper()
	cmd := m.command("git", "status")
	if cmd == nil || m.git == nil {
		t.Fatalf("dashboard did not open, notice=%q", m.notice)
	}
	msg := cmd()
	if msg == nil {
		t.Fatal("inspection command returned nil")
	}
	m.Update(msg)
	if m.git == nil {
		t.Fatal("dashboard closed while loading")
	}
	if m.git.snap == nil || m.git.err != nil {
		t.Fatalf("inspection failed: err=%v", m.git.err)
	}
	return m.git
}

func execGitMsg(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected command")
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			if c == nil {
				continue
			}
			if m := c(); m != nil {
				return m
			}
		}
		t.Fatal("empty batch")
	}
	if msg == nil {
		t.Fatal("command returned nil message")
	}
	return msg
}

func TestGitSessionContextIsolationAndNoFocusedSession(t *testing.T) {
	m, _ := gitTestModel(t)
	repoA, repoB := newTUIRepo(t), newTUIRepo(t)
	tuiWrite(t, repoA, "a.txt", "a")
	tuiWrite(t, repoB, "b.txt", "b")

	m.Update(session.Snapshot{Active: "", Sessions: nil})
	for _, arg := range []string{"status", "log", "root", "init", "add all", "commit msg"} {
		m.notice = ""
		if cmd := m.command("git", arg); cmd != nil {
			t.Fatalf("/git %s returned a command without a focused session", arg)
		}
		if m.git != nil {
			t.Fatalf("/git %s opened a dashboard without a focused session", arg)
		}
		if !strings.Contains(m.notice, "No focused session") {
			t.Fatalf("/git %s notice = %q", arg, m.notice)
		}
	}

	m.Update(session.Snapshot{
		Active: "A",
		Sessions: []session.Session{
			{ID: "A", AgentID: "codex-rpc", Title: "A", CWD: repoA, Status: "running", PID: 1},
			{ID: "B", AgentID: "codex-rpc", Title: "B", CWD: repoB, Status: "running", PID: 1},
		},
	})
	root := execGitMsg(t, m.command("git", "root"))
	m.Update(root)
	if m.dialog == nil || m.dialog.review != repoA {
		t.Fatalf("root dialog for A = %#v", m.dialog)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	// Switch active session; the next Git command must resolve B.
	m.Update(session.Snapshot{
		Active: "B",
		Sessions: []session.Session{
			{ID: "A", AgentID: "codex-rpc", Title: "A", CWD: repoA, Status: "running", PID: 1},
			{ID: "B", AgentID: "codex-rpc", Title: "B", CWD: repoB, Status: "running", PID: 1},
		},
	})
	root = execGitMsg(t, m.command("git", "root"))
	m.Update(root)
	if m.dialog == nil || m.dialog.review != repoB {
		t.Fatalf("root dialog for B = %#v", m.dialog)
	}
	if strings.Contains(m.dialog.review, repoA) {
		t.Fatal("previous session repository leaked into new session")
	}
}

func TestGitNestedPTYAndInvalidDirectory(t *testing.T) {
	m, out := gitTestModel(t)
	repo := newTUIRepo(t)
	m.Update(tuiSnapshot("pty", repo, "freebuff"))
	if !m.native() || !m.direct() {
		t.Fatal("expected native PTY session")
	}
	d := loadGitDashboard(t, m)
	if d.dir != repo || d.snap.Root != repo || d.snap.Context.SessionID != "pty" {
		t.Fatalf("nested PTY context mismatch: dir=%q snap=%+v", d.dir, d.snap.Context)
	}
	if m.direct() {
		t.Fatal("direct mode still active while dashboard is open")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.git != nil {
		t.Fatal("dashboard did not close")
	}
	// No PTY key or interrupt requests were sent while the dashboard was open.
	for len(out) > 0 {
		req := <-out
		if req.Op == "key" || req.Op == "interrupt" || req.Op == "paste" {
			t.Fatalf("dashboard leaked input to PTY: %+v", req)
		}
	}

	invalid := filepath.Join(t.TempDir(), "missing-dir")
	m.Update(tuiSnapshot("bad", invalid, "codex-rpc"))
	cmd := m.command("git", "status")
	if cmd == nil || m.git == nil {
		t.Fatal("status should open dashboard even for an invalid working directory")
	}
	msg := cmd()
	m.Update(msg)
	if m.git == nil || m.git.err == nil {
		t.Fatal("expected dashboard inspection error for invalid directory")
	}
	if !strings.Contains(frame(t, m), "Git inspection failed") {
		t.Fatal("dashboard did not show inspection failure")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m.notice = ""
	root := m.command("git", "root")
	if root == nil {
		t.Fatal("expected async root command")
	}
	m.Update(root())
	if m.notice == "" || strings.Contains(m.notice, "No focused session") {
		t.Fatalf("invalid dir should report directory error, got %q", m.notice)
	}
}

func TestGitDashboardFocusLifecycleAndResize(t *testing.T) {
	m, out := gitTestModel(t)
	repo := newTUIRepo(t)
	m.Update(tuiSnapshot("pty", repo, "freebuff"))
	m.editor.SetValue("draft text")
	m.scroll = 7
	m.sel.valid = true
	// Preserve a previously open dialog and restore it on close.
	m.show("inspect", "previous focus", nil)
	m.dialog.review = "keep me"
	prevDialog := m.dialog
	drain := func() {
		for len(out) > 0 {
			<-out
		}
	}
	drain()

	cmd := m.command("git", "status")
	if cmd == nil || m.git == nil {
		t.Fatal("failed to open dashboard")
	}
	if m.git.returnDialog != prevDialog || m.dialog != nil {
		t.Fatal("previous dialog focus was not preserved")
	}
	m.Update(cmd())
	if m.git == nil || m.git.snap == nil {
		t.Fatal("dashboard inspection failed")
	}
	if !m.git.polling || m.git.pendingPoll || m.git.pollStarts != 1 {
		t.Fatalf("polling lifecycle not started once: polling=%v pending=%v starts=%d", m.git.polling, m.git.pendingPoll, m.git.pollStarts)
	}
	d := m.git
	// Repeated updates must not create duplicate polling timers.
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
	if d.pollStarts != 1 || !d.polling {
		t.Fatalf("duplicate poll scheduled: starts=%d polling=%v", d.pollStarts, d.polling)
	}
	// Keys must stay inside the dashboard.
	beforeScroll := m.scroll
	beforeEditor := m.editor.Value()
	m.Update(tea.KeyPressMsg{Text: "x", Code: 'x'})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.scroll != beforeScroll || m.editor.Value() != beforeEditor {
		t.Fatal("dashboard key leaked to underlying editor or scroll")
	}
	drain()
	// Manual refresh key does not reach the PTY and triggers one inspection.
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'r'})
	if cmd == nil || d.refreshStarts != 2 || !d.inflight {
		t.Fatalf("manual refresh did not start once: starts=%d inflight=%v", d.refreshStarts, d.inflight)
	}
	// A duplicate refresh while in flight must not spawn another inspection.
	_ = m.gitKey(tea.KeyPressMsg{Code: 'r'})
	if d.refreshStarts != 2 || d.reqSeq != 2 || !d.pending {
		t.Fatalf("duplicate refresh was not coalesced: starts=%d seq=%d pending=%v", d.refreshStarts, d.reqSeq, d.pending)
	}
	for len(out) > 0 {
		req := <-out
		if req.Op == "key" || req.Op == "interrupt" || req.Op == "paste" {
			t.Fatalf("key leaked to PTY: %+v", req)
		}
	}

	// Resizing at many terminal dimensions must keep a valid stable frame.
	for _, dim := range [][2]int{{120, 44}, {90, 24}, {55, 15}, {39, 9}, {16, 7}} {
		m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
		got := frame(t, m)
		if dim[0] >= 39 && !strings.Contains(got, "Git") {
			t.Fatalf("dashboard not visible at %v", dim)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 44})
	top := frame(t, m)
	m.gitScroll(1000)
	bottom := frame(t, m)
	got := top + "\n" + bottom
	for _, want := range []string{"Repository overview", "Working tree", "Branches", "Remotes", "Repository state"} {
		if !strings.Contains(got, want) {
			t.Fatalf("dashboard missing %q after scrolling:\n%s", want, got)
		}
	}
	m.Update(tea.KeyPressMsg{Code: 'g'})
	// Close with Escape: no input forwarded and previous state restored.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.git != nil {
		t.Fatal("Escape did not close Git dashboard")
	}
	select {
	case <-d.ctx.Done():
	default:
		t.Fatal("dashboard context was not cancelled on close")
	}
	if d.polling {
		t.Fatal("polling flag remained set after close")
	}
	if m.dialog != prevDialog {
		t.Fatal("previous dialog was not restored")
	}
	if m.editor.Value() != beforeEditor || m.scroll != beforeScroll || !m.sel.valid {
		t.Fatalf("underlying state changed: editor=%q scroll=%d sel=%v", m.editor.Value(), m.scroll, m.sel.valid)
	}
	for len(out) > 0 {
		req := <-out
		if req.Op == "key" || req.Op == "interrupt" || req.Op == "paste" {
			t.Fatalf("Escape leaked to PTY: %+v", req)
		}
	}
	// Stale poll messages must be ignored after close.
	if _, cmd := m.Update(gitPollMsg{dashboard: d}); cmd != nil && m.git != nil {
		t.Fatal("stale poll restarted dashboard")
	}
	if d.pollStarts != 1 {
		t.Fatalf("stale poll scheduled another timer: %d", d.pollStarts)
	}
}

func TestGitDashboardContentAndDashboardCloseViaSessionChange(t *testing.T) {
	m, _ := gitTestModel(t)
	repo := newTUIRepo(t)
	tuiWrite(t, repo, "README.md", "changed\n")
	tuiWrite(t, repo, "new file.txt", "new")
	tuiGit(t, repo, "branch", "feature")
	tuiGit(t, repo, "remote", "add", "origin", "https://user:pass@example.com/repo.git")
	tuiGit(t, repo, "tag", "v1")
	m.Update(tuiSnapshot("A", repo, "codex-rpc"))
	m.Update(tea.WindowSizeMsg{Width: 130, Height: 48})
	d := loadGitDashboard(t, m)
	if d.snap.CommitCount != 1 || d.snap.Branch != "main" || len(d.snap.Branches) != 2 {
		t.Fatalf("unexpected snapshot: %+v", d.snap)
	}
	top := frame(t, m)
	m.gitScroll(1000)
	bottom := frame(t, m)
	got := top + "\n" + bottom
	for _, want := range []string{
		"Repository overview", filepath.Base(repo), "main", "initial commit",
		"Working tree", "Staged", "Unstaged", "Untracked", "new file.txt",
		"Branches", "feature", "Activity", "initial commit",
		"Remotes", "origin", "https://***@example.com/repo.git",
		"Repository state", "Tags", "v1", "Repository initialized",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("dashboard missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "user:pass") {
		t.Fatal("dashboard exposed remote credentials")
	}
	// Manual refresh sees an external mutation.
	m.Update(tea.KeyPressMsg{Code: 'g'})
	tuiWrite(t, repo, "second.txt", "second")
	tuiGit(t, repo, "add", "second.txt")
	tuiGit(t, repo, "commit", "-q", "-m", "second commit")
	refresh := m.gitKey(tea.KeyPressMsg{Code: 'r'})
	if refresh == nil {
		t.Fatal("refresh command missing")
	}
	m.Update(refresh())
	if m.git.snap.CommitCount != 2 || m.git.snap.Latest.Subject != "second commit" {
		t.Fatalf("refresh did not update snapshot: %+v", m.git.snap)
	}

	// Switching focused session must immediately close the dashboard, without
	// carrying the old repository into the new context.
	other := newTUIRepo(t)
	m.Update(session.Snapshot{Active: "B", Sessions: []session.Session{
		{ID: "A", AgentID: "codex-rpc", Title: "A", CWD: repo, Status: "running", PID: 1},
		{ID: "B", AgentID: "codex-rpc", Title: "B", CWD: other, Status: "running", PID: 1},
	}})
	if m.git != nil {
		t.Fatal("dashboard stayed open across session switch")
	}
	d2 := loadGitDashboard(t, m)
	if d2.snap.Root != other {
		t.Fatalf("new session resolved wrong repo: %q", d2.snap.Root)
	}
}

func (d *gitDashboard) cancelInspectForTest() {
	if d.inspectCancel != nil {
		d.inspectCancel()
		d.inspectCancel = nil
	}
}

func TestGitDashboardMouseFocusIsolation(t *testing.T) {
	m, _ := gitTestModel(t)
	repo := newTUIRepo(t)
	m.Update(tuiSnapshot("A", repo, "codex-rpc"))
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	loadGitDashboard(t, m)
	m.sel = selectionState{valid: true, start: anchor{id: 42}, end: anchor{id: 42}}
	m.scroll = 4
	m.git.scroll = 0
	pt := m.layout.chat.Min.Add(image.Pt(2, 2))
	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: pt.X, Y: pt.Y})
	if !m.sel.valid || m.sel.start.id != 42 {
		t.Fatal("dashboard click changed underlying selection")
	}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: pt.X, Y: pt.Y})
	if m.scroll != 4 {
		t.Fatal("dashboard wheel scrolled underlying chat")
	}
	if m.git.scroll == 0 {
		t.Fatal("dashboard wheel did not scroll dashboard")
	}
}

func TestGitInitNeutralNotificationAndFailure(t *testing.T) {
	m, _ := gitTestModel(t)
	dir := t.TempDir()
	m.Update(tuiSnapshot("A", dir, "codex-rpc"))
	cmd := m.command("git", "init")
	if cmd == nil {
		t.Fatal("init command missing")
	}
	m.Update(cmd())
	if !strings.Contains(m.notice, "initialized") || !strings.Contains(m.notice, dir) {
		t.Fatalf("unexpected init notice: %q", m.notice)
	}
	if m.neutralNotice == "" || m.neutralNotice != m.notice {
		t.Fatalf("init success notice is not neutral: notice=%q neutral=%q", m.notice, m.neutralNotice)
	}
	if !strings.Contains(frame(t, m), "initialized") {
		t.Fatal("init notice not visible in frame")
	}
	// Second /git init reports already initialized with the same neutral tone.
	cmd = m.command("git", "init")
	if cmd == nil {
		t.Fatal("second init command missing")
	}
	m.Update(cmd())
	if !strings.Contains(m.notice, "already initialized") || m.neutralNotice != m.notice {
		t.Fatalf("second init notice: notice=%q neutral=%q", m.notice, m.neutralNotice)
	}
	// Failure uses normal error notice, not neutral.
	missing := filepath.Join(t.TempDir(), "nope")
	m.Update(tuiSnapshot("bad", missing, "codex-rpc"))
	cmd = m.command("git", "init")
	if cmd == nil {
		t.Fatal("failing init command missing")
	}
	m.Update(cmd())
	if m.notice == "" || strings.Contains(m.notice, "initialized") || m.neutralNotice != "" {
		t.Fatalf("init failure notice wrong: notice=%q neutral=%q", m.notice, m.neutralNotice)
	}
}

func TestGitMutationRefreshAndDestructiveConfirmations(t *testing.T) {
	m, _ := gitTestModel(t)
	repo := newTUIRepo(t)
	m.Update(tuiSnapshot("A", repo, "codex-rpc"))
	loadGitDashboard(t, m)

	// Add mutation while dashboard is open requests a dashboard refresh.
	tuiWrite(t, repo, "staged.txt", "new")
	msg := execGitMsg(t, m.command("git", "add all"))
	_, refresh := m.Update(msg)
	if !m.git.inflight {
		t.Fatal("successful mutation did not start dashboard refresh")
	}
	if m.notice != "Staged all changes" {
		t.Fatalf("unexpected mutation notice: %q", m.notice)
	}
	if refresh == nil {
		t.Fatal("refresh missing after mutation")
	}
	m.Update(refresh())
	if m.git.snap.Status.Staged != 1 {
		t.Fatalf("dashboard did not refresh after add: %+v", m.git.snap.Status)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	// Restore is destructive and high-risk: first confirmation, Esc cancels.
	tuiWrite(t, repo, "README.md", "dirty\n")
	cmd := m.command("git", "restore README.md")
	if cmd == nil {
		t.Fatal("restore preview missing")
	}
	m.Update(cmd())
	if m.dialog == nil || m.dialog.name != "gitConfirm" {
		t.Fatal("restore did not open confirmation")
	}
	if !strings.Contains(m.dialog.review, "Discard") || !strings.Contains(m.dialog.review, "README.md") {
		t.Fatalf("restore preview lacks detail: %q", m.dialog.review)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	data, _ := os.ReadFile(filepath.Join(repo, "README.md"))
	if string(data) != "dirty\n" {
		t.Fatal("cancelled restore modified file")
	}
	cmd = m.command("git", "restore README.md")
	m.Update(cmd())
	// First Enter only advances to additional confirmation.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.dialog == nil || !strings.Contains(m.dialog.review, "Additional confirmation") {
		t.Fatalf("high-risk restore lacked second confirmation: %#v", m.dialog)
	}
	data, _ = os.ReadFile(filepath.Join(repo, "README.md"))
	if string(data) != "dirty\n" {
		t.Fatal("restore ran before second confirmation")
	}
	_, action := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if action == nil {
		t.Fatal("second confirmation did not return action command")
	}
	m.Update(execGitMsg(t, action))
	data, _ = os.ReadFile(filepath.Join(repo, "README.md"))
	if string(data) != "initial\n" {
		t.Fatalf("restore did not restore file: %q", data)
	}
	if m.notice == "" {
		t.Fatal("restore success notice missing")
	}

	// Amend opens a preview confirmation; cancel leaves history unchanged.
	before := tuiGit(t, repo, "rev-list", "--count", "HEAD")
	cmd = m.command("git", "amend")
	m.Update(execGitMsg(t, cmd))
	if m.dialog == nil || m.dialog.name != "gitConfirm" || !strings.Contains(m.dialog.review, "initial commit") {
		t.Fatalf("amend confirmation missing preview: %#v", m.dialog)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if got := tuiGit(t, repo, "rev-list", "--count", "HEAD"); got != before {
		t.Fatal("cancelled amend changed history")
	}

	// Branch deletion warns about unmerged work and leaves branch intact on cancel.
	tuiGit(t, repo, "branch", "unmerged")
	tuiGit(t, repo, "checkout", "-q", "unmerged")
	tuiWrite(t, repo, "unmerged.txt", "unmerged")
	tuiGit(t, repo, "add", "unmerged.txt")
	tuiGit(t, repo, "commit", "-q", "-m", "unmerged work")
	tuiGit(t, repo, "checkout", "-q", "main")
	cmd = m.command("git", "branch delete unmerged")
	m.Update(execGitMsg(t, cmd))
	if m.dialog == nil || !strings.Contains(m.dialog.review, "unmerged") {
		t.Fatalf("branch delete did not warn: %#v", m.dialog)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if branches := tuiGit(t, repo, "branch", "--format=%(refname:short)"); !strings.Contains(branches, "unmerged") {
		t.Fatal("cancelled branch delete removed branch")
	}
}

func TestGitInfoCommandsValidationAndCompletion(t *testing.T) {
	m, _ := gitTestModel(t)
	repo := newTUIRepo(t)
	m.Update(tuiSnapshot("A", repo, "codex-rpc"))

	logMsg := execGitMsg(t, m.command("git", "log"))
	m.Update(logMsg)
	if m.dialog == nil || m.dialog.name != "inspect" || !strings.Contains(m.dialog.review, "initial commit") {
		t.Fatalf("log dialog = %#v", m.dialog)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	for _, arg := range []string{"branch create", "branch delete", "switch", "merge", "remote add onlyone", "tag create", "add", "reset", "restore", "show", "blame"} {
		m.notice = ""
		if cmd := m.command("git", arg); cmd != nil {
			t.Fatalf("/git %s should fail validation without command", arg)
		}
		if !strings.Contains(m.notice, "Usage") {
			t.Fatalf("/git %s notice = %q", arg, m.notice)
		}
	}
	m.notice = ""
	_ = m.command("git", "status extra")
	if !strings.Contains(m.notice, "Usage") {
		t.Fatalf("status with argument notice = %q", m.notice)
	}
	m.notice = ""
	_ = m.command("git", "unknown")
	if !strings.Contains(m.notice, "Unknown Git command") {
		t.Fatalf("unknown notice = %q", m.notice)
	}
	_ = m.command("git", "help")
	if m.dialog == nil || !strings.Contains(m.dialog.review, "/git status") || !strings.Contains(m.dialog.review, "15s") {
		t.Fatalf("help dialog missing usage: %#v", m.dialog)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	// Completion menu for /git arguments.
	m.editor.Reset()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	typeText(m, "/git stat")
	if m.menu == nil || m.argument != "/git " {
		t.Fatalf("git command completion missing: menu=%v argument=%q", m.menu, m.argument)
	}
	if !strings.Contains(fmt.Sprint(m.menu.SelectedItem()), "status") {
		t.Fatalf("completion did not suggest status: %v", m.menu.SelectedItem())
	}
	m.editor.Reset()
	typeText(m, "/git branch ")
	if m.menu == nil || m.argument != "/git branch " {
		t.Fatalf("git branch completion missing: menu=%v argument=%q", m.menu, m.argument)
	}
}

func TestGitNoBackgroundPollWhenClosedAndNoSession(t *testing.T) {
	m, _ := gitTestModel(t)
	// Normal session without dashboard open must not create Git state.
	repo := newTUIRepo(t)
	m.Update(tuiSnapshot("A", repo, "codex-rpc"))
	if m.git != nil {
		t.Fatal("git dashboard created without opening")
	}
	if _, cmd := m.Update(tea.WindowSizeMsg{Width: 90, Height: 24}); cmd != nil {
		// Color polling may schedule unrelated commands; ensure no git dashboard exists.
		if m.git != nil {
			t.Fatal("git dashboard appeared without command")
		}
	}
	// Open then close, ensuring old context is canceled and polling flag cleared.
	cmd := m.command("git", "status")
	msg := cmd()
	m.Update(msg)
	d := m.git
	if d == nil || !d.polling {
		t.Fatal("polling not active while open")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	select {
	case <-d.ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("poll context not canceled immediately")
	}
	if d.polling {
		t.Fatal("polling flag remained true after close")
	}
	if _, cmd := m.Update(gitPollMsg{dashboard: d}); cmd != nil && m.git != nil {
		t.Fatal("stale poll recreated dashboard")
	}
}
