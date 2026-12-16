package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

func isToolCall(msg session.Message) bool {
	return msg.Role == "Tool" && (msg.ToolCallID != "" || msg.ToolOwner != "" || msg.ToolSession != "" || msg.ToolTitle != "" || msg.ToolKind != "")
}

func messageToolKey(msg session.Message) string {
	if msg.ToolCallID != "" || msg.ToolOwner != "" || msg.ToolSession != "" {
		return "tool:" + msg.ToolOwner + "\x00" + msg.ToolSession + "\x00" + msg.ToolCallID
	}
	return fmt.Sprintf("tool:msg:%d", msg.ID)
}

func (m *Model) toolOpen(key string) bool {
	if open, ok := m.toolExpanded[key]; ok {
		return open
	}
	return m.expanded[m.Active]
}

func toolInput(raw string) map[string]any {
	if raw == "" || raw[0] != '{' {
		return nil
	}
	var obj map[string]any
	if json.Unmarshal([]byte(raw), &obj) != nil {
		return nil
	}
	return obj
}

func toolInputString(obj map[string]any, keys ...string) string {
	for _, key := range keys {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func toolCommand(msg session.Message) string {
	obj := toolInput(msg.ToolInput)
	if obj == nil {
		return ""
	}
	return toolInputString(obj, "command", "cmd", "script")
}

func toolDisplayName(msg session.Message) string {
	if msg.ToolName != "" {
		return msg.ToolName
	}
	if cmd := toolCommand(msg); cmd != "" {
		if fields := strings.Fields(cmd); len(fields) > 0 {
			return filepath.Base(fields[0])
		}
	}
	if obj := toolInput(msg.ToolInput); obj != nil {
		if name := toolInputString(obj, "toolName", "name", "tool"); name != "" {
			return name
		}
	}
	if msg.ToolKind != "" {
		return msg.ToolKind
	}
	return "tool"
}

func toolDisplayTitle(msg session.Message) string {
	if title := strings.TrimSpace(clean(msg.ToolTitle)); title != "" {
		return title
	}
	if cmd := toolCommand(msg); cmd != "" {
		line := strings.Join(strings.Fields(cmd), " ")
		return ansi.Truncate(clean(line), 80, "…")
	}
	if target := toolTarget(msg); target != "" {
		if msg.ToolKind != "" {
			kind := msg.ToolKind
			return strings.ToUpper(kind[:1]) + kind[1:] + " " + target
		}
		return target
	}
	if msg.ToolKind != "" {
		kind := msg.ToolKind
		return strings.ToUpper(kind[:1]) + kind[1:]
	}
	return "Tool call"
}

func toolTarget(msg session.Message) string {
	if msg.ToolLocations != "" && msg.ToolLocations[0] == '[' {
		var locs []struct {
			Path string `json:"path"`
			Line int    `json:"line"`
		}
		if json.Unmarshal([]byte(msg.ToolLocations), &locs) == nil && len(locs) > 0 && locs[0].Path != "" {
			target := clean(locs[0].Path)
			if locs[0].Line > 0 {
				target += fmt.Sprintf(":%d", locs[0].Line)
			}
			if len(locs) > 1 {
				target += fmt.Sprintf(" +%d", len(locs)-1)
			}
			return target
		}
	}
	if obj := toolInput(msg.ToolInput); obj != nil {
		if path := toolInputString(obj, "path", "filePath", "file_path", "file", "target", "directory"); path != "" {
			return clean(path)
		}
	}
	if cmd := toolCommand(msg); cmd != "" {
		if fields := strings.Fields(cmd); len(fields) > 1 {
			return ansi.Truncate(strings.Join(fields[1:], " "), 40, "…")
		}
	}
	return ""
}

func toolStatus(msg session.Message) (icon string, label string, colorIdx int) {
	if toolFailed(msg) {
		return "✗", "failed", 2
	}
	switch strings.ToLower(msg.ToolStatus) {
	case "completed":
		return "✓", "completed", 1
	case "failed":
		return "✗", "failed", 2
	case "in_progress":
		return "◌", "running", 0
	case "pending":
		return "○", "pending", 3
	case "":
		return "○", "pending", 3
	default:
		return "◌", strings.ToLower(msg.ToolStatus), 0
	}
}

func (m *Model) toolColor(idx int) color.Color {
	switch idx {
	case 1:
		return m.compFG(theme.ComponentSuccess, m.colors.Success)
	case 2:
		return m.compFG(theme.ComponentError, m.colors.Error)
	case 3:
		return m.compFG(theme.ComponentMuted, m.colors.Muted)
	default:
		return m.compFG(theme.ComponentTool, m.colors.Primary)
	}
}

func toolComponent(idx int) theme.Component {
	switch idx {
	case 1:
		return theme.ComponentSuccess
	case 2:
		return theme.ComponentError
	case 3:
		return theme.ComponentMuted
	default:
		return theme.ComponentTool
	}
}

func formatToolDuration(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

func prettyToolJSON(raw string) string {
	trim := strings.TrimSpace(raw)
	if trim == "" {
		return ""
	}
	var b bytes.Buffer
	if json.Indent(&b, []byte(trim), "", "  ") == nil {
		return b.String()
	}
	return raw
}

func cleanToolText(s string) string {
	s = ansi.Strip(strings.ReplaceAll(s, "\r\n", "\n"))
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func toolDetailText(msg session.Message) string {
	var lines []string
	add := func(label, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		lines = append(lines, label+":")
		for _, line := range strings.Split(cleanToolText(value), "\n") {
			lines = append(lines, "  "+line)
		}
	}
	name := toolDisplayName(msg)
	if msg.Speaker != "" {
		add("Agent", msg.Speaker)
	}
	if msg.ToolKind != "" && msg.ToolKind != name {
		add("Tool", name+" ("+msg.ToolKind+")")
	} else {
		add("Tool", name)
	}
	_, status, _ := toolStatus(msg)
	add("Status", status)
	add("Working directory", msg.ToolCWD)
	if msg.ToolStartedMs > 0 && msg.ToolEndedMs > 0 && msg.ToolEndedMs >= msg.ToolStartedMs {
		add("Duration", formatToolDuration(msg.ToolEndedMs-msg.ToolStartedMs))
	}
	if msg.ToolHasExit {
		add("Exit code", fmt.Sprint(msg.ToolExitCode))
	}
	if msg.ToolInput != "" {
		add("Command and arguments", prettyToolJSON(msg.ToolInput))
	}
	if msg.ToolOutput != "" {
		add("Output", msg.ToolOutput)
	}
	if msg.ToolError != "" {
		add("Error", msg.ToolError)
	}
	if c := strings.TrimSpace(msg.ToolContent); c != "" && c != "[]" && c != "null" {
		add("Structured results", prettyToolJSON(c))
	}
	if msg.ToolRawOutput != "" {
		add("Raw output", prettyToolJSON(msg.ToolRawOutput))
	}
	if msg.ToolLocations != "" && msg.ToolLocations != "[]" && msg.ToolLocations != "null" {
		add("Locations", prettyToolJSON(msg.ToolLocations))
	}
	if len(lines) == 0 {
		return ""
	}
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderToolCall(b *chatBlock, msg session.Message, open bool, width int) {
	icon, label, colorIdx := toolStatus(msg)
	fg := m.toolColor(colorIdx)
	comp := toolComponent(colorIdx)
	title := toolDisplayTitle(msg)
	head := m.styled(comp, fg, true, icon+" "+title)
	if msg.Speaker != "" {
		name, _, _ := strings.Cut(clean(msg.Speaker), " · ")
		if name != "" {
			head += m.styled(theme.ComponentMuted, m.colors.Muted, false, " · "+name)
		}
	}
	b.addLine(m.eventHeader(msg, head, width), sourceRow{header: true})

	parts := []string{toolDisplayName(msg)}
	if target := toolTarget(msg); target != "" {
		parts = append(parts, target)
	}
	parts = append(parts, label)
	summary := strings.Join(parts, " · ")
	summaryLine := "  " + m.styled(theme.ComponentMuted, m.colors.Muted, false, clean(summary))
	b.addLine(ansi.Truncate(summaryLine, max(1, width), "…"), sourceRow{header: true})

	if !open && toolFailed(msg) {
		detail := cleanToolText(msg.ToolError)
		if detail == "" {
			detail = cleanToolText(msg.ToolOutput)
		}
		if msg.ToolHasExit {
			detail = fmt.Sprintf("Exit %d  %s", msg.ToolExitCode, detail)
		}
		if detail != "" {
			b.body(paint(m.colors.Error, detail), detail, width, false)
		}
	}
	if open {
		if detail := toolDetailText(msg); detail != "" {
			b.body(detail, detail, width, false)
		}
	}
}
