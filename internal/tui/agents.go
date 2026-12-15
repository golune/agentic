package tui

import (
	"os"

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

func executableAvailable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}
