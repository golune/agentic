package adapters

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kilocode/agentic/internal/discovery"
)

// CustomProtocol is one protocol selected for a custom integration. Args, when
// non-nil (including an explicit empty slice), overrides the integration's
// shared launch arguments for this protocol.
type CustomProtocol struct {
	Protocol Protocol `json:"protocol"`
	Args     []string `json:"args,omitempty"`
	// ArgsSet records an explicit (possibly empty) protocol-specific override.
	ArgsSet bool `json:"args_set,omitempty"`
}

// CustomAgent is a user-registered integration persisted in config.
type CustomAgent struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Executable string           `json:"executable"`
	Args       []string         `json:"args,omitempty"`
	Protocols  []CustomProtocol `json:"protocols"`
	// Model advertises explicit model selection for the PTY mode. The model
	// flag defaults to --model.
	Model     bool   `json:"model,omitempty"`
	ModelFlag string `json:"model_flag,omitempty"`
}

// CloneCustomAgent copies slice fields.
func CloneCustomAgent(c CustomAgent) CustomAgent {
	c.Args = append([]string(nil), c.Args...)
	out := make([]CustomProtocol, len(c.Protocols))
	for i, p := range c.Protocols {
		out[i] = p
		if p.Args != nil {
			out[i].Args = append([]string{}, p.Args...)
		} else if p.ArgsSet {
			out[i].Args = []string{}
		}
	}
	c.Protocols = out
	return c
}

// EffectiveArgs returns the launch arguments for one selected protocol.
func EffectiveArgs(c CustomAgent, p CustomProtocol) []string {
	if p.ArgsSet || p.Args != nil {
		return append([]string(nil), p.Args...)
	}
	return append([]string(nil), c.Args...)
}

// CloneCustomAgents copies a custom integration list.
func CloneCustomAgents(list []CustomAgent) []CustomAgent {
	if list == nil {
		return nil
	}
	out := make([]CustomAgent, len(list))
	for i, c := range list {
		out[i] = CloneCustomAgent(c)
	}
	return out
}

func customModeID(base string, protocol Protocol) string {
	switch protocol {
	case ACP:
		return base + "-acp"
	case RPC:
		return base + "-rpc"
	default:
		return base
	}
}

