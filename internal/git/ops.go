package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// Init initializes a repository at this context's session directory.
func (c Context) Init(ctx context.Context) (Context, bool, error) {
	return Initialize(ctx, c.SessionID, c.Dir)
}

func (c Context) mutate(ctx context.Context, operation string, args ...string) (string, error) {
	out, err := c.Run(ctx, args...)
	if err == nil {
		return out, nil
	}
	if st, serr := c.Status(ctx); serr == nil && st.Conflicted > 0 {
		var files []string
		for _, f := range st.Files {
			if f.Conflicted {
				files = append(files, f.Path)
			}
		}
		return out, &ConflictError{Operation: operation, Files: files, Output: err.Error(), Err: err}
	}
	return out, err
}

// Add stages one path, or all changes when all is true.
func (c Context) Add(ctx context.Context, path string, all bool) (string, error) {
	if all {
		return c.mutate(ctx, "add", "add", "--all")
	}
	p, err := validatePath(path)
	if err != nil {
		return "", err
	}
	return c.mutate(ctx, "add", "add", "--", p)
}

// Reset unstages one path, or all staged changes when all is true.
func (c Context) Reset(ctx context.Context, path string, all bool) (string, error) {
	if all {
		return c.mutate(ctx, "reset", "reset")
	}
	p, err := validatePath(path)
	if err != nil {
		return "", err
	}
	return c.mutate(ctx, "reset", "reset", "--", p)
}

// Commit creates a commit. For amend, an empty message reuses the existing
// commit message with --no-edit. User hooks and signing configuration remain
// untouched.
func (c Context) Commit(ctx context.Context, message string, amend bool) (string, error) {
	if amend {
		args := []string{"commit", "--amend"}
		if strings.TrimSpace(message) != "" {
			args = append(args, "-m", message)
		} else {
			args = append(args, "--no-edit")
		}
		return c.mutate(ctx, "commit", args...)
	}
	if strings.TrimSpace(message) == "" {
		return "", fmt.Errorf("%w: commit message is required", ErrInvalidArgument)
	}
	return c.mutate(ctx, "commit", "commit", "-m", message)
}

// Restore discards working-tree changes to path, or restores the index entry
// to HEAD when staged is true.
func (c Context) Restore(ctx context.Context, path string, staged bool) (string, error) {
	p, err := validatePath(path)
	if err != nil {
		return "", err
	}
	if staged {
		return c.mutate(ctx, "restore", "restore", "--staged", "--source=HEAD", "--", p)
	}
	return c.mutate(ctx, "restore", "restore", "--", p)
}

// CreateBranch creates a branch without switching to it.
func (c Context) CreateBranch(ctx context.Context, name string) (string, error) {
	if err := validateName("branch", name); err != nil {
		return "", err
	}
	return c.mutate(ctx, "branch", "branch", name)
}

// DeleteBranch deletes a local branch with git's safe -d check; unmerged work
// is never force-deleted.
func (c Context) DeleteBranch(ctx context.Context, name string) (string, error) {
	if err := validateName("branch", name); err != nil {
		return "", err
	}
	return c.mutate(ctx, "branch", "branch", "-d", name)
}

// SwitchBranch checks out an existing branch.
func (c Context) SwitchBranch(ctx context.Context, name string) (string, error) {
	if err := validateName("branch", name); err != nil {
		return "", err
	}
	return c.mutate(ctx, "switch", "switch", name)
}

// SwitchCreate creates a branch and switches to it.
func (c Context) SwitchCreate(ctx context.Context, name string) (string, error) {
	if err := validateName("branch", name); err != nil {
		return "", err
	}
	return c.mutate(ctx, "switch", "switch", "-c", name)
}

// Merge merges branch into the current branch without opening an editor and
// without discarding local changes.
func (c Context) Merge(ctx context.Context, branch string) (string, error) {
	if err := validateName("branch", branch); err != nil {
		return "", err
	}
	return c.mutate(ctx, "merge", "merge", "--no-edit", branch)
}

