package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/config"
	"github.com/golune/agentic/internal/discovery"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/tui/list"
	"github.com/golune/agentic/internal/utility"
)

type choice struct{ value, label string }

var commands = append([]choice{
	{"new", "Launch an agent"},
	{"attach", "Add a project file to the draft"}, {"edit", "Edit last message as a new draft"}, {"code", "Copy a fenced code block"}, {"coordinate", "Review and delegate a prompt from AgenticChat"},
	{"library", "Search saved sessions and rooms"}, {"stats", "Workspace activity and usage"}, {"chat", "AgenticChat conversations"}, {"ideas", "Generate ideas with utility model"}, {"inbox", "Requests and decisions"}, {"access", "Session permissions"},
	{"enhance", "Ctrl+L · enhance draft · Ctrl+Z undo"},
	{"utility", "Alt+L / Ctrl+Shift+L · utility model"},
	{"selection", "Text selection · Ctrl+Shift+C copy"},
	{"agents", "Room members or installed agents"},
	{"agent", "Inspect / add / edit / remove custom agents"},
	{"sessions", "Browse sessions"},
	{"switch", "Select a session"},
	{"model", "Set model and restart"},
	{"cwd", "Change directory and restart"},
	{"rename", "Edit session title"}, {"retry", "Resubmit the last request"},
	{"stop", "Cancel room cycle or stop standalone"},
	{"restart", "Start a fresh process"},
	{"resumes", "Learned PTY resume templates"},
	{"detach", "Return to dashboard"},
	{"resume", "Attach or relaunch"},
	{"send", "Review a standalone terminal prompt"}, {"status", "Usage dashboard · tokens, context and limits"}, {"processes", "Inspect processes"}, {"actions", "Session actions · F10"},
	{"resources", "Sample CPU and memory"},
	{"broadcast", "All room members or standalone agents"},
	{"refresh", "Scan for agents"},
	{"theme", "Choose, reload or validate themes"}, {"animations", "Motion and frame rate"},
	{"settings", "Dashboard settings"},
	{"dashboard", "Return home"},
	{"room", "Create shared session"},
	{"rooms", "Browse shared sessions"},
	{"add", "Launch a room member"},
	{"members", "Inspect shared agents"},
	{"lead", "Move a member to the first turn"},
	{"relay", "Send last reply to a member"},
	{"activity", "Room events · filter by @name, type or request ID"},
	{"ask", "@name [message] · F9 participants"},
	{"remove", "Stop a room member"},
	{"rounds", "Rounds per discussion"},
	{"cancel", "Cancel shared turn queue"},
	{"disband", "Close room and stop members"},
	{"prompt", "Edit global prompt prefix"},
	{"insert", "Paste global prompt into PTY · F8"},
	{"instructions", "Save prompt as project instructions"},
	{"rtk", "RTK project setup · status / remove"},
	{"git", "Git dashboard and repository actions"},
	{"clear", "Clear visible history"},
	{"help", "Keyboard and commands"},
	{"about", "Project, licenses and credits"},
	{"quit", "Close dashboard"},
}, collaboration...)

type dialog struct {
	sessionList        bool
	run                func(string) tea.Cmd
	accept             func(string)
	form               *creation
	agent              *agentDraft
	hint, problem      string
	name, title, token string
	field              textinput.Model
	items              *list.FilterableList
	review             string
	offset             int
}

