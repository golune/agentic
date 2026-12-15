package adapters

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/kilocode/agentic/internal/discovery"
)

// ValidSessionID accepts only conservative identifiers from terminal output or
// inference. Identifiers are passed as argv values, never through a shell.
func ValidSessionID(id string) bool {
	if len(id) < 4 || len(id) > 128 {
		return false
	}
	if id[0] == '-' || id[0] == '.' {
		return false
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			continue
		}
		switch r {
		case '.', '_', ':', '-':
		default:
			return false
		}
	}
	return true
}

func plausibleSessionID(id string) bool {
	if !ValidSessionID(id) {
		return false
	}
	hasDigit, hasSeparator := false, false
	for _, r := range id {
		if r >= '0' && r <= '9' {
			hasDigit = true
		}
		if r == '.' || r == '_' || r == ':' || r == '-' {
			hasSeparator = true
		}
	}
	return hasDigit || hasSeparator || len(id) >= 16
}

func resumeBase(id string) string {
	base := For(id).Base
	switch base {
	case "claude":
		return "claude-code"
	case "free_pi_cli":
		return "free-pi-cli"
	}
	return base
}

func builtinMeta(id string) (discovery.Builtin, bool) {
	b, ok := discovery.Builtins[resumeBase(id)]
	return b, ok
}

// ResumeSupported reports whether Agentic knows a safe deterministic resume
// invocation for the registered agent executable.
func ResumeSupported(id string) bool {
	b, ok := builtinMeta(id)
	return ok && b.Resume != nil && len(b.Resume.Args) > 0
}

func validModel(model string) bool {
	if model == "" || len(model) > 256 || strings.IndexFunc(model, unicode.IsControl) >= 0 {
		return false
	}
	for _, r := range model {
		if !validArgChar(r) {
			return false
		}
	}
	return true
}

func usesModelTemplate(args []string) bool {
	for _, a := range args {
		if strings.Contains(a, ModelPlaceholder) {
			return true
		}
	}
	return false
}

// ResumeArgs builds argv for a native agent resume invocation. The executable
// is always p.Executable; only these validated arguments are added.
func ResumeArgs(id, sessionID, model string) ([]string, bool) {
	if !ResumeSupported(id) || !ValidSessionID(sessionID) {
		return nil, false
	}
	b, _ := builtinMeta(id)
	tpl := b.Resume.Args
	includeModel := usesModelTemplate(tpl) && For(id).Model && model != ""
	if includeModel && !validModel(model) {
		return nil, false
	}
	out := make([]string, 0, len(tpl))
	for _, arg := range tpl {
		if !strings.Contains(arg, ModelPlaceholder) {
			value := strings.ReplaceAll(arg, SessionPlaceholder, sessionID)
			if !validExpandedArg(value) {
				return nil, false
			}
			out = append(out, value)
			continue
		}
		if includeModel {
			value := strings.ReplaceAll(strings.ReplaceAll(arg, SessionPlaceholder, sessionID), ModelPlaceholder, model)
			if !validExpandedArg(value) {
				return nil, false
			}
			out = append(out, value)
			continue
		}
		// Drop the model flag that belongs to the skipped model placeholder.
		if len(out) > 0 && strings.HasPrefix(out[len(out)-1], "-") && !strings.Contains(out[len(out)-1], sessionID) {
			out = out[:len(out)-1]
		}
	}
	return out, true
}

func validExpandedArg(value string) bool {
	if value == "" || len(value) > 512 || strings.ContainsAny(value, "{}") {
		return false
	}
	for _, r := range value {
		if !validArgChar(r) {
			return false
		}
	}
	return true
}

var token = `([A-Za-z0-9][A-Za-z0-9._:-]{3,127})`