// Rebase rebases the current branch onto another branch without autostashing
// or discarding local changes.
func (c Context) Rebase(ctx context.Context, onto string) (string, error) {
	if err := validateName("branch", onto); err != nil {
		return "", err
	}
	return c.mutate(ctx, "rebase", "rebase", onto)
}

// CherryPick applies a commit onto the current branch without auto-resolving
// conflicts.
func (c Context) CherryPick(ctx context.Context, commit string) (string, error) {
	if err := validateRevision(commit); err != nil {
		return "", err
	}
	return c.mutate(ctx, "cherry-pick", "cherry-pick", commit)
}

// Revert creates a revert commit without opening an editor.
func (c Context) Revert(ctx context.Context, commit string) (string, error) {
	if err := validateRevision(commit); err != nil {
		return "", err
	}
	return c.mutate(ctx, "revert", "revert", "--no-edit", commit)
}

// Fetch downloads remote refs without pruning or modifying the working tree.
func (c Context) Fetch(ctx context.Context) (string, error) {
	remotes, err := c.remotes(ctx)
	if err != nil {
		return "", err
	}
	if len(remotes) == 0 {
		return "", fmt.Errorf("no remotes configured")
	}
	return c.mutate(ctx, "fetch", "fetch")
}

// Pull integrates remote changes with the user's normal configuration.
func (c Context) Pull(ctx context.Context) (string, error) {
	return c.mutate(ctx, "pull", "pull", "--no-edit")
}

// Push pushes without ever forcing or implicitly changing the upstream.
func (c Context) Push(ctx context.Context) (string, error) {
	return c.mutate(ctx, "push", "push")
}

func validateRemoteName(name string) error { return validateName("remote", name) }

// RemoteAdd adds a named remote.
func (c Context) RemoteAdd(ctx context.Context, name, url string) (string, error) {
	if err := validateRemoteName(name); err != nil {
		return "", err
	}
	if err := validateURL(url); err != nil {
		return "", err
	}
	return c.mutate(ctx, "remote", "remote", "add", name, url)
}

// RemoteRemove removes a named remote and its tracking branches.
func (c Context) RemoteRemove(ctx context.Context, name string) (string, error) {
	if err := validateRemoteName(name); err != nil {
		return "", err
	}
	return c.mutate(ctx, "remote", "remote", "remove", name)
}

// RemoteRename renames a remote.
func (c Context) RemoteRename(ctx context.Context, oldName, newName string) (string, error) {
	if err := validateRemoteName(oldName); err != nil {
		return "", err
	}
	if err := validateRemoteName(newName); err != nil {
		return "", err
	}
	return c.mutate(ctx, "remote", "remote", "rename", oldName, newName)
}

// RemoteSetURL changes a remote's URL.
func (c Context) RemoteSetURL(ctx context.Context, name, url string) (string, error) {
	if err := validateRemoteName(name); err != nil {
		return "", err
	}
	if err := validateURL(url); err != nil {
		return "", err
	}
	return c.mutate(ctx, "remote", "remote", "set-url", name, url)
}

// Stash saves tracked changes to a new stash entry.
func (c Context) Stash(ctx context.Context) (string, error) {
	if st, err := c.Status(ctx); err == nil && st.Staged == 0 && st.Unstaged == 0 && st.Conflicted == 0 {
		return "", fmt.Errorf("no local changes to stash")
	}
	return c.mutate(ctx, "stash", "stash", "push")
}

func validateStashRef(ref string) error {
	if ref == "" {
		return nil
	}
	if !strings.HasPrefix(ref, "stash@{") || !strings.HasSuffix(ref, "}") {
		return fmt.Errorf("%w: stash reference must look like stash@{0}", ErrInvalidArgument)
	}
	n := strings.TrimSuffix(strings.TrimPrefix(ref, "stash@{"), "}")
	if _, err := strconv.Atoi(n); err != nil {
		return fmt.Errorf("%w: stash reference must look like stash@{0}", ErrInvalidArgument)
	}
	return nil
}

