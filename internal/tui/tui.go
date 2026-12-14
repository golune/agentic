// Package tui implements the Bubble Tea user interface: a sidebar of active
// agent sessions, a main output area, an input composer, and a searchable
// slash command menu. Its visual language is adapted from Crush's design
// system.
package tui

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sahilm/fuzzy"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/supervisor"
	"github.com/kilocode/agentic/internal/tui/style"
)

const (
	resourceTickInterval = 2 * time.Second
)

// focusMode is where keyboard input is directed.
type focusMode string

const (
	focusSidebar  focusMode = "sidebar"
	focusComposer focusMode = "composer"
	focusSlash    focusMode = "slash"
)

// procSample holds a previous /proc/pid/stat sample for CPU calculation.
type procSample struct {
	totalTicks float64
	last       time.Time
}

// Model is the top-level Bubble Tea model.
type Model struct {
	ctx       context.Context
	service   *session.Service
	sup       *supervisor.Supervisor
	registry  *adapters.Registry
	discovery *discovery.Discovery
	config    *config.Service
	styles    *style.Styles
	log       *slog.Logger

	width, height int

	currentSessionID string
	sidebarIndex     int
	sessions         []*session.Session

	focus focusMode

	composer textinput.Model

	slashOpen     bool
	slashInput    string
	slashMatches  []Command
	slashSelected int

	selectedModel string

	statusMessage string
	statusTime    time.Time

	outputView string

	notifications []string

	events      chan session.Event
	prevSamples map[int]procSample
}

// NewModel creates the UI model wired to the services.
func NewModel(ctx context.Context, svc *session.Service, sup *supervisor.Supervisor, reg *adapters.Registry, disc *discovery.Discovery, cfg *config.Service, log *slog.Logger) *Model {
	if log == nil {
		log = slog.Default()
	}
	ti := textinput.New()
	ti.Placeholder = "Send a prompt to the selected agent... (/ for commands)"
	ti.CharLimit = 5000

	theme := cfg.Config().Theme
	if theme == "" {
		theme = config.ThemeDark
	}
	m := &Model{
		ctx:         ctx,
		service:     svc,
		sup:         sup,
		registry:    reg,
		discovery:   disc,
		config:      cfg,
		styles:      style.NewStyles(style.PaletteFor(string(theme))),
		log:         log,
		focus:       focusComposer,
		composer:    ti,
		events:      make(chan session.Event, 16),
		prevSamples: make(map[int]procSample),
	}
	svc.Subscribe(m)
	m.reloadSessions()
	return m
}

// Init satisfies the Bubble Tea model interface.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.tickCmd(), m.eventCmd())
}

// OnEvent handles session service events by forwarding them to the tea
// goroutine through a channel (the service publishes from background
// goroutines).
func (m *Model) OnEvent(evt session.Event) {
	select {
	case m.events <- evt:
	default:
		// Drop if the UI can't keep up; output is still buffered in the
		// session service and rendered on the next redraw.
	}
}

func (m *Model) eventCmd() tea.Cmd {
	return func() tea.Msg {
		return <-m.events
	}
}

// reloadSessions refreshes the in-memory session cache from the service.
func (m *Model) reloadSessions() {
	m.sessions = m.service.List()
	if m.currentSessionID != "" {
		found := false
		for _, s := range m.sessions {
			if s.ID == m.currentSessionID {
				found = true
				break
			}
		}
		if !found {
			m.currentSessionID = ""
		}
	}
	if m.currentSessionID == "" && len(m.sessions) > 0 {
		m.currentSessionID = m.sessions[0].ID
	}
	m.sidebarIndex = m.clamp(m.sidebarIndex, 0, max(0, len(m.sessions)-1))
	m.rebuildOutputView()
}

