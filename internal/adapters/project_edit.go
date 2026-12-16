package adapters

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type projectSnapshot struct {
	exists bool
	text   string
	mode   os.FileMode
}
type projectChange struct {
	path          string
	before, after projectSnapshot
}

// Refuse links and special files, including linked parent directories.
func snapshot(root *os.Root, path string) (projectSnapshot, error) {
	empty := projectSnapshot{mode: 0600}
	if !filepath.IsLocal(path) {
		return empty, errors.New("invalid project path")
	}
	parts := strings.Split(path, string(filepath.Separator))
	for i := range parts {
		info, err := root.Lstat(filepath.Join(parts[:i+1]...))
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		if err != nil {
			return empty, err
		}
		if i < len(parts)-1 && info.IsDir() {
			continue
		}
		if i < len(parts)-1 || !info.Mode().IsRegular() {
			return empty, fmt.Errorf("unsafe project path %s", path)
		}
	}
	f, err := root.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return empty, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return empty, err
	}
	if !info.Mode().IsRegular() {
		return empty, fmt.Errorf("not a regular file · %s", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return empty, err
	}
	if len(data) > 1<<20 {
		return empty, fmt.Errorf("%s exceeds 1 MiB", path)
	}
	return projectSnapshot{true, string(data), info.Mode().Perm()}, nil
}

func checkSnapshot(root *os.Root, path string, want projectSnapshot) error {
	now, err := snapshot(root, path)
	if err != nil {
		return err
	}
	if now != want {
		return fmt.Errorf("%s changed · preview again", path)
	}
	return nil
}

func replace(root *os.Root, path string, before, after projectSnapshot) error {
	if err := checkSnapshot(root, path, before); err != nil {
		return err
	}
	if !after.exists {
		return root.Remove(path)
	}
	if !before.exists {
		return (ProjectFile{path, after.text}).create(root, after.mode)
	}
	tmp := filepath.Join(filepath.Dir(path), ".agentic-"+rand.Text())
	if err := (ProjectFile{tmp, after.text}).create(root, 0600); err != nil {
		return err
	}
	defer func() { _ = root.Remove(tmp) }()
	if err := root.Chmod(tmp, after.mode); err != nil {
		return err
	}
	if err := checkSnapshot(root, path, before); err != nil {
		return err
	}
	return root.Rename(tmp, path)
}

// Serialize changes by directory across dashboards. Check the reviewed inputs
// again before writing and undo completed edits if a later write fails.
func (p *RTKPlan) Apply() (err error) {
	if !p.Changed() {
		return nil
	}
	dir := filepath.Dir(p.state)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err = os.Chmod(dir, 0700); err != nil {
		return err
	}
	state, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = state.Close() }()
	lock, err := state.OpenFile(".lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	name := filepath.Base(p.state)
	prior, err := snapshot(state, name)
	if err != nil {
		return err
	}
	if prior.text != p.prior {
		return errors.New("RTK settings changed · preview again")
	}
	root, err := os.OpenRoot(p.dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for path, before := range p.files {
		if err = checkSnapshot(root, path, before); err != nil {
			return err
		}
	}
	done := 0
	defer func() {
		if err == nil {
			return
		}
		for i := done - 1; i >= 0; i-- {
			c := p.changes[i]
			if undo := replace(root, c.path, c.after, c.before); undo != nil {
				err = errors.Join(err, fmt.Errorf("rollback %s: %w", c.path, undo))
			}
		}
	}()
	for _, c := range p.changes {
		if err = replace(root, c.path, c.before, c.after); err != nil {
			return err
		}
		done++
	}
	next := projectSnapshot{}
	if len(p.owned) > 0 {
		data, e := json.Marshal(p.owned)
		if e != nil {
			return e
		}
		next = projectSnapshot{true, string(data), 0600}
	}
	return replace(state, name, prior, next)
}
