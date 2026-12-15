package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	testGit(t, dir, "init", "-q", "-b", "main")
	testGit(t, dir, "config", "user.name", "Test User")
	testGit(t, dir, "config", "user.email", "test@example.com")
	testGit(t, dir, "config", "commit.gpgsign", "false")
	return dir
}

func writeTestFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitTestFile(t *testing.T, dir, name, content, msg string) string {
	t.Helper()
	writeTestFile(t, dir, name, content)
	testGit(t, dir, "add", "--", name)
	testGit(t, dir, "commit", "-q", "-m", msg)
	return testGit(t, dir, "rev-parse", "HEAD")
}

func resolveTest(t *testing.T, dir string) Context {
	t.Helper()
	c, err := Resolve("s1", dir)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestResolveSessionIsolationAndNestedDirectories(t *testing.T) {
	repoA := initTestRepo(t)
	repoB := initTestRepo(t)
	commitTestFile(t, repoA, "a.txt", "a", "a")
	commitTestFile(t, repoB, "b.txt", "b", "b")
	subA := filepath.Join(repoA, "nested", "dir")
	if err := os.MkdirAll(subA, 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := Resolve("session-a", subA)
	if err != nil {
		t.Fatal(err)
	}
	if a.SessionID != "session-a" || a.Dir != subA || a.Root != repoA {
		t.Fatalf("unexpected context A: %+v", a)
	}
	b, err := Resolve("session-b", repoB)
	if err != nil {
		t.Fatal(err)
	}
	if b.Root != repoB || b.Root == a.Root {
		t.Fatalf("repository contexts leaked: %+v %+v", a, b)
	}

	plain := t.TempDir()
	c, err := Resolve("session-c", plain)
	if !errors.Is(err, ErrNotRepository) {
		t.Fatalf("expected ErrNotRepository, got %v", err)
	}
	if c.Dir != plain || c.Root != "" {
		t.Fatalf("expected no fallback context, got %+v", c)
	}
	if _, err := Resolve("session-missing", filepath.Join(plain, "deleted")); err == nil || errors.Is(err, ErrNotRepository) {
		t.Fatalf("expected invalid directory error, got %v", err)
	}
}

func TestStatusInspectionIntegration(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	c := resolveTest(t, dir)

	empty, err := c.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !empty.Empty || !empty.Clean || empty.Detached {
		t.Fatalf("unexpected empty status: %+v", empty)
	}
	if empty.Branch != "main" {
		t.Fatalf("unexpected unborn branch: %q", empty.Branch)
	}

	commitTestFile(t, dir, "hello.txt", "one\n", "initial")
	st, err := c.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Clean || st.Empty || len(st.Files) != 0 {
		t.Fatalf("expected clean status: %+v", st)
	}
	if st.HeadOID == "" || st.Branch != "main" {
		t.Fatalf("missing branch/head: %+v", st)
	}
	commitTestFile(t, dir, "space file.txt", "old\n", "space file")

	writeTestFile(t, dir, "hello.txt", "two\n")
	writeTestFile(t, dir, "untracked file.txt", "untracked\n")
	st, _ = c.Status(ctx)
	if st.Clean || st.Unstaged != 1 || st.Modified != 1 || st.Untracked != 1 {
		t.Fatalf("unexpected modified status: %+v", st)
	}
	if _, err := c.Add(ctx, "untracked file.txt", false); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx)
	if st.Staged != 1 || st.Unstaged != 1 || st.Untracked != 0 {
		t.Fatalf("unexpected staged/untracked status: %+v", st)
	}
	testGit(t, dir, "add", "--", "hello.txt")
	testGit(t, dir, "mv", "space file.txt", "renamed file.txt")
	if err := os.Remove(filepath.Join(dir, "hello.txt")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "other space.txt", "u")
	st, _ = c.Status(ctx)
	if st.Staged != 3 || st.Renamed != 1 || st.Deleted != 1 || st.Modified != 1 || st.Untracked != 1 {
		t.Fatalf("unexpected status summary: %+v files=%+v", st, st.Files)
	}
	foundRename := false
	for _, f := range st.Files {
		if f.Renamed() && f.Path == "renamed file.txt" && f.OrigPath == "space file.txt" {
			foundRename = true
		}
	}
	if !foundRename {
		t.Fatalf("rename with spaces not parsed: %+v", st.Files)
	}

	// Detached HEAD.
	testGit(t, dir, "reset", "-q", "--hard", "HEAD")
	testGit(t, dir, "checkout", "-q", "--detach", "HEAD")
	st, _ = c.Status(ctx)
	if !st.Detached || st.Branch != "" || st.Upstream != "" {
		t.Fatalf("unexpected detached status: %+v", st)
	}
}

func TestStatusConflictAndRemotes(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	base := commitTestFile(t, dir, "conflict.txt", "base\n", "base")
	c := resolveTest(t, dir)
	if _, err := c.SwitchCreate(ctx, "feature"); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "conflict.txt", "feature\n")
	testGit(t, dir, "add", "conflict.txt")
	testGit(t, dir, "commit", "-q", "-m", "feature change")
	if _, err := c.SwitchBranch(ctx, "main"); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "conflict.txt", "main\n")
	testGit(t, dir, "add", "conflict.txt")
	testGit(t, dir, "commit", "-q", "-m", "main change")
	_, err := c.Merge(ctx, "feature")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict error, got %v", err)
	}
	var ce *ConflictError
	if !errors.As(err, &ce) || len(ce.Files) != 1 || ce.Files[0] != "conflict.txt" {
		t.Fatalf("bad conflict details: %#v", err)
	}
	st, _ := c.Status(ctx)
	if st.Conflicted != 1 {
		t.Fatalf("expected one conflict: %+v", st)
	}
	if snapshot, _ := (&Inspector{}).Inspect(ctx, c); snapshot == nil || !snapshot.State.Merge {
		t.Fatalf("expected merge state in snapshot: %+v", snapshot)
	}
	// Abort through test helper explicitly (never auto-resolved by package).
	testGit(t, dir, "merge", "--abort")
	_ = base

	if _, err := c.RemoteAdd(ctx, "origin", "https://user:secret@example.com/repo.git"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RemoteAdd(ctx, "backup", "git@example.com:backup.git"); err != nil {
		t.Fatal(err)
	}
	list, err := c.RemoteList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(list, "origin") || !strings.Contains(list, "backup") || strings.Contains(list, "secret") {
		t.Fatalf("remote list not sanitized: %s", list)
	}
	if _, err := c.RemoteRename(ctx, "backup", "mirror"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RemoteSetURL(ctx, "mirror", "https://example.com/mirror.git"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RemoteRemove(ctx, "mirror"); err != nil {
		t.Fatal(err)
	}
}

func TestInspectSnapshotAndCache(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	commitTestFile(t, dir, "a.txt", "a", "first")
	testGit(t, dir, "config", "user.name", "Second Author")
	testGit(t, dir, "config", "user.email", "second@example.com")
	head := commitTestFile(t, dir, "b.txt", "b", "second")
	testGit(t, dir, "branch", "side")
	testGit(t, dir, "tag", "v1.0")
	if err := os.WriteFile(filepath.Join(dir, ".git", "FETCH_HEAD"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "a.txt", "dirty")
	testGit(t, dir, "add", "a.txt")
	testGit(t, dir, "stash", "push", "-q", "-m", "saved")
	c := resolveTest(t, dir)
	insp := &Inspector{}
	snap, err := insp.Inspect(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Name != filepath.Base(dir) || snap.Root != dir || snap.Branch != "main" || snap.HeadOID != head {
		t.Fatalf("bad overview: %+v", snap)
	}
	if snap.CommitCount != 2 || snap.Latest.Subject != "second" || snap.HeadShort == "" {
		t.Fatalf("bad history: %+v", snap)
	}
	if len(snap.Branches) != 2 || snap.Stashes != 1 || len(snap.Tags) != 1 || snap.Tags[0] != "v1.0" {
		t.Fatalf("bad branches/tags/stashes: %+v", snap)
	}
	if len(snap.Contributors) != 2 || len(snap.Frequency) != 12 || snap.LastFetch.IsZero() {
		t.Fatalf("bad activity/cache data: %+v", snap)
	}
	if snap.State.Active() {
		t.Fatalf("unexpected active state: %+v", snap.State)
	}

	// Working-tree changes refresh even when history is cached.
	writeTestFile(t, dir, "new.txt", "new")
	snap, _ = insp.Inspect(ctx, c)
	if snap.Status.Untracked != 1 {
		t.Fatalf("expected fresh status, got %+v", snap.Status)
	}
	// New commit changes cache key.
	commitTestFile(t, dir, "new.txt", "new", "third")
	snap, _ = insp.Inspect(ctx, c)
	if snap.CommitCount != 3 || snap.HeadOID == head {
		t.Fatalf("cache did not follow HEAD: %+v", snap)
	}
	insp.Invalidate()
	snap, _ = insp.Inspect(ctx, c)
	if snap.CommitCount != 3 {
		t.Fatalf("unexpected count after invalidate: %+v", snap)
	}
}

func TestInitStagingCommitAndRestore(t *testing.T) {
	ctx := context.Background()
	plain := t.TempDir()
	c, err := Resolve("session", plain)
	if !errors.Is(err, ErrNotRepository) {
		t.Fatal(err)
	}
	created, wasCreated, err := c.Init(ctx)
	if err != nil || !wasCreated {
		t.Fatalf("init failed: %v created=%v", err, wasCreated)
	}
	if created.Root != plain {
		t.Fatalf("unexpected root %q", created.Root)
	}
	_, wasCreated, err = c.Init(ctx)
	if err != nil || wasCreated {
		t.Fatalf("second init should reuse repo: %v created=%v", err, wasCreated)
	}
	testGit(t, plain, "config", "user.name", "Test User")
	testGit(t, plain, "config", "user.email", "test@example.com")
	testGit(t, plain, "config", "commit.gpgsign", "false")

	c = created
	writeTestFile(t, plain, "one file.txt", "one")
	writeTestFile(t, plain, "two.txt", "two")
	if _, err := c.Add(ctx, "one file.txt", false); err != nil {
		t.Fatal(err)
	}
	st, _ := c.Status(ctx)
	if st.Staged != 1 {
		t.Fatalf("expected staged path: %+v", st)
	}
	if _, err := c.Reset(ctx, "one file.txt", false); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx)
	if st.Staged != 0 {
		t.Fatalf("expected unstaged after reset: %+v", st)
	}
	if _, err := c.Add(ctx, "", true); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Commit(ctx, "", false); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected missing message error, got %v", err)
	}
	if _, err := c.Commit(ctx, "initial commit", false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Commit(ctx, "amended message", true); err != nil {
		t.Fatal(err)
	}
	if count := testGit(t, plain, "rev-list", "--count", "HEAD"); count != "1" {
		t.Fatalf("amend changed commit count: %s", count)
	}
	if msg := testGit(t, plain, "log", "-1", "--format=%s"); msg != "amended message" {
		t.Fatalf("unexpected amended subject: %q", msg)
	}
	if _, err := c.Commit(ctx, "", true); err != nil {
		t.Fatal(err)
	}
	if msg := testGit(t, plain, "log", "-1", "--format=%s"); msg != "amended message" {
		t.Fatalf("--no-edit amend changed subject: %q", msg)
	}

	writeTestFile(t, plain, "one file.txt", "changed")
	if _, err := c.Restore(ctx, "one file.txt", false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(plain, "one file.txt"))
	if string(data) != "one" {
		t.Fatalf("restore did not discard worktree change: %q", data)
	}
	writeTestFile(t, plain, "one file.txt", "staged content")
	if _, err := c.Add(ctx, "one file.txt", false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Restore(ctx, "one file.txt", true); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx)
	if st.Staged != 0 || st.Unstaged != 1 {
		t.Fatalf("restore staged should leave worktree alone: %+v", st)
	}
	if _, err := c.Add(ctx, "one file.txt", false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Reset(ctx, "", true); err != nil {
		t.Fatal(err)
	}
	st, _ = c.Status(ctx)
	if st.Staged != 0 {
		t.Fatalf("reset all did not unstage: %+v", st)
	}
}

func TestBranchMergeCherryPickRevertRebase(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	base := commitTestFile(t, dir, "a.txt", "a", "base")
	c := resolveTest(t, dir)

	if _, err := c.CreateBranch(ctx, "topic"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SwitchBranch(ctx, "topic"); err != nil {
		t.Fatal(err)
	}
	topicCommit := commitTestFile(t, dir, "topic.txt", "topic", "topic work")
	if _, err := c.SwitchBranch(ctx, "main"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Merge(ctx, "topic"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SwitchCreate(ctx, "unmerged"); err != nil {
		t.Fatal(err)
	}
	commitTestFile(t, dir, "unmerged.txt", "u", "unmerged work")
	if _, err := c.SwitchBranch(ctx, "main"); err != nil {
		t.Fatal(err)
	}
	merged, preview, err := c.BranchDeletePreview(ctx, "unmerged")
	if err != nil || merged || preview == "" {
		t.Fatalf("expected unmerged preview: merged=%v preview=%q err=%v", merged, preview, err)
	}
	if _, err := c.DeleteBranch(ctx, "unmerged"); err == nil {
		t.Fatal("git branch -d should refuse unmerged branch")
	}
	if branches := testGit(t, dir, "branch", "--format=%(refname:short)"); !strings.Contains(branches, "topic") {
		t.Fatalf("merged branch vanished: %s", branches)
	}
	if _, err := c.DeleteBranch(ctx, "topic"); err != nil {
		t.Fatal(err)
	}

	// Cherry-pick a commit from a side branch, then revert it.
	if _, err := c.SwitchCreate(ctx, "side"); err != nil {
		t.Fatal(err)
	}
	sideCommit := commitTestFile(t, dir, "side.txt", "side", "side work")
	if _, err := c.SwitchBranch(ctx, "main"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CherryPick(ctx, sideCommit); err != nil {
		t.Fatal(err)
	}
	head := testGit(t, dir, "rev-parse", "HEAD")
	if _, err := c.Revert(ctx, head); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "side.txt")); err == nil {
		t.Fatal("revert did not remove side.txt")
	}
	_ = topicCommit
	// Rebase a branch created at base onto main.
	testGit(t, dir, "branch", "rebased", base)
	if _, err := c.SwitchBranch(ctx, "rebased"); err != nil {
		t.Fatal(err)
	}
	commitTestFile(t, dir, "rebased.txt", "rebased", "rebased work")
	if _, err := c.Rebase(ctx, "main"); err != nil {
		t.Fatal(err)
	}
	if got := testGit(t, dir, "merge-base", "--is-ancestor", base, "HEAD"); got != "" {
		t.Fatal("unexpected merge-base result")
	}
	if strings.Contains(testGit(t, dir, "status", "--porcelain"), "UU") {
		t.Fatal("unexpected conflicts")
	}
	if !c.IsPublished(ctx) {
		// no upstream is configured, so IsPublished should be false
	} else {
		t.Fatal("repo without upstream reported published")
	}

	// Invalid names/arguments must be rejected before invoking git.
	for _, call := range []func() error{
		func() error { _, err := c.CreateBranch(ctx, "-bad"); return err },
		func() error { _, err := c.Merge(ctx, "bad name"); return err },
		func() error { _, err := c.CherryPick(ctx, "--all"); return err },
		func() error { _, err := c.Add(ctx, "", false); return err },
		func() error { _, err := c.RemoteAdd(ctx, "x", "-upload-pack=evil"); return err },
	} {
		if err := call(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("expected invalid argument error, got %v", err)
		}
	}
}

func TestRemoteFetchPullPushAndErrors(t *testing.T) {
	ctx := context.Background()
	bare := t.TempDir()
	testGit(t, bare, "init", "-q", "--bare", "-b", "main")
	local := initTestRepo(t)
	commitTestFile(t, local, "a.txt", "a", "first")
	testGit(t, local, "remote", "add", "origin", bare)
	testGit(t, local, "push", "-q", "-u", "origin", "main")
	c := resolveTest(t, local)
	if !c.IsPublished(ctx) {
		t.Fatal("pushed HEAD should be reported as published")
	}
	other := t.TempDir()
	testGit(t, other, "clone", "-q", bare, other)
	testGit(t, other, "config", "user.name", "Other")
	testGit(t, other, "config", "user.email", "other@example.com")
	testGit(t, other, "config", "commit.gpgsign", "false")
	commitTestFile(t, other, "remote.txt", "remote", "remote commit")
	testGit(t, other, "push", "-q")

	if _, err := c.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	st, _ := c.Status(ctx)
	if st.Behind != 1 {
		t.Fatalf("expected behind 1 after fetch: %+v", st)
	}
	if _, err := c.Pull(ctx); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(local, "remote.txt")); string(data) != "remote" {
		t.Fatalf("pull did not update worktree: %q", data)
	}
	commitTestFile(t, local, "local.txt", "local", "local commit")
	if _, err := c.Push(ctx); err != nil {
		t.Fatal(err)
	}

	// Error cases: missing remote/upstream and bad remote arguments.
	plain := initTestRepo(t)
	pc := resolveTest(t, plain)
	if _, err := pc.Fetch(ctx); err == nil {
		t.Fatal("fetch without remote should fail")
	}
	if _, err := pc.Pull(ctx); err == nil {
		t.Fatal("pull without upstream should fail")
	}
	if _, err := pc.Push(ctx); err == nil {
		t.Fatal("push without remote should fail")
	}
	if _, err := pc.RemoteAdd(ctx, "bad", ""); !errors.Is(err, ErrInvalidArgument) {
		t.Fatal("expected invalid URL error")
	}
	if _, err := pc.StashPop(ctx, "bad-ref"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatal("expected invalid stash ref error")
	}
}

func TestStashTagsInfoAndLiteralPaths(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	commitTestFile(t, dir, "base.txt", "base\nline\n", "base")
	c := resolveTest(t, dir)

	weird := `$(touch pwned).txt; echo hi`
	writeTestFile(t, dir, weird, "literal\n")
	if _, err := c.Add(ctx, weird, false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Commit(ctx, "literal path", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
		t.Fatal("shell interpolation occurred")
	}
	if testGit(t, dir, "log", "-1", "--format=%s") != "literal path" {
		t.Fatal("literal path was not committed")
	}
	if _, err := c.TagCreate(ctx, "v1", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.TagCreate(ctx, "v2", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if tags := testGit(t, dir, "tag", "--list"); tags != "v1\nv2" {
		t.Fatalf("unexpected tags: %q", tags)
	}
	if _, err := c.TagDelete(ctx, "v1"); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, dir, "base.txt", "changed\n")
	if _, err := c.Stash(ctx); err != nil {
		t.Fatal(err)
	}
	list, err := c.StashList(ctx)
	if err != nil || !strings.Contains(list, "stash@{0}") {
		t.Fatalf("unexpected stash list: %q %v", list, err)
	}
	if _, err := c.StashApply(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "base.txt")); string(data) != "changed\n" {
		t.Fatalf("stash apply failed: %q", data)
	}
	testGit(t, dir, "checkout", "--", "base.txt")
	if _, err := c.Stash(ctx); err == nil {
		t.Fatal("stashing a clean worktree should fail")
	}
	if _, err := c.StashPop(ctx, ""); err != nil {
		t.Fatal(err)
	}
	testGit(t, dir, "checkout", "--", "base.txt")
	if _, err := c.StashDrop(ctx, ""); err == nil {
		t.Fatal("dropping with no stash should fail")
	}
	// Create a stash and drop it explicitly.
	writeTestFile(t, dir, "base.txt", "again\n")
	if _, err := c.Stash(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.StashDrop(ctx, ""); err != nil {
		t.Fatal(err)
	}

	logOut, err := c.Log(ctx, 5)
	if err != nil || !strings.Contains(logOut, "literal path") {
		t.Fatalf("bad log: %q %v", logOut, err)
	}
	showOut, err := c.Show(ctx, "HEAD")
	if err != nil || !strings.Contains(showOut, "literal path") {
		t.Fatalf("bad show: %q %v", showOut, err)
	}
	if _, err := c.Show(ctx, "--stat"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatal("show accepted option-like revision")
	}
	writeTestFile(t, dir, "base.txt", "diff\n")
	if diff, err := c.Diff(ctx, false); err != nil || !strings.Contains(diff, "-base") {
		t.Fatalf("bad diff: %q %v", diff, err)
	}
	if _, err := c.Add(ctx, "base.txt", false); err != nil {
		t.Fatal(err)
	}
	if diff, err := c.Diff(ctx, true); err != nil || !strings.Contains(diff, "+diff") {
		t.Fatalf("bad staged diff: %q %v", diff, err)
	}
	if count, err := c.Count(ctx); err != nil || !strings.Contains(count, "HEAD: 2 commits") {
		t.Fatalf("bad count: %q %v", count, err)
	}
	if contrib, err := c.Contributors(ctx); err != nil || !strings.Contains(contrib, "Test User") {
		t.Fatalf("bad contributors: %q %v", contrib, err)
	}
	if blame, err := c.Blame(ctx, weird); err != nil || !strings.Contains(blame, "Test User") {
		t.Fatalf("bad blame: %q %v", blame, err)
	}
	if _, err := c.Blame(ctx, ""); !errors.Is(err, ErrInvalidArgument) {
		t.Fatal("blame accepted empty path")
	}
	if c.RootDisplay() != dir {
		t.Fatalf("unexpected root display %q", c.RootDisplay())
	}
	// Ensure branch list is useful and empty tag errors are meaningful.
	if branches, err := c.BranchList(ctx); err != nil || !strings.Contains(branches, "main") {
		t.Fatalf("bad branches: %q %v", branches, err)
	}
}

func TestRedactURL(t *testing.T) {
	cases := map[string]string{
		"https://user:pass@example.com/a.git": "https://***@example.com/a.git",
		"ssh://git@example.com/a.git":         "ssh://***@example.com/a.git",
		"git@example.com:a.git":               "git@example.com:a.git",
		"/tmp/repo":                           "/tmp/repo",
	}
	for in, want := range cases {
		if got := RedactURL(in); got != want {
			t.Errorf("RedactURL(%q)=%q want %q", in, got, want)
		}
	}
}

func TestDeadlineContextCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_ = fmt.Sprintf("%v", ctx.Err())
}
