// Package supervisor owns the child processes and terminal grids independently
// of the lifetime of any dashboard. All mutable session state is under hub.mu.
package supervisor

import (
	"bufio"
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/store"
	"github.com/golune/agentic/internal/utility"
)

type hub struct {
	decisions  []session.Decision
	inference  utility.Service
	utility    utility.Config
	hasUtility bool
	naming     int
	roomErr    error
	storeErr   error
	historyErr error
	store      *store.Store
	stateDir   string
	learned    []adapters.ResumeTemplate
	mu         sync.Mutex
	sessions   []*process
	rooms      []*room
	clients    map[*client]bool
	listener   *net.UnixListener
	limit      int
}
type process struct {
	planned                        string
	alternative                    string
	started                        time.Time
	promptTicket                   string
	removing                       bool
	cancelName                     context.CancelFunc
	pending, ticket                string
	quiet                          *time.Timer
	profile                        session.Profile
	lastContext, answer, workspace string
	turn                           int
	timer                          *time.Timer
	usage                          int64
	session.Session
	hub           *hub
	agentSession  string
	ptySession    string
	ptyProposal   *adapters.ResumeTemplate
	ptyInferred   bool
	ptyTranscript string
	resumeConfirm *adapters.ResumeTemplate
	historyLoaded bool
	terminal
	file          *os.File
	cmd           *exec.Cmd
	in            chan string
	done          chan struct{}
	restart       bool
	w, h          int
	rpc           *conversation
	room          *room
	reportedModel string
}

func newHub(limit int, stateDir string) *hub {
	s := &hub{clients: map[*client]bool{}, limit: min(max(limit, 1), 10000), stateDir: stateDir}
	if stateDir != "" {
		st, err := store.Open(stateDir)
		if err != nil {
			s.storeErr = err
		} else {
			s.store = st
			if err := store.MigrateLegacy(st, stateDir, ""); err != nil {
				s.storeErr = err
			}
			s.loadSessions()
			s.loadRooms()
		}
	}
	return s
}

// Save launch metadata and resumable agent identities. Drafts and raw
// terminal contents remain in memory.
func (s *hub) save() {
	s.saveSessionRecords()
}

func (s *hub) idle() bool {
	if len(s.clients) > 0 {
		return false
	}
	for _, room := range s.rooms {
		for _, p := range room.members {
			if p.PID != 0 {
				return false
			}
		}
	}
	for _, p := range s.sessions {
		if p.PID != 0 {
			return false
		}
	}
	return true
}
func (s *hub) checkIdle() {
	if s.listener != nil && s.idle() {
		_ = s.listener.SetDeadline(time.Now())
	}
}
func (c *client) signal() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}
func (s *hub) notify() {
	for c := range s.clients {
		c.signal()
	}
}

func (s *hub) snapshot(v *client) session.Snapshot {
	f := session.Snapshot{Decisions: slices.Clone(s.decisions[:min(24, len(s.decisions))]), Active: v.active, Notice: v.notice}
	f.Inspection, v.inspection = v.inspection, ""
	v.notice = ""
	for _, room := range s.rooms {
		f.Rooms = append(f.Rooms, room.snapshot())
		if v.active == room.ID {
			s.ensureRoomHistory(room)
		}
		for _, p := range room.members {
			p.projectInbox(&f)
			if p.ID == v.active && !p.Structured() {
				view := p.Session
				if view.Model == "" {
					view.Model = p.reportedModel
				}
				if p.PID != 0 && p.resumeConfirm != nil {
					cp := adapters.CloneResumeTemplate(*p.resumeConfirm)
					view.ResumeProposal = &cp
				}
				f.Terminal, f.RoomID, f.TurnToken, f.PendingPrompt = &view, room.ID, p.ticket, p.preview()
				if p.vt != nil {
					p.frame(&f, v.position(p.ID))
				}
			}
		}
		if v.active == room.ID {
			f.Messages = slices.Clone(room.history)
		}
	}
	for _, p := range s.sessions {
		p.projectInbox(&f)
		view := p.Session
		if view.Model == "" {
			view.Model = p.reportedModel
		}
		if p.PID != 0 && p.resumeConfirm != nil {
			cp := adapters.CloneResumeTemplate(*p.resumeConfirm)
			view.ResumeProposal = &cp
		}
		f.Sessions = append(f.Sessions, view)
		if p.ID != v.active {
			continue
		}
		f.PromptTicket = p.promptTicket
		if adapters.For(p.AgentID).Protocol != adapters.Native {
			s.ensureHistory(p)
			if p.rpc != nil {
				f.Messages = slices.Clone(p.rpc.history)
				if p.vt == nil {
					continue
				}
			}
		}
		if p.vt == nil {
			continue
		}
		p.frame(&f, v.position(p.ID))
	}
	slices.SortFunc(f.Inbox, func(a, b session.Attention) int { return cmp.Compare(a.Created, b.Created) })
	return f
}