func (m *Model) picker(opts []choice, query string) *list.FilterableList {
	c := m.colors
	l := list.NewFilterableList()
	normal := m.applyComponent(theme.ComponentMenu, c.FG, false).Background(m.compBG(theme.ComponentMenu, c.Surface))
	selected := m.selectionStyle()
	match := m.applyComponent(theme.ComponentAccent, c.Accent, false).Underline(true)
	var items []list.FilterableItem
	for _, o := range opts {
		label := o.label
		for _, cmd := range commands {
			if o == cmd {
				label = fmt.Sprintf("/%-12s %s", o.value, o.label)
				break
			}
		}
		items = append(items, NewCompletionItem(clean(label), o.value, normal, selected, match))
	}
	l.SetItems(items...)
	l.SetFilter(query)
	l.Focus()
	l.SelectFirst()
	return l
}
func (m *Model) show(name, title string, opts []choice) {
	f := textinput.New()
	f.CharLimit = 4096
	f.Prompt = "› "
	f.Placeholder = "Type a value…"
	f.SetVirtualCursor(false)
	f.SetStyles(m.textInputStyles())
	f.Focus()
	d := &dialog{name: name, title: title, field: f}
	if opts != nil {
		d.items = m.picker(opts, "")
		d.field.Prompt = m.icon("search") + "  "
		d.field.Placeholder = "Search…"
	}
	m.dialog = d
	if name == "confirmTurn" {
		d.hint = "↑↓ inspect   Enter continue   Esc cancel"
	}
}
func (d *dialog) edit(msg tea.Msg) {
	if d.review != "" {
		return
	}
	before := d.field.Value()
	d.field, _ = d.field.Update(msg)
	if d.items != nil && before != d.field.Value() {
		q := d.field.Value()
		if d.name == "help" {
			q = strings.TrimPrefix(q, "/")
			q, _, _ = strings.Cut(q, " ")
		}
		d.items.SetFilter(q)
		d.items.SelectFirst()
		if d.name == "help" {
			selectCommand(d.items, q)
		}
	}
}
func direction(key string) int {
	if key == "up" {
		return -1
	}
	return 1
}
func move(l *list.FilterableList, d int) {
	if d < 0 {
		if !l.SelectPrev() {
			l.SelectLast()
		}
	} else if !l.SelectNext() {
		l.SelectFirst()
	}
	l.ScrollToSelected()
}
func (d *dialog) move(n int) {
	if d.review != "" {
		d.offset = max(0, d.offset+n)
	} else if d.items != nil {
		move(d.items, n)
	}
}
func (m *Model) review() {
	if s := m.current(); s != nil && s.Permission != "" {
		for _, q := range m.Inbox {
			if q.ID == s.RequestID {
				m.openRequest(q)
				return
			}
		}
		m.show("review", "Permission request · ↑↓ inspect", nil)
		m.dialog.token = s.RequestID
		m.dialog.review = s.Permission
	} else {
		m.notice = "No pending structured request"
	}
}
func (m *Model) dialogKey(k tea.KeyPressMsg) tea.Cmd {
	d := m.dialog
	if d.form != nil {
		m.formKey(k)
		return nil
	}
	if d.agent != nil {
		m.agentKey(k)
		return nil
	}
	key := k.String()
	switch key {
	case "esc", "ctrl+c":
		if d.name == "resumeConfirm" {
			m.resumeAsked = ""
			m.resumeDefer = true
		}
		m.dialog = nil
		return nil
	case "up", "down":
		d.move(direction(key))
		return nil
	}
	if d.review != "" {
		if (d.name == "confirmTurn" || d.name == "gitConfirm") && key == "enter" {
			m.dialog = nil
			if d.run != nil {
				return d.run(d.review)
			}
			d.accept(d.review)
			return nil
		}
		if d.name == "review" && (key == "y" || key == "n") {
			op := "deny"
			if key == "y" {
				op = "approve"
			}
			m.request(session.Request{Op: op, ID: m.Active, Token: d.token})
			m.dialog = nil
		}
		return nil
	}
	if d.name == "help" && key == "enter" {
		raw := strings.TrimPrefix(d.field.Value(), "/")
		if name, arg, ok := strings.Cut(raw, " "); ok {
			m.dialog = nil
			return m.command(name, strings.TrimSpace(arg))
		}
	}
	if key != "enter" {
		d.edit(k)
		return nil
	}
	value := strings.TrimSpace(d.field.Value())
	if d.items != nil {
		item, ok := d.items.SelectedItem().(*CompletionItem)
		if !ok {
			return nil
		}
		value = item.Value().(string)
	}
	if d.run != nil {
		m.dialog = nil
		return d.run(value)
	}
	if d.accept != nil {
		m.dialog = nil
		d.accept(value)
		return nil
	}
	if d.name == "prefix" {
		m.dialog = nil
		m.setPrefix(value)
		return nil
	}
	if value == "" {
		return nil
	}
	m.dialog = nil
	switch d.name {
	case "new":
		for _, a := range m.agents {
			if a.ID == value {
				m.create(a)
				return nil
			}
		}
	case "settings":
		if value == "rtk" || value == "instructions" {
			return m.projectSetup(value, "")
		}
		m.changeSetting(value)
	case "relaytext":
		m.roomCommand("relay", d.token+" "+value)
	case "asktext":
		m.roomCommand("ask", d.token+" "+value)
	case "disband":
		if value == "confirm" {
			m.roomCommand("disband", value)
		}
	case "help", "manage":
		return m.command(value, "")
	case "sessions", "switch", "processes", "resources":
		m.selectSession(value)
	default:
		return m.command(d.name, value)
	}
	return nil
}

