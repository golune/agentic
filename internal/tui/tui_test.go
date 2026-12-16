package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/config"
	"github.com/golune/agentic/internal/discovery"
	"github.com/golune/agentic/internal/session"
)

func model(t *testing.T) (*Model, chan session.Request) {
	t.Helper()
	cfg, err := config.NewService(filepath.Join(t.TempDir(), "test.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := make(chan session.Request, 256)
	m := NewModel(cfg, []discovery.Agent{discovery.KnownAgents["codex"]}, "/work/猫", nil, out)
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
	return m, out
}
func typeText(m *Model, text string) {
	for _, r := range text {
		m.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
}
func press(m *Model, key rune) { m.Update(tea.KeyPressMsg{Code: key}) }
func frame(t *testing.T, m *Model) string {
	t.Helper()
	v := m.View()
	s := ansi.Strip(v.Content)
	lines := strings.Split(s, "\n")
	if !v.AltScreen || !utf8.ValidString(v.Content) || len(lines) != m.height {
		t.Fatalf("bad frame %dx%d %q", m.width, m.height, s)
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w != m.width {
			t.Fatalf("%dx%d row %d width %d: %q", m.width, m.height, i, w, l)
		}
	}
	if next := m.View(); next.Content != v.Content {
		t.Fatal("unstable frame")
	}
	return s
}
func active() session.Snapshot {
	return session.Snapshot{Active: "1", Sessions: []session.Session{{ID: "1", AgentID: "codex-rpc", Title: strings.Repeat("猫🦊", 20), CWD: "/tmp/项目", Status: "running", PID: 1}, {ID: "2", Title: "B"}}, Messages: []session.Message{{Role: "You", Text: "hello 界"}}, Lines: []string{"\x1b[32mhello 界\x1b[0m", strings.Repeat("猫", 120)}}
}
func TestLayout(t *testing.T) {
	m, _ := model(t)
	if !strings.Contains(frame(t, m), "Start a session") {
		t.Fatal("landing")
	}
	for _, dim := range [][2]int{{120, 36}, {80, 24}, {55, 15}, {39, 9}, {16, 6}, {9, 3}, {1, 1}, {91, 20}} {
		t.Run(fmt.Sprint(dim), func(t *testing.T) {
			m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
			m.Update(session.Snapshot{})
			frame(t, m)
			m.Update(active())
			m.cfg.Config().QuietEffects = true // compare the backdrop without transient input trails
			before := frame(t, m)
			if dim[0] > 20 && !strings.Contains(before, "hello 界") {
				t.Fatal(before)
			}
			typeText(m, "/")
			frame(t, m)
			for range 12 {
				press(m, tea.KeyDown)
			}
			frame(t, m)
			press(m, tea.KeyEscape)
			typeText(m, "/theme")
			press(m, tea.KeyEnter)
			frame(t, m)
			press(m, tea.KeyEscape)
			if got := frame(t, m); got != before {
				t.Fatalf("overlay leaked\n%s\n%s", before, got)
			}
		})
	}
}
func TestComposer(t *testing.T) {
	m, out := model(t)
	m.Update(active())
	for _, text := range []string{"query q/猫", "//help", "/rename my project"} {
		typeText(m, text)
		press(m, tea.KeyEnter)
		select {
		case r := <-out:
			if r.ID != "1" || r.Text != strings.TrimPrefix(strings.TrimPrefix(text, "/rename "), "/") {
				t.Fatal(r)
			}
		default:
			t.Fatal("no input", text)
		}
	}
	typeText(m, "/re")
	if !strings.Contains(frame(t, m), "/rename") {
		t.Fatal("no autocomplete")
	}
	press(m, tea.KeyTab)
	typeText(m, "猫")
	press(m, tea.KeyEnter)
	if len(out) == 0 {
		t.Fatal("missing rename completion")
	}
	if r := <-out; r.Op != "rename" || r.Text != "猫" {
		t.Fatal(r)
	}
	typeText(m, "draft")
	press(m, tea.KeyTab)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if a, b := <-out, <-out; a.Op != "draft" || a.Text != "draft" || b.Op != "select" || b.ID != "2" {
		t.Fatal(a, b)
	}
}
func TestStructuredChat(t *testing.T) {
	m, _ := model(t)
	s := active()
	s.Sessions[0].AgentID = "codex-rpc"
	s.Messages = []session.Message{{Role: "Assistant", Text: "**strong**\n\n```go\nvar answer = 42\n```"}}
	m.Update(s)
	got := frame(t, m)
	if !strings.Contains(got, "answer") || strings.Contains(got, "**strong**") || strings.Contains(got, "```") {
		t.Fatal(got)
	}
}

func TestCreationPaths(t *testing.T) {
	m, out := model(t)
	m.cwd = t.TempDir()
	t.Setenv("HOME", m.cwd)
	dir := filepath.Join(m.cwd, "test space")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if v, e := resolveDir(m.cwd, "test space"); e != nil || v != dir {
		t.Fatal(v, e)
	}
	m.create(m.agents[0])
	typeText(m, "~/tes")
	press(m, tea.KeyTab)
	if v := m.dialog.field.Value(); v != dir+"/" {
		t.Fatal(v)
	}
	press(m, tea.KeyEnter)
	typeText(m, "client")
	press(m, tea.KeyEnter)
	typeText(m, "small")
	press(m, tea.KeyEnter)
	select {
	case r := <-out:
		if r.Text != dir || r.Model != "small" || r.Title != "client" || r.Width == 0 {
			t.Fatal(r)
		}
	default:
		t.Fatal("launch missing")
	}
	m.create(m.agents[0])
	typeText(m, "$(pwd)")
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.problem == "" || len(out) > 0 {
		t.Fatal("expected inline path error")
	}
}
func TestDirectoryFuzzySharedSetup(t *testing.T) {
	m, _ := model(t)
	root := t.TempDir()
	m.cwd = root
	dir := filepath.Join(root, "test space")
	roomDir := filepath.Join(root, "shared work")
	for _, path := range []string{dir, roomDir, filepath.Join(root, "other")} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	room := session.Session{ID: "room", Title: "Studio", Shared: true, Status: "running", Members: []session.Member{{Name: "Nova", CWD: roomDir}}}
	m.Update(session.Snapshot{Active: room.ID, Rooms: []session.Session{room}})
	found := false
	for _, path := range m.recentDirs() {
		if path == roomDir {
			found = true
		}
	}
	if !found {
		t.Fatal("shared member directory missing from recent paths")
	}
	m.setAgents([]discovery.Agent{discovery.KnownAgents["kilo"]})
	typeText(m, "/add kilo-acp")
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.name != "directory" || m.dialog.form == nil || m.dialog.form.room != room.ID {
		t.Fatal("shared add did not open directory selector")
	}
	typeText(m, "tsp")
	matches := m.dialog.items.FilteredItems()
	if len(matches) != 1 || !strings.Contains(matches[0].(*CompletionItem).Text(), "test space") {
		t.Fatalf("fuzzy directory filter failed: %+v", matches)
	}
	press(m, tea.KeyTab)
	if got := m.dialog.field.Value(); got != dir+"/" {
		t.Fatalf("shared directory completion = %q, want %q", got, dir+"/")
	}
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.name != "title" {
		t.Fatal("shared directory choice did not advance to nickname")
	}
	m.dialog = nil
	m.create(m.agents[0])
	typeText(m, "tsp")
	if got := m.dialog.items.FilteredItems(); len(got) != 1 || !strings.Contains(got[0].(*CompletionItem).Text(), "test space") {
		t.Fatalf("single fuzzy directory filter failed: %+v", got)
	}
	press(m, tea.KeyTab)
	if got := m.dialog.field.Value(); got != dir+"/" {
		t.Fatalf("single directory completion = %q, want %q", got, dir+"/")
	}
}

func TestMotionLifecycle(t *testing.T) {
	m, _ := model(t)
	now := time.Unix(100, 0)
	m.motion.now = func() time.Time { return now }
	m.motion.begin(m.level())
	for _, dim := range [][2]int{{96, 24}, {1, 1}, {20, 7}, {46, 12}, {72, 17}, {125, 33}} {
		m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
		frame(t, m)
		now = now.Add(260 * time.Millisecond)
		m.Update(animTickMsg{gen: m.motion.gen})
		frame(t, m)
	}
	typeText(m, "q")
	if m.motion.intro || m.editor.Value() != "" {
		t.Fatal("skip leaked into input")
	}
	stale := animTickMsg{gen: m.motion.gen}
	m.command("animations", "off")
	m.Update(stale)
	if m.motion.running || m.animate() != nil || m.motion.t != 0 {
		t.Fatal("stale animation tick")
	}
	m.command("animations", "fps 31")
	m.command("animations", "maximal")
	if m.cfg.Config().FPS != 31 || m.animate() == nil {
		t.Fatal("clock failed to restart")
	}
}

func TestCharacterThemeSwitch(t *testing.T) {
	m, _ := model(t)
	m.command("animations", "off")
	m.command("theme", "miku")
	original := m.View().Content
	miku := m.character
	if miku == nil {
		t.Fatal("missing default character")
	}
	typeText(m, "/theme")
	press(m, tea.KeyEnter)
	menu := frame(t, m)
	for _, name := range []string{"Hatsune Miku", "Kasane Teto"} {
		if !strings.Contains(menu, name) {
			t.Fatalf("%s missing from theme menu", name)
		}
	}
	typeText(m, "teto")
	press(m, tea.KeyEnter)
	if m.character == nil || m.character == miku || m.cfg.Config().Theme != config.ThemeTeto || m.animate() != nil {
		t.Fatal("wrong character or motion setting")
	}
	teto := m.View().Content
	if original == teto {
		t.Fatal("dashboard unchanged")
	}
	if err := m.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewService(m.cfg.Path())
	if err != nil {
		t.Fatal(err)
	}
	restored := NewModel(cfg, nil, m.cwd, nil, m.out)
	if restored.character != m.character || restored.colors != m.colors {
		t.Fatal("theme lost after reload")
	}
	for _, d := range [][2]int{{128, 34}, {96, 24}, {72, 17}, {46, 12}, {16, 7}} {
		m.Update(tea.WindowSizeMsg{Width: d[0], Height: d[1]})
		for _, intro := range []bool{true, false} {
			m.motion.intro = intro
			frame(t, m)
		}
	}
	m.command("theme", "matte")
	if m.character != nil {
		t.Fatal("stale character")
	}
	m.command("theme", "miku")
	if m.character != miku {
		t.Fatal("failed to restore Hatsune Miku")
	}
}

func TestDashboardTabs(t *testing.T) {
	m, out := model(t)
	s := session.Snapshot{Sessions: []session.Session{
		{ID: "abc", Title: "Notes", AgentName: "Codex", AgentID: "codex-rpc", CWD: "/tmp/猫", PID: 23, Phase: "generating"},
		{ID: "def", Title: "Manual", AgentName: "Kilo Code", AgentID: "kilo", CWD: "/tmp/cli"},
	}}
	m.Update(s)
	press(m, tea.KeyDown)
	if strings.Contains(frame(t, m), "Notes") && m.homeRail() == 0 {
		t.Fatal("mixed lists")
	}
	press(m, tea.KeyTab)
	m.motion.t = .12
	if m.tabPosition() <= 0 || m.tabPosition() >= 1 {
		t.Fatal("missing transition")
	}
	frame(t, m)
	m.motion.t = .3
	for _, dim := range [][2]int{{128, 34}, {96, 24}, {81, 21}, {46, 12}, {32, 11}, {16, 7}} {
		m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
		f := frame(t, m)
		if dim[0] > 40 {
			for _, v := range []string{"Notes", "RPC", "Codex", "generating", "/tmp/猫"} {
				if !strings.Contains(f, v) {
					t.Fatal(v, f)
				}
			}
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 96, Height: 24})
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	press(m, tea.KeyLeft)
	if m.dashboard.cursor[startTab] != 1 || m.dashboard.tab != startTab {
		t.Fatal("lost selection")
	}
	r := m.layout.tabs[1]
	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: r.Min.X, Y: r.Min.Y})
	if m.dashboard.cursor[resumeTab] != 1 || m.dashboard.tab != resumeTab {
		t.Fatal("resume click")
	}
	press(m, tea.KeyEnter)
	if len(out) != 2 {
		t.Fatal("expected relaunch", len(out))
	}
	for _, op := range []string{"select", "resume"} {
		if v := <-out; v.Op != op || v.ID != "def" {
			t.Fatal(v)
		}
	}
	m.motion.t = .7
	r = m.layout.home
	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: r.Min.X, Y: r.Min.Y + 1})
	if len(out) != 1 {
		t.Fatal("live session should only attach")
	}
	if v := <-out; v.ID != "abc" || v.Op != "select" {
		t.Fatal(v)
	}
	m.Update(session.Snapshot{})
	if !strings.Contains(frame(t, m), "No sessions yet") {
		t.Fatal("missing empty state")
	}
	m.command("animations", "off")
	press(m, tea.KeyTab)
	if m.tabPosition() != 2 || !strings.Contains(frame(t, m), "New shared session") {
		t.Fatal("missing shared tab")
	}
	press(m, tea.KeyTab)
	if m.tabPosition() != 0 {
		t.Fatal("motion off")
	}
	typeText(m, "abc")
	press(m, tea.KeyRight)
	if m.dashboard.tab != startTab {
		t.Fatal("arrow lost to navigation")
	}
}

