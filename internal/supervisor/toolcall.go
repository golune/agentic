package supervisor

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/kilocode/agentic/internal/session"
)

// transcriptIndex maps logical tool call identities to message IDs and message
// IDs to their current position in the transcript. It is only used under
// hub.mu, like the history it indexes.
type transcriptIndex struct {
	tools map[string]uint64
	pos   map[uint64]int
}

func (x *transcriptIndex) reset() {
	x.tools = nil
	x.pos = nil
}

func (x *transcriptIndex) ensure(h []session.Message) {
	if x.tools == nil && len(h) > 0 {
		x.rebuild(h)
	}
}

func (x *transcriptIndex) rebuild(h []session.Message) {
	x.tools = make(map[string]uint64)
	x.pos = make(map[uint64]int)
	for i, m := range h {
		if m.ID == 0 || !isToolCallMessage(m) {
			continue
		}
		key := toolIdentity(m)
		if key == "" {
			continue
		}
		x.pos[m.ID] = i
		x.tools[key] = m.ID
	}
}

func (x *transcriptIndex) find(h []session.Message, key string) (int, bool) {
	if x.tools == nil {
		return -1, false
	}
	id, ok := x.tools[key]
	if !ok {
		return -1, false
	}
	if p, ok := x.pos[id]; ok && p >= 0 && p < len(h) && h[p].ID == id {
		return p, true
	}
	// A prefix trim can shift positions. The transcript is bounded, so this
	// repair is short and happens only after a trim.
	for i := range h {
		if h[i].ID == id {
			if x.pos == nil {
				x.pos = make(map[uint64]int)
			}
			x.pos[id] = i
			return i, true
		}
	}
	delete(x.tools, key)
	delete(x.pos, id)
	return -1, false
}

func (x *transcriptIndex) record(key string, id uint64, pos int) {
	if x.tools == nil {
		x.tools = make(map[string]uint64)
		x.pos = make(map[uint64]int)
	}
	x.tools[key] = id
	x.pos[id] = pos
}

func isToolCallMessage(m session.Message) bool {
	return m.Role == "Tool" && (m.ToolCallID != "" || m.ToolOwner != "" || m.ToolSession != "")
}

// toolIdentity scopes an ACP tool call ID to its Agentic session/agent
// instance and ACP session. IDs from different agents or sessions never merge.
func toolIdentity(m session.Message) string {
	if !isToolCallMessage(m) {
		return ""
	}
	return m.ToolOwner + "\x00" + m.ToolSession + "\x00" + m.ToolCallID
}

// acpToolUpdate matches the ACP tool_call and tool_call_update update payload.
// Pointer and RawMessage fields preserve the difference between an omitted
// field and a supplied value.
type acpToolUpdate struct {
	ToolCallID string          `json:"toolCallId"`
	Title      *string         `json:"title"`
	Kind       *string         `json:"kind"`
	Status     *string         `json:"status"`
	Content    json.RawMessage `json:"content"`
	Locations  json.RawMessage `json:"locations"`
	RawInput   json.RawMessage `json:"rawInput"`
	RawOutput  json.RawMessage `json:"rawOutput"`
}

type toolPatch struct {
	title, kind, status                     *string
	content, locations, rawInput, rawOutput json.RawMessage
}

func (u acpToolUpdate) patch() toolPatch {
	return toolPatch{
		title: u.Title, kind: u.Kind, status: u.Status,
		content: u.Content, locations: u.Locations,
		rawInput: u.RawInput, rawOutput: u.RawOutput,
	}
}

func rawPresent(raw json.RawMessage) bool {
	trim := bytes.TrimSpace(raw)
	return len(trim) > 0 && !bytes.Equal(trim, []byte("null"))
}

func compactJSON(raw json.RawMessage) string {
	trim := bytes.TrimSpace(raw)
	if len(trim) == 0 || bytes.Equal(trim, []byte("null")) {
		return ""
	}
	var b bytes.Buffer
	if json.Compact(&b, trim) == nil {
		return strings.Clone(b.String())
	}
	return strings.Clone(string(trim))
}

func statusRank(s string) int {
	switch s {
	case "completed", "failed":
		return 2
	case "in_progress":
		return 1
	case "pending":
		return 0
	default:
		return -1
	}
}

// acceptStatus keeps lifecycle transitions monotonic. A delayed or repeated
// nonterminal update cannot revert a completed or failed tool call.
func acceptStatus(old, next string) bool {
	if statusRank(next) < 0 {
		return false
	}
	if old == "" {
		return true
	}
	return statusRank(next) >= statusRank(old)
}