// selectSession makes the given session the active one.
func (m *Model) selectSession(id string) {
	for _, s := range m.sessions {
		if s.ID == id {
			m.currentSessionID = id
			// Reposition sidebar index to match.
			for i, s := range m.sessions {
				if s.ID == id {
					m.sidebarIndex = i
					break
				}
			}
			m.rebuildOutputView()
			return
		}
	}
}

func (m *Model) rebuildOutputView() {
	sess := m.currentSession()
	if sess == nil {
		m.outputView = "No active session. Use /new to launch an agent, or /agents to see discovered agents.\n"
		return
	}
	var b strings.Builder
	b.WriteString(lipgloss.JoinVertical(lipgloss.Left,
		m.styles.Primary.Render(fmt.Sprintf("Session: %s", sess.Title)),
		m.styles.Muted.Render(fmt.Sprintf("  [%s]  agent: %s  model: %s  cwd: %s", sess.Status, sess.AgentName, sess.Model, sess.CWD)),
	))
	if sess.PermissionsPending {
		b.WriteString("\n" + m.styles.Error.Render("  [!] awaiting permission reply\n"))
	}
	b.WriteString("\n")
	for _, e := range sess.Output {
		b.WriteString(m.renderOutputLine(e) + "\n")
	}
	m.outputView = b.String()
}

func (m *Model) renderOutputLine(e session.OutputEntry) string {
	prefix := ""
	switch e.Stream {
	case "stdout":
		prefix = m.styles.Primary.Render("> ")
	case "stderr":
		prefix = m.styles.Error.Render("! ")
	case "system":
		prefix = m.styles.Muted.Render("* ")
	}
	return prefix + e.Text
}

func (m *Model) currentSession() *session.Session {
	for _, s := range m.sessions {
		if s.ID == m.currentSessionID {
			return s
		}
	}
	return nil
}

func (m *Model) resolveSession(name string) string {
	if name == "" {
		return m.currentSessionID
	}
	for _, s := range m.sessions {
		if shortID(s.ID) == name || s.ID == name || s.Title == name {
			return s.ID
		}
	}
	return ""
}

// refreshSessions reloads the session list (tea.Cmd).
func (m *Model) refreshSessions() tea.Cmd {
	return func() tea.Msg {
		m.reloadSessions()
		return sessionsRefreshedMsg{}
	}
}

type sessionsRefreshedMsg struct{}

// tickCmd returns a command that ticks periodically for resource sampling.
func (m *Model) tickCmd() tea.Cmd {
	return tea.Tick(resourceTickInterval, func(t time.Time) tea.Msg {
		return resourceTickMsg{time: t}
	})
}

type resourceTickMsg struct{ time time.Time }

// refreshAgents redisCOVERS agents (tea.Cmd).
func (m *Model) refreshAgents() tea.Cmd {
	return func() tea.Msg {
		agents, err := m.discovery.Discover()
		if err != nil {
			m.log.Warn("Agent discovery failed", "error", err)
			return agentsRefreshedMsg{err: err}
		}
		m.config.SetDiscoveredAgents(agents)
		return agentsRefreshedMsg{agents: agents}
	}
}

type agentsRefreshedMsg struct {
	agents []discovery.Agent
	err    error
}

// rebuildStyles reapplies the current theme.
func (m *Model) rebuildStyles() {
	m.styles = style.NewStyles(style.PaletteFor(string(m.config.Config().Theme)))
}

