package discovery

// Protocol identifies how Agentic talks to an agent integration.
type Protocol string

const (
	// Native runs the CLI in a pseudo-terminal (PTY).
	Native Protocol = "PTY"
	// ACP uses the Agent Client Protocol over stdio.
	ACP Protocol = "ACP"
	// RPC uses Agentic's JSON-RPC app-server adapter over stdio.
	RPC Protocol = "RPC"
)