// mergeSnapshot reconciles complete ACP tool output snapshots. An identical
// snapshot is kept once; a growing snapshot replaces its prefix; an older
// prefix does not shrink the output; otherwise the new snapshot replaces the
// previous one. Genuine repeated lines inside a snapshot are untouched.
func mergeSnapshot(existing, incoming string) string {
	if incoming == "" {
		return existing
	}
	if existing == "" {
		return incoming
	}
	if incoming == existing {
		return existing
	}
	if strings.HasPrefix(incoming, existing) {
		return incoming
	}
	if strings.HasPrefix(existing, incoming) {
		return existing
	}
	if strings.HasSuffix(existing, incoming) {
		return existing
	}
	return incoming
}

func appendToolText(b *strings.Builder, text string) {
	if text == "" {
		return
	}
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
	b.WriteString(text)
}

func contentText(raw json.RawMessage) string {
	trim := bytes.TrimSpace(raw)
	if len(trim) == 0 || bytes.Equal(trim, []byte("null")) {
		return ""
	}
	if trim[0] == '"' {
		var s string
		if json.Unmarshal(trim, &s) == nil {
			return s
		}
		return ""
	}
	if trim[0] == '[' {
		var parts []json.RawMessage
		if json.Unmarshal(trim, &parts) == nil {
			var b strings.Builder
			for _, p := range parts {
				appendToolText(&b, contentText(p))
			}
			return b.String()
		}
		return ""
	}
	var block struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(trim, &block) == nil && block.Text != "" {
		return block.Text
	}
	return ""
}

// parseToolContent extracts text output from ACP ToolCallContent while keeping
// the full structured content for the expanded view.
func parseToolContent(raw json.RawMessage) (text, canonical string) {
	canonical = compactJSON(raw)
	trim := bytes.TrimSpace(raw)
	if len(trim) == 0 || bytes.Equal(trim, []byte("null")) {
		return "", ""
	}
	parts := []json.RawMessage{trim}
	if trim[0] == '[' {
		if json.Unmarshal(trim, &parts) != nil {
			return "", canonical
		}
	}
	var b strings.Builder
	for _, item := range parts {
		var part struct {
			Type    string          `json:"type"`
			Content json.RawMessage `json:"content"`
			Text    string          `json:"text"`
		}
		if json.Unmarshal(item, &part) != nil {
			continue
		}
		switch part.Type {
		case "content", "":
			if t := contentText(part.Content); t != "" {
				appendToolText(&b, t)
			} else if part.Text != "" {
				appendToolText(&b, part.Text)
			}
		case "text":
			if part.Text != "" {
				appendToolText(&b, part.Text)
			}
		}
	}
	return b.String(), canonical
}

