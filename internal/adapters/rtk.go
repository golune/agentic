package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Only the exact tracking-only file produced by older /rtk releases can
// be migrated automatically. Custom project instructions are left intact.
const legacyRule = "For external commands, use `rtk proxy <command> <arguments>` to track usage. Leave shell builtins and shell syntax unchanged.\n"

const guide = `# RTK command output

Prefix external commands with the rtk executable to reduce output.
Examples: rtk git status, rtk go test ./..., rtk ls.
Keep the prefix inside command chains. Leave shell builtins, keywords,
redirections and commands already wrapped by RTK unchanged.
Use rtk bypass only when unfiltered output is necessary.
Preserve the original command's permissions and approval requirements.
`

// Keep a short actionable instruction for CLIs that don't expand @ references.
const reference = "<!-- agentic:rtk -->\n@RTK.md\nPrefix external commands with `rtk` (e.g. `rtk git status`). Leave shell builtins unchanged.\n<!-- /agentic:rtk -->\n"

type integration struct {
	path   string
	args   []string
	global string
}

func nativeIntegration(id string) integration {
	home, _ := os.UserHomeDir()
	switch For(id).Base {
	case "codex":
		dir := os.Getenv("CODEX_HOME")
		if dir == "" {
			dir = filepath.Join(home, ".codex")
		}
		return integration{".codex/hooks.json", []string{"--codex"}, filepath.Join(dir, "hooks.json")}
	case "kilo":
		return integration{".kilocode/rules/rtk-rules.md", []string{"--agent", "kilocode"}, ""}
	case "pi":
		dir := os.Getenv("PI_CODING_AGENT_DIR")
		if dir == "" {
			dir = filepath.Join(home, ".pi", "agent")
		}
		return integration{".pi/extensions/rtk.ts", []string{"--agent", "pi"}, filepath.Join(dir, "extensions/rtk.ts")}
	case "claude-code":
		dir := os.Getenv("CLAUDE_CONFIG_DIR")
		if dir == "" {
			dir = filepath.Join(home, ".claude")
		}
		// Request a hook-only template in the disposable HOME used by generateNative.
		return integration{".claude/settings.json", []string{"-g", "--agent", "claude", "--hook-only", "--auto-patch"}, filepath.Join(dir, "settings.json")}
	case "gemini-cli":
		return integration{path: ".gemini/settings.json", global: filepath.Join(home, ".gemini", "settings.json")}
	case "opencode":
		dir, _ := os.UserConfigDir()
		return integration{path: ".opencode/plugins/rtk.ts", global: filepath.Join(dir, "opencode", "plugins", "rtk.ts")}
	}
	return integration{}
}

func hasRTK(text string) bool {
	s := strings.ToLower(text)
	for _, hint := range []string{"rtk.md", "rtk hook", "rtk-rewrite", "rtk-hook", "rtk proxy", "rtk bypass", "rtk git", "rtk ls", "with `rtk`", "agentic:rtk"} {
		if strings.Contains(s, hint) {
			return true
		}
	}
	return false
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

// MigrateRTK copies legacy RTK receipts into the XDG data directory without
// removing the source files. Existing destination receipts always win.
func MigrateRTK(dst, src string) error {
	if dst == "" || src == "" || filepath.Clean(dst) == filepath.Clean(src) {
		return nil
	}
	entries, err := os.ReadDir(src)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	if err := os.Chmod(dst, 0700); err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil || len(data) > 1<<20 {
			continue
		}
		path := filepath.Join(dst, entry.Name())
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, werr := f.Write(data)
		cerr := f.Close()
		if werr != nil || cerr != nil {
			_ = os.Remove(path)
			return errors.Join(werr, cerr)
		}
	}
	return nil
}

// A receipt stores fingerprints and our own additions only, never project text.
type ownership struct {
	Digest  string
	Block   string
	Created bool
	Legacy  bool
}
type receipt map[string]ownership