// StashApply applies a stash entry (latest when ref is empty).
func (c Context) StashApply(ctx context.Context, ref string) (string, error) {
	if err := validateStashRef(ref); err != nil {
		return "", err
	}
	args := []string{"stash", "apply"}
	if ref != "" {
		args = append(args, ref)
	}
	return c.mutate(ctx, "stash apply", args...)
}

// StashPop applies and removes a stash entry (latest when ref is empty).
func (c Context) StashPop(ctx context.Context, ref string) (string, error) {
	if err := validateStashRef(ref); err != nil {
		return "", err
	}
	args := []string{"stash", "pop"}
	if ref != "" {
		args = append(args, ref)
	}
	return c.mutate(ctx, "stash pop", args...)
}

// StashDrop removes a stash entry (latest when ref is empty).
func (c Context) StashDrop(ctx context.Context, ref string) (string, error) {
	if err := validateStashRef(ref); err != nil {
		return "", err
	}
	args := []string{"stash", "drop"}
	if ref != "" {
		args = append(args, ref)
	}
	return c.mutate(ctx, "stash drop", args...)
}

// TagCreate creates a lightweight tag, optionally at commit.
func (c Context) TagCreate(ctx context.Context, name, commit string) (string, error) {
	if err := validateName("tag", name); err != nil {
		return "", err
	}
	args := []string{"tag", name}
	if commit != "" {
		if err := validateRevision(commit); err != nil {
			return "", err
		}
		args = append(args, commit)
	}
	return c.mutate(ctx, "tag", args...)
}

// TagDelete deletes a tag.
func (c Context) TagDelete(ctx context.Context, name string) (string, error) {
	if err := validateName("tag", name); err != nil {
		return "", err
	}
	return c.mutate(ctx, "tag", "tag", "-d", name)
}

// LatestCommitPreview returns the latest commit summary for amend confirmation.
func (c Context) LatestCommitPreview(ctx context.Context) (string, error) {
	return c.Run(ctx, "log", "-1", "--date=short", "--stat", "--format=%h %ad %an%n%s")
}

// CommitPreview returns a compact commit summary for revert/cherry-pick
// confirmation.
func (c Context) CommitPreview(ctx context.Context, commit string) (string, error) {
	if err := validateRevision(commit); err != nil {
		return "", err
	}
	return c.Run(ctx, "show", "--no-ext-diff", "--stat", "--format=%h %ad %an%n%s", commit)
}

// DiffStat returns a stat preview of unstaged changes for path.
func (c Context) DiffStat(ctx context.Context, path string) (string, error) {
	p, err := validatePath(path)
	if err != nil {
		return "", err
	}
	out, err := c.Run(ctx, "diff", "--stat", "--", p)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no unstaged diff for this path)", nil
	}
	return out, nil
}

// BranchDeletePreview reports whether the branch is merged into HEAD and shows
// its latest commit. Unmerged branches produce a warning but are still left
// for explicit confirmation; DeleteBranch never force-deletes.
func (c Context) BranchDeletePreview(ctx context.Context, name string) (merged bool, preview string, err error) {
	if err := validateName("branch", name); err != nil {
		return false, "", err
	}
	if _, err := c.Run(ctx, "rev-parse", "--verify", "refs/heads/"+name); err != nil {
		return false, "", err
	}
	mergedOut, _ := c.Run(ctx, "branch", "--merged", "HEAD", "--format=%(refname:short)")
	for _, line := range splitLines(mergedOut) {
		if strings.TrimSpace(line) == name {
			merged = true
			break
		}
	}
	preview, _ = c.Run(ctx, "log", "-1", "--date=short", "--format=%h %ad %an%n%s", "refs/heads/"+name)
	return merged, preview, nil
}

// IsPublished reports whether HEAD is already contained in the current
// branch's configured upstream.
func (c Context) IsPublished(ctx context.Context) bool {
	up, err := c.Run(ctx, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	if err != nil || strings.TrimSpace(up) == "" {
		return false
	}
	_, err = c.Run(ctx, "merge-base", "--is-ancestor", "HEAD", "@{upstream}")
	return err == nil
}