func (m *Model) command(name, arg string) tea.Cmd {
	m.sidebar = false
	switch name {
	case "ideas":
		m.ideas()
		return nil
	case "edit", "retry", "code", "coordinate", "attach":
		m.chatAction(name, arg)
		return nil
	case "inbox":
		m.inbox()
		return nil
	case "stats":
		m.statistics()
		return nil
	case "library":
		m.library(arg)
		return nil
	case "chat":
		m.library("chat")
		return nil
	case "access":
		if s := m.current(); s != nil {
			m.access(*s)
		} else {
			m.notice = "Select a structured session"
		}
		return nil
	case "send":
		m.nativePrompt(arg)
		return nil
	case "actions":
		m.activeActions()
		return nil
	case "status":
		if arg != "" {
			for _, s := range m.sideRows() {
				if s.ID == arg || strings.EqualFold(session.Short(s.Title), arg) {
					m.usage(s.ID)
					return nil
				}
			}
			m.notice = "Session not found"
			return nil
		}
		if m.RoomID != "" {
			m.usage(m.RoomID)
		} else if m.Active != "" {
			m.usage(m.Active)
		} else {
			var opts []choice
			for _, s := range m.sideRows() {
				opts = append(opts, choice{s.ID, session.Short(s.Title) + " · " + s.State()})
			}
			if len(opts) == 0 {
				m.notice = "No sessions"
				return nil
			}
			m.choose("Usage   /   Select session or room", opts, m.usage)
		}
		return nil
	case "git":
		return m.gitCommand(arg)
	case "resumes":
		m.resumeCommand(arg)
		return nil
	case "agent":
		m.agentCommand(arg)
		return nil
	case "utility":
		return m.utilityPicker(utility.Provider{})
	case "enhance":
		return m.enhance()
	case "selection":
		m.selectionSettings()
		return nil
	case "insert":
		m.insertPrompt(arg)
		return nil
	case "rtk", "instructions":
		return m.projectSetup(name, arg)
	case "terminal":
		m.openTerminal(arg)
		return nil
	case "deliver", "reply":
		m.terminalTurn(name, arg)
		return nil
	}
	if m.Terminal != nil {
		switch name {
		case "stop", "cancel":
			m.request(session.Request{ID: m.RoomID, Op: "interrupt"})
			return nil
		case "broadcast":
			m.notice = "F7 to broadcast from the room"
			return nil
		}
	}
	r := m.selectedRoom()
	inside := r != nil && m.Active == r.ID
	if inside {
		switch name {
		case "agents":
			name = "members"
		case "broadcast", "stop", "model", "rename":
			return m.orchestrate(r, name, arg)
		case "resume":
			if arg == "" {
				return m.orchestrate(r, name, arg)
			}
		}
	}
	switch name {
	case "globals":
		m.promptSetting(arg)
		return nil
	case "defaults":
		m.budget(nil, arg)
		return nil
	case "manage":
		m.manage()
		return nil
	case "compact":
		m.changeSetting("compact")
		m.dialog = nil
		return nil
	case "groups":
		m.groups()
		return nil
	case "worktree":
		return m.worktree(arg)
	case "rename":
		if r != nil {
			return m.orchestrate(r, name, arg)
		}
	}
	for _, o := range collaboration {
		if o.value == name {
			return m.orchestrate(r, name, arg)
		}
	}
	switch name {
	case "quit":
		return tea.Quit
	case "new", "agents":
		if arg == "" {
			opts := []choice{}
			// Offer structured protocol modes before PTY variants.
			for _, native := range []bool{false, true} {
				for _, a := range m.agents {
					if (adapters.For(a.ID).Protocol == adapters.Native) != native {
						continue
					}
					opts = append(opts, choice{a.ID, fmt.Sprintf("%-16s %-4s  %-8s %-18s %s", a.Name, adapters.For(a.ID).Protocol, adapters.KindLabel(a.ID), a.ID, a.Executable)})
				}
			}
			m.show("new", "New session · "+shortPath(m.cwd), opts)
			return nil
		}
		id, dir, _ := strings.Cut(arg, " ")
		if dir == "" {
			dir = m.cwd
		}
		for _, a := range m.agents {
			if a.ID == id || a.Basename == id {
				if err := m.launch(&creation{agent: a, path: dir}); err != nil {
					m.notice = err.Error()
				}
				return nil
			}
		}
		m.notice = "Agent unavailable · /refresh"
	case "sessions", "switch", "resume", "processes", "resources":
		if name == "resume" && arg == "" {
			if s := m.current(); s != nil && !s.Shared {
				if s.PID == 0 {
					m.request(session.Request{Op: "resume", ID: s.ID})
				} else {
					m.notice = "Session already running"
				}
				return nil
			}
		}
		if arg != "" {
			for _, s := range m.sideRows() {
				if s.ID == arg || s.Title == arg || strings.EqualFold(session.Short(s.Title), arg) {
					m.selectSession(s.ID)
					if name == "resume" && !s.Shared && s.PID == 0 {
						m.request(session.Request{Op: "resume", ID: s.ID})
					}
					return nil
				}
			}
			m.notice = "Session not found"
			return nil
		}
		opts := []choice{}
		for _, s := range m.sideRows() {
			if s.Shared {
				if name != "resources" {
					opts = append(opts, choice{s.ID, "◆ " + session.Short(s.Title) + "   shared · " + roomLabel(s)})
				}
				continue
			}
			label := fmt.Sprintf("%s  %s  %s  %s", session.Short(s.Title), s.State(), s.ID, shortPath(s.CWD))
			if name == "processes" {
				label = fmt.Sprintf("%s  %s  PID %d  %s  %s", session.Short(s.Title), s.State(), s.PID, s.Model, s.Detail)
			}
			opts = append(opts, choice{s.ID, label})
		}
		if name == "resources" {
			sessions := append([]session.Session(nil), m.Sessions...)
			for _, room := range m.Rooms {
				for _, a := range room.Members {
					sessions = append(sessions, session.Session{ID: room.ID, Title: room.Title + " / " + a.Name, PID: a.PID})
				}
			}
			if len(sessions) == 0 {
				m.notice = "No processes"
				return nil
			}
			m.show(name, "Sampling CPU and memory…", []choice{})
			return func() tea.Msg { return resources(sessions) }
		}
		m.show(name, "Sessions · "+name, opts)
	case "about":
		m.inspect("Agentic · maintained by golune\nhttps://github.com/golune/agentic\n\nTerminal orchestration for independently installed agents.\n\nSource available under FSL-1.1-MIT. See LICENSE and NOTICE for permitted use and version-specific future grants. The workspace and motion design are Agentic’s. NOTICE traces retained UI adaptations and the fetch renderer. Character rights and dependency terms are separate. See ARTWORK.md and THIRD_PARTY_NOTICES.txt.")
		m.dialog.title = "About Agentic"
	case "help":
		m.show("help", "Agentic · F2 commands · F3 sessions", commands)
	case "settings":
		m.settings()
	case "dashboard":
		m.switchTab(startTab)
		m.selectSession("")
	case "activity":
		if !inside {
			m.notice = "Open a room first"
		} else {
			m.op("activity", arg)
		}
		return nil
	case "room", "rooms", "add", "members", "lead", "relay", "ask", "remove", "cancel", "disband":
		m.roomCommand(name, arg)
	case "prompt":
		m.promptSetting(arg)
	case "rounds", "rows", "wheel", "buffer":
		if name == "rounds" && arg == "" {
			m.show(name, "Rounds per message · each agent runs once per round", []choice{{"1", "1  ·  One pass"}, {"2", "2  ·  Review peer replies"}, {"3", "3  ·  Extended discussion"}})
			return nil
		}
		m.numberSetting(name, arg)
	case "sidebar":
		m.collapse()
	case "animations":
		if arg == "" {
			cfg := m.cfg.Config()
			preset := cfg.Animations
			if cfg.ReducedMotion {
				preset = "reduced"
			}
			m.show(name, fmt.Sprintf("Motion  /  %s  ·  %d fps", preset, cfg.FPS), []choice{
				{"maximal", "Maximal   /   full spectrum"}, {"normal", "Normal   /   softer ambience"}, {"minimal", "Minimal   /   activity only"}, {"off", "Off   /   static"}, {"reduced", "Reduced motion"}, {"fps 12", "12 fps"}, {"fps 24", "24 fps"}, {"fps 30", "30 fps"}, {"fps 60", "60 fps"}})
			return nil
		}
		cfg := m.cfg.Config()
		switch arg {
		case "maximal", "normal", "minimal", "off":
			cfg.Animations = arg
			cfg.ReducedMotion = false
		case "reduced":
			cfg.ReducedMotion = true
		default:
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "fps "))
			if err != nil || n < 1 || n > 60 {
				m.notice = "Use /animations fps 1–60"
				return nil
			}
			cfg.FPS = n
		}
		m.motion.reset()
		m.dashboard.from, m.dashboard.changed = float64(m.dashboard.tab), 0
		m.notice = "Motion · " + arg
	case "theme":
		if arg == "" {
			_, _ = m.cfg.ReloadThemes()
			var choices []choice
			for _, d := range theme.All() {
				label := d.Label
				if d.Custom {
					label += "  ·  user"
				}
				choices = append(choices, choice{string(d.ID), label})
			}
			m.show(name, "Theme  ·  "+shortPath(m.cfg.ThemeDir()), choices)
			return nil
		}
		if arg == "reload" {
			ids, err := m.cfg.ReloadThemes()
			if err != nil {
				m.notice = "Themes · " + err.Error()
			} else {
				m.notice = fmt.Sprintf("Themes reloaded · %d user themes", len(ids))
			}
			return nil
		}
		if strings.HasPrefix(arg, "validate ") {
			path, err := expand(m.cwd, strings.TrimSpace(strings.TrimPrefix(arg, "validate ")))
			if err != nil {
				m.notice = err.Error()
				return nil
			}
			if d, err := theme.LoadFile(path); err != nil {
				m.notice = err.Error()
			} else {
				m.notice = fmt.Sprintf("Valid theme · %s · %s", d.ID, d.Label)
			}
			return nil
		}
		_, _ = m.cfg.ReloadThemes()
		if err := m.cfg.SetTheme(config.Theme(arg)); err != nil {
			m.notice = err.Error()
		} else {
			m.theme()
			m.notice = "Theme · " + theme.Lookup(config.Theme(arg)).Label

		}
	case "refresh":
		return func() tea.Msg { a, _ := discovery.NewDiscovery().Discover(); return discovered(a) }
	case "detach":
		m.selectSession("")
	case "rename", "cwd", "model", "broadcast":
		if s := m.current(); s != nil && s.Shared && name != "broadcast" {
			m.notice = "Change members with /remove and /add"
			return nil
		}
		if name != "broadcast" && m.Active == "" {
			m.notice = "Select a session first"
			return nil
		}
		if arg == "" {
			if name == "cwd" {
				m.createStep(&creation{}, "cwd")
				return nil
			}
			if name == "model" && len(m.current().Models) > 0 {
				var opts []choice
				for _, model := range m.current().Models {
					opts = append(opts, choice{model, model})
				}
				m.show("model", "Choose model · restarts process", opts)
				return nil
			}
			titles := map[string]string{"rename": "Rename session", "cwd": "Directory · restarts process", "model": "Model ID · restarts process", "broadcast": "Send to standalone agents including PTYs"}
			m.show(name, titles[name], nil)
			if name == "rename" {
				m.dialog.field.SetValue(session.Short(m.current().Title))
				m.dialog.field.CursorEnd()
			}
			return nil
		}
		if name == "cwd" {
			path, err := resolveDir(m.cwd, arg)
			if err != nil {
				m.notice = err.Error()
				return nil
			}
			arg = path
		}
		if name == "model" {
			if _, err := adapters.Args(m.current().AgentID, arg); err != nil {
				m.notice = err.Error()
				return nil
			}
		}
		if name == "broadcast" {
			for _, target := range m.Sessions {
				if !target.Structured() && target.Status == "running" {
					m.show("confirmTurn", "Broadcast · verify all native prompts are ready", nil)
					m.dialog.review = clean(arg)
					if prefix := m.cfg.Config().GlobalPrompt; prefix != "" && !strings.HasPrefix(strings.TrimSpace(arg), "/") {
						m.dialog.review = clean(prefix) + "\n\n" + m.dialog.review
					}
					m.dialog.hint = "Enter send to standalone sessions   Esc cancel"
					m.dialog.accept = func(string) { m.request(session.Request{Op: name, Text: arg}) }
					return nil
				}
			}
			m.request(session.Request{Op: name, Text: arg})
		} else {
			m.op(name, arg)
		}
	case "stop", "restart", "clear":
		id := m.Active
		if arg != "" {
			id = ""
			for _, s := range m.Sessions {
				if s.ID == arg || s.Title == arg || strings.EqualFold(session.Short(s.Title), arg) {
					id = s.ID
					break
				}
			}
		}
		if id == "" {
			m.notice = "Select a session first"
			return nil
		}
		m.request(session.Request{Op: name, ID: id})
	default:
		m.notice = "Unknown command · use // to forward"
	}
	return nil
}

