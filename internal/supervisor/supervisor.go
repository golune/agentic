// Package supervisor launches and supervises agent background processes,
// provides PTY-backed sessions, and exposes a Unix domain socket per session
// so the TUI can detach and later reconnect to running agents.
package supervisor

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/creack/pty"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
)

// Proc supervises a single agent process.
type Proc struct {
	mu       sync.Mutex
	Session  *session.Session
	Cmd      *exec.Cmd
	PTY      *os.File
	Conn     net.Conn // current socket client, if any
	Cancel   context.CancelFunc
	Done     chan struct{}
	Closing  bool
	doneOnce sync.Once
}

// Supervisor manages agent processes and their PTY/socket sessions.
type Supervisor struct {
	mu        sync.Mutex
	procs     map[string]*Proc
	service   *session.Service
	socketDir string
	log       *slog.Logger
}

// NewSupervisor creates a supervisor. socketDir is where per-session Unix
// domain sockets are created.
func NewSupervisor(service *session.Service, socketDir string, log *slog.Logger) *Supervisor {
	if log == nil {
		log = slog.Default()
	}
	if err := os.MkdirAll(socketDir, 0o755); err != nil {
		log.Warn("Failed to create socket dir", "dir", socketDir, "error", err)
	}
	return &Supervisor{
		procs:     make(map[string]*Proc),
		service:   service,
		socketDir: socketDir,
		log:       log,
	}
}

// Launch starts the agent for the given session in a PTY and begins
// supervision. It returns an error if the session is already running or the
// process cannot be started.
func (s *Supervisor) Launch(ctx context.Context, sess *session.Session, agent discovery.Agent, args []string) error {
	s.mu.Lock()
	if _, exists := s.procs[sess.ID]; exists {
		s.mu.Unlock()
		return fmt.Errorf("session %s already running", sess.ID)
	}
	s.mu.Unlock()

	// Build the command. Agents are launched in their assigned working
	// directory so relative paths resolve naturally.
	cmd := exec.CommandContext(ctx, agent.Executable, args...)
	cmd.Dir = sess.CWD
	cmd.Env = append(os.Environ(),
		"AGENTIC_SESSION_ID="+sess.ID,
		"AGENTIC_AGENT_ID="+agent.ID,
	)

	ptyFile, err := pty.Start(cmd)
	if err != nil {
		s.service.SetStatus(sess.ID, session.StatusError)
		return fmt.Errorf("starting pty for %s: %w", sess.ID, err)
	}

	pid := cmd.Process.Pid
	s.service.SetPID(sess.ID, pid)
	s.service.SetStatus(sess.ID, session.StatusRunning)

	proc := &Proc{
		Session: sess.Clone(),
		Cmd:     cmd,
		PTY:     ptyFile,
		Done:    make(chan struct{}),
	}

	s.mu.Lock()
	s.procs[sess.ID] = proc
	s.mu.Unlock()

	// Listen for reconnect clients on a Unix domain socket.
	socketPath := filepath.Join(s.socketDir, sess.ID+".sock")
	os.Remove(socketPath)
	listener, err := net.Listen("unix", socketPath)
	if err == nil {
		s.service.SetSocketPath(sess.ID, socketPath)
		go s.acceptLoop(proc, listener)
	} else {
		s.log.Warn("Failed to listen on session socket", "session", sess.ID, "path", socketPath, "error", err)
	}

	// Pump PTY output into the session buffer and to socket clients.
	go s.outputPump(proc)

	// Reap the process when it exits.
	go s.reap(proc)

	return nil
}

// acceptLoop accepts Unix socket clients and relays their input to the PTY
// while streaming PTY output back to them.
func (s *Supervisor) acceptLoop(proc *Proc, listener net.Listener) {
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		proc.mu.Lock()
		if proc.Closing {
			proc.mu.Unlock()
			conn.Close()
			return
		}
		proc.Conn = conn
		proc.mu.Unlock()

		go s.relay(proc, conn)
	}
}

// relay copies client input into the PTY and PTY output to the client until
// either side closes.
func (s *Supervisor) relay(proc *Proc, conn net.Conn) {
	defer conn.Close()
	proc.mu.Lock()
	ptyFile := proc.PTY
	proc.mu.Unlock()

	if ptyFile == nil {
		return
	}

	// Client -> PTY.
	go func() {
		_, _ = io.Copy(ptyFile, conn)
		proc.mu.Lock()
		if proc.Conn == conn {
			proc.Conn = nil
		}
		proc.mu.Unlock()
		_ = conn.Close()
	}()

	// PTY -> client.
	_, _ = io.Copy(conn, ptyFile)
}

