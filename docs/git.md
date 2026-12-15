# Git integration

Agentic treats Git as part of the focused session, not as a global shell
feature. Every Git command is bound to the working directory of the session
that is focused when the command starts. Agentic never falls back to the
launch directory, the process working directory or another session.

## Session-aware repository context

- The authoritative directory is the focused session's `CWD` metadata. This
  also applies to native PTY sessions and sessions inside nested terminals.
- Git's normal upward repository discovery finds the root. The dashboard shows
  both the session directory and the resolved root.
- Switching sessions changes the context for the next command. An open Git
  dashboard closes immediately when the focused session or its working
  directory changes.
- A missing, deleted or inaccessible working directory is reported as an
  error. Agentic does not substitute another directory.
- A valid directory that is not a repository is reported as such. `/git init`
  initializes that focused directory; it does not search elsewhere.
- Git commands are unavailable when no session is focused, including
  informational commands such as `/git log` and `/git root`.

## Dashboard

`/git status` opens a centered, animated Git dashboard over the current
interface. It is a separate popup with its own focus, not a section appended
to the Agentic dashboard.

- The underlying session keeps its scroll position, terminal contents,
  selection, draft and interaction state.
- The dashboard captures keyboard and paste input. Keys are not forwarded to
  the underlying PTY.
- `Esc` closes the dashboard and restores the previous focus. Closing does not
  send Escape, Ctrl+C or any other input to the agent.
- `↑`/`↓` or `j`/`k` scroll. `PgUp`/`PgDn`, `g`/`Home` and `G`/`End` jump.
- `r` starts a manual refresh. A refresh already in progress is not duplicated.
- The popup resizes with the terminal and remains scrollable in small
  terminals.

The dashboard shows:

- repository name, root, branch, detached HEAD, HEAD commit, latest commit
  subject/author/date, reachable commit count and repository state;
- staged, unstaged, modified, deleted, renamed, untracked and conflicted
  counts, a change-mix bar and grouped changed paths;
- local branches with the current branch, upstream, ahead/behind tracking,
  recent branch activity and detached/missing-upstream states;
- recent commits, a 12-week commit-frequency sparkline and recent
  contributors;
- remotes with credential-redacted URLs, push URLs, tracking state and the
  last known fetch time;
- stash count, tag count and names, merge/rebase/cherry-pick/revert state and
  initialization status.

Animations use the active theme and respect reduced motion and animation
settings. Expensive history is cached by repository and HEAD; working-tree,
branch and remote information is refreshed on each inspection. Successful
mutations invalidate the cache and refresh the dashboard when it is open.

## Polling lifecycle

The dashboard performs an immediate inspection when it opens, then refreshes
every **15 seconds only while it is visible**. Polling stops when the dashboard
closes or the focused session changes. There is no global Git monitor, no
background polling for the normal dashboard and no polling while an agent
session is used without the Git dashboard open. Stale results from a closed
dashboard are ignored.

## Commands

All Git functionality is exposed through the `/git` slash-command namespace.
Arguments are passed to Git as explicit argv entries; Agentic never builds a
shell command. Paths may contain spaces. Ref, remote and URL arguments are
validated before execution.

### Inspection

| Command | Effect |
|---|---|
| `/git status` | Open the animated Git dashboard |
| `/git init` | Initialize the focused session directory |
| `/git log` | Show recent commits |
| `/git show <commit>` | Show one commit |
| `/git diff` | Show unstaged differences |
| `/git diff staged` | Show staged differences |
| `/git branch` | List local branches |
| `/git remote` | List configured remotes |
| `/git tag` | List tags |
| `/git stash list` | List stashes |
| `/git count` | Show reachable commit counts |
| `/git root` | Show the resolved repository root |
| `/git contributors` | Show contributor statistics |
| `/git blame <file>` | Show file attribution |

### Staging, commits and restore

| Command | Effect |
|---|---|
| `/git add <path>` | Stage one path |
| `/git add all` | Stage all changes |
| `/git reset <path>` | Unstage one path |
| `/git reset all` | Unstage all staged changes |
| `/git commit [message]` | Create a commit; omit the message for an input dialog |
| `/git amend [message]` | Amend the latest commit after confirmation |
| `/git restore <path>` | Discard working-tree changes after confirmation |
| `/git restore staged <path>` | Restore the index entry to HEAD |

### Branches and history

| Command | Effect |
|---|---|
| `/git branch create <name>` | Create a branch |
| `/git branch delete <name>` | Delete a branch after confirmation |
| `/git switch <name>` | Switch branches |
| `/git switch create <name>` | Create and switch to a branch |
| `/git merge <branch>` | Merge after confirmation |
| `/git rebase <branch>` | Rebase after confirmation |
| `/git cherry-pick <commit>` | Cherry-pick after confirmation |
| `/git revert <commit>` | Revert a commit after confirmation |

### Remotes

| Command | Effect |
|---|---|
| `/git fetch` | Fetch remote changes |
| `/git pull` | Pull remote changes |
| `/git push` | Push changes; never forced |
| `/git remote add <name> <url>` | Add a remote |
| `/git remote remove <name>` | Remove a remote after confirmation |
| `/git remote rename <old> <new>` | Rename a remote after confirmation |
| `/git remote set-url <name> <url>` | Change a remote URL after confirmation |

### Stash and tags

| Command | Effect |
|---|---|
| `/git stash` | Stash tracked changes |
| `/git stash apply [stash@{n}]` | Apply a stash |
| `/git stash pop [stash@{n}]` | Apply and remove a stash |
| `/git stash drop [stash@{n}]` | Drop a stash after confirmation |
| `/git tag create <name> [commit]` | Create a lightweight tag |
| `/git tag delete <name>` | Delete a tag after confirmation |

`/git help` shows the same command surface inside Agentic. `/git` argument
completion lists subcommands and their second-level actions.

## Safety

- Agentic never interpolates user input into a shell and never executes
  arbitrary shell fragments.
- Destructive operations require explicit confirmation. Operations that
  discard uncommitted changes or rewrite published history require a second
  confirmation.
- Branch deletion uses Git's safe `-d` check. Unmerged branches are warned
  about and are never force-deleted.
- Merge, rebase, cherry-pick and revert conflicts are reported with the
  conflicted paths. Agentic never resolves conflicts or discards changes to
  make an operation succeed.
- Agentic never force-pushes, automatically resets or cleans a repository,
  changes the user's Git identity, or edits hooks, signing configuration,
  credential helpers or remotes outside the requested command.
- Remote URLs are redacted before display. Credentials should still not be
  stored in remote URLs.

## Notifications and errors

A successful `/git init` uses the existing Agentic notice with a neutral
colorscheme color and includes the initialized repository path. Re-running it
on an existing repository reports that it is already initialized. Failures use
the normal error notice and colors.

Common errors include no focused session, an unavailable working directory,
a directory that is not a repository, no configured remotes, no upstream
branch, invalid refs or paths, and unresolved conflicts. Use `/git status` to
inspect the repository state after a conflict, then resolve and continue or
abort with Git as appropriate.

## Implementation

The subsystem lives in `internal/git`:

- `git.go` resolves session-bound contexts and runs Git with explicit argv.
- `status.go` parses porcelain v2 NUL-delimited status output.
- `inspect.go` gathers repository, branch, remote, state and cached history
  data.
- `info.go` provides read-only command output.
- `ops.go` implements validated mutations and conflict detection.

The TUI dashboard and polling lifecycle live in `internal/tui/git.go` and
`internal/tui/gitview.go`. They reuse the existing focus, overlay, theme,
animation, command and notice infrastructure.
