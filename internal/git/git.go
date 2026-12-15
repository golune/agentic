// Package git implements Agentic's native Git integration. Every operation is
// bound to a resolved session working directory and invokes git with explicit
// argument arrays, never through a shell.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var (
	// ErrNotRepository reports a valid working directory that is not inside a
	// Git repository.
	ErrNotRepository = errors.New("not a git repository")
	// ErrConflict reports an operation stopped on merge/rebase conflicts.
	ErrConflict = errors.New("git conflict")
	// ErrInvalidArgument reports a rejected ref, remote, URL or path argument.
	ErrInvalidArgument = errors.New("invalid git argument")
)

// Context identifies the focused Agentic session and its resolved repository.
// Dir is always the session's working directory, while Root is the repository
// root found by Git's normal upward discovery.
type Context struct {
	SessionID string
	Dir       string
	Root      string
	GitDir    string
	CommonDir string
	Bare      bool
}

// CommandError captures a failed git invocation without exposing command line
// arguments such as remote URLs that may contain credentials.
type CommandError struct {
	Output string
	Err    error
}

func (e *CommandError) Error() string {
	if e.Output != "" {
		return e.Output
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "git command failed"
}

func (e *CommandError) Unwrap() error { return e.Err }

// ConflictError describes a command that stopped because Git left conflicts.
type ConflictError struct {
	Operation string
	Files     []string
	Output    string
	Err       error
}

func (e *ConflictError) Error() string {
	files := "unknown files"
	if len(e.Files) > 0 {
		shown := e.Files
		if len(shown) > 4 {
			shown = shown[:4]
		}
		files = strings.Join(shown, ", ")
		if len(e.Files) > len(shown) {
			files += fmt.Sprintf(" +%d more", len(e.Files)-len(shown))
		}
	}
	op := e.Operation
	if op == "" {
		op = "git"
	}
	return fmt.Sprintf("%s conflict · %d conflicted file(s) · %s · resolve conflicts, then continue or abort", op, len(e.Files), files)
}

func (e *ConflictError) Unwrap() error { return ErrConflict }

// ValidateDir normalizes and checks a session working directory. It never
// falls back to another directory on failure.
func ValidateDir(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("%w: session working directory is empty", ErrInvalidArgument)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("working directory unavailable: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory: %s", abs)
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", fmt.Errorf("working directory inaccessible: %w", err)
	}
	_ = f.Close()
	return abs, nil
}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	full := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	cmd.Stdin = nil
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return strings.TrimRight(stdout.String(), "\r\n"), nil
	}
	var out string
	if s := strings.TrimSpace(stderr.String()); s != "" {
		out = s
	}
	if s := strings.TrimSpace(stdout.String()); s != "" {
		if out != "" {
			out += "\n"
		}
		out += s
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", &CommandError{Output: "git executable not found", Err: err}
	}
	if ctx.Err() != nil {
		return "", &CommandError{Output: "git command timed out or was cancelled", Err: ctx.Err()}
	}
	return "", &CommandError{Output: out, Err: err}
}

// Run invokes git in the focused session's working directory. The arguments
// are passed directly to git without shell interpolation.
func (c Context) Run(ctx context.Context, args ...string) (string, error) {
	if c.Dir == "" {
		return "", fmt.Errorf("%w: missing session working directory", ErrInvalidArgument)
	}
	return runGit(ctx, c.Dir, args...)
}

