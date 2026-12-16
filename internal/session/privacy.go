package session

import "regexp"

// Credential detects common secret formats. Free-form prose cannot be guaranteed secret-free.
var Credential = regexp.MustCompile(`(?i)(-----BEGIN [A-Z ]*PRIVATE KEY|bearer\s+\S+|(?:password|passwd|secret|credential|api[_-]?key|token|authorization)["']?\s*[:=]|(?:sk-|gh[pousr]_|github_pat_|AKIA|xox[baprs]-)[a-z0-9_-]{8,}|://[^/\s:]+:[^/\s@]+@)`)