func parseRawOutput(raw json.RawMessage) (text, errText string, exitCode int, hasExit bool) {
	trim := bytes.TrimSpace(raw)
	if len(trim) == 0 || bytes.Equal(trim, []byte("null")) {
		return "", "", 0, false
	}
	if trim[0] == '"' {
		var s string
		if json.Unmarshal(trim, &s) == nil {
			return s, "", 0, false
		}
		return string(trim), "", 0, false
	}
	if trim[0] != '{' {
		return string(trim), "", 0, false
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(trim, &obj) != nil {
		return "", "", 0, false
	}
	stringField := func(keys ...string) string {
		for _, k := range keys {
			v, ok := obj[k]
			if !ok {
				continue
			}
			v = bytes.TrimSpace(v)
			if len(v) == 0 || bytes.Equal(v, []byte("null")) {
				continue
			}
			if v[0] == '"' {
				var s string
				if json.Unmarshal(v, &s) == nil && s != "" {
					return s
				}
			} else if v[0] == '{' || v[0] == '[' {
				if t := contentText(v); t != "" {
					return t
				}
				return string(v)
			}
		}
		return ""
	}
	text = strings.Join(nonEmpty(stringField("output"), stringField("stdout"), stringField("text"), stringField("content"), stringField("result")), "\n")
	errText = strings.Join(nonEmpty(stringField("stderr"), stringField("error"), stringField("errorMessage")), "\n")
	for _, k := range []string{"exitCode", "exit_code", "exitStatus", "exit_status", "exit"} {
		v, ok := obj[k]
		if !ok {
			continue
		}
		v = bytes.TrimSpace(v)
		if len(v) == 0 || bytes.Equal(v, []byte("null")) {
			continue
		}
		s := strings.Trim(string(v), `"`)
		if n, err := strconv.Atoi(s); err == nil {
			exitCode, hasExit = n, true
			break
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			exitCode, hasExit = int(f), true
			break
		}
	}
	return text, errText, exitCode, hasExit
}

func nonEmpty(values ...string) []string {
	var out []string
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func inputFields(raw string) map[string]any {
	if raw == "" || raw[0] != '{' {
		return nil
	}
	var obj map[string]any
	if json.Unmarshal([]byte(raw), &obj) != nil {
		return nil
	}
	return obj
}

func rawCommand(raw string) string {
	obj := inputFields(raw)
	if obj == nil {
		return ""
	}
	for _, key := range []string{"command", "cmd", "script"} {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func fieldString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := obj[k].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func deriveToolName(rawInput, kind string) string {
	if cmd := rawCommand(rawInput); cmd != "" {
		if fields := strings.Fields(cmd); len(fields) > 0 {
			return filepath.Base(fields[0])
		}
	}
	if obj := inputFields(rawInput); obj != nil {
		if name := fieldString(obj, "toolName", "name", "tool"); name != "" {
			return name
		}
	}
	if kind != "" {
		return kind
	}
	return "tool"
}

func firstLocationPath(locations string) string {
	if locations == "" || locations[0] != '[' {
		return ""
	}
	var locs []struct {
		Path string `json:"path"`
		Line int    `json:"line"`
	}
	if json.Unmarshal([]byte(locations), &locs) != nil || len(locs) == 0 {
		return ""
	}
	return locs[0].Path
}

func deriveToolTitle(m session.Message) string {
	if cmd := rawCommand(m.ToolInput); cmd != "" {
		return clip(strings.Join(strings.Fields(cmd), " "), 120)
	}
	if path := firstLocationPath(m.ToolLocations); path != "" {
		if m.ToolKind != "" {
			return strings.ToUpper(m.ToolKind[:1]) + m.ToolKind[1:] + " " + path
		}
		return path
	}
	if m.ToolKind != "" {
		return strings.ToUpper(m.ToolKind[:1]) + m.ToolKind[1:]
	}
	return "Tool call"
}

func clampToolText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	t := s[len(s)-limit:]
	for len(t) > 0 && !utf8.RuneStart(t[0]) {
		t = t[1:]
	}
	return "…" + strings.Clone(t)
}

func clampToolMessage(m *session.Message) {
	m.ToolTitle = clampToolText(m.ToolTitle, 512)
	m.ToolName = clampToolText(m.ToolName, 128)
	m.ToolKind = clampToolText(m.ToolKind, 64)
	m.ToolStatus = clampToolText(m.ToolStatus, 32)
	m.ToolCWD = clampToolText(m.ToolCWD, 4096)
	m.ToolInput = clampToolText(m.ToolInput, 65536)
	m.ToolOutput = clampToolText(m.ToolOutput, 65536)
	m.ToolError = clampToolText(m.ToolError, 65536)
	m.ToolContent = clampToolText(m.ToolContent, 65536)
	m.ToolLocations = clampToolText(m.ToolLocations, 8192)
	m.ToolRawOutput = clampToolText(m.ToolRawOutput, 65536)
	m.Text = clampToolText(m.Text, 512)
}

func messageSize(m session.Message) int {
	return len(m.Text) + len(m.ToolInput) + len(m.ToolOutput) + len(m.ToolError) + len(m.ToolContent) + len(m.ToolRawOutput) + len(m.ToolLocations)
}

func applyToolPatch(m *session.Message, patch toolPatch, now int64) {
	if m.ToolStartedMs == 0 {
		m.ToolStartedMs = now
	}
	lateNonTerminal := false
	if patch.status != nil {
		next := strings.TrimSpace(*patch.status)
		if statusRank(m.ToolStatus) == 2 && statusRank(next) >= 0 && statusRank(next) < 2 {
			lateNonTerminal = true
		}
		if acceptStatus(m.ToolStatus, next) {
			m.ToolStatus = next
		}
	}
	if m.ToolStatus == "" {
		m.ToolStatus = "pending"
	}
	// A delayed nonterminal status cannot revert terminal metadata, but valid
	// output carried by that update must still reconcile.
	if !lateNonTerminal {
		if patch.title != nil && strings.TrimSpace(*patch.title) != "" {
			m.ToolTitle = strings.TrimSpace(*patch.title)
		}
		if patch.kind != nil && strings.TrimSpace(*patch.kind) != "" {
			m.ToolKind = strings.TrimSpace(*patch.kind)
		}
		if rawPresent(patch.rawInput) {
			m.ToolInput = compactJSON(patch.rawInput)
			if obj := inputFields(m.ToolInput); obj != nil {
				if cwd := fieldString(obj, "cwd", "workdir", "workingDirectory", "working_directory"); cwd != "" {
					m.ToolCWD = cwd
				}
			}
		}
		if rawPresent(patch.locations) {
			m.ToolLocations = compactJSON(patch.locations)
		}
	}
	if rawPresent(patch.rawOutput) {
		m.ToolRawOutput = compactJSON(patch.rawOutput)
		text, errText, code, hasExit := parseRawOutput(patch.rawOutput)
		if errText != "" {
			m.ToolError = errText
		}
		if hasExit {
			m.ToolExitCode, m.ToolHasExit = code, true
		}
		if text != "" {
			m.ToolOutput = mergeSnapshot(m.ToolOutput, text)
		}
	}
	if rawPresent(patch.content) {
		text, canonical := parseToolContent(patch.content)
		m.ToolContent = canonical
		if text != "" {
			m.ToolOutput = mergeSnapshot(m.ToolOutput, text)
		}
	}
	if statusRank(m.ToolStatus) == 2 && m.ToolEndedMs == 0 {
		m.ToolEndedMs = now
	}
	if m.ToolName == "" {
		m.ToolName = deriveToolName(m.ToolInput, m.ToolKind)
	}
	if m.ToolTitle == "" {
		m.ToolTitle = deriveToolTitle(*m)
	}
	m.Text = m.ToolTitle
	clampToolMessage(m)
}

// reconcileToolCall updates one logical transcript entry in place. New calls
// append once; updates merge only supplied fields and never reorder the entry.
func reconcileToolCall(h []session.Message, idx *transcriptIndex, base session.Message, patch toolPatch) ([]session.Message, session.Message, string) {
	if idx != nil {
		idx.ensure(h)
	}
	key := toolIdentity(base)
	now := time.Now().UnixMilli()
	if idx != nil && key != "" {
		if pos, ok := idx.find(h, key); ok {
			before := h[pos]
			m := before
			applyToolPatch(&m, patch, now)
			if m.Speaker == "" && base.Speaker != "" {
				m.Speaker, m.Avatar, m.Color = base.Speaker, base.Avatar, base.Color
			}
			if m.Turn == 0 && m.Cycle == 0 {
				m.Turn, m.Cycle = base.Turn, base.Cycle
			}
			if m.ToolCWD == "" {
				m.ToolCWD = base.ToolCWD
			}
			h[pos] = m
			action := "update"
			if m == before {
				action = "ignored"
			}
			return h, m, action
		}
	}
	m := base
	applyToolPatch(&m, patch, now)
	h = appendMessage(h, m, false)
	pos := len(h) - 1
	if idx != nil && key != "" && h[pos].ID != 0 {
		idx.record(key, h[pos].ID, pos)
	}
	return h, h[pos], "insert"
}

// reconcileStoredHistory safely merges legacy duplicated tool call rows when
// identity information is present. It never merges by identical command text.
func reconcileStoredHistory(h []session.Message) []session.Message {
	out := make([]session.Message, 0, len(h))
	pos := map[string]int{}
	for _, m := range h {
		if !isToolCallMessage(m) {
			out = append(out, m)
			continue
		}
		key := toolIdentity(m)
		if key == "" {
			out = append(out, m)
			continue
		}
		if i, ok := pos[key]; ok {
			out[i] = mergeStoredTool(out[i], m)
			continue
		}
		pos[key] = len(out)
		out = append(out, m)
	}
	return out
}

func mergeStoredTool(older, newer session.Message) session.Message {
	m := older
	patch := toolPatch{}
	if newer.ToolTitle != "" {
		title := newer.ToolTitle
		patch.title = &title
	}
	if newer.ToolKind != "" {
		kind := newer.ToolKind
		patch.kind = &kind
	}
	if newer.ToolStatus != "" {
		status := newer.ToolStatus
		patch.status = &status
	}
	if newer.ToolInput != "" {
		patch.rawInput = json.RawMessage(newer.ToolInput)
	}
	if newer.ToolRawOutput != "" {
		patch.rawOutput = json.RawMessage(newer.ToolRawOutput)
	}
	if newer.ToolOutput != "" {
		m.ToolOutput = mergeSnapshot(m.ToolOutput, newer.ToolOutput)
	}
	if newer.ToolError != "" {
		m.ToolError = newer.ToolError
	}
	if newer.ToolContent != "" {
		m.ToolContent = newer.ToolContent
	}
	if newer.ToolLocations != "" {
		m.ToolLocations = newer.ToolLocations
	}
	if newer.ToolName != "" {
		m.ToolName = newer.ToolName
	}
	if newer.ToolCWD != "" {
		m.ToolCWD = newer.ToolCWD
	}
	if newer.ToolHasExit {
		m.ToolExitCode, m.ToolHasExit = newer.ToolExitCode, true
	}
	if newer.ToolStartedMs != 0 && (m.ToolStartedMs == 0 || newer.ToolStartedMs < m.ToolStartedMs) {
		m.ToolStartedMs = newer.ToolStartedMs
	}
	if newer.ToolEndedMs != 0 && m.ToolEndedMs == 0 {
		m.ToolEndedMs = newer.ToolEndedMs
	}
	now := newer.ToolEndedMs
	if now == 0 {
		now = m.ToolEndedMs
	}
	if now == 0 {
		now = m.ToolStartedMs
	}
	applyToolPatch(&m, patch, now)
	return m
}

var toolEventSeq atomic.Uint64

func (p *process) handleACPTool(event string, u acpToolUpdate) {
	if p.rpc == nil {
		return
	}
	seq := toolEventSeq.Add(1)
	id := strings.TrimSpace(u.ToolCallID)
	if id == "" {
		// ACP requires toolCallId. Without it, association is impossible; keep
		// each event separate instead of guessing by title or command text.
		id = "missing:" + strconv.FormatUint(seq, 10)
	}
	owner := p.ID
	if owner == "" {
		owner = p.Title
	}
	if owner == "" {
		owner = p.AgentID
	}
	status := ""
	if u.Status != nil {
		status = *u.Status
	}
	rawInput, rawOutput := string(u.RawInput), string(u.RawOutput)
	if t := string(u.Content); t != "" {
		rawOutput += t
	}
	traceACPEvent(seq, event, owner, p.rpc.thread, id, status, rawInput, rawOutput)
	base := session.Message{
		Role:        "Tool",
		ToolCallID:  id,
		ToolOwner:   owner,
		ToolSession: p.rpc.thread,
		ToolCWD:     p.CWD,
	}
	if p.room != nil {
		base.Speaker = p.identity()
		base.Avatar, base.Color = p.profile.Avatar, p.profile.Color
		base.Turn, base.Cycle = p.turn, p.room.cycle
	}
	patch := u.patch()
	subsystem := "solo"
	if p.room != nil {
		subsystem = "collaboration"
		var action string
		var entry session.Message
		p.room.history, entry, action = reconcileToolCall(p.room.history, &p.room.toolIndex, base, patch)
		traceToolAction(seq, "supervisor", action, subsystem, entry.ID, owner, p.rpc.thread, id, entry.ToolStatus, len(p.room.history), len(entry.ToolInput), len(entry.ToolOutput))
		traceToolAction(seq, "collaboration", action, "room.history", entry.ID, owner, p.rpc.thread, id, entry.ToolStatus, len(p.room.history), len(entry.ToolInput), len(entry.ToolOutput))
	} else {
		var action string
		var entry session.Message
		p.rpc.history, entry, action = reconcileToolCall(p.rpc.history, &p.rpc.toolIndex, base, patch)
		traceToolAction(seq, "supervisor", action, subsystem, entry.ID, owner, p.rpc.thread, id, entry.ToolStatus, len(p.rpc.history), len(entry.ToolInput), len(entry.ToolOutput))
		traceToolAction(seq, "solo", action, "conversation.history", entry.ID, owner, p.rpc.thread, id, entry.ToolStatus, len(p.rpc.history), len(entry.ToolInput), len(entry.ToolOutput))
	}
	if p.room != nil {
		if h := p.room.hub; h != nil {
			h.saveRoomHistory(p.room)
		}
	} else if p.hub != nil {
		p.hub.saveSessionHistory(p)
	}
	p.Phase = "executing"
}