// Update is the main Bubble Tea update loop.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.updateKey(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.composer.SetWidth(msg.Width - 4)
		return m, nil
	case session.Event:
		return m.updateSessionEvent(msg), m.eventCmd()
	case sessionsRefreshedMsg:
		m.reloadSessions()
		return m, nil
	case agentsRefreshedMsg:
		if msg.err != nil {
			m.setStatus("Agent discovery failed: " + msg.err.Error())
		} else {
			m.setStatus(fmt.Sprintf("Discovered %d agent(s).", len(msg.agents)))
		}
		return m, nil
	case resourceTickMsg:
		return m.updateResources()
	case tea.QuitMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m *Model) updateSessionEvent(evt session.Event) tea.Model {
	switch evt.Type {
	case session.EventCreated, session.EventUpdated, session.EventStatus, session.EventDeleted:
		m.reloadSessions()
		if evt.ID == m.currentSessionID || evt.Type == session.EventDeleted {
			m.rebuildOutputView()
		}
	case session.EventOutput:
		if evt.ID == m.currentSessionID && evt.Output != nil {
			m.outputView += m.renderOutputLine(*evt.Output) + "\n"
		}
	case session.EventPermission:
		if evt.ID == m.currentSessionID {
			sess := m.currentSession()
			if sess != nil && sess.PermissionsPending {
				m.notifications = append(m.notifications, fmt.Sprintf("[%s] awaiting permission", sess.AgentName))
			}
		}
	}
	return m
}

func (m *Model) updateResources() (tea.Model, tea.Cmd) {
	now := time.Now()
	const clkTick = 100.0
	for _, s := range m.sessions {
		if s.PID == 0 {
			continue
		}
		memKB := sampleMemKB(s.PID)
		totalTicks := sampleTotalTicks(s.PID)
		var cpuPerc float64
		if prev, ok := m.prevSamples[s.PID]; ok && !prev.last.IsZero() {
			dt := now.Sub(prev.last).Seconds()
			if dt > 0 {
				cpuPerc = (totalTicks - prev.totalTicks) / clkTick / dt * 100.0
				if cpuPerc < 0 {
					cpuPerc = 0
				}
				if cpuPerc > 100 {
					cpuPerc = 100
				}
			}
		}
		m.prevSamples[s.PID] = procSample{totalTicks: totalTicks, last: now}
		m.service.SetResources(s.ID, cpuPerc, memKB)
	}
	return m, m.tickCmd()
}

func sampleMemKB(pid int) int64 {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if v, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					return v
				}
			}
			break
		}
	}
	return 0
}

func sampleTotalTicks(pid int) float64 {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) >= 17 {
		utime, _ := strconv.ParseFloat(fields[13], 64)
		stime, _ := strconv.ParseFloat(fields[14], 64)
		return utime + stime
	}
	return 0
}

func (m *Model) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Slash command menu takes priority.
	if m.slashOpen {
		return m.updateSlashKey(key)
	}

	// Global keys.
	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "/":
		m.openSlash()
		return m, nil
	case "tab":
		if m.focus == focusComposer {
			m.focus = focusSidebar
		} else {
			m.focus = focusComposer
		}
		return m, nil
	}

	switch m.focus {
	case focusComposer:
		return m.updateComposerKey(msg)
	case focusSidebar:
		return m.updateSidebarKey(key)
	}
	return m, nil
}

func (m *Model) updateComposerKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "enter" {
		return m.sendPrompt()
	}
	// Delegate everything else to the textinput when composer-focused.
	var cmd tea.Cmd
	m.composer, cmd = m.composer.Update(msg)
	return m, cmd
}

func (m *Model) resetComposer() {
	m.composer = textinput.New()
	m.composer.Placeholder = "Send a prompt to the selected agent... (/ for commands)"
	m.composer.CharLimit = 5000
	m.composer.SetWidth(max(0, m.width-4))
}

func (m *Model) sendPrompt() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.composer.Value())
	if text == "" {
		return m, nil
	}
	sess := m.currentSession()
	if sess == nil {
		m.setStatus("No active session. Launch one with /new <agent> [cwd].")
		m.resetComposer()
		return m, nil
	}
	if sess.Status != session.StatusRunning && sess.Status != session.StatusIdle {
		m.setStatus(fmt.Sprintf("Session %s is not running (status: %s).", shortID(sess.ID), sess.Status))
		m.resetComposer()
		return m, nil
	}
	m.outputView += m.styles.Primary.Render("> ") + text + "\n"
	if err := m.sup.SendInput(sess.ID, text+"\n"); err != nil {
		m.setStatus(fmt.Sprintf("Failed to send input: %v", err))
	}
	m.resetComposer()
	m.service.AppendOutput(sess.ID, "stdout", text)
	return m, nil
}