// CustomAgentModes returns the selectable mode IDs for a custom integration.
func CustomAgentModes(c CustomAgent) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range c.Protocols {
		id := customModeID(c.ID, p.Protocol)
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// ParseArgs splits a conservative argv string without invoking a shell.
// Single quotes, double quotes and backslash escapes are supported.
func ParseArgs(input string) ([]string, error) {
	if len(input) > 4096 || strings.IndexFunc(input, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return nil, errors.New("launch arguments contain control characters or are too long")
	}
	var out []string
	var cur strings.Builder
	inToken := false
	quote := rune(0)
	escaped := false
	flush := func() {
		if inToken {
			out = append(out, cur.String())
			cur.Reset()
			inToken = false
		}
	}
	for _, r := range input {
		if escaped {
			cur.WriteRune(r)
			inToken = true
			escaped = false
			continue
		}
		if quote != 0 {
			if r == '\\' && quote == '"' {
				escaped = true
				continue
			}
			if r == quote {
				quote = 0
				inToken = true
				continue
			}
			cur.WriteRune(r)
			inToken = true
			continue
		}
		switch {
		case r == '\\':
			escaped = true
			inToken = true
		case r == '\'' || r == '"':
			quote = r
			inToken = true
		case unicode.IsSpace(r):
			flush()
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}
	if escaped || quote != 0 {
		return nil, errors.New("unterminated quote or escape in launch arguments")
	}
	flush()
	if len(out) > 64 {
		return nil, errors.New("too many launch arguments")
	}
	for _, a := range out {
		if a == "" || len(a) > 1024 || !utf8.ValidString(a) {
			return nil, errors.New("launch arguments must be non-empty valid UTF-8 values")
		}
	}
	return out, nil
}

// FormatArgs renders argv for display and editing and round-trips through
// ParseArgs.
func FormatArgs(args []string) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		if a != "" && !strings.ContainsAny(a, " \t\n\"'\\") {
			parts = append(parts, a)
			continue
		}
		var b strings.Builder
		b.WriteByte('"')
		for _, r := range a {
			if r == '"' || r == '\\' {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		b.WriteByte('"')
		parts = append(parts, b.String())
	}
	return strings.Join(parts, " ")
}

// ParseProtocols parses the interactive protocol field:
//
//	PTY, ACP=--acp, RPC=--rpc app-server
//
// Anything after "=" is the protocol-specific launch arguments override.
func ParseProtocols(input string) ([]CustomProtocol, error) {
	parts := strings.Split(input, ",")
	var out []CustomProtocol
	seen := map[Protocol]bool{}
	for _, raw := range parts {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		name, argText, hasArgs := strings.Cut(raw, "=")
		name = strings.ToUpper(strings.TrimSpace(name))
		var proto Protocol
		switch name {
		case "PTY", "NATIVE":
			proto = Native
		case "ACP":
			proto = ACP
		case "RPC":
			proto = RPC
		default:
			return nil, fmt.Errorf("unknown protocol %q · use PTY, ACP or RPC", strings.TrimSpace(name))
		}
		if seen[proto] {
			return nil, fmt.Errorf("protocol %s listed more than once", proto)
		}
		seen[proto] = true
		entry := CustomProtocol{Protocol: proto}
		if hasArgs {
			args, err := ParseArgs(strings.TrimSpace(argText))
			if err != nil {
				return nil, err
			}
			if args == nil {
				args = []string{}
			}
			entry.Args = args
			entry.ArgsSet = true
		}
		out = append(out, entry)
	}
	if len(out) == 0 {
		return nil, errors.New("select at least one protocol: PTY, ACP or RPC")
	}
	return out, nil
}

// FormatProtocols renders a protocol selection for the edit workflow.
func FormatProtocols(protocols []CustomProtocol) string {
	parts := make([]string, 0, len(protocols))
	for _, p := range protocols {
		s := string(p.Protocol)
		if p.ArgsSet || p.Args != nil {
			s += "=" + FormatArgs(p.Args)
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}

// ResolveExecutable finds an executable on PATH or validates an absolute or
// relative path. It never runs the executable.
func ResolveExecutable(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("executable is required")
	}
	if strings.IndexFunc(input, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return "", errors.New("executable contains control characters")
	}
	if strings.HasPrefix(input, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			input = filepath.Join(home, input[2:])
		}
	}
	var candidates []string
	if strings.ContainsAny(input, `/\`) {
		abs, err := filepath.Abs(input)
		if err != nil {
			return "", err
		}
		candidates = []string{abs}
	} else {
		if filepath.IsAbs(input) {
			candidates = []string{input}
		} else {
			path, err := exec.LookPath(input)
			if err != nil {
				return "", fmt.Errorf("%s was not found on PATH · install it or enter an absolute path", input)
			}
			if abs, err := filepath.Abs(path); err == nil {
				path = abs
			}
			candidates = []string{path}
		}
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return "", fmt.Errorf("executable not found: %s", candidate)
			}
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("executable is not a regular file: %s", candidate)
		}
		if info.Mode()&0o111 == 0 {
			return "", fmt.Errorf("file is not executable: %s", candidate)
		}
		return filepath.Clean(candidate), nil
	}
	return "", fmt.Errorf("executable not found: %s", input)
}

func validCustomID(id string) bool {
	if id == "" || len(id) > 64 || id[0] == '-' {
		return false
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// CustomID derives a stable slug from a display name and avoids collisions
// with built-in IDs, protocol mode IDs and existing custom integrations.
func CustomID(name string, existing []CustomAgent) string {
	base := slug(name)
	if base == "" {
		base = "agent"
	}
	candidate := base
	for n := 2; ; n++ {
		if !customIDTaken(candidate, existing) {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, n)
	}
}

func slug(name string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 48 {
		out = strings.Trim(out[:48], "-")
	}
	return out
}

func reservedID(id string) bool {
	if id == "" {
		return true
	}
	if _, ok := builtinProfiles[id]; ok {
		return true
	}
	if discoveryBuiltinIDs[id] || discoveryKnownAliases[id] {
		return true
	}
	return false
}

var (
	discoveryBuiltinIDs   = map[string]bool{}
	discoveryKnownAliases = map[string]bool{}
)

func init() {
	for id := range discovery.Builtins {
		discoveryBuiltinIDs[id] = true
	}
	for alias := range discovery.KnownAgents {
		discoveryKnownAliases[alias] = true
	}
}

func customIDTaken(id string, existing []CustomAgent) bool {
	if reservedID(id) {
		return true
	}
	for _, c := range existing {
		if c.ID == id {
			return true
		}
		for _, mode := range CustomAgentModes(c) {
			if mode == id {
				return true
			}
		}
	}
	for _, suffix := range []string{"-acp", "-rpc"} {
		if reservedID(id + suffix) {
			return true
		}
		for _, c := range existing {
			if c.ID == id+suffix {
				return true
			}
			for _, mode := range CustomAgentModes(c) {
				if mode == id+suffix {
					return true
				}
			}
		}
	}
	return false
}

// ValidateCustomAgent validates an integration before registration, including
// current executable availability. When editingID is non-empty, that existing
// entry is ignored for uniqueness checks.
func ValidateCustomAgent(c CustomAgent, existing []CustomAgent, editingID string) error {
	return validateCustomAgent(c, existing, editingID, true)
}

// ValidateStoredCustomAgent validates the persisted shape without requiring the
// executable to be present. This keeps an integration configurable when its
// binary is temporarily unavailable.
func ValidateStoredCustomAgent(c CustomAgent, existing []CustomAgent, editingID string) error {
	return validateCustomAgent(c, existing, editingID, false)
}

func validateCustomAgent(c CustomAgent, existing []CustomAgent, editingID string, checkExecutable bool) error {
	if len(c.Protocols) > 3 {
		return errors.New("at most three protocols can be selected")
	}
	if !validCustomID(c.ID) {
		return errors.New("custom agent ID must use lowercase letters, digits and hyphens")
	}
	name := strings.TrimSpace(c.Name)
	if name == "" || len(name) > 80 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return errors.New("agent name is required and must be at most 80 characters")
	}
	if checkExecutable {
		if err := validateExecutablePath(c.Executable); err != nil {
			return err
		}
	} else if err := validateExecutableShape(c.Executable); err != nil {
		return err
	}
	if len(c.Args) > 64 {
		return errors.New("too many launch arguments")
	}
	for _, a := range c.Args {
		if a == "" || len(a) > 1024 || strings.IndexFunc(a, unicode.IsControl) >= 0 {
			return errors.New("launch arguments must be non-empty values without control characters")
		}
	}
	if len(c.Protocols) == 0 {
		return errors.New("select at least one protocol: PTY, ACP or RPC")
	}
	seen := map[Protocol]bool{}
	for _, p := range c.Protocols {
		switch p.Protocol {
		case Native, ACP, RPC:
		default:
			return fmt.Errorf("unknown protocol %q · use PTY, ACP or RPC", p.Protocol)
		}
		if seen[p.Protocol] {
			return fmt.Errorf("protocol %s listed more than once", p.Protocol)
		}
		seen[p.Protocol] = true
		if len(p.Args) > 64 {
			return errors.New("too many protocol launch arguments")
		}
		for _, a := range p.Args {
			if a == "" || len(a) > 1024 || strings.IndexFunc(a, unicode.IsControl) >= 0 {
				return errors.New("protocol launch arguments must be non-empty values without control characters")
			}
		}
	}
	if c.Model && c.ModelFlag != "" && (len(c.ModelFlag) > 64 || strings.IndexFunc(c.ModelFlag, unicode.IsControl) >= 0) {
		return errors.New("invalid model flag")
	}
	// Reject collisions with built-in integrations, built-in mode IDs, aliases
	// and other custom integrations (including their protocol mode IDs).
	others := make([]CustomAgent, 0, len(existing))
	for _, other := range existing {
		if editingID != "" && other.ID == editingID {
			continue
		}
		others = append(others, other)
	}
	ids := append(append([]string(nil), CustomAgentModes(c)...), c.ID)
	for _, id := range ids {
		if id == c.ID && editingID != "" && id == editingID {
			// Editing keeps its own base ID; still ensure it does not collide
			// with built-in integration metadata.
			if reservedID(id) {
				return fmt.Errorf("ID %q is reserved by a built-in integration", id)
			}
		} else if reservedID(id) {
			return fmt.Errorf("ID %q is reserved by a built-in integration", id)
		}
		for _, other := range others {
			if other.ID == id {
				return fmt.Errorf("ID %q is already used by custom agent %q", id, other.Name)
			}
			for _, mode := range CustomAgentModes(other) {
				if mode == id {
					return fmt.Errorf("ID %q collides with custom agent %q", id, other.Name)
				}
			}
		}
	}
	return nil
}

func validateExecutableShape(path string) error {
	if path == "" || !filepath.IsAbs(path) || len(path) > 4096 || strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return errors.New("executable must be a resolved absolute path")
	}
	return nil
}

func validateExecutablePath(path string) error {
	if err := validateExecutableShape(path); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("executable not found: %s", path)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("executable is not a regular file: %s", path)
	}
	if info.Mode()&0o111 == 0 {
		return fmt.Errorf("file is not executable: %s", path)
	}
	return nil
}
