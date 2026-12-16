package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/discovery"
	"github.com/golune/agentic/internal/session"
	"golang.org/x/sys/unix"
)

type creation struct {
	chat, standalone   bool
	origin, seed       string
	room               string
	newRoom            bool
	agent              discovery.Agent
	path, title, model string
}

func expand(base, path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[1:]), nil
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	return filepath.Clean(path), nil
}
func resolveDir(base, path string) (string, error) {
	dir, err := expand(base, path)
	if err != nil {
		return "", err
	}
	fi, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("not a directory · %s", dir)
	}
	if err = unix.Access(dir, unix.R_OK|unix.X_OK); err != nil {
		return "", fmt.Errorf("%v · %s", err, dir)
	}
	return dir, nil
}
func (m *Model) recentDirs() []string {
	var dirs []string
	add := func(path string) {
		if path != "" && !slices.Contains(dirs, path) {
			dirs = append(dirs, path)
		}
	}
	for _, s := range m.Sessions {
		add(s.CWD)
	}
	for _, r := range m.Rooms {
		for _, member := range r.Members {
			add(member.CWD)
		}
	}
	return dirs
}
func (m *Model) directories() {
	d := m.dialog
	q := d.field.Value()
	opts := []choice{}
	d.problem = ""
	prefix, part := filepath.Split(q)
	if q == "~" {
		prefix, part = "~/", ""
	}
	if part == "" {
		for _, path := range m.recentDirs() {
			opts = append(opts, choice{path, "Recent   " + shortPath(path)})
		}
	}
	parent, err := expand(m.cwd, prefix)
	if err == nil {
		var entries []os.DirEntry
		entries, err = os.ReadDir(parent)
		if err == nil {
			if part == "" {
				opts = append(opts, choice{filepath.Dir(parent), "↰  " + shortPath(filepath.Dir(parent))})
			}
			for _, e := range entries {
				if part == "" && strings.HasPrefix(e.Name(), ".") {
					continue
				}
				path := filepath.Join(parent, e.Name())
				if !e.IsDir() {
					if e.Type()&os.ModeSymlink == 0 {
						continue
					}
					fi, err := os.Stat(path)
					if err != nil || !fi.IsDir() {
						continue
					}
				}
				opts = append(opts, choice{path, "▸  " + e.Name() + "/"})
			}
		}
	}
	if err != nil {
		d.problem = err.Error()
	}
	d.items = m.picker(opts, part)
	d.items.SetSelected(-1)
}
func (m *Model) create(a discovery.Agent) {
	m.createStep(&creation{agent: a}, "directory")
}
func (m *Model) createRoom() {
	m.createStep(&creation{newRoom: true}, "directory")
}
func (m *Model) createStep(f *creation, step string) {
	m.show(step, "", nil)
	d := m.dialog
	d.form = f
	if f.newRoom {
		d.title = "New  /  Shared session"
		d.hint = "Enter next   Esc back"
		switch step {
		case "directory":
			d.title += "   /   Directory"
			d.field.Placeholder = shortPath(m.cwd)
			d.field.SetValue(f.path)
			d.hint = "↑↓ browse  Tab complete  Enter next  Esc back"
			m.directories()
		case "title":
			d.title += "   /   Name"
			d.field.Placeholder = "Room name · blank to name from first request"
			d.field.SetValue(f.title)
			d.hint = "Enter create   Esc back"
		}
		d.field.CursorEnd()
		return
	}
	mode := string(adapters.For(f.agent.ID).Protocol)
	d.title = "New  /  " + f.agent.Name + "  ·  " + mode + "  ·  " + adapters.KindLabel(f.agent.ID)
	d.hint = "Enter next   ^S launch   ^T mode   Esc back"
	switch step {
	case "directory", "cwd":
		d.title += "   /   Directory"
		if step == "cwd" {
			d.title = "Change directory · restarts process"
		}
		d.field.Placeholder = shortPath(m.cwd)
		d.field.SetValue(f.path)
		d.hint = "↑↓ browse  Tab complete  Enter use  ^S launch  ^T mode"
		if step == "cwd" {
			d.hint = "↑↓ browse   Tab complete   Enter restart   Esc cancel"
		}
		m.directories()
	case "title":
		d.title += "   /   Name"
		d.field.Placeholder = "Session name · " + f.agent.Name
		d.field.SetValue(f.title)
	case "modelID":
		d.title += "   /   Model"
		d.field.Placeholder = "Model ID · blank for agent default"
		d.field.SetValue(f.model)
		d.hint = "Enter launch   ^T mode   Esc back"
	}
	if f.chat {
		d.title = "AgenticChat   /   " + f.agent.Name + "   /   " + map[string]string{"directory": "Project directory", "title": "Name", "modelID": "Model"}[step]
		d.hint = strings.ReplaceAll(d.hint, "^T mode", "")
	}
	if f.room != "" {
		d.title = "Add  /  " + f.agent.Name + "  ·  " + map[string]string{"directory": "Directory", "title": "Nickname (one word)", "modelID": "Model ID"}[step]
		d.hint = "Enter next   ^S add   Esc back"
		if step == "directory" {
			d.hint = "↑↓ browse   Tab complete   Enter next   ^S add   Esc back"
		}
		if step == "title" {
			d.field.Placeholder = "Nickname · blank for automatic"
		}
	}
	d.field.CursorEnd()
}
func (m *Model) launch(f *creation) error {
	path, err := resolveDir(m.cwd, f.path)
	if err != nil {
		return err
	}
	if f.newRoom {
		m.SaveDraft()
		defaults := m.cfg.Config().Defaults
		if !m.request(session.Request{Op: "room", Text: f.title, CWD: path, Defaults: &defaults}) {
			return fmt.Errorf("queue full · try again")
		}
		m.dialog = nil
		return nil
	}
	if _, err = adapters.Args(f.agent.ID, f.model); err != nil {
		return err
	}
	m.SaveDraft()
	r := session.Request{Op: "new", Chat: f.chat, Origin: f.origin, Draft: literalDraft(f.seed), Agent: f.agent, Title: f.title, Text: path, Model: f.model}
	if f.standalone {
		r.Mode = "standalone"
	}
	if f.room != "" {
		r.Op = "add"
		r.ID = f.room
	}
	if adapters.For(f.agent.ID).Protocol == adapters.Native {
		r.Width, r.Height = m.nativeSize()
	}
	if !f.chat && f.seed == "" && m.Active == "" && adapters.For(f.agent.ID).Protocol != adapters.Native {
		r.Draft = m.editor.Value()
	}
	if !m.request(r) {
		return fmt.Errorf("queue full · try again")
	}
	m.dialog = nil
	return nil
}
func (m *Model) formKey(msg tea.Msg) {
	d := m.dialog
	f := d.form
	k := ""
	if key, ok := msg.(tea.KeyPressMsg); ok {
		k = key.String()
	}
	dir := d.name == "directory" || d.name == "cwd"
	switch k {
	case "esc", "ctrl+c":
		switch d.name {
		case "title":
			if f.standalone {
				m.dialog = nil
				return
			}
			m.createStep(f, "directory")
		case "modelID":
			m.createStep(f, "title")
		default:
			m.dialog = nil
		}
		return
	case "ctrl+t":
		if f.chat || d.name == "cwd" || f.room != "" || f.newRoom {
			return
		}
		for _, a := range m.agents {
			if a.ID != f.agent.ID && adapters.For(a.ID).Base == adapters.For(f.agent.ID).Base {
				f.agent = a
				d.title = "New  /  " + a.Name + "  ·  " + string(adapters.For(a.ID).Protocol)
				d.title += "   /   " + map[string]string{"directory": "Directory", "title": "Name", "modelID": "Model"}[d.name]
				return
			}
		}
		d.problem = "Only native PTY available"
		return
	case "up", "down":
		if dir {
			d.move(direction(k))
		}
		return
	case "tab", "enter", "ctrl+s":
		if dir {
			if k == "ctrl+s" && f.newRoom {
				k = "enter"
			}
			if k == "tab" && d.items.Selected() < 0 {
				for i, item := range d.items.FilteredItems() {
					if strings.HasPrefix(item.(*CompletionItem).Text(), "▸") {
						d.items.SetSelected(i)
						break
					}
				}
			}
			if item, ok := d.items.SelectedItem().(*CompletionItem); ok {
				d.field.SetValue(filepath.Clean(item.Value().(string)) + "/")
				d.field.CursorEnd()
				m.directories()
			}
			if k == "tab" {
				return
			}
			path, err := resolveDir(m.cwd, d.field.Value())
			if err != nil {
				d.problem = err.Error()
				return
			}
			if d.name == "cwd" {
				m.dialog = nil
				m.op("cwd", path)
				return
			}
			f.path = path
			if k != "ctrl+s" {
				m.createStep(f, "title")
				return
			}
		} else if d.name == "title" {
			f.title = strings.TrimSpace(d.field.Value())

			if f.room != "" && strings.ContainsAny(f.title, " \t") {
				d.problem = "Use a one-word nickname"
				return
			}
			if !f.newRoom && adapters.For(f.agent.ID).Model && k != "ctrl+s" {
				m.createStep(f, "modelID")
				return
			}
		} else {
			f.model = strings.TrimSpace(d.field.Value())
		}
		if err := m.launch(f); err != nil {
			d.problem = err.Error()
		}
	default:
		before := d.field.Value()
		d.field, _ = d.field.Update(msg)
		if dir && before != d.field.Value() {
			m.directories()
		}
	}
}
