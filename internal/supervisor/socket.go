package supervisor

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/golune/agentic/internal/config"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/xdg"
)

// socketProtocol invalidates connections to an older background supervisor
// after transcript storage or wire semantics change. Without this, a rebuilt
// client can keep talking to a detached process that still runs old code.
const socketProtocol = "6"

func socketPath(dir string) string {
	return filepath.Join(dir, "agentic-v"+socketProtocol+".sock")
}

// Connect starts a detached copy of this executable only when necessary.
// Bind before re-exec so the first client can connect without polling.
func Connect(dir string, limit int) (net.Conn, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("socket_dir must be absolute")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%s must be a private directory owned by you (0700)", dir)
	}
	lock, err := os.OpenFile(filepath.Join(dir, "start.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	defer func() { _ = lock.Close() }()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	path := socketPath(dir)
	if c, e := net.DialTimeout("unix", path, 2*time.Second); e == nil {
		return c, nil
	} else if !errors.Is(e, syscall.ENOENT) && !errors.Is(e, syscall.ECONNREFUSED) {
		return nil, e
	}
	if fi, e := os.Lstat(path); e == nil && fi.Mode()&os.ModeSocket != 0 {
		if err = os.Remove(path); err != nil {
			return nil, err
		}
	}
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	defer func() { _ = ln.Close() }()
	f, err := ln.File()
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(exe, "--serve", fmt.Sprint(limit))
	cmd.ExtraFiles = []*os.File{f}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Dir = dir
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	ln.SetUnlinkOnClose(false)
	go func() { _ = cmd.Wait() }()
	return net.Dial("unix", path)
}

func loadCustomAgents() {
	path := filepath.Join(xdg.ConfigDir(), config.DefaultConfigFile)
	// Invalid config keeps built-in integrations available; NewService resets
	// the custom registry in both success and failure paths.
	_, _ = config.NewService(path)
}

func Serve(limit int) error {
	f := os.NewFile(3, "listener")
	ln, err := net.FileListener(f)
	_ = f.Close()
	if err != nil {
		return err
	}
	defer func() { _ = ln.Close() }()
	listener, ok := ln.(*net.UnixListener)
	if !ok {
		return errors.New("expected Unix listener")
	}
	listener.SetUnlinkOnClose(true)
	loadCustomAgents()
	h := newHub(limit, xdg.StateDir())
	defer h.close()
	return h.serve(listener)
}

type client struct {
	inspection string
	active     string
	w, h       int
	views      map[string]*position
	notice     string
	wake       chan struct{}
}

func (s *hub) serve(ln *net.UnixListener) error {
	for {
		s.mu.Lock()
		idle := s.idle()
		var deadline time.Time
		if idle {
			deadline = time.Now().Add(5 * time.Second)
		}
		err := ln.SetDeadline(deadline)
		s.mu.Unlock()
		if err != nil {
			return err
		}
		c, err := ln.Accept()
		if err != nil {
			if e, ok := err.(net.Error); ok && e.Timeout() {
				s.mu.Lock()
				done := s.idle()
				s.mu.Unlock()
				if done && idle {
					return nil
				}
				continue
			}
			return err
		}
		s.mu.Lock()
		s.listener = ln
		v := &client{wake: make(chan struct{}, 1), w: 80, h: 20}
		if s.roomErr != nil {
			v.notice = s.roomErr.Error()
		}
		s.clients[v] = true
		for _, p := range s.sessions {
			if p.PID != 0 {
				v.active = p.ID
				break
			}
		}
		s.notify()
		s.mu.Unlock()
		go s.attach(c, v)
	}
}

func (s *hub) attach(c net.Conn, v *client) {
	defer func() { _ = c.Close() }()
	done := make(chan struct{})
	go func() {
		defer func() { _ = c.Close() }()
		enc := json.NewEncoder(c)
		for {
			select {
			case <-done:
				return
			case <-v.wake:
			}
			s.mu.Lock()
			frame := s.snapshot(v)
			s.mu.Unlock()
			if err := c.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
				return
			}
			if enc.Encode(frame) != nil {
				return
			}
			time.Sleep(32 * time.Millisecond) // coalesce output bursts
		}
	}()
	dec := json.NewDecoder(c)
	for {
		var r session.Request
		if dec.Decode(&r) != nil {
			break
		}
		s.mu.Lock()
		if err := s.handle(v, r); err != nil {
			v.notice = err.Error()
		}
		s.notify()
		s.mu.Unlock()
	}
	close(done)
	s.mu.Lock()
	delete(s.clients, v)
	s.checkIdle()
	s.mu.Unlock()
}
