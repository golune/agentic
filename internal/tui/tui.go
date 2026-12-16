// Package tui composes Agentic workspaces, structured conversations and native
// terminals. NOTICE records upstream event routing and editor influences.
package tui

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/config"
	"github.com/golune/agentic/internal/discovery"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/tui/list"
	"github.com/golune/agentic/internal/utility"
)

type Model struct {
	customTheme bool
	chatRows    []session.Session
	hover       image.Point
	recent      []session.Session
	totals      summary

	inference     utility.Service
	aux           utilityState
	sel           selectionState
	installed     int
	reuseBackdrop bool
	cfg           *config.Service
	rawAgents     []discovery.Agent
	agents        []discovery.Agent
	cwd           string
	input         *json.Decoder
	out           chan<- session.Request
	Err           error
	session.Snapshot
	width, height int
	layout        layout
	renderer      frameRenderer
	colors        theme.Palette
	styles        [theme.ComponentCount]theme.Style
	effects       theme.Effects
	artwork       *theme.Artwork
	character     *theme.Character

	light  bool
	editor textarea.Model

	motion             motion
	Connect            func() (*json.Decoder, error)
	scanned, linked    bool
	sidebar, collapsed bool
	inRail             bool
	participant        int
	positions          map[string]int
	expanded           map[string]bool
	toolExpanded       map[string]bool
	dashboard          dashboard
	index, scroll      int
	menu               *list.FilterableList
	dialog             *dialog
	git                *gitDashboard
	notice             string
	neutralNotice      string
	chat               chatCache
	folded             map[string]map[int]bool
	argument           string
	workdir            string
	resumeAsked        string
	resumeDefer        bool
}

type discovered []discovery.Agent
type disconnected struct{ err error }

func NewModel(cfg *config.Service, agents []discovery.Agent, cwd string, in *json.Decoder, out chan<- session.Request) *Model {
	// Adapted from Crush model/ui.go. A native cursor avoids idle blink timers.
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.CharLimit = 32768
	ta.SetVirtualCursor(false)
	ta.DynamicHeight = true
	ta.MinHeight = 1
	ta.MaxHeight = 4
	ta.MaxWidth = 0
	ta.Prompt = "› "
	ta.EndOfBufferCharacter = ' '
	ta.Placeholder = "Send a message…"
	ta.KeyMap.LineStart = key.NewBinding(key.WithKeys("home", "ctrl+a"))
	ta.KeyMap.SelectAll = key.NewBinding(key.WithKeys("ctrl+shift+a"))
	ta.Focus()
	m := &Model{positions: map[string]int{}, expanded: map[string]bool{}, toolExpanded: map[string]bool{}, cfg: cfg, cwd: cwd, input: in, out: out, editor: ta, collapsed: cfg.Config().Collapsed}
	if cfg.MigratedTheme != "" {
		m.notice = "Theme unavailable · switched to Matte Graphite"
	}
	m.setAgents(agents)
	m.theme()
	return m
}