func (s *hub) handle(c *client, r session.Request) error {
	if r.Utility != nil {
		s.utility, s.hasUtility = *r.Utility, true
	}
	if r.LearnedResumes != nil {
		s.learned = adapters.CloneResumeTemplates(*r.LearnedResumes)
	}
	if r.CustomAgents != nil {
		adapters.SetCustomAgents(adapters.CloneCustomAgents(*r.CustomAgents))
	}
	switch r.Op {
	case "delegate", "unschedule":
		return s.delegate(c, r)
	case "approve", "deny", "grant", "answer":
		return s.routeDecision(r)
	}
	if ok, err := s.workspaceRequest(c, r); ok {
		return err
	}
	if r.Op == "resume_templates" {
		return nil
	}
	if r.Op == "resume_confirm" {
		return s.confirmResume(r)
	}
	if (r.Op == "new" || r.Op == "select") && r.Width > 0 && r.Height > 0 {
		c.w, c.h = min(r.Width, 500), min(r.Height, 200)
	}
	if r.Op == "room" {
		err := s.newRoom(c, r)
		if err == nil {
			err = s.saveRooms()
		}
		return err
	}
	for i, room := range s.rooms {
		if r.ID == room.ID {
			err := s.handleRoom(c, i, r)
			if err == nil {
				switch r.Op {
				case "room", "add", "remove", "lead", "profile", "policy", "archive", "rename", "duplicate", "disband", "restore":
					err = s.saveRooms()
					if err == nil && r.Op != "disband" {
						target := room
						if r.Op == "duplicate" {
							target = s.rooms[len(s.rooms)-1]
						}
						if e := target.configure(); e != nil {
							target.configured = false
							return fmt.Errorf("room updated, local sync failed: %w", e)
						}
					}
				}
			}
			return err
		}
	}
	if r.Op == "new" {
		if r.Agent.Executable == "" || !strings.HasPrefix(r.Agent.Executable, "/") {
			return errors.New("missing executable")
		}
		title := r.Title
		if title == "" {
			title = r.Agent.Name
		}
		if _, err := adapters.Args(r.Agent.ID, r.Model); err != nil {
			return err
		}
		p := &process{hub: s, historyLoaded: true, Session: session.Session{ID: rand.Text()[:10], UUID: s.uniqueUUID(), Untitled: r.Title == "", Model: r.Model, Draft: r.Draft, AgentID: r.Agent.ID, AgentName: r.Agent.Name, Executable: r.Agent.Executable, CWD: r.Text}, w: c.w, h: c.h}
		p.Desk = s.newDesk()
		if r.Chat && !p.Structured() {
			return errors.New("AgenticChat requires ACP or Codex-compatible RPC")
		}
		p.Desk.Chat, p.Desk.Origin = r.Chat, r.Origin
		if r.Chat && r.Mode == "standalone" {
			if s.stateDir == "" || s.store == nil {
				return errors.New("private state directory unavailable")
			}
			dir, err := os.MkdirTemp(s.stateDir, "chat-")
			if err != nil {
				return err
			}
			p.CWD = dir
			p.Desk.Standalone = true
			p.Desk.Origin = ""
		}
		p.Title = s.named(p, title)
		s.sessions = append([]*process{p}, s.sessions...)
		c.active = p.ID
		s.save()
		if err := s.persistDesk(p); err != nil {
			return err
		}
		return s.launch(p)
	}
	if r.Op == "broadcast" {
		n := 0
		for _, p := range s.sessions {
			if p.Status == "running" && p.Permission == "" && p.send(r.Text, r.Prefix) == nil {
				s.nameFirst(p, r)
				n++
			}
		}
		c.notice = fmt.Sprintf("Queued for %d sessions", n)
		return nil
	}
	if r.Op == "resize" {
		c.w, c.h = min(500, max(1, r.Width)), min(200, max(1, r.Height))
		r.ID = c.active
	}
	if r.Op == "select" || r.Op == "resize" {
		if r.ID == "" {
			c.active = ""
			return nil
		}
	}
	rows := s.sessions
	for _, room := range s.rooms {
		for _, p := range room.members {
			if p.ID != r.ID || p.Structured() {
				continue
			}
			switch r.Op {
			case "select", "resize", "key", "paste", "insert", "scroll", "latest", "wheel", "motion", "click", "release":
				rows = []*process{p}
			default:
				return room.nativeRequest(c, p, r)
			}
		}
	}
	for _, p := range rows {
		if p.ID != r.ID {
			continue
		}
		if p.removing {
			return errors.New("session removal in progress")
		}
		if p.Desk.Archived && (r.Op == "resume" || r.Op == "restart" || r.Op == "send") {
			return errors.New("unarchive this session first")
		}
		if r.Op == "forget" || r.Op == "stop" || r.Op == "restart" || r.Op == "cwd" || r.Op == "model" {
			for _, other := range s.sessions {
				if other.QueuedBy == p.ID {
					other.cancelPlanned()
				}
			}
		}
		if r.Op == "forget" {
			if p.room != nil {
				return errors.New("remove participants from their room")
			}
			if p.cancelName != nil {
				p.cancelName()
				p.cancelName = nil
			}
			p.restart, p.Naming, p.removing = false, false, true
			if p.PID == 0 {
				return s.forget(p)
			}
			s.terminate(p)
			return nil
		}
		switch r.Op {
		case "select", "resize":

			c.active = p.ID
			if r.Op == "select" && p.room == nil {
				p.Desk.Opened = time.Now().UnixMilli()
				if err := s.persistDesk(p); err != nil {
					return err
				}
			}
			p.w, p.h = c.w, c.h
			if p.vt != nil && p.PID != 0 && (p.vt.Width() != c.w || p.vt.Height() != c.h) {

				s.resizeTerminal(p, c.w, c.h)
				return pty.Setsize(p.file, p.size())
			}
		case "scroll":
			p.scroll(c, r.Delta)
		case "latest":
			*c.position(p.ID) = position{}
		case "draft":
			p.Draft = r.Text
		case "rename":
			if p.cancelName != nil {
				p.cancelName()
				p.cancelName = nil
			}
			p.Untitled, p.Naming, p.NameNote = false, false, ""
			p.Title = s.named(p, r.Text)
			s.save()
		case "clear":
			if p.vt != nil {
				if p.PID == 0 {
					p.vt = nil
				} else {
					p.rows = nil
					p.head = 0
					p.vt.ClearScrollback()
					if _, err := p.vt.WriteString("\x1b[2J\x1b[H"); err != nil {
						return err
					}
				}
			}
			if p.rpc != nil {
				p.rpc.history = nil
				p.rpc.toolIndex.reset()
			}
			p.historyLoaded = true
			s.deleteHistory("session", p.ID)
			*c.position(p.ID) = position{}
		case "model", "cwd", "restart", "resume", "stop":
			if r.Op == "resume" && p.PID != 0 {
				return errors.New("already running")
			}
			if r.Op == "restart" {
				s.resetConversation(p)
			}
			if r.Op == "model" {
				if _, err := adapters.Args(p.AgentID, r.Text); err != nil {
					return err
				}
				p.Model = r.Text
			}
			if r.Op == "cwd" {
				if info, err := os.Stat(r.Text); err != nil || !info.IsDir() {
					return errors.New("invalid directory")
				}
				p.Desk.Grant, p.Desk.Access, p.Desk.Origin, p.Desk.Standalone = "", "", "", false
				if err := s.persistDesk(p); err != nil {
					return err
				}
				p.CWD = r.Text
				if !p.Structured() {
					p.setPTYSession("")
					p.ptyTranscript = ""
				}
			}
			s.save()
			if p.PID == 0 {
				if r.Op == "stop" {
					return errors.New("already stopped")
				}
				if r.Op == "resume" || r.Op == "restart" {
					p.w, p.h = c.w, c.h
					return s.launch(p)
				}
				return nil
			}
			p.restart = r.Op != "stop"
			if p.Status == "stopping" {
				return nil
			}
			s.terminate(p)
		case "send":
			*c.position(p.ID) = position{}
			if err := p.send(r.Text, r.Prefix); err != nil {
				return err
			}
			s.nameFirst(p, r)
			return nil
		case "click", "wheel", "release", "motion":
			if r.Op == "wheel" && p.vt != nil && (!p.mouse() || r.Mouse.Mod.Contains(uv.ModAlt) || c.position(p.ID).offset > 0) {
				if p.vt.IsAltScreen() && !r.Mouse.Mod.Contains(uv.ModAlt) && c.position(p.ID).offset == 0 {
					return nil
				}
				delta := 3
				if r.Mouse.Button == uv.MouseWheelDown {
					delta = -3
				}
				p.scroll(c, delta)
				return nil
			}
			if c.position(p.ID).offset > 0 {
				return nil
			}
			if p.vt == nil || p.Status != "running" {
				return nil
			}
			switch r.Op {
			case "click":
				if p.room == nil {
					p.promptTicket = rand.Text()
				}
				p.vt.SendMouse(uv.MouseClickEvent(r.Mouse))
			case "wheel":
				p.vt.SendMouse(uv.MouseWheelEvent(r.Mouse))
			case "release":
				p.vt.SendMouse(uv.MouseReleaseEvent(r.Mouse))
			case "motion":
				p.vt.SendMouse(uv.MouseMotionEvent(r.Mouse))
			}
		case "prompt":
			if c.active != p.ID || p.Structured() || p.PID == 0 || p.vt == nil || p.Status != "running" || p.Busy || c.position(p.ID).offset != 0 || p.promptTicket == "" || r.Token != p.promptTicket {
				return errors.New("terminal changed · verify an empty prompt and review again")
			}
			if strings.TrimSpace(r.Text) == "" || strings.IndexFunc(r.Text, unicode.IsControl) >= 0 || strings.HasPrefix(strings.TrimSpace(r.Text), "/") {
				return errors.New("use one line of plain prompt text")
			}
			if err := p.send(r.Text, ""); err != nil {
				return err
			}
			s.nameFirst(p, r)
			c.notice = "Prompt queued · check terminal for acceptance"
		case "insert":
			if c.active != p.ID || p.Structured() || p.vt == nil || p.Status != "running" || p.Busy || c.position(p.ID).offset != 0 || r.Target != fmt.Sprint(p.PID) {
				return errors.New("return to a live, idle terminal and review again")
			}
			if len(r.Text) > 128*1024 || strings.IndexFunc(r.Text, unicode.IsControl) >= 0 || strings.TrimSpace(r.Text) == "" {
				return errors.New("invalid terminal prefix")
			}
			if len(p.in) >= cap(p.in)-8 {
				return errors.New("agent input queue full")
			}
			p.promptTicket = rand.Text()
			p.vt.Paste(r.Text)
		case "key", "paste", "interrupt":
			if p.PID != 0 && len(p.in) >= cap(p.in)-8 {
				return errors.New("agent input queue full")
			}
			if p.Status != "running" {
				return errors.New("session stopped")
			}
			if p.rpc != nil {
				return p.interrupt()
			}
			*c.position(p.ID) = position{}
			if p.room == nil {
				p.promptTicket = rand.Text()
			}
			switch r.Op {
			case "paste":
				p.vt.Paste(r.Text)
			case "interrupt":
				p.vt.SendText("\x03")
			default:
				p.vt.SendKey(r.Key)
			}
		default:
			return errors.New("unknown operation")
		}
		return nil
	}
	return errors.New("select a session first")
}

