package git

import (
	"context"
	"fmt"
	"strings"
)

// Log returns a formatted recent commit history for /git log.
func (c Context) Log(ctx context.Context, limit int) (string, error) {
	if limit <= 0 {
		limit = 30
	}
	return c.Run(ctx, "log", fmt.Sprintf("--max-count=%d", limit), "--date=short", "--format=%h %ad %an  %s")
}

// Show returns commit details for /git show.
func (c Context) Show(ctx context.Context, commit string) (string, error) {
	if err := validateRevision(commit); err != nil {
		return "", err
	}
	out, err := c.Run(ctx, "show", "--no-ext-diff", "--stat", "--patch", "--format=fuller", commit)
	if err != nil {
		return "", err
	}
	return out, nil
}

// Diff returns unstaged or staged working-tree differences.
func (c Context) Diff(ctx context.Context, staged bool) (string, error) {
	args := []string{"diff", "--no-ext-diff", "--no-color"}
	if staged {
		args = append(args, "--cached")
	}
	return c.Run(ctx, args...)
}

// BranchList returns a formatted local branch listing.
func (c Context) BranchList(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "for-each-ref",
		"--sort=-committerdate",
		"--format=%(HEAD) %(refname:short)%09%(upstream:short)%09%(upstream:track)%09%(objectname:short)%09%(committerdate:short)%09%(subject)",
		"refs/heads")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no local branches yet)", nil
	}
	return out, nil
}

// RemoteList returns configured remotes with credentials redacted.
func (c Context) RemoteList(ctx context.Context) (string, error) {
	remotes, err := c.remotes(ctx)
	if err != nil {
		return "", err
	}
	if len(remotes) == 0 {
		return "(no remotes configured)", nil
	}
	var b strings.Builder
	for _, r := range remotes {
		fmt.Fprintf(&b, "%s\t%s", r.Name, r.URL)
		if r.PushURL != "" {
			fmt.Fprintf(&b, "\n\tpush: %s", r.PushURL)
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// TagList returns tags in creation-date order.
func (c Context) TagList(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "tag", "--list", "--sort=-creatordate")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no tags)", nil
	}
	return out, nil
}

// StashList returns the stash list.
func (c Context) StashList(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "stash", "list", "--format=%gd %h %gs")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no stashes)", nil
	}
	return out, nil
}

// Count returns reachable commit counts for HEAD and all refs.
func (c Context) Count(ctx context.Context) (string, error) {
	head := "0"
	if out, err := c.Run(ctx, "rev-list", "--count", "HEAD"); err == nil {
		head = strings.TrimSpace(out)
	}
	all, err := c.Run(ctx, "rev-list", "--count", "--all")
	if err != nil {
		all = "0"
	}
	return fmt.Sprintf("HEAD: %s commits\nAll refs: %s commits", head, strings.TrimSpace(all)), nil
}

// Contributors returns contributor commit counts for HEAD.
func (c Context) Contributors(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "shortlog", "-sne", "HEAD")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no contributors yet)", nil
	}
	return out, nil
}

// Blame returns file attribution for /git blame.
func (c Context) Blame(ctx context.Context, path string) (string, error) {
	path, err := validatePath(path)
	if err != nil {
		return "", err
	}
	return c.Run(ctx, "blame", "--date=short", "--", path)
}

// RootDisplay returns the resolved repository root for /git root.
func (c Context) RootDisplay() string { return c.Root }