type RTKPlan struct {
	dir, state, prior string
	owned             receipt
	files             map[string]projectSnapshot
	changes           []projectChange
	notes             []string
}

func (p *RTKPlan) Changed() bool { return len(p.changes) > 0 }
func (p *RTKPlan) Preview() string {
	return strings.Join(append([]string{p.dir}, p.notes...), "\n\n")
}

func (p *RTKPlan) read(root *os.Root, path string) (projectSnapshot, error) {
	f, err := snapshot(root, path)
	if err == nil {
		p.files[path] = f
	}
	return f, err
}

func (p *RTKPlan) add(path, text string) {
	before := p.files[path]
	after := text
	o := ownership{Created: !before.exists}
	action := "Create "
	if text == reference && before.text == legacyRule {
		action = "Replace legacy tracking-only instructions in "
		o.Legacy = true
		o.Block = text
	} else if text == reference {
		if before.exists {
			action = "Append to "
			if strings.Contains(before.text, "\r\n") {
				text = strings.ReplaceAll(text, "\n", "\r\n")
			}
			if before.text != "" {
				sep := "\n"
				if strings.Contains(before.text, "\r\n") {
					sep = "\r\n"
				}
				if !strings.HasSuffix(before.text, "\n") {
					sep += sep
				}
				text = sep + text
			}
		}
		o.Block = text
		after = before.text + text
	}
	o.Digest = digest(after)
	p.owned[path] = o
	p.changes = append(p.changes, projectChange{path, before, projectSnapshot{true, after, before.mode}})
	p.notes = append(p.notes, action+path+"\n"+text)
}