func agentNames(id string) []string {
	b, ok := builtinMeta(id)
	if !ok {
		return nil
	}
	var names []string
	if b.Resume != nil && len(b.Resume.Names) > 0 {
		names = append(names, b.Resume.Names...)
	} else {
		names = append(names, b.Executables...)
		if b.ID != "" {
			names = append(names, b.ID)
		}
	}
	seen := map[string]bool{}
	out := names[:0]
	for _, n := range names {
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

func templatePrefix(args []string) ([]string, bool) {
	var prefix []string
	for _, arg := range args {
		if strings.Contains(arg, ModelPlaceholder) {
			if len(prefix) > 0 && strings.HasPrefix(prefix[len(prefix)-1], "-") {
				prefix = prefix[:len(prefix)-1]
			}
			continue
		}
		if before, _, ok := strings.Cut(arg, SessionPlaceholder); ok {
			if before != "" {
				before = strings.TrimSuffix(before, "=")
				prefix = append(prefix, before)
			}
			return prefix, true
		}
		prefix = append(prefix, arg)
	}
	return nil, false
}

func flagPattern(tokens []string) string {
	quoted := make([]string, 0, len(tokens))
	for _, t := range tokens {
		quoted = append(quoted, regexp.QuoteMeta(t))
	}
	return strings.Join(quoted, `\s+`)
}

func commandPatterns(id string) []*regexp.Regexp {
	b, ok := builtinMeta(id)
	if !ok || b.Resume == nil {
		return nil
	}
	var flagSets [][]string
	if prefix, ok := templatePrefix(b.Resume.Args); ok && len(prefix) > 0 {
		quoted := make([]string, len(prefix))
		for i, t := range prefix {
			quoted[i] = regexp.QuoteMeta(t)
		}
		flagSets = append(flagSets, quoted)
	}
	for _, extra := range b.Resume.Flags {
		if len(extra) == 0 {
			continue
		}
		quoted := make([]string, len(extra))
		for i, t := range extra {
			quoted[i] = regexp.QuoteMeta(t)
		}
		flagSets = append(flagSets, quoted)
	}
	if len(flagSets) == 0 {
		return nil
	}
	var alts []string
	for _, set := range flagSets {
		alts = append(alts, flagPattern(set))
	}
	flags := `(?:` + strings.Join(alts, `|`) + `)(?:=|\s+)`
	var patterns []*regexp.Regexp
	for _, name := range agentNames(id) {
		n := regexp.QuoteMeta(name)
		patterns = append(patterns, regexp.MustCompile(`(?i)(?:^|[\s/\\'"`+"`"+`(])`+n+`(?:\.exe)?\s+`+flags+token+`(?:\s|$|[`+"`"+`'\".,;:)])`))
	}
	return patterns
}

var sessionLabel = regexp.MustCompile(`(?i)\b(?:session(?:\s+id)?|conversation(?:\s+id)?)\s*[:=]\s*` + token + `(?:\s|$|[` + "`" + `'\".,;:)])`)

// ParseSessionID extracts a reported session identifier deterministically.
// It reads the most recent matching lines first and rejects unsafe tokens.
func ParseSessionID(id, transcript string) string {
	if !ResumeSupported(id) || transcript == "" {
		return ""
	}
	lines := strings.Split(transcript, "\n")
	commands := commandPatterns(id)
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		for _, re := range commands {
			if m := re.FindStringSubmatch(line); len(m) == 2 {
				candidate := strings.TrimRight(m[1], ".,;:")
				if plausibleSessionID(candidate) {
					return candidate
				}
			}
		}
		if m := sessionLabel.FindStringSubmatch(line); len(m) == 2 {
			candidate := strings.TrimRight(m[1], ".,;:")
			if plausibleSessionID(candidate) {
				return candidate
			}
		}
	}
	return ""
}

// HasResumeHint reports whether output mentions resumable session information.
// It limits inference fallback calls to terminals that might contain an ID.
func HasResumeHint(transcript string) bool {
	lower := strings.ToLower(transcript)
	for _, hint := range []string{"resume", "continue", "session id", "session:", "conversation id", "conversation:"} {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}