func TestAnimatedDashboardLayouts(t *testing.T) {
	m, _ := model(t)
	m.Update(session.Snapshot{Sessions: []session.Session{{Title: strings.Repeat("音🎵", 24), AgentName: "Codex", AgentID: "codex-rpc", CWD: "/tmp/長い名前"}}})
	for _, id := range []string{"kagamine", "gumi"} {
		m.command("theme", id)
		if m.character == nil || string(m.cfg.Config().Theme) != id {
			t.Fatal(id)
		}
		for _, dim := range [][2]int{{128, 34}, {96, 24}, {72, 17}, {46, 12}, {30, 9}, {16, 7}} {
			m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
			m.motion.intro = true
			m.motion.t = .6
			frame(t, m)
			m.motion.intro = false
			for _, at := range []float64{1.8, 5.1, 5.6, 6.2, 7.5, 11.2} {
				m.motion.t = at
				press(m, tea.KeyTab)
				m.motion.t += .1
				frame(t, m)
				m.motion.t += .2
				frame(t, m)
			}
		}
	}
}

func TestResumeFocusedSession(t *testing.T) {
	m, out := model(t)
	m.Update(session.Snapshot{Active: "abc", Sessions: []session.Session{{ID: "abc", Title: "agentic-kilo-pty-8f4c2a91-7b36-4e08-a5d2-c19f63e740b", AgentID: "kilo", Status: "stopped"}}})
	for len(out) > 0 {
		<-out
	}
	m.command("resume", "")
	if len(out) != 1 {
		t.Fatal("missing resume request")
	}
	if r := <-out; r.Op != "resume" || r.ID != "abc" {
		t.Fatal(r)
	}
}