func (p *process) size() *pty.Winsize { return &pty.Winsize{Cols: uint16(p.w), Rows: uint16(p.h)} }

func (p *process) send(text, prefix string) error {
	if p.Status != "running" {
		return errors.New("session stopped")
	}
	if p.rpc != nil {
		return p.submit(text, prefixed(prefix, text))
	}
	if prefix != "" && !strings.HasPrefix(strings.TrimSpace(text), "/") {
		text = prefixed(prefix, text)
	}
	var err error
	if text, err = nativeText(text); err != nil {
		return err
	}
	text = p.forPaste(text)
	// Keep reviewed text and its terminating key together. A full writer
	// queue must leave the review ticket valid for a deliberate retry.
	if strings.Contains(text, "\n") {
		text = ansi.BracketedPasteStart + text + ansi.BracketedPasteEnd
	}
	select {
	case p.in <- text + "\r":
		if p.room == nil {
			p.promptTicket = rand.Text()
		}
		return nil
	default:
		return errors.New("agent input queue full")
	}
}

func (s *hub) launch(p *process) (err error) {
	if p.hub == nil {
		p.hub = s
	}
	p.DispatchID = rand.Text()
	p.started = time.Time{}
	p.Limits = session.LimitsSnapshot{}
	p.reportedModel = ""
	p.Phase, p.Models, p.Tokens, p.Used, p.Window = "", nil, 0, 0, 0
	p.Status, p.Detail, p.Permission, p.RequestID, p.Busy = "starting", "", "", "", false
	defer func() {
		if err != nil {
			p.Status, p.Detail = "error", err.Error()
		}
	}()
	p.resumeConfirm = nil
	args, err := adapters.Args(p.AgentID, p.Model)
	if err != nil {
		return err
	}
	var resumeTemplate *adapters.ResumeTemplate
	inferredResume := false
	if !p.Structured() && p.ptySession != "" {
		if resumeArgs, tpl, inferred, ok := s.resumeArgsFor(p); ok {
			args, resumeTemplate, inferredResume = resumeArgs, tpl, inferred
		}
	}
	cmd := exec.Command(p.Executable, args...)
	cmd.Dir = p.CWD
	cmd.Env = append(cmd.Environ(), "AGENTIC_SESSION_ID="+p.ID, "AGENTIC_AGENT_ID="+p.AgentID, "TERM=xterm-256color", "COLORTERM=truecolor")
	var output io.ReadCloser
	var input io.WriteCloser
	if p.Structured() {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if output, err = cmd.StdoutPipe(); err != nil {
			return err
		}
		if input, err = cmd.StdinPipe(); err != nil {
			return err
		}
		if err = cmd.Start(); err != nil {
			return err
		}
		p.reportedModel = ""
		s.ensureHistory(p)
		history := p.rpc.history
		p.rpc = &conversation{history: history, resume: p.agentSession, resuming: p.agentSession != ""}
		p.Initializing = true
	} else {
		if p.w < 1 || p.h < 1 {
			p.w, p.h = 80, 24
		}
		p.file, err = pty.StartWithSize(cmd, p.size())
		if err != nil {
			return err
		}
		input, output = p.file, p.file
		p.terminal = newTerminal(p.w, p.h, s.limit)
		p.promptTicket = rand.Text()
		for c := range s.clients {
			delete(c.views, p.ID)
		}
	}
	p.cmd, p.PID, p.Status = cmd, cmd.Process.Pid, "running"
	if !p.Structured() && inferredResume && resumeTemplate != nil {
		proposal := adapters.CloneResumeTemplate(*resumeTemplate)
		confirm := adapters.CloneResumeTemplate(*resumeTemplate)
		p.ptyProposal = &proposal
		p.ptyInferred = true
		p.resumeConfirm = &confirm
	} else if !p.Structured() && p.ptyInferred && !inferredResume {
		p.ptyInferred = false
	}
	p.in, p.done = make(chan string, 128), make(chan struct{})
	go s.writeInput(p, input, p.in, p.done)
	if p.rpc != nil {
		p.initialize()
	} else {
		go terminalInput(p.vt, p.in, p.done)
	}
	go s.pump(p, output, cmd)
	return nil
}