func (m *Model) updateSidebarKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.sidebarIndex > 0 {
			m.sidebarIndex--
		}
	case "down", "j":
		if m.sidebarIndex < len(m.sessions)-1 {
			m.sidebarIndex++
		}
	case "enter":
		if len(m.sessions) > 0 {
			m.selectSession(m.sessions[m.sidebarIndex].ID)
		}
	case "d":
		if len(m.sessions) > 0 {
			id := m.sessions[m.sidebarIndex].ID
			if err := m.service.Delete(id); err != nil {
				m.setStatus(err.Error())
			}
			m.reloadSessions()
		}
	}
	if len(m.sessions) > 0 && m.currentSessionID == "" {
		m.selectSession(m.sessions[0].ID)
	}
	return m, nil
}

func (m *Model) openSlash() {
	m.slashOpen = true
	m.slashInput = ""
	m.slashMatches = List()
	m.slashSelected = 0
	m.focus = focusSlash
}

func (m *Model) closeSlash() {
	m.slashOpen = false
	m.slashInput = ""
	m.slashMatches = nil
	m.slashSelected = 0
	m.focus = focusComposer
	m.composer.Focus()
}

func (m *Model) updateSlashKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.closeSlash()
		return m, nil
	case "enter":
		return m.runSlash()
	case "up", "k":
		if m.slashSelected > 0 {
			m.slashSelected--
		}
	case "down", "j":
		if m.slashSelected < len(m.slashMatches)-1 {
			m.slashSelected++
		}
	default:
		if len(key) == 1 {
			m.slashInput += key
		} else if key == "backspace" {
			if len(m.slashInput) > 0 {
				m.slashInput = m.slashInput[:len(m.slashInput)-1]
			}
		}
	}
	// Filter matches by command name.
	cmds := List()
	names := make([]string, 0, len(cmds))
	for _, c := range cmds {
		names = append(names, c.Name)
	}
	fz := fuzzy.Find(m.slashInput, names)
	matches := make([]Command, 0, len(fz))
	for _, mt := range fz {
		if c := Find(mt.Str); c != nil {
			matches = append(matches, *c)
		}
	}
	m.slashMatches = matches
	if m.slashSelected >= len(m.slashMatches) {
		m.slashSelected = max(0, len(m.slashMatches)-1)
	}
	return m, nil
}

func (m *Model) runSlash() (tea.Model, tea.Cmd) {
	if len(m.slashMatches) == 0 {
		m.closeSlash()
		return m, nil
	}
	cmd := m.slashMatches[m.slashSelected]
	name := cmd.Name
	args := strings.TrimSpace(strings.TrimPrefix(m.slashInput, name))
	m.closeSlash()

	handler, ok := Commands[name]
	if !ok {
		m.setStatus(fmt.Sprintf("Unknown command /%s", name))
		return m, nil
	}
	cmdOut, msg := handler.Handler(m, args)
	if msg != "" {
		m.setStatus(msg)
	}
	return m, cmdOut
}

func (m *Model) setStatus(msg string) {
	m.statusMessage = msg
	m.statusTime = time.Now()
}

func (m *Model) clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// View renders the full UI.
func (m *Model) View() tea.View {
	s := m.styles

	sidebar := m.viewSidebar()
	main := m.viewMain()
	body := lipgloss.JoinHorizontal(lipgloss.Top, s.Sidebar.Render(sidebar), s.Main.Render(main))

	composer := m.viewComposer()
	footer := m.viewFooter()

	page := lipgloss.JoinVertical(lipgloss.Left, body, composer, footer)
	return tea.View{Content: s.Base.Render(page)}
}