// PlanRTK performs discovery and staging only. An explicit confirmation calls Apply.
func PlanRTK(ctx context.Context, id, dir, stateDir, action string) (*RTKPlan, error) {
	if action != "" && action != "install" && action != "status" && action != "remove" {
		return nil, errors.New("use /rtk, /rtk status or /rtk remove")
	}
	if !filepath.IsAbs(dir) || !filepath.IsAbs(stateDir) {
		return nil, errors.New("absolute project and state directories required")
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	p := &RTKPlan{dir: dir, state: filepath.Join(stateDir, "rtk", digest(dir)+".json"), files: map[string]projectSnapshot{}, owned: receipt{}}
	if b, err := os.ReadFile(p.state); err == nil {
		p.prior = string(b)
		if json.Unmarshal(b, &p.owned) != nil || p.owned == nil {
			return nil, errors.New("invalid RTK receipt")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if action == "remove" {
		return p, p.remove(root)
	}
	entry := InstructionPath(id)
	if entry == "" {
		return nil, errors.New("no known RTK project integration for this CLI · use F8")
	}
	bin, err := exec.LookPath("rtk")
	if err != nil {
		if action != "status" {
			return nil, errors.New("rtk not found on PATH")
		}
		p.notes = append(p.notes, "rtk missing from PATH")
	} else {
		p.notes = append(p.notes, "Executable · "+bin)
	}
	native := nativeIntegration(id)
	paths := []string{"RTK.md", entry}
	if native.path != "" {
		paths = append(paths, native.path)
	}
	for _, path := range paths {
		f, err := p.read(root, path)
		if err != nil {
			return nil, err
		}
		status := "absent"
		if f.exists {
			status = "existing · preserved"
			if o, ok := p.owned[path]; ok && o.Digest == digest(f.text) {
				status = "Agentic-managed"
			} else if hasRTK(f.text) {
				status = "RTK detected · preserved"
			}
		}
		p.notes = append(p.notes, path+" · "+status)
	}
	global := false
	if native.global != "" {
		if info, err := os.Stat(native.global); err == nil && info.Mode().IsRegular() && info.Size() < 1<<20 {
			if b, err := os.ReadFile(native.global); err == nil && (hasRTK(string(b)) || filepath.Base(native.global) == "rtk.ts") {
				global = true
				p.notes = append(p.notes, "Existing user integration · "+native.global)
			}
		}
	}
	if strings.Contains(strings.ToLower(p.files[entry].text), "rtk proxy") {
		p.notes = append(p.notes, "Legacy rtk proxy in "+entry+" tracks commands without filtering.")
	}
	if action == "status" {
		return p, nil
	}
	link := p.files[entry].text
	if len(link)+2*len(reference)+4 > 1<<20 || strings.ContainsRune(link, 0) {
		return nil, fmt.Errorf("%s is too large or contains binary data", entry)
	}
	if link == legacyRule || !hasRTK(link) || strings.Contains(strings.ToLower(link), "rtk.md") {
		if !p.files["RTK.md"].exists {
			p.add("RTK.md", guide)
		}
		if link == legacyRule || !hasRTK(link) {
			p.add(entry, reference)
		}
	} else {
		p.notes = append(p.notes, "Existing inline RTK guidance retained.")
	}
	if len(native.args) > 0 && p.files[native.path].exists && !hasRTK(p.files[native.path].text) {
		p.notes = append(p.notes, "Existing "+native.path+" was left untouched. Review it before configuring native RTK support.")
	}
	if !global && len(native.args) > 0 && !p.files[native.path].exists {
		file, err := generateNative(ctx, bin, native.path, native.args)
		if err != nil {
			return nil, err
		}
		p.add(file.Path, file.Content)
	}
	if !p.Changed() {
		p.notes = append(p.notes, "No changes needed.")
	}
	return p, nil
}

func (p *RTKPlan) remove(root *os.Root) error {
	p.notes = append(p.notes, "Remove Agentic RTK setup for all agents in this directory.")
	var paths []string
	for path := range p.owned {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	// Remove the guide last, and only when no surviving entry still links to it.
	if _, ok := p.owned["RTK.md"]; ok {
		paths = slices.DeleteFunc(paths, func(v string) bool { return v == "RTK.md" })
		paths = append(paths, "RTK.md")
	}
	for _, path := range paths {
		o := p.owned[path]
		f, err := p.read(root, path)
		if err != nil {
			return err
		}
		if !f.exists {
			continue
		}
		if path == "RTK.md" && p.stillReferenced(root) {
			p.notes = append(p.notes, "Keep RTK.md · project instructions may still reference it")
			continue
		}
		after := projectSnapshot{mode: 0600}
		if o.Block != "" && !strings.Contains(f.text, "<!-- agentic:rtk -->") {
			p.notes = append(p.notes, "Reference already removed · "+path)
			continue
		}
		if o.Block != "" && strings.Count(f.text, o.Block) == 1 {
			restore := ""
			if o.Legacy {
				restore = legacyRule
			}
			after.text = strings.Replace(f.text, o.Block, restore, 1)
			after.exists = !o.Created || after.text != ""
			if after.exists {
				after.mode = f.mode
			}
		} else if o.Block != "" || digest(f.text) != o.Digest {
			p.notes = append(p.notes, "Keep edited file · "+path)
			continue
		}
		if o.Legacy {
			p.notes = append(p.notes, "Restore previous tracking-only instruction in "+path+"\n"+legacyRule)
		} else if after.exists {
			p.notes = append(p.notes, "Remove only this block from "+path+"\n"+o.Block)
		} else {
			p.notes = append(p.notes, "Delete unchanged file · "+path)
		}
		p.changes = append(p.changes, projectChange{path, f, after})
		delete(p.owned, path)
	}
	if !p.Changed() {
		p.notes = append(p.notes, "No unchanged Agentic additions to remove.")
	}
	return nil
}

func (p *RTKPlan) stillReferenced(root *os.Root) bool {
	for _, name := range []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md"} {
		f, ok := p.files[name]
		if !ok {
			var err error
			f, err = p.read(root, name)
			if err != nil {
				return true
			}
		}
		for _, change := range p.changes {
			if change.path == name {
				f = change.after
				break
			}
		}
		if strings.Contains(strings.ToLower(f.text), "rtk.md") {
			return true
		}
	}
	return false
}
