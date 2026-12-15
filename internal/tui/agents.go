package tui

import (
	"github.com/kilocode/agentic/internal/adapters"
)

type agentDraft struct {
	editing    string
	step       int
	name       string
	executable string
	args       []string
	protocols  []adapters.CustomProtocol
}