// outputPump reads PTY output, appends it to the session buffer, and
// forwards it to any connected socket client.
func (s *Supervisor) outputPump(proc *Proc) {
	defer proc.closeDone()
	proc.mu.Lock()
	ptyFile := proc.PTY
	proc.mu.Unlock()
	if ptyFile == nil {
		return
	}
	buf := make([]byte, 4096)
	for {
		n, err := ptyFile.Read(buf)
		if n > 0 {
			text := string(buf[:n])
			// Split on newlines so each line is a discrete buffer entry.
			for _, line := range splitLines(text) {
				s.service.AppendOutput(proc.Session.ID, "stdout", line)
			}
			proc.mu.Lock()
			conn := proc.Conn
			proc.mu.Unlock()
			if conn != nil {
				_, _ = conn.Write(buf[:n])
			}
		}
		if err != nil {
			if err != io.EOF {
				s.log.Warn("PTY read ended", "session", proc.Session.ID, "error", err)
			}
			return
		}
	}
}

// closeDone closes the proc's done channel exactly once.
func (p *Proc) closeDone() {
	p.doneOnce.Do(func() {
		close(p.Done)
	})
}

// reap waits for the process to exit and updates session status.
func (s *Supervisor) reap(proc *Proc) {
	_ = proc.Cmd.Wait()
	proc.mu.Lock()
	proc.Closing = true
	if proc.PTY != nil {
		_ = proc.PTY.Close()
	}
	if proc.Conn != nil {
		_ = proc.Conn.Close()
	}
	proc.mu.Unlock()

	s.service.SetStatus(proc.Session.ID, session.StatusStopped)
	proc.closeDone()

	s.mu.Lock()
	delete(s.procs, proc.Session.ID)
	s.mu.Unlock()
}

// SendInput writes text to the session's PTY so the running agent receives it.
func (s *Supervisor) SendInput(sessionID, text string) error {
	s.mu.Lock()
	proc, ok := s.procs[sessionID]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("session %s is not running", sessionID)
	}
	proc.mu.Lock()
	ptyFile := proc.PTY
	proc.mu.Unlock()
	if ptyFile == nil {
		return fmt.Errorf("session %s has no active pty", sessionID)
	}
	if _, err := ptyFile.Write([]byte(text)); err != nil {
		return fmt.Errorf("writing input to session %s: %w", sessionID, err)
	}
	return nil
}

// Stop signals the session's process to terminate and waits briefly.
func (s *Supervisor) Stop(sessionID string) error {
	s.mu.Lock()
	proc, ok := s.procs[sessionID]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("session %s is not running", sessionID)
	}
	s.service.SetStatus(sessionID, session.StatusStopping)
	proc.mu.Lock()
	if proc.Cmd != nil && proc.Cmd.Process != nil {
		_ = proc.Cmd.Process.Signal(syscall.SIGTERM)
	}
	proc.mu.Unlock()
	return nil
}

// Kill force-terminates the session's process.
func (s *Supervisor) Kill(sessionID string) error {
	s.mu.Lock()
	proc, ok := s.procs[sessionID]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("session %s is not running", sessionID)
	}
	s.service.SetStatus(sessionID, session.StatusStopping)
	proc.mu.Lock()
	if proc.Cmd != nil && proc.Cmd.Process != nil {
		_ = proc.Cmd.Process.Kill()
	}
	proc.mu.Unlock()
	return nil
}

// Running returns true if the session currently has a supervised process.
func (s *Supervisor) Running(sessionID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.procs[sessionID]
	return ok
}

// ProcFor returns the supervised process for a session, if running.
func (s *Supervisor) ProcFor(sessionID string) (*Proc, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.procs[sessionID]
	return p, ok
}

// Shutdown stops all running processes.
func (s *Supervisor) Shutdown() error {
	s.mu.Lock()
	procs := make([]*Proc, 0, len(s.procs))
	for _, p := range s.procs {
		procs = append(procs, p)
	}
	s.mu.Unlock()
	for _, p := range procs {
		_ = s.Kill(p.Session.ID)
	}
	return nil
}

// splitLines splits text into lines, preserving empty trailing segments so
// output is not silently dropped.
func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			lines = append(lines, text[start:i])
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

// ensure discovery and session types are referenced.
var _ = discovery.Agent{}
var _ = session.StatusRunning