func TestRenameRunningSession(t *testing.T) {
	m, out := model(t)
	m.Update(session.Snapshot{Active: "1", Sessions: []session.Session{{ID: "1", AgentID: "freebuff", Title: "agentic-freebuff-pty-8f4c2a91-7b36-4e08-a5d2-c19f63e740b", Status: "running", PID: 1}}})
	for len(out) > 0 {
		<-out
	}
	// A running PTY session sends keys to the agent, so F2 opens the commands.
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	typeText(m, "/rename freebuff")
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal("missing rename request")
	}
	if r := <-out; r.Op != "rename" || r.ID != "1" || r.Text != "freebuff" {
		t.Fatal(r)
	}
}

func TestRenameDialogShowsShortName(t *testing.T) {
	m, _ := model(t)
	m.Update(session.Snapshot{Active: "1", Sessions: []session.Session{{ID: "1", AgentID: "freebuff", Title: "agentic-freebuff-pty-8f4c2a91-7b36-4e08-a5d2-c19f63e740b", Status: "running", PID: 1}}})
	m.command("rename", "")
	if m.dialog == nil || m.dialog.field.Value() != "freebuff" {
		t.Fatalf("rename dialog did not show the short name: %#v", m.dialog)
	}
}

func TestSidebarShowsShortName(t *testing.T) {
	m, _ := model(t)
	m.Update(session.Snapshot{Active: "1", Sessions: []session.Session{{ID: "1", AgentID: "freebuff", Title: "agentic-freebuff-pty-8f4c2a91-7b36-4e08-a5d2-c19f63e740b", CWD: "/work", Status: "running", PID: 1}}})
	found := false
	for _, line := range strings.Split(frame(t, m), "\n") {
		if strings.Contains(line, "freebuff") && !strings.Contains(line, "agentic") {
			found = true
		}
	}
	if !found {
		t.Fatal("sidebar did not show the short name")
	}
}

