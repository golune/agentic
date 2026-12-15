package adapters

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	SessionPlaceholder = "{session}"
	ModelPlaceholder   = "{model}"
)

// ResumeTemplate is a validated, argv-safe way to resume a PTY agent. It is
// associated with one executable and invocation structure and contains a
// placeholder instead of a literal session identifier.
type ResumeTemplate struct {
	Executable string   `json:"executable"`
	Invocation []string `json:"invocation,omitempty"`
	AgentID    string   `json:"agent_id,omitempty"`
	Args       []string `json:"args"`
	Pattern    string   `json:"extract_pattern"`
}

// Invocation returns the base agent arguments with any model value replaced by
// a stable placeholder. It identifies the invocation structure for learning.
func Invocation(id, model string) []string {
	args, err := Args(id, model)
	if err != nil || len(args) == 0 {
		return nil
	}
	out := append([]string(nil), args...)
	if model != "" {
		for i := range out {
			if i > 0 && out[i-1] == "--model" && out[i] == model {
				out[i] = ModelPlaceholder
				break
			}
		}
	}
	return out
}

func validAgentID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	if strings.IndexFunc(id, unicode.IsControl) >= 0 {
		return false
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' || r == ':' {
			continue
		}
		return false
	}
	return true
}

func validArgChar(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
		return true
	}
	return strings.ContainsRune("._:/=+@,-", r)
}

// validArgTemplate checks one resume argument template. Only the two known
// placeholders and conservative argument characters are accepted.
func validArgTemplate(arg string) bool {
	if arg == "" || len(arg) > 256 || strings.IndexFunc(arg, unicode.IsControl) >= 0 {
		return false
	}
	rest := arg
	for {
		i := strings.IndexByte(rest, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(rest[i:], '}')
		if j < 0 {
			return false
		}
		if ph := rest[i : i+j+1]; ph != SessionPlaceholder && ph != ModelPlaceholder {
			return false
		}
		rest = rest[i+j+1:]
	}
	cleaned := strings.ReplaceAll(strings.ReplaceAll(arg, SessionPlaceholder, ""), ModelPlaceholder, "")
	for _, r := range cleaned {
		if !validArgChar(r) {
			return false
		}
	}
	return true
}

// ValidateArgsTemplate verifies that an inferred or learned argument template
// has exactly one session placeholder and no unsafe argument shape.
func ValidateArgsTemplate(args []string) bool {
	if len(args) == 0 || len(args) > 32 {
		return false
	}
	sessions := 0
	for _, arg := range args {
		if !validArgTemplate(arg) {
			return false
		}
		sessions += strings.Count(arg, SessionPlaceholder)
	}
	return sessions == 1
}

// ValidExtractPattern verifies that a pattern compiles and has one capture
// group for the session identifier.
func ValidExtractPattern(pattern string) bool {
	if pattern == "" || len(pattern) > 512 || strings.IndexFunc(pattern, unicode.IsControl) >= 0 {
		return false
	}
	re, err := regexp.Compile(pattern)
	return err == nil && re.NumSubexp() == 1
}

// Validate reports whether this template is safe to store and use.
func (t ResumeTemplate) Validate() bool {
	if t.Executable == "" || len(t.Executable) > 4096 || !filepath.IsAbs(t.Executable) || strings.IndexFunc(t.Executable, unicode.IsControl) >= 0 {
		return false
	}
	if t.AgentID != "" && !validAgentID(t.AgentID) {
		return false
	}
	if len(t.Invocation) > 16 {
		return false
	}
	for _, arg := range t.Invocation {
		if !validArgTemplate(arg) || strings.Contains(arg, SessionPlaceholder) {
			return false
		}
	}
	if !ValidateArgsTemplate(t.Args) || !ValidExtractPattern(t.Pattern) {
		return false
	}
	return true
}

// SameTarget reports whether the template is associated with this executable,
// agent and invocation structure.
func (t ResumeTemplate) SameTarget(executable, agentID string, invocation []string) bool {
	return t.Executable == executable && t.AgentID == agentID && slices.Equal(t.Invocation, invocation)
}

// ExpandTemplate substitutes a validated session identifier and optional model
// into the stored argument template. It never runs a shell.
func ExpandTemplate(t ResumeTemplate, sessionID, model string) ([]string, bool) {
	if !t.Validate() || !ValidSessionID(sessionID) {
		return nil, false
	}
	usesModel := false
	for _, arg := range t.Args {
		if strings.Contains(arg, ModelPlaceholder) {
			usesModel = true
			break
		}
	}
	if usesModel {
		if model == "" || len(model) > 256 || strings.IndexFunc(model, unicode.IsControl) >= 0 {
			return nil, false
		}
		for _, r := range model {
			if !validArgChar(r) {
				return nil, false
			}
		}
	}
	out := make([]string, 0, len(t.Args))
	for _, arg := range t.Args {
		value := strings.ReplaceAll(arg, SessionPlaceholder, sessionID)
		if usesModel {
			value = strings.ReplaceAll(value, ModelPlaceholder, model)
		}
		if value == "" || len(value) > 512 || strings.ContainsAny(value, "{}") {
			return nil, false
		}
		for _, r := range value {
			if !validArgChar(r) {
				return nil, false
			}
		}
		out = append(out, value)
	}
	return out, true
}

// ExtractWithPattern returns the most recent validated capture from the
// transcript using a learned extraction pattern.
func ExtractWithPattern(pattern, transcript string) (string, bool) {
	if transcript == "" || !ValidExtractPattern(pattern) {
		return "", false
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", false
	}
	matches := re.FindAllStringSubmatch(transcript, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		if len(matches[i]) < 2 {
			continue
		}
		candidate := strings.TrimRight(matches[i][1], ".,;:")
		if plausibleSessionID(candidate) {
			return candidate, true
		}
	}
	return "", false
}

// CloneResumeTemplate copies a template including its slice fields.
func CloneResumeTemplate(t ResumeTemplate) ResumeTemplate {
	out := t
	out.Invocation = append([]string(nil), t.Invocation...)
	out.Args = append([]string(nil), t.Args...)
	return out
}

// CloneResumeTemplates copies a list of learned templates.
func CloneResumeTemplates(list []ResumeTemplate) []ResumeTemplate {
	if list == nil {
		return nil
	}
	out := make([]ResumeTemplate, len(list))
	for i, t := range list {
		out[i] = CloneResumeTemplate(t)
	}
	return out
}
