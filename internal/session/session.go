// Package session defines the dashboard/supervisor wire protocol.
package session

import (
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/discovery"
	"github.com/golune/agentic/internal/utility"
)

// Session is a value snapshot, never a pointer to mutable process state.
type Session struct {
	DispatchID, QueuedBy                                        string
	Desk                                                        Workspace
	NameNote                                                    string
	Limits                                                      LimitsSnapshot
	Untitled, Naming                                            bool
	Policy                                                      Policy
	Archived, Paused                                            bool
	Pending, Running                                            []string
	Spent, Cost                                                 int64
	Shared                                                      bool
	Members                                                     []Member
	Speaker                                                     string
	Phase                                                       string
	Tokens, Used, Window                                        int64
	Models                                                      []string
	ID, UUID, Title, AgentID, AgentName, Executable, CWD, Model string
	Status, Detail, Draft, Permission, RequestID                string
	PID                                                         int
	Activity                                                    time.Time
	Busy, Initializing                                          bool
	// ResumeProposal asks the user to confirm an inferred PTY resume.
	ResumeProposal *adapters.ResumeTemplate `json:"resume_proposal,omitempty"`
}

func (s Session) Structured() bool {
	return s.Shared || adapters.For(s.AgentID).Protocol != adapters.Native
}
func (s Session) ACP() bool { return adapters.For(s.AgentID).Protocol == adapters.ACP }

type LimitWindow struct {
	UsedPercent                  *float64
	WindowDurationMins, ResetsAt int64
}
type LimitsSnapshot struct{ Primary, Secondary LimitWindow }

type Member struct {
	Limits                         LimitsSnapshot
	Assignment                     string
	ID, AgentID                    string
	Name, Agent, Model, State, CWD string
	Profile                        Profile
	Tokens, Used, Window           int64
	PID                            int
	Models                         []string
	// ResumeProposal asks the user to confirm an inferred PTY resume.
	ResumeProposal *adapters.ResumeTemplate `json:"resume_proposal,omitempty"`
}

type Request struct {
	Chat                       bool
	Origin                     string
	Answers                    map[string]string
	Attach                     bool
	Utility                    *utility.Config            `json:",omitempty"`
	LearnedResumes             *[]adapters.ResumeTemplate `json:",omitempty"`
	CustomAgents               *[]adapters.CustomAgent    `json:",omitempty"`
	Defaults                   *Policy
	Mode                       string
	Relay                      bool
	Prefix, Target             string
	Rounds                     int
	Title, Model               string
	CWD                        string
	Op, ID, Text, Token, Draft string
	Agent                      discovery.Agent
	Width, Height, Delta       int
	Key                        uv.KeyPressEvent
	Mouse                      uv.Mouse
}

type Message struct {
	CreatedMs                          int64 `json:",omitempty"`
	ID                                 uint64
	Role, Text, Speaker, Avatar, Color string
	Cycle, Turn                        int
	// ACP tool call lifecycle. All fields are value types so messages stay
	// comparable and cache-friendly. Identity is the triple below; tool call
	// IDs are never assumed to be globally unique.
	ToolCallID, ToolOwner, ToolSession        string
	ToolTitle, ToolName, ToolKind, ToolStatus string
	ToolInput, ToolOutput, ToolError          string
	ToolContent, ToolLocations, ToolRawOutput string
	ToolCWD                                   string
	ToolStartedMs, ToolEndedMs                int64
	ToolExitCode                              int
	ToolHasExit                               bool
}
type Snapshot struct {
	Inbox                                        []Attention
	Decisions                                    []Decision
	PromptTicket                                 string
	Terminal                                     *Session
	RoomID, TurnToken, PendingPrompt             string
	Inspection                                   string
	Alternate, MouseReporting, AllMotion, Unread bool
	Sessions, Rooms                              []Session
	Active, Notice                               string
	Lines                                        []string
	Messages                                     []Message
	Offset                                       int
	CursorX, CursorY                             int
	CursorVisible                                bool
}

// State only claims a turn phase if the integration reported one.
func (s Session) State() string {
	switch {
	case s.Archived:
		return "archived"
	case s.Paused:
		return "paused"
	case s.Status == "error":
		return "failed"
	case s.PID == 0 && !s.Shared:
		return "offline"
	case s.Status == "stopping":
		return "stopping"
	case s.Initializing:
		return "connecting"
	case s.Permission != "":
		return "approval"
	case !s.Structured() && !s.Busy:
		return "PTY"
	case s.Phase != "":
		return s.Phase
	case s.Busy:
		return "working"
	default:
		return "idle"
	}
}