// Drain terminal queries independently. A stalled child must never block
// the hub while another session is receiving output.
func terminalInput(vt *cvt.Emulator, in chan<- string, done <-chan struct{}) {
	b := make([]byte, 4*32768+16)
	for {
		n, err := vt.Read(b)
		if err != nil {
			return
		}
		select {
		case <-done:
			return
		case in <- string(b[:n]):
		default:
		}
	}
}
func (s *hub) writeInput(p *process, w io.WriteCloser, in <-chan string, done <-chan struct{}) {
	defer func() { _ = w.Close() }()
	for {
		select {
		case <-done:
			return
		case b := <-in:
			n, err := io.WriteString(w, b)
			if err == nil && n != len(b) {
				err = io.ErrShortWrite
			}
			if err != nil {
				s.mu.Lock()
				if p.done == done && p.PID != 0 && p.Status == "running" {
					p.transportFailure(err)
					if p.room != nil {
						p.clearTurn()
						p.room.advance(p)
					}
					s.notify()
				}
				s.mu.Unlock()
				return
			}
		}
	}
}

func (s *hub) pump(p *process, r io.ReadCloser, cmd *exec.Cmd) {
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		if p.rpc != nil {
			scan := bufio.NewScanner(r)
			scan.Buffer(nil, 8<<20)
			for scan.Scan() {
				s.mu.Lock()
				p.receive(scan.Bytes())
				if p.room != nil {
					p.room.advance(p)
				}
				s.notify()
				s.mu.Unlock()
			}
			if scan.Err() != nil {
				_ = cmd.Process.Kill()
			}
			return
		}
		buf := make([]byte, 16384)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				s.mu.Lock()
				s.writeTerminal(p, buf[:n])
				p.Activity = time.Now()
				p.observeOutput()
				for c := range s.clients {
					if c.active == p.ID {
						c.signal()
					}
				}
				s.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	err := cmd.Wait()
	select {
	case <-finished:
	case <-time.After(300 * time.Millisecond):
		_ = r.Close()
		<-finished
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var transcript string
	if !p.Structured() && p.vt != nil {
		transcript = p.transcript(32 * 1024)
	}
	p.expireAll()
	close(p.done)
	if p.vt != nil {
		_ = p.vt.Close()
	}
	if err != nil && p.Status != "stopping" {
		p.Status, p.Detail = "error", err.Error()
	} else {
		p.Status = "stopped"
	}
	p.Initializing = false
	p.PID, p.Busy, p.Permission, p.RequestID = 0, false, "", ""
	p.resumeConfirm = nil
	if p.room != nil {
		p.clearTurn()
		p.room.advance(p)
	}
	if p.removing {
		if err := s.forget(p); err != nil {
			for c := range s.clients {
				c.notice = err.Error()
			}
		}
		s.notify()
		s.checkIdle()
		return
	}
	if !p.restart && !p.Structured() {
		if transcript == "" || !adapters.HasResumeHint(transcript) {
			if p.ptyTranscript != "" {
				transcript = p.ptyTranscript
			}
		}
		if transcript != "" {
			s.capturePTYSession(p, transcript)
		}
	}
	if p.restart {
		p.restart = false
		if err := s.launch(p); err != nil && p.room != nil {
			p.room.note(p.Title + " · restart failed · " + err.Error())
		}
	}
	s.notify()
	s.checkIdle()
}

func (s *hub) terminate(p *process) {
	if p.PID == 0 || p.Status == "stopping" {
		return
	}
	p.cancelPlanned()
	p.Status = "stopping"
	_ = syscall.Kill(-p.PID, syscall.SIGTERM)
	cmd := p.cmd
	time.AfterFunc(2*time.Second, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if p.cmd == cmd && p.PID != 0 {
			_ = syscall.Kill(-p.PID, syscall.SIGKILL)
		}
	})
}

// Finish removal only after Wait has reaped the process and drained its output.
// Keeping the process registered also keeps the supervisor alive during SIGTERM.
func (s *hub) forget(p *process) error {
	i := slices.Index(s.sessions, p)
	if i < 0 || p.PID != 0 {
		return errors.New("session still active or already removed")
	}
	if s.store != nil {
		if err := s.store.DeleteSession(p.ID); err != nil {
			p.removing = false
			return fmt.Errorf("session stopped, retry removal: %w", err)
		}
	}
	s.sessions = slices.Delete(s.sessions, i, i+1)
	for c := range s.clients {
		delete(c.views, p.ID)
		if c.active == p.ID {
			c.active = ""
		}
	}
	return nil
}