// Resolve validates dir and resolves Git's repository root from it. A valid
// directory that is not a repository returns a usable Context with Dir set
// and wraps ErrNotRepository. Invalid directories return a separate error.
func Resolve(sessionID, dir string) (Context, error) {
	abs, err := ValidateDir(dir)
	if err != nil {
		return Context{}, err
	}
	c := Context{SessionID: sessionID, Dir: abs}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	gitDir, err := runGit(ctx, abs, "rev-parse", "--absolute-git-dir")
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not a git repository") {
			return c, fmt.Errorf("%w: %s", ErrNotRepository, abs)
		}
		return c, err
	}
	c.GitDir = filepath.Clean(strings.TrimSpace(gitDir))
	bare, _ := runGit(ctx, abs, "rev-parse", "--is-bare-repository")
	c.Bare = strings.TrimSpace(bare) == "true"
	if c.Bare {
		c.Root = abs
	} else {
		root, err := runGit(ctx, abs, "rev-parse", "--show-toplevel")
		if err != nil {
			return c, err
		}
		c.Root = filepath.Clean(strings.TrimSpace(root))
	}
	if common, err := runGit(ctx, abs, "rev-parse", "--git-common-dir"); err == nil {
		common = strings.TrimSpace(common)
		if !filepath.IsAbs(common) {
			common = filepath.Join(abs, common)
		}
		c.CommonDir = filepath.Clean(common)
	} else {
		c.CommonDir = c.GitDir
	}
	return c, nil
}

// Initialize creates a repository in the focused session's working directory.
// The bool reports whether a new repository was created; an existing
// repository is returned unchanged.
func Initialize(ctx context.Context, sessionID, dir string) (Context, bool, error) {
	c, err := Resolve(sessionID, dir)
	if err == nil {
		return c, false, nil
	}
	if !errors.Is(err, ErrNotRepository) {
		return Context{}, false, err
	}
	if _, err := runGit(ctx, c.Dir, "init"); err != nil {
		return Context{}, false, err
	}
	created, err := Resolve(sessionID, c.Dir)
	if err != nil {
		return Context{}, false, err
	}
	return created, true, nil
}

func validateName(kind, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: %s name is required", ErrInvalidArgument, kind)
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("%w: %s name must not start with -", ErrInvalidArgument, kind)
	}
	if len(name) > 255 {
		return fmt.Errorf("%w: %s name is too long", ErrInvalidArgument, kind)
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f || r == ' ' || r == '\t' {
			return fmt.Errorf("%w: %s name contains whitespace or control characters", ErrInvalidArgument, kind)
		}
	}
	if kind == "branch" || kind == "tag" {
		if strings.ContainsAny(name, "~^:?*[\\") || strings.Contains(name, "..") || strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") || strings.HasSuffix(name, ".lock") {
			return fmt.Errorf("%w: invalid %s name %q", ErrInvalidArgument, kind, name)
		}
	}
	return nil
}

func validatePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("%w: path is required", ErrInvalidArgument)
	}
	if strings.ContainsRune(path, 0) {
		return "", fmt.Errorf("%w: path contains NUL", ErrInvalidArgument)
	}
	return path, nil
}

func validateURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%w: remote URL is required", ErrInvalidArgument)
	}
	if strings.ContainsAny(raw, "\x00\r\n") {
		return fmt.Errorf("%w: remote URL contains control characters", ErrInvalidArgument)
	}
	if strings.HasPrefix(strings.TrimSpace(raw), "-") {
		return fmt.Errorf("%w: remote URL must not start with -", ErrInvalidArgument)
	}
	return nil
}

func validateRevision(rev string) error {
	rev = strings.TrimSpace(rev)
	if rev == "" {
		return fmt.Errorf("%w: commit is required", ErrInvalidArgument)
	}
	if strings.HasPrefix(rev, "-") || strings.ContainsAny(rev, "\x00\r\n \t") {
		return fmt.Errorf("%w: invalid commit %q", ErrInvalidArgument, rev)
	}
	return nil
}

// RedactURL removes embedded credentials from a remote URL before display.
func RedactURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if i := strings.Index(raw, "://"); i >= 0 {
		rest := raw[i+3:]
		slash := strings.IndexByte(rest, '/')
		authority := rest
		tail := ""
		if slash >= 0 {
			authority, tail = rest[:slash], rest[slash:]
		}
		if at := strings.LastIndexByte(authority, '@'); at >= 0 {
			return raw[:i+3] + "***@" + authority[at+1:] + tail
		}
		return raw
	}
	return raw
}