func (m *Model) viewSidebar() string {
	var b strings.Builder
	b.WriteString(m.styles.Primary.Render("Agentic") + "\n")
	b.WriteString(m.styles.Muted.Render("sessions") + "\n\n")
	for i, sess := range m.sessions {
		active := m.currentSessionID == sess.ID
		item := m.sidebarItem(sess, active)
		if i == m.sidebarIndex && !active {
			item = m.styles.Selected.Render(item)
		}
		if active {
			item = m.styles.SidebarActive.Render(item)
		}
		b.WriteString(item + "\n")
	}
	if len(m.sessions) == 0 {
		b.WriteString(m.styles.Muted.Render("  (none)") + "\n")
	}
	// status legend
	b.WriteString("\n")
	b.WriteString(m.styles.Muted.Render("keys: ↑/↓ navigate · enter select · tab focus · / commands · q quit") + "\n")
	return b.String()
}

func (m *Model) sidebarItem(sess *session.Session, active bool) string {
	icon := "●"
	if sess.Status == session.StatusStopped {
		icon = "○"
	} else if sess.Status == session.StatusError {
		icon = "✖"
	}
	iconStyle := m.styles.Success
	if sess.Status == session.StatusStopped {
		iconStyle = m.styles.Muted
	} else if sess.Status == session.StatusError {
		iconStyle = m.styles.Error
	}
	part := fmt.Sprintf("%s %s", iconStyle.Render(icon), shortID(sess.ID))
	if sess.PermissionsPending {
		part += " " + m.styles.Warning.Render("[perm]")
	}
	title := sess.Title
	if len(title) > 28 {
		title = title[:25] + "..."
	}
	part += "  " + title
	return part
}

func (m *Model) viewMain() string {
	if m.slashOpen {
		return m.viewSlashMenu()
	}
	sess := m.currentSession()
	panel := m.styles.Panel.Render(m.outputView)
	if sess == nil {
		return panel
	}
	header := m.styles.DialogTitle.Render(fmt.Sprintf("%s · %s · %s", sess.AgentName, sess.Model, sess.CWD))
	return header + "\n" + panel
}

func (m *Model) viewComposer() string {
	prompt := m.styles.Primary.Render("> ")
	return m.styles.Composer.Render(prompt + " " + m.composer.View())
}

func (m *Model) viewFooter() string {
	var parts []string
	if m.statusMessage != "" && time.Since(m.statusTime) < 5*time.Second {
		parts = append(parts, m.styles.Success.Render(m.statusMessage))
	}
	if len(m.notifications) > 0 {
		parts = append(parts, m.styles.Warning.Render(strings.Join(m.notifications, "  ")))
	}
	if m.config != nil {
		parts = append(parts, m.styles.Muted.Render("theme: "+string(m.config.Config().Theme)))
	}
	if len(parts) == 0 {
		return ""
	}
	return m.styles.Footer.Render(strings.Join(parts, "   "))
}

func (m *Model) viewSlashMenu() string {
	var b strings.Builder
	b.WriteString(m.styles.DialogTitle.Render("Slash commands") + "\n\n")
	for i, c := range m.slashMatches {
		prefix := "  "
		if i == m.slashSelected {
			prefix = m.styles.Selected.Render("> ")
		}
		line := fmt.Sprintf("/%s", c.Name)
		if c.Usage != "" {
			line += " " + c.Usage
		}
		if i == m.slashSelected {
			b.WriteString(prefix + m.styles.Primary.Render(line) + "\n")
			b.WriteString(m.styles.Muted.Render("    "+c.Description) + "\n")
		} else {
			b.WriteString(prefix + line + "  " + m.styles.Muted.Render(c.Description) + "\n")
		}
	}
	if len(m.slashMatches) == 0 {
		b.WriteString(m.styles.Muted.Render("  (no matches)") + "\n")
	}
	b.WriteString("\n" + m.styles.Muted.Render("input: "+m.slashInput))
	return m.styles.Dialog.Render(b.String())
}
