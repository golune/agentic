package session

// Workspace contains durable, per-session preferences and measured counters.
// A zero-value workspace never grants permission.
type Workspace struct {
	Standalone                                                     bool
	Chat, Pinned, Archived                                         bool
	Origin, Accent, Access, Grant                                  string
	Created, Opened, Last, Completed, DurationMS, Approved, Denied int64
	Input, Output, Reported                                        int64
}
type Question struct {
	ID, Header, Question string
	IsSecret             bool
	Options              []struct{ Label, Description string }
}
type Attention struct {
	CanGrant                                                       bool
	ID, SessionID, Member, Transport, Description, Directory, Kind string
	Created                                                        int64
	Questions                                                      []Question
}
type Decision struct {
	SessionID, Title, Kind, Outcome string
	At                              int64
}

var Accents = []string{"Blue", "Orange", "Purple", "Teal", "Pink", "Green", "Yellow"}