func TestSharedRoomSetupFromDashboard(t *testing.T) {
	m, out := model(t)
	m.cwd = t.TempDir()
	m.command("animations", "off")
	press(m, tea.KeyTab)
	press(m, tea.KeyTab)
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.name != "directory" || m.dialog.form == nil || !m.dialog.form.newRoom {
		t.Fatal("dashboard shared session did not open directory selector")
	}
	typeText(m, m.cwd)
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.name != "title" {
		t.Fatal("shared session directory did not advance to name")
	}
	typeText(m, "Studio")
	press(m, tea.KeyEnter)
	select {
	case req := <-out:
		if req.Op != "room" || req.Text != "Studio" || req.CWD != m.cwd {
			t.Fatal(req)
		}
	default:
		t.Fatal("missing room request")
	}
}

func TestSharedNavigation(t *testing.T) {
	m, out := model(t)
	m.cwd = t.TempDir()
	m.setAgents([]discovery.Agent{discovery.KnownAgents["kilo"]})
	run := func(text string) { t.Helper(); typeText(m, text); press(m, tea.KeyEnter) }
	expect := func(op string) session.Request {
		t.Helper()
		if len(out) == 0 {
			t.Fatal("missing", op)
		}
		r := <-out
		if r.Op != op {
			t.Fatalf("want %s, got %+v", op, r)
		}
		return r
	}
	run("/room")
	run(m.cwd)
	run("Studio")
	if req := expect("room"); req.Text != "Studio" || req.CWD != m.cwd {
		t.Fatal(req)
	}
	r := session.Session{ID: "abc", Title: "Studio", Shared: true, Status: "running"}
	m.Update(session.Snapshot{Active: r.ID, Rooms: []session.Session{r}})
	run("/add")
	if m.dialog == nil || m.dialog.name != "add" {
		t.Fatal("missing ACP picker")
	}
	press(m, tea.KeyEnter)
	press(m, tea.KeyEnter)
	run("Nova")
	run("local/example")
	expect("draft")
	if req := expect("add"); req.ID != r.ID || req.Agent.ID != "kilo-acp" || req.Title != "Nova" || req.Model != "local/example" {
		t.Fatal(req)
	}
	r.Members = []session.Member{{Name: "Nova", Model: "local/example"}}
	m.Update(session.Snapshot{Active: r.ID, Rooms: []session.Session{r}})
	run("/rounds 2")
	run("/prompt hidden")
	run("question")
	if req := expect("send"); req.Text != "question" || req.Prefix != "hidden" || req.Rounds != 2 {
		t.Fatal(req)
	}
	run("/relay Nova review")
	if req := expect("send"); !req.Relay || req.Target != "Nova" || req.Text != "review" {
		t.Fatal(req)
	}
	if strings.Contains(frame(t, m), "hidden") {
		t.Fatal("prefix shown")
	}
	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 3, Y: 2})
	if m.dialog == nil || m.dialog.name != "settings" {
		t.Fatal("missing settings")
	}
	press(m, tea.KeyEsc)
	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 3, Y: 1})
	expect("draft")
	if req := expect("select"); req.ID != "" {
		t.Fatal(req)
	}
}

func TestReactiveSettings(t *testing.T) {
	m, _ := model(t)
	m.Update(active())
	m.motion.t = 2
	typeText(m, "x")
	if !m.reacting() {
		t.Fatal("missing input feedback")
	}
	a := m.View().Content
	m.motion.t += .22
	if a == m.View().Content {
		t.Fatal("stationary trails")
	}
	m.motion.t++
	if m.reacting() {
		t.Fatal("trail did not expire")
	}
	m.command("settings", "")
	for _, d := range [][2]int{{96, 24}, {76, 17}, {46, 12}, {18, 7}} {
		m.Update(tea.WindowSizeMsg{Width: d[0], Height: d[1]})
		frame(t, m)
	}
	typeText(m, "Reduced motion")
	press(m, tea.KeyEnter)
	if m.level() != 0 || m.animate() != nil || m.reacting() {
		t.Fatal("motion still active")
	}
	m.command("prompt", "saved prefix")
	m.command("rounds", "3")
	if err := m.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewService(m.cfg.Path())
	if err != nil || cfg.Config().Rounds != 3 || cfg.Config().GlobalPrompt != "saved prefix" || !cfg.Config().ReducedMotion {
		t.Fatal("settings not persisted", err)
	}
}