func (m *Model) setAgents(agents []discovery.Agent) {
	m.rawAgents = append([]discovery.Agent(nil), agents...)
	m.rebuildAgents()
}
func (m *Model) theme() {
	d := theme.Lookup(m.cfg.Config().Theme)
	m.colors, m.character, m.artwork = d.Palette, d.Character, d.Artwork
	m.customTheme = d.Custom
	m.styles, m.effects, m.light = d.Components, d.Effects, d.IsLight()
	if m.effects.GlowSpeed <= 0 {
		m.effects.GlowSpeed = 3
	}
	c := m.colors
	editorText := m.applyComponent(theme.ComponentEditor, c.FG, false)
	prompt := m.applyComponent(theme.ComponentComposer, c.Primary, true)
	placeholder := m.applyComponent(theme.ComponentMuted, c.Muted, false)
	selection := m.selectionStyle()
	s := textarea.StyleState{Text: editorText, Prompt: prompt, Placeholder: placeholder, Selection: selection}
	m.editor.SetStyles(textarea.Styles{Focused: s, Blurred: s})
	m.chat = chatCache{}
	m.resize()

}
func (m *Model) Init() tea.Cmd {

	if m.Connect == nil {
		return tea.Batch(m.read)
	}
	m.motion.begin(m.level())
	if m.cfg.Config().SkipIntro {
		m.motion.skip()
	}
	return tea.Batch(func() tea.Msg {
		d, err := m.Connect()
		if err != nil {
			return disconnected{err}
		}
		return d
	}, func() tea.Msg { a, _ := discovery.NewDiscovery().Discover(); return discovered(a) }, m.animate())
}
func (m *Model) read() tea.Msg {
	var f session.Snapshot
	if err := m.input.Decode(&f); err != nil {
		return disconnected{err}
	}
	return f
}
func (m *Model) request(r session.Request) bool {
	cfg := m.cfg.Config().Utility
	if strings.Contains(r.Text, "\n\nFile ") {
		cfg.Name = false
	}
	if r.Op == "send" && r.Token == "" {
		r.Token = rand.Text()
	}
	if r.Op == "send" || r.Op == "broadcast" {
		if cfg.Name {
			cfg.Enhancement = ""
		}
		r.Prefix = m.cfg.Config().GlobalPrompt
		r.Rounds = m.cfg.Config().Rounds
	}
	r.Utility = &cfg
	templates := adapters.CloneResumeTemplates(m.cfg.Config().LearnedResumes)
	if templates == nil {
		templates = []adapters.ResumeTemplate{}
	}
	r.LearnedResumes = &templates
	custom := adapters.CloneCustomAgents(m.cfg.Config().CustomAgents)
	if custom == nil {
		custom = []adapters.CustomAgent{}
	}
	r.CustomAgents = &custom
	select {
	case m.out <- r:
		return true
	default:
		m.notice = "Input queue full · try again"
		return false
	}
}
func (m *Model) op(op, text string) bool {
	return m.request(session.Request{Op: op, Text: text, ID: m.Active})
}
func (m *Model) SaveDraft() {
	if m.Active != "" && !m.native() {
		m.op("draft", m.editor.Value())
	}
}
func (m *Model) current() *session.Session {
	if m.Terminal != nil && m.Terminal.ID == m.Active {
		return m.Terminal
	}
	for i := range m.Rooms {
		if m.Rooms[i].ID == m.Active {
			return &m.Rooms[i]
		}
	}
	for i := range m.Sessions {
		if m.Sessions[i].ID == m.Active {
			return &m.Sessions[i]
		}
	}
	return nil
}
func (m *Model) native() bool { s := m.current(); return s != nil && !s.Structured() }
func (m *Model) direct() bool {
	return m.native() && m.current().PID != 0 && !m.sidebar && m.dialog == nil && m.git == nil
}
func (m *Model) working() bool {
	s := m.current()
	return s != nil && s.Phase != "deliver" && s.Phase != "review" && s.Phase != "waiting" && (s.PID != 0 || len(s.Running) > 0) && s.Permission == "" && s.Busy
}
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.reuseBackdrop = false
	if _, ok := msg.(tea.MouseMsg); ok && m.motion.intro {
		m.motion.skip()
		return m, m.animate()
	}
	if e, ok := msg.(tea.MouseMsg); ok && m.direct() {
		mouse := uv.Mouse(e.Mouse())
		if _, motion := e.(tea.MouseMotionMsg); motion && !m.MouseReporting {
			return m, nil
		}
		r := m.layout.chat
		if image.Pt(mouse.X, mouse.Y).In(r) {
			mouse.X -= r.Min.X
			mouse.Y -= r.Min.Y
			op := "click"
			switch e.(type) {
			case tea.MouseWheelMsg:
				op = "wheel"
			case tea.MouseReleaseMsg:
				op = "release"
			case tea.MouseMotionMsg:
				op = "motion"
			}
			m.request(session.Request{Op: op, ID: m.Active, Mouse: mouse})
			return m, nil
		}
	}
	switch v := msg.(type) {
	case copied:
		if v.generation == m.sel.generation {
			if v.err != nil {
				m.notice = "Clipboard unavailable · " + v.backend + " · selection retained"
			} else if m.cfg.Config().Selection.Notify {
				m.notice = "Copied selection"
				if v.backend == "osc52" {
					m.notice = "Selection sent via OSC 52"
				}
			}
		}
	case edgeScroll:
		if m.sel.drag && uint64(v) == m.sel.generation {
			m.sel.edge = false
			pt := m.sel.point
			m.sel.point = image.Pt(-1, -1)
			cmd = m.dragTo(pt)
		}
	case tea.MouseMotionMsg:
		if !m.sel.drag && !m.direct() {
			m.hover = image.Pt(v.X, v.Y)
		}
		if m.sel.drag {
			cmd = m.dragTo(image.Pt(v.X, v.Y))
		}
	case tea.MouseReleaseMsg:
		if v.Button == tea.MouseLeft || v.Button == tea.MouseNone {
			cmd = m.endSelection(image.Pt(v.X, v.Y))
		}
	case enhancement:
		m.enhanced(v)
	case ideaResult:
		m.ideaReady(v)
	case catalog:
		m.showCatalog(v)
	case setupResult:
		m.reviewRTK(v)
	case worktreeResult:
		if v.err != nil {
			m.notice = v.err.Error()
		} else if m.Active == v.id {
			m.workdir = v.path
			m.roomCommand("add", "")
		} else {
			m.notice = "Worktree created · " + v.path
		}
	case *json.Decoder:
		m.input = v
		cmd = m.read
	case disconnected:
		m.Err = fmt.Errorf("supervisor disconnected: %w", v.err)
		return m, tea.Quit
	case session.Snapshot:
		if m.level() > 0 && m.working() && m.current().Phase == "generating" && m.motion.running {
			m.motion.step()
		}
		m.agentEffects(v)
		m.linked = true
		if m.Active != v.Active || len(v.Sessions) != len(m.Sessions) || len(v.Rooms) != len(m.Rooms) {
			m.motion.burst()
			if m.Active == v.Active {
				m.react("collection")
			}
		}
		for i, s := range v.Sessions {
			if i < len(m.Sessions) && m.Sessions[i].ID == s.ID && ((m.Sessions[i].Busy && s.Phase == "completed") || (m.Sessions[i].PID != 0 && s.PID == 0)) {
				m.motion.burst()
			}
		}
		changed := v.Active != m.Active
		if changed {
			m.clearSelection()
			m.positions[m.Active] = m.scroll
		}
		if m.TurnToken != "" && m.TurnToken != v.TurnToken && m.dialog != nil && m.dialog.name == "confirmTurn" {
			m.dialog = nil
		}
		// Preserve focus by ID when another dashboard adds or removes a row.
		if !changed && (len(m.Sessions) != len(v.Sessions) || len(m.Rooms) != len(v.Rooms)) {
			target := v.Active
			if v.RoomID != "" {
				target = v.RoomID
			}
			if m.sidebar && m.index >= 0 && m.index < len(m.navigation()) {
				target = m.navigation()[m.index].ID
			}
			if !m.sidebar || m.index >= 0 {
				m.index = max(0, min(m.index, len(v.Sessions)+len(v.Rooms)-1))
				for i, s := range v.Sessions {
					if s.ID == target {
						m.index = i
					}
				}
				for i, s := range v.Rooms {
					if s.ID == target {
						m.index = len(v.Sessions) + i
					}
				}
			}
		}
		if len(m.Inbox) != len(v.Inbox) {
			m.react("approval")
		}
		m.Snapshot = v
		m.summarize()
		if s := m.current(); s != nil && s.Desk.Chat && !changed && m.index >= 0 {
			m.index = min(m.index, len(m.navigation())-1)
		}
		if d := m.dialog; d != nil && d.name == "inspect" && d.token != "" {
			d.review = "Session removed"
			for _, s := range m.sideRows() {
				if s.ID == d.token {
					d.review = usageText(s)
					break
				}
			}
		}
		if m.git != nil {
			cur := m.current()
			if m.Active != m.git.sessionID || cur == nil || cur.CWD != m.git.dir {
				m.closeGitDashboard()
			}
		}
		if d := m.dialog; d != nil && d.name == "review" && (m.current() == nil || m.current().RequestID != d.token) {
			m.dialog = nil
		}
		if changed {
			m.inRail = false
			m.participant = 0
			m.sidebar, m.menu, m.dialog, m.scroll = false, nil, nil, m.positions[v.Active]
			m.chat = chatCache{}
			m.editor.Reset()
			if s := m.current(); s != nil {
				if s.Structured() {
					m.editor.SetValue(s.Draft)
				}
				if _, ok := m.expanded[s.ID]; !ok {
					m.expanded[s.ID] = m.cfg.Config().ExpandTools
				}
				for i, r := range m.navigation() {
					if r.ID == s.ID || r.ID == m.RoomID {
						m.index = i
					}
				}
			}
		}
		if v.Inspection != "" {
			m.inspect(v.Inspection)
		}
		if v.Notice != "" {
			m.react("notice")
			m.notice = v.Notice
		}
		cmd = m.read
	case tea.WindowSizeMsg:
		m.wake()
		m.width, m.height = v.Width, v.Height
	case tea.KeyPressMsg:
		if m.motion.intro {
			m.motion.skip()
			m.wake()
			return m, m.animate()
		}
		m.reuseBackdrop = (m.dialog != nil || m.git != nil) && m.notice == ""
		m.notice = ""
		m.neutralNotice = ""
		if !m.direct() {
			if v.Code == tea.KeyEnter {
				m.react("send")
			} else if v.Text != "" {
				m.react("type")
			} else {
				m.react("navigate")
			}
		}
		before := m.dialog
		cmd = m.key(v)
		if before != m.dialog {
			if m.dialog == nil {
				m.react("dismiss")
			} else {
				m.react("present")
			}
		}
	case tea.PasteMsg:
		if !m.direct() {
			m.react("type")
		}
		m.motion.skip()
		if m.git != nil {
			// The Git dashboard owns focus; ignore paste without forwarding.
		} else if m.direct() {
			m.op("paste", v.Content)
		} else if m.dialog != nil && m.dialog.form != nil {
			m.formKey(v)
		} else if m.dialog != nil {
			m.dialog.edit(v)
		} else if !m.sidebar && !m.native() {
			cmd = m.edit(v)
		}
	case tea.MouseClickMsg:
		if v.Button == tea.MouseRight {
			m.contextAt(image.Pt(v.X, v.Y))
		}
		if v.Button == tea.MouseLeft {
			if !m.beginSelection(image.Pt(v.X, v.Y)) {
				m.react("open")
				cmd = m.click(v.X, v.Y)
			}
		}
	case tea.MouseWheelMsg:
		m.react("navigate")
		d := m.cfg.Config().WheelLines
		if v.Button == tea.MouseWheelDown {
			d = -d
		}
		if m.git != nil {
			m.gitScroll(-d)
			return m, m.animate()
		}
		if m.dialog != nil {
			m.dialog.move(-d)
		} else if m.menu != nil {
			move(m.menu, -d)
		} else if image.Pt(v.X, v.Y).In(m.layout.rail) {
			m.sidebar, m.inRail = true, true
			m.moveParticipant(-d)
		} else if m.Active == "" {
			if d > 0 {
				m.moveHome(-1)
			} else {
				m.moveHome(1)
			}
		} else {
			m.scrollBy(d)
			if m.sel.drag {
				pt := m.sel.point
				m.sel.point = image.Pt(-1, -1)
				cmd = m.dragTo(pt)
			}
		}
	case animTickMsg:
		if !m.motion.running || v.gen != m.motion.gen {
			return m, nil
		}
		m.motion.running = false
		m.reuseBackdrop = m.dialog != nil
		m.motion.step()
		return m, m.animate()
	case discovered:
		m.setAgents(v)
		if m.scanned {
			m.notice = fmt.Sprintf("Found %d agents", len(v))
		}
		m.scanned = true
	case resourcesMsg:
		if m.dialog != nil && m.dialog.name == "resources" {
			m.show("resources", "Resources · CPU / RSS", v)
		}
	case gitInspectMsg:
		if m.git != nil && v.dashboard == m.git && v.seq == m.git.reqSeq {
			d := m.git
			if d.inspectCancel != nil {
				d.inspectCancel = nil
			}
			d.inflight = false
			d.loading = false
			d.updatedAt = m.motion.t
			if v.err != nil {
				d.err = v.err
				d.snap = nil
			} else {
				d.err = nil
				changes := len(v.snap.Status.Files)
				if d.lastChanges >= 0 && changes != d.lastChanges {
					d.highlight = m.motion.t + 1.2
				}
				d.lastChanges = changes
				d.snap = v.snap
			}
			if d.pending {
				d.pending = false
				if next := m.gitRefresh(false); next != nil {
					cmd = tea.Batch(cmd, next)
				}
			}
		}
	case gitPollMsg:
		if m.git != nil && v.dashboard == m.git && !v.canceled {
			d := m.git
			d.polling = false
			var cmds []tea.Cmd
			if next := m.gitRefresh(false); next != nil {
				cmds = append(cmds, next)
			}
			if poll := m.gitSchedulePoll(); poll != nil {
				cmds = append(cmds, poll)
			}
			if len(cmds) > 0 {
				cmd = tea.Batch(cmds...)
			}
		}
	case gitTextMsg:
		if v.err != nil {
			m.gitNoticeError(v.err)
		} else {
			m.show("inspect", "Git · "+v.title, nil)
			m.dialog.review = gitOutputText(v.output)
		}
	case gitMutationMsg:
		if v.err != nil {
			m.gitNoticeError(v.err)
		} else {
			if v.neutral {
				m.notice = v.summary
				m.neutralNotice = v.summary
			} else {
				m.neutralNotice = ""
				m.notice = v.summary
			}
			if m.git != nil && m.git.sessionID == v.sessionID {
				if next := m.gitDashboardInvalidate(); next != nil {
					cmd = tea.Batch(cmd, next)
				}
			}
		}
	case gitConfirmMsg:
		m.gitConfirm(v.title, v.review, v.highRisk, v.action)
	default:
		if m.git != nil {
			// Keep underlying controls inert while the Git dashboard holds focus.
		} else if m.dialog != nil {
			m.dialog.edit(msg)
		} else if !m.native() && !m.sidebar {
			cmd = m.edit(msg)
		}
	}
	if m.sel.drag && (m.dialog != nil || m.menu != nil) {
		m.clearSelection()
	}
	m.checkDraft()
	m.promptResume()
	m.resize()
	if m.git != nil && m.git.pendingPoll {
		m.git.pendingPoll = false
		if poll := m.gitSchedulePoll(); poll != nil {
			cmd = tea.Batch(cmd, poll)
		}
	}
	if motion := m.animate(); motion != nil {
		cmd = tea.Batch(cmd, motion)
	}
	return m, cmd
}
func (m *Model) edit(msg tea.Msg) tea.Cmd {
	old := m.editor.Value()
	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	text := m.editor.Value()
	if old != text {
		m.menu = nil
		m.argument = ""
		if strings.HasPrefix(text, "/") && !strings.HasPrefix(text, "//") && !strings.ContainsAny(text, " \n\t") {
			m.menu = m.picker(commands, text[1:])
			selectCommand(m.menu, text[1:])
		} else {
			m.suggest(text)
		}
	}
	return cmd
}
func (m *Model) scrollBy(d int) {
	if m.Active == "" {
		return
	}
	if s := m.current(); s != nil && s.Structured() {
		h := m.layout.chat.Dy()
		if s.Shared && h >= 10 {
			h--
		}
		m.scroll = min(max(0, m.scroll+d), max(0, len(m.chat.lines)-h))
		return
	}
	m.request(session.Request{ID: m.Active, Op: "scroll", Delta: d})
}
func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	key := k.String()
	if m.dialog == nil && !m.direct() {
		cfg := m.cfg.Config()
		if key == cfg.InboxKey || key == cfg.ChatKey {
			if m.git != nil {
				m.closeGitDashboard()
			}
			if key == cfg.ChatKey {
				m.library("chat")
			} else if len(m.Inbox) > 0 {
				m.openRequest(m.Inbox[0])
			} else {
				m.inbox()
			}
			return nil
		}
	}
	if m.git != nil {
		return m.gitKey(k)
	}
	if m.dialog != nil {
		return m.dialogKey(k)
	}
	if key == "esc" && (m.sel.valid || m.sel.drag) {
		m.clearSelection()
		return nil
	}
	if key == "ctrl+shift+c" && m.sel.valid {
		return m.copySelection()
	}
	if key == "alt+l" || key == "ctrl+shift+l" {
		return m.utilityPicker(utility.Provider{})
	}
	if !m.native() && !m.sidebar {
		if (key == "esc" || key == "ctrl+c") && m.aux.cancel != nil {
			m.cancelEnhancement()
			m.notice = "Enhancement cancelled"
			return nil
		}
		if key == "ctrl+l" {
			return m.enhance()
		}
		if key == "ctrl+z" && m.aux.result != "" && m.editor.Value() == m.aux.result {
			m.editor.SetValue(m.aux.original)
			m.aux.result, m.aux.original = "", ""
			m.notice = "Original restored"
			return nil
		}
	}
	switch key {
	case "f10":
		if !m.direct() {
			m.activeActions()
			return nil
		}
	case "f9":
		if s := m.current(); s != nil && s.Shared {
			if m.layout.rail.Empty() {
				return m.command("members", "")
			}
			m.menu = nil
			m.argument = ""
			m.inRail = !m.inRail
			m.sidebar = m.inRail
			return nil
		}
	case "f7":
		if m.Terminal != nil || m.current() != nil && m.current().Shared {
			m.openTerminal("")
			return nil
		}
	case "f8":
		if m.Terminal != nil && m.TurnToken != "" {
			m.terminalTurn("", "")
			return nil
		}
		if m.direct() && m.cfg.Config().GlobalPrompt != "" {
			m.insertPrompt("")
			return nil
		}
		if m.direct() && m.Terminal == nil && m.PromptTicket != "" {
			m.nativePrompt("")
			return nil
		}
	case "f2":
		m.show("help", "Agentic  /  Commands", commands)
		return nil
	case "f5":
		if !m.direct() {
			m.manage()
			return nil
		}
	case "f3":
		return m.command("sessions", "")
	case "f4":
		m.scroll = 0
		if m.native() {
			m.op("latest", "")
		}
		return nil
	case "ctrl+t":
		if m.layout.side.Empty() {
			return m.command("sessions", "")
		}
		m.sidebar = !m.sidebar
		return nil
	case "ctrl+b":
		m.collapse()
		return nil
	case "ctrl+n":
		return m.command("new", "")
	case "ctrl+q":
		return tea.Quit
	case "f6":
		if m.native() {
			break
		}
		m.expanded[m.Active] = !m.expanded[m.Active]
		prefix := m.Active + "\x00"
		for key := range m.toolExpanded {
			if strings.HasPrefix(key, prefix) {
				delete(m.toolExpanded, key)
			}
		}
		m.chat = chatCache{}
		return nil
	}
	if m.native() && !m.sidebar {
		switch key {
		case "alt+pgup", "alt+pgdown", "pgup", "pgdown":
			if strings.HasPrefix(key, "alt+") || m.Offset > 0 || (!m.Alternate && !m.MouseReporting) {
				d := max(1, m.layout.chat.Dy()-1)
				if strings.HasSuffix(key, "pgdown") {
					d = -d
				}
				m.scrollBy(d)
				return nil
			}
		}
		if m.direct() {
			m.request(session.Request{ID: m.Active, Op: "key", Key: uv.KeyPressEvent(k)})
		}
		return nil
	}
	switch key {
	case "ctrl+p":
		m.review()
		return nil
	case "ctrl+c":
		if m.editor.Value() != "" {
			m.editor.Reset()
			m.menu = nil
		} else if m.Active != "" {
			m.op("interrupt", "")
		}
		return nil
	case "pgup":
		m.scrollBy(max(1, m.layout.chat.Dy()-1))
		return nil
	case "pgdown":
		m.scrollBy(-max(1, m.layout.chat.Dy()-1))
		return nil
	}
	if m.menu != nil {
		if key == "enter" && m.argument == "/ask " {
			target := strings.TrimSpace(strings.TrimPrefix(m.editor.Value(), "/ask "))
			m.menu = nil
			m.argument = ""
			m.editor.Reset()
			return m.command("ask", target)
		}
		switch key {
		case "esc":
			m.menu = nil
			m.editor.Reset()
			return nil
		case "up", "down":
			move(m.menu, direction(key))
			return nil
		case "enter", "tab":
			if item, ok := m.menu.SelectedItem().(*CompletionItem); ok {
				name := item.Value().(string)
				if m.argument != "" {
					arg := m.argument
					m.argument = ""
					m.menu = nil
					m.editor.Reset()
					if key == "tab" || arg == "@" {
						m.editor.SetValue(arg + name + " ")
						m.editor.CursorEnd()
						return nil
					}
					if strings.HasPrefix(arg, "/git ") {
						sub := strings.TrimSpace(strings.TrimPrefix(arg, "/git"))
						return m.command("git", strings.TrimSpace(sub+" "+name))
					}
					return m.command(strings.TrimSpace(strings.TrimPrefix(arg, "/")), name)
				}
				m.menu = nil
				m.editor.Reset()
				if key == "tab" {
					m.editor.SetValue("/" + name + " ")
					return nil
				}
				return m.command(name, "")
			}
			m.notice = "Unknown command · use // to forward"
			return nil
		}
	}
	if m.Active == "" && m.menu == nil {
		switch key {
		case "tab", "shift+tab":
			delta := dashboardTab(1)
			if key == "shift+tab" {
				delta = -1
			}
			m.switchTab((m.dashboard.tab + delta + tabCount) % tabCount)
			return nil
		case "left", "right":
			if m.editor.Value() == "" {
				if key == "left" {
					m.switchTab((m.dashboard.tab + tabCount - 1) % tabCount)
				} else {
					m.switchTab((m.dashboard.tab + 1) % tabCount)
				}
				return nil
			}
		case "up", "down":
			m.moveHome(direction(key))
			return nil
		}
	}
	if key == "tab" {
		if m.layout.side.Empty() {
			return m.command("sessions", "")
		}
		m.sidebar = !m.sidebar
		return nil
	}
	if m.sidebar {
		if m.inRail {
			switch key {
			case "left":
				m.inRail = false
			case "esc":
				m.sidebar = false
			case "up", "down":
				m.moveParticipant(direction(key))
			case "enter":
				return m.command("ask", m.current().Members[m.participant].Name)
			}
			return nil
		}
		switch key {
		case "right":
			m.inRail = !m.layout.rail.Empty()
		case "up", "down":
			m.index = min(max(-2, m.index+direction(key)), len(m.navigation())-1)
		case "esc":
			m.sidebar = false
		case "enter":
			if m.index == -2 {
				return m.command("dashboard", "")
			}
			if m.index == -1 {
				return m.command("settings", "")
			}
			if m.index < len(m.navigation()) {
				m.selectSession(m.navigation()[m.index].ID)
			}
		}
		return nil
	}
	if key == "enter" {
		value := m.editor.Value()
		if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
			name, args, _ := strings.Cut(value[1:], " ")
			m.editor.Reset()
			return m.command(name, strings.TrimSpace(args))
		}
		if m.Active == "" {
			return m.openHome()
		}
		if strings.TrimSpace(value) == "" {
			return nil
		}
		if s := m.current(); s == nil || s.Status != "running" || s.Initializing || s.Busy || s.Permission != "" {
			m.notice = "Session unavailable · check /status or Ctrl+P"
			return nil
		}
		if s := m.current(); s.Shared {
			if s.Archived {
				m.notice = "Archived · /restore"
				return nil
			}
			if strings.HasPrefix(value, "@") {
				who, task, _ := strings.Cut(value[1:], " ")
				if task == "" {
					m.notice = "Use @name message"
					return nil
				}
				found := false
				for _, a := range s.Members {
					if strings.EqualFold(a.Name, who) && !a.Profile.Muted && a.PID != 0 {
						found = true
					}
				}
				if !found {
					m.notice = "Member unavailable · /members"
					return nil
				}
				if m.request(session.Request{Op: "send", ID: s.ID, Target: who, Text: task}) {
					m.editor.Reset()
				}
				return nil
			}
			if s.Policy.Mode == "manual" {
				m.notice = "Manual · @name message"
				return nil
			}
			for _, member := range s.Members {
				if !member.Profile.Muted && member.State == "offline" {
					m.notice = "Member offline · /restore or /ask another"
					return nil
				}
			}
		}
		if s := m.current(); s.Shared && len(s.Members) == 0 {
			m.notice = "Use /add to invite a member"
			return nil
		}
		if m.op("send", strings.TrimPrefix(value, "/")) {
			m.editor.Reset()
			m.scroll = 0
		}
		return nil
	}
	if key == "shift+enter" || key == "alt+enter" {
		m.editor.InsertString("\n")
		return nil
	}
	return m.edit(k)
}
func (m *Model) selectSession(id string) {
	m.SaveDraft()
	r := session.Request{Op: "select", ID: id}
	if s := m.current(); s != nil && s.Shared && id != "" {
		r.Width, r.Height = m.nativeSize()
	}
	for _, s := range m.Sessions {
		if s.ID == id && !s.Structured() {
			r.Width, r.Height = m.nativeSize()
		}
	}
	m.request(r)
	m.sidebar = false
}
func (m *Model) collapse() {
	m.collapsed = !m.collapsed
	m.cfg.Config().Collapsed = m.collapsed
	m.sidebar = false
}
