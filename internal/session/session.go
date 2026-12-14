// Package session defines the dashboard/supervisor wire protocol.
package session

import (
	"strings"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/kilocode/agentic/internal/discovery"
)

// Session is a value snapshot, never a pointer to mutable process state.
type Session struct {
	ID, Title, AgentID, AgentName, Executable, CWD, Model string
	Status, Detail, Draft, Permission, RequestID          string
	PID                                                   int
	Activity                                              time.Time
	Busy, Initializing                                    bool
}

func (s Session) Structured() bool { return s.AgentID == "codex-rpc" || s.ACP() }
func (s Session) ACP() bool        { return strings.HasSuffix(s.AgentID, "-acp") }

type Request struct {
	Op, ID, Text, Token, Draft string
	Agent                      discovery.Agent
	Width, Height, Delta       int
	Key                        uv.KeyPressEvent
	Mouse                      uv.Mouse
}

type Message struct{ Role, Text string }
type Snapshot struct {
	Sessions         []Session
	Active, Notice   string
	Lines            []string
	Messages         []Message
	Offset           int
	CursorX, CursorY int
	CursorVisible    bool
}