type resourcesMsg []choice

func sample(pid int) (int64, int64) {
	b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	fields := strings.Fields(string(b[strings.LastIndexByte(string(b), ')')+1:]))
	if len(fields) < 22 {
		return -1, 0
	}
	parse := func(i int) int64 { n, _ := strconv.ParseInt(fields[i], 10, 64); return n }
	return parse(11) + parse(12), parse(21) * int64(os.Getpagesize())
}
func resources(sessions []session.Session) resourcesMsg {
	before := map[int]int64{}
	for _, s := range sessions {
		if s.PID > 0 {
			before[s.PID], _ = sample(s.PID)
		}
	}
	start := time.Now()
	time.Sleep(350 * time.Millisecond)
	var rows = resourcesMsg{}
	for _, s := range sessions {
		info := "stopped"
		if s.PID > 0 {
			ticks, rss := sample(s.PID)
			info = "unavailable"
			if ticks >= 0 && before[s.PID] >= 0 {
				info = fmt.Sprintf("%.1f%%   %.1f MiB", float64(ticks-before[s.PID])/time.Since(start).Seconds(), float64(rss)/(1<<20))
			}
		}
		rows = append(rows, choice{s.ID, session.Short(s.Title) + "    " + info})
	}
	return rows
}

// Keep established prefixes stable when a new fuzzy match scores higher.
func selectCommand(l *list.FilterableList, query string) {
	if query == "" {
		return
	}
	var preferred string
	for _, cmd := range commands {
		if cmd.value == query {
			preferred = query
			break
		}
		if preferred == "" && strings.HasPrefix(cmd.value, query) {
			preferred = cmd.value
		}
	}
	if preferred != "" {
		for i, item := range l.FilteredItems() {
			if item.(*CompletionItem).Value() == preferred {
				l.SetSelected(i)
				return
			}
		}
	}
}
