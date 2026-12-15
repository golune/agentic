package adapters

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// InstructionPath is relative to the member's own working directory.
func InstructionPath(id string) string {
	switch For(id).Base {
	case "claude-code":
		return "CLAUDE.md"
	case "gemini-cli":
		return "GEMINI.md"
	case "freebuff", "codex", "opencode", "kilo", "pi", "crush":
		return "AGENTS.md"
	}
	return ""
}

type ProjectFile struct{ Path, Content string }

func Instructions(id, prompt string) (ProjectFile, error) {
	path := InstructionPath(id)
	if path == "" {
		return ProjectFile{}, errors.New("no known project instructions for this CLI · use F8")
	}
	if strings.TrimSpace(prompt) == "" {
		return ProjectFile{}, errors.New("set a global prompt with /prompt first")
	}
	return projectFile(path, prompt+"\n")
}

func projectFile(path, text string) (ProjectFile, error) {
	if len(text) > 64*1024 || !utf8.ValidString(text) || strings.TrimSpace(text) == "" || strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0 {
		return ProjectFile{}, errors.New("invalid or oversized project instructions")
	}
	return ProjectFile{path, text}, nil
}

// Generate a single supported project artifact with the installed RTK version.
// No init process ever runs in the user's project or real configuration tree.
func RTK(ctx context.Context, id string) (ProjectFile, error) {
	bin, err := exec.LookPath("rtk")
	if err != nil {
		return ProjectFile{}, errors.New("rtk not found on PATH")
	}
	var path string
	args := []string{"init", "--no-trust-filters"}
	switch For(id).Base {
	case "codex":
		path = ".codex/hooks.json"
		args = append(args, "--codex")
	case "pi":
		path = ".pi/extensions/rtk.ts"
		args = append(args, "--agent", "pi")
	case "kilo":
		path = ".kilocode/rules/rtk-rules.md"
		args = append(args, "--agent", "kilocode")
	default:
		// Agents without project hooks can still follow a tracking instruction.
		return Instructions(id, "For external commands, use `rtk proxy <command> <arguments>` to track usage. Leave shell builtins and shell syntax unchanged.")
	}
	dir, err := os.MkdirTemp("", "agentic-rtk-")
	if err != nil {
		return ProjectFile{}, err
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH"), "XDG_CONFIG_HOME=" + filepath.Join(dir, ".config"), "XDG_DATA_HOME=" + filepath.Join(dir, ".local/share")}
	if err := cmd.Run(); err != nil {
		return ProjectFile{}, fmt.Errorf("rtk %s failed (%w) · check RTK version", strings.Join(args, " "), err)
	}
	data, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil || strings.Contains(string(data), dir) {
		return ProjectFile{}, fmt.Errorf("RTK did not generate a portable %s", path)
	}
	return projectFile(path, string(data))
}

// Only create a new file. Never replace existing project instructions, hooks
// or symlinks, even if another client wrote them after the preview.
func (f ProjectFile) Create(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	parent := "."
	for _, part := range strings.Split(filepath.Dir(f.Path), string(filepath.Separator)) {
		if part == "." {
			continue
		}
		parent = filepath.Join(parent, part)
		if err := root.Mkdir(parent, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		info, err := root.Lstat(parent)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("refusing non-directory or symlink %s", parent)
		}
	}
	out, err := root.OpenFile(f.Path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s exists · left unchanged", f.Path)
	}
	if err != nil {
		return err
	}
	_, err = out.WriteString(f.Content)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = root.Remove(f.Path)
	}
	return err
}
