// Package session manages agent sessions: their lifecycle, state, output
// buffers, and subscriptions used by the TUI and supervisor.
package session

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/kilocode/agentic/internal/discovery"
)

// Status is the lifecycle status of a session.
type Status string

const (
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusIdle     Status = "idle"
	StatusStopping Status = "stopping"
	StatusStopped  Status = "stopped"
	StatusError    Status = "error"
)

// AllStatuses lists every session status in display order.
var AllStatuses = []Status{StatusStarting, StatusRunning, StatusIdle, StatusStopping, StatusStopped, StatusError}

// ErrNotFound is returned when a session does not exist.
var ErrNotFound = errors.New("session not found")

// ResourceUsage records observed CPU and memory consumption for a session.
type ResourceUsage struct {
	CPUPerc float64   `json:"cpu_perc"`
	MemKB   int64     `json:"mem_kb"`
	Updated time.Time `json:"updated"`
}

// OutputEntry is a single line of session output with metadata.
type OutputEntry struct {
	Time   time.Time `json:"time"`
	Stream string    `json:"stream"` // "stdout", "stderr", "system"
	Text   string    `json:"text"`
}

// Session is an agent execution session.
type Session struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	AgentID      string    `json:"agent_id"`
	AgentName    string    `json:"agent_name"`
	Executable   string    `json:"executable"`
	Basename     string    `json:"basename"`
	CWD          string    `json:"cwd"`
	Model        string    `json:"model"`
	Status       Status    `json:"status"`
	PID          int       `json:"pid"`
	SocketPath   string    `json:"socket_path"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastActivity time.Time `json:"last_activity"`
	// Output is a bounded ring of recent output lines.
	Output             []OutputEntry `json:"output,omitempty"`
	Resources          ResourceUsage `json:"resources"`
	PermissionsPending bool          `json:"permissions_pending"`
	Tags               []string      `json:"tags,omitempty"`
}

// EventType is the kind of session event published to subscribers.
type EventType string

const (
	EventCreated    EventType = "created"
	EventUpdated    EventType = "updated"
	EventDeleted    EventType = "deleted"
	EventOutput     EventType = "output"
	EventStatus     EventType = "status"
	EventResources  EventType = "resources"
	EventPermission EventType = "permission"
)

// Event is published to session subscribers.
type Event struct {
	Type      EventType      `json:"type"`
	ID        string         `json:"id"`
	Session   *Session       `json:"session,omitempty"`
	Output    *OutputEntry   `json:"output,omitempty"`
	Resources *ResourceUsage `json:"resources,omitempty"`
}

// Subscriber receives session events.
type Subscriber interface {
	OnEvent(Event)
}

// Service manages sessions and publishes events to subscribers.
type Service struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	// subsMu guards the subscribers map independently of mu so that event
	// delivery never blocks on a session write lock (which would
	// self-deadlock when publish is invoked from within a locked method).
	subsMu   sync.RWMutex
	subs     map[Subscriber]struct{}
	maxLines int
	log      *slog.Logger
}

// NewService creates a session service with the given output buffer limit.
func NewService(maxLines int, log *slog.Logger) *Service {
	if maxLines <= 0 {
		maxLines = 10000
	}
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		sessions: make(map[string]*Session),
		subs:     make(map[Subscriber]struct{}),
		maxLines: maxLines,
		log:      log,
	}
}

// Create registers a new session and publishes a created event.
func (s *Service) Create(id, title, agentID, agentName, executable, cwd, model string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	sess := &Session{
		ID:           id,
		Title:        title,
		AgentID:      agentID,
		AgentName:    agentName,
		Executable:   executable,
		Basename:     filepath.Base(executable),
		CWD:          cwd,
		Model:        model,
		Status:       StatusStarting,
		CreatedAt:    now,
		UpdatedAt:    now,
		LastActivity: now,
		Output:       []OutputEntry{},
		Resources:    ResourceUsage{Updated: now},
	}
	s.sessions[id] = sess
	s.publish(Event{Type: EventCreated, ID: id, Session: sess.clone()})
	return sess.clone()
}

// CreateSession stores a fully-built session and publishes a created event.
func (s *Service) CreateSession(sess *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess.ID == "" {
		sess.ID = newID()
	}
	now := time.Now()
	sess.CreatedAt = now
	sess.UpdatedAt = now
	sess.LastActivity = now
	if sess.Status == "" {
		sess.Status = StatusStarting
	}
	if sess.Output == nil {
		sess.Output = []OutputEntry{}
	}
	s.sessions[sess.ID] = sess
	s.publish(Event{Type: EventCreated, ID: sess.ID, Session: sess.clone()})
	return nil
}

// SetCWD updates the working directory of a session.
func (s *Service) SetCWD(id, cwd string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.CWD = cwd
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// ClearOutput removes all buffered output for a session.
func (s *Service) ClearOutput(id string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.Output = []OutputEntry{}
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// Get returns the session by ID, or nil and ErrNotFound.
func (s *Service) Get(id string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sess.clone(), nil
}

// List returns all sessions sorted by most recent activity.
func (s *Service) List() []*Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		out = append(out, sess.clone())
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].LastActivity.After(out[i].LastActivity) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// SetStatus updates the session status and publishes an event.
func (s *Service) SetStatus(id string, status Status) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.Status = status
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventStatus, ID: id, Session: clone})
	return nil
}

// SetPID records the process ID for a session.
func (s *Service) SetPID(id string, pid int) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.PID = pid
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// SetSocketPath records the Unix domain socket path for reconnection.
func (s *Service) SetSocketPath(id, path string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.SocketPath = path
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// AppendOutput adds an output line to the session, bounding the buffer.
func (s *Service) AppendOutput(id, stream, text string) {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return
	}
	entry := OutputEntry{Time: time.Now(), Stream: stream, Text: text}
	sess.Output = append(sess.Output, entry)
	if len(sess.Output) > s.maxLines {
		sess.Output = sess.Output[len(sess.Output)-s.maxLines:]
	}
	sess.LastActivity = time.Now()
	sess.UpdatedAt = sess.LastActivity
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventOutput, ID: id, Session: clone, Output: &entry})
}

// SetResources updates observed CPU/memory usage and publishes an event.
func (s *Service) SetResources(id string, cpu float64, memKB int64) {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return
	}
	sess.Resources = ResourceUsage{CPUPerc: cpu, MemKB: memKB, Updated: time.Now()}
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventResources, ID: id, Session: clone, Resources: &clone.Resources})
}

// SetPermissionsPending flags whether the session awaits a permission reply.
func (s *Service) SetPermissionsPending(id string, pending bool) {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return
	}
	if sess.PermissionsPending == pending {
		s.mu.Unlock()
		return
	}
	sess.PermissionsPending = pending
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventPermission, ID: id, Session: clone})
}

// SetModel updates the model assigned to a session.
func (s *Service) SetModel(id, model string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.Model = model
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// Rename changes the session title.
func (s *Service) Rename(id, title string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sess.Title = title
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// AddTag appends a tag to a session.
func (s *Service) AddTag(id, tag string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	for _, t := range sess.Tags {
		if t == tag {
			s.mu.Unlock()
			return nil
		}
	}
	sess.Tags = append(sess.Tags, tag)
	sess.UpdatedAt = time.Now()
	clone := sess.clone()
	s.mu.Unlock()
	s.publish(Event{Type: EventUpdated, ID: id, Session: clone})
	return nil
}

// Delete removes a session and publishes a deleted event.
func (s *Service) Delete(id string) error {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	delete(s.sessions, id)
	s.mu.Unlock()
	s.publish(Event{Type: EventDeleted, ID: id, Session: sess.clone()})
	return nil
}

// Subscribe registers a subscriber for session events.
func (s *Service) Subscribe(sub Subscriber) {
	s.subsMu.Lock()
	defer s.subsMu.Unlock()
	s.subs[sub] = struct{}{}
}

// Unsubscribe removes a subscriber.
func (s *Service) Unsubscribe(sub Subscriber) {
	s.subsMu.Lock()
	defer s.subsMu.Unlock()
	delete(s.subs, sub)
}

// Len returns the number of active sessions.
func (s *Service) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}

func (s *Service) publish(evt Event) {
	s.subsMu.RLock()
	subs := make([]Subscriber, 0, len(s.subs))
	for sub := range s.subs {
		subs = append(subs, sub)
	}
	s.subsMu.RUnlock()
	for _, sub := range subs {
		// Deliver asynchronously to avoid blocking publishers on a slow
		// subscriber (e.g. the TUI).
		go sub.OnEvent(evt)
	}
}

// clone returns a defensive copy of the session.
func (s *Session) clone() *Session {
	if s == nil {
		return nil
	}
	out := *s
	out.Output = append([]OutputEntry{}, s.Output...)
	out.Tags = append([]string{}, s.Tags...)
	return &out
}

// Clone returns a defensive copy of the session (exported for use by other
// packages, e.g. the supervisor).
func (s *Session) Clone() *Session {
	return s.clone()
}

// DiscoverySession fields used when creating a session from an agent.
func FromAgent(a discovery.Agent, cwd, model string) *Session {
	return &Session{
		ID:           newID(),
		Title:        fmt.Sprintf("%s · %s", a.Name, cwd),
		AgentID:      a.ID,
		AgentName:    a.Name,
		Executable:   a.Executable,
		Basename:     a.Basename,
		CWD:          cwd,
		Model:        model,
		Status:       StatusStarting,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		LastActivity: time.Now(),
	}
}

// newID generates a short session id.
func newID() string {
	return fmt.Sprintf("sess-%d", time.Now().UnixNano())
}
