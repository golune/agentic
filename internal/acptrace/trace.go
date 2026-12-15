// Package acptrace writes opt-in ACP tool pipeline diagnostics.
//
// Tracing is disabled unless AGENTIC_TRACE_ACP is set to a file path. It never
// writes to the dashboard terminal. Callers must log metadata, lengths, and
// fingerprints only; never credentials or complete command/output payloads.
package acptrace

import (
	"os"
	"strings"
	"sync"
)

var (
	mu   sync.Mutex
	path string
	file *os.File
)

// Enabled reports whether diagnostics are enabled.
func Enabled() bool { return strings.TrimSpace(os.Getenv("AGENTIC_TRACE_ACP")) != "" }

// Log appends one metadata-only diagnostic line when tracing is enabled.
// Open and write errors are ignored so diagnostics cannot change behavior.
func Log(line string) {
	p := strings.TrimSpace(os.Getenv("AGENTIC_TRACE_ACP"))
	if p == "" {
		return
	}
	line = strings.NewReplacer("\n", " ", "\r", " ").Replace(line)
	mu.Lock()
	defer mu.Unlock()
	if p != path {
		if file != nil {
			_ = file.Close()
			file = nil
		}
		path = p
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err == nil {
			file = f
		}
	}
	if file != nil {
		_, _ = file.WriteString(line + "\n")
	}
}
