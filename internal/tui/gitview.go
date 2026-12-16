package tui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/git"
	"github.com/golune/agentic/internal/theme"
)

func (m *Model) gitSpinner() string {
	if m.level() < 2 {
		return "◆"
	}
	frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
	return string(frames[int(m.motion.t*9)%len(frames)])
}

func (m *Model) gitSection(title string, width int) string {
	head := m.styled(theme.ComponentAccent, m.colors.Accent, true, "◆ "+title)
	used := ansi.StringWidth(ansi.Strip(head))
	ruleWidth := width - used - 1
	if ruleWidth < 0 {
		ruleWidth = 0
	}
	rule := strings.Repeat("─", ruleWidth)
	if rule != "" {
		if m.customTheme && m.level() >= 2 && !m.cfg.Config().QuietEffects {
			rule = paint(m.glow(0), rule)
		} else {
			rule = paint(m.colors.Muted, rule)
		}
	}
	if rule == "" {
		return head
	}
	return head + " " + rule
}

func gitWhen(t time.Time) string {
	if t.IsZero() {
		return "unknown"
	}
	return t.Local().Format("2006-01-02 15:04")
}

func gitShortWhen(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Local().Format("2006-01-02")
}

func gitStateText(s *git.Snapshot) string {
	if s.Empty {
		return "empty"
	}
	if s.Status.Conflicted > 0 {
		return fmt.Sprintf("conflicted (%d)", s.Status.Conflicted)
	}
	if s.State.Active() {
		return s.State.String()
	}
	if !s.Status.Clean {
		return "dirty"
	}
	return "clean"
}

func (m *Model) gitChangeBar(width int, st git.Status) string {
	if st.Clean {
		return paint(m.colors.Success, "clean")
	}
	if width < 6 {
		width = 6
	}
	total := st.Staged + st.Unstaged + st.Untracked + st.Conflicted
	if total <= 0 {
		return ""
	}
	var b strings.Builder
	addCustom := func(n int, glyph string, col color.Color) {
		if n <= 0 {
			return
		}
		w := max(1, width*n/total)
		b.WriteString(paint(col, strings.Repeat(glyph, w)))
	}
	addCustom(st.Staged, "█", m.colors.Primary)
	addCustom(st.Unstaged, "▓", m.colors.Accent)
	addCustom(st.Untracked, "░", m.colors.Muted)
	addCustom(st.Conflicted, "!", m.colors.Warning)
	return b.String()
}

func (m *Model) gitSparkline(width int, freq []git.DayCount) string {
	if len(freq) == 0 {
		return paint(m.colors.Muted, "no recent activity")
	}
	maxCount := 0
	for _, d := range freq {
		if d.Count > maxCount {
			maxCount = d.Count
		}
	}
	if maxCount == 0 {
		return paint(m.colors.Muted, "no commits in the last 12 weeks")
	}
	glyphs := []rune("▁▂▃▄▅▆▇█")
	var b strings.Builder
	for i, d := range freq {
		if width > 0 && i >= width {
			break
		}
		idx := 0
		if d.Count > 0 {
			idx = min(len(glyphs)-1, max(0, (d.Count*len(glyphs)-1)/maxCount))
		}
		glyph := string(glyphs[idx])
		if m.customTheme && m.level() >= 2 && !m.cfg.Config().QuietEffects {
			phase := float64(i) * .55
			b.WriteString(paint(m.glow(phase), glyph))
		} else {
			fg := m.colors.Muted
			if d.Count > 0 {
				fg = m.colors.Primary
			}
			b.WriteString(paint(fg, glyph))
		}
	}
	return b.String()
}

func (m *Model) gitFileLines(status git.Status, width int) []string {
	var lines []string
	if status.Clean {
		lines = append(lines, m.styled(theme.ComponentMuted, m.colors.Success, false, "✓ Working tree clean"))
		return lines
	}
	limit := 4
	if width >= 90 {
		limit = 7
	}
	addGroup := func(label, glyph string, match func(git.FileChange) bool, list []git.FileChange) {
		if len(list) == 0 {
			return
		}
		shown := 0
		for _, f := range list {
			if !match(f) || shown >= limit {
				continue
			}
			shown++
			path := clean(f.Path)
			if f.OrigPath != "" {
				path = clean(f.OrigPath) + " → " + path
			}
			line := fmt.Sprintf("  %s %s %s", paint(m.colors.Accent, glyph), paint(m.colors.Muted, f.StatusCode()), path)
			lines = append(lines, line)
		}
		if len(list) > shown {
			lines = append(lines, paint(m.colors.Muted, fmt.Sprintf("  … +%d more %s", len(list)-shown, strings.ToLower(label))))
		}
	}
	var staged, unstaged, untracked, conflicted []git.FileChange
	for _, f := range status.Files {
		switch {
		case f.Conflicted:
			conflicted = append(conflicted, f)
		case f.Untracked:
			untracked = append(untracked, f)
		case f.Staged():
			staged = append(staged, f)
		}
		if !f.Conflicted && !f.Untracked && f.Unstaged() {
			unstaged = append(unstaged, f)
		}
	}
	addGroup("Staged", "S", func(f git.FileChange) bool { return f.Staged() }, staged)
	if len(conflicted) > 0 {
		addGroup("Conflicted", "!", func(f git.FileChange) bool { return f.Conflicted }, conflicted)
	}
	addGroup("Unstaged", "W", func(f git.FileChange) bool { return f.Unstaged() && !f.Conflicted }, unstaged)
	if len(untracked) > 0 {
		addGroup("Untracked", "?", func(f git.FileChange) bool { return f.Untracked }, untracked)
	}
	return lines
}

func (m *Model) gitLines(width int) []string {
	d := m.git
	if d == nil {
		return nil
	}
	c := m.colors
	muted := func(s string) string { return m.styled(theme.ComponentMuted, c.Muted, false, s) }
	accent := func(s string) string { return m.styled(theme.ComponentAccent, c.Accent, false, s) }
	primary := func(s string) string { return m.styled(theme.ComponentDialog, c.Primary, true, s) }
	addSection := func(lines []string, title string) []string {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		return append(lines, m.gitSection(title, width))
	}
	var lines []string
	if d.snap == nil {
		if d.err != nil {
			if errors.Is(d.err, git.ErrNotRepository) {
				lines = append(lines, primary("◆ Not a Git repository"))
				lines = append(lines, muted("Path   ")+clean(d.dir))
				lines = append(lines, "")
				lines = append(lines, "Initialize this session's workspace with "+primary("/git init")+".")
				lines = append(lines, muted("Git operations always stay bound to the focused session."))
			} else {
				lines = append(lines, m.styled(theme.ComponentWarning, c.Warning, true, "◆ Git inspection failed"))
				lines = append(lines, muted("Path   ")+clean(d.dir))
				lines = append(lines, clean(gitOneLine(d.err.Error())))
			}
			return lines
		}
		lines = append(lines, primary(m.gitSpinner()+" Inspecting repository…"))
		lines = append(lines, muted("Path   ")+clean(d.dir))
		return lines
	}

	s := d.snap
	lines = append(lines, m.gitSection("Repository overview", width))
	state := gitStateText(s)
	stateStyle := accent(state)
	if s.Status.Conflicted > 0 || !s.Status.Clean {
		stateStyle = m.styled(theme.ComponentWarning, c.Warning, false, state)
	}
	// Animated repository indicator; static under reduced motion.
	indicator := paint(m.colors.Primary, "●")
	if m.customTheme && m.level() >= 2 && !m.cfg.Config().QuietEffects {
		indicator = paint(m.glow(0), "●")
	}
	if d.highlight > m.motion.t {
		indicator = paint(m.glow(1.2), "✦")
	}
	lines = append(lines, fmt.Sprintf("%s %s   %s", indicator, primary(clean(s.Name)), stateStyle))
	lines = append(lines, muted("Root    ")+clean(s.Root))
	branch := s.Branch
	if s.Detached {
		branch = "detached @" + firstNonEmpty(s.HeadShort, "HEAD")
	} else if branch == "" {
		branch = "unborn"
	}
	tracking := "no upstream"
	if s.Upstream != "" {
		tracking = fmt.Sprintf("%s  ↑%d ahead  ↓%d behind", clean(s.Upstream), s.Ahead, s.Behind)
	}
	lines = append(lines, muted("Branch  ")+primary(clean(branch))+"   "+muted("Tracking  ")+clean(tracking))
	lines = append(lines, muted("HEAD    ")+firstNonEmpty(clean(s.HeadShort), "—")+"   "+muted("Commits  ")+fmt.Sprintf("%d reachable", s.CommitCount))
	if s.Empty {
		lines = append(lines, muted("Latest  ")+muted("no commits yet"))
	} else {
		lines = append(lines, muted("Latest  ")+clean(s.Latest.Subject))
		lines = append(lines, muted("        ")+clean(s.Latest.Author)+" · "+gitWhen(s.Latest.Date))
	}
	stateDetail := "none"
	if s.State.Active() {
		stateDetail = s.State.String()
	}
	if s.Status.Conflicted > 0 {
		stateDetail += fmt.Sprintf(" · %d conflicted", s.Status.Conflicted)
	}
	lines = append(lines, muted("State   ")+clean(stateDetail)+"   "+muted("Init  ")+"initialized")

	lines = addSection(lines, "Working tree")
	lines = append(lines, fmt.Sprintf("%s %d   %s %d   %s %d   %s %d",
		muted("Staged"), s.Status.Staged, muted("Unstaged"), s.Status.Unstaged,
		muted("Untracked"), s.Status.Untracked, muted("Conflicted"), s.Status.Conflicted))
	lines = append(lines, fmt.Sprintf("%s %d   %s %d   %s %d",
		muted("Modified"), s.Status.Modified, muted("Deleted"), s.Status.Deleted, muted("Renamed"), s.Status.Renamed))
	barWidth := min(28, max(10, width-20))
	lines = append(lines, muted("Changes ")+m.gitChangeBar(barWidth, s.Status))
	lines = append(lines, m.gitFileLines(s.Status, width)...)

	lines = addSection(lines, "Branches")
	currentLine := "detached HEAD"
	if !s.Detached && s.Branch != "" {
		currentLine = s.Branch
	}
	lines = append(lines, fmt.Sprintf("%s %s   %s", muted("Current"), primary(clean(currentLine)), clean(tracking)))
	if len(s.Branches) == 0 {
		lines = append(lines, muted("No local branches yet"))
	} else {
		shown := 0
		for _, b := range s.Branches {
			if shown >= 6 {
				break
			}
			shown++
			marker := "○"
			fg := m.colors.Muted
			if b.Current {
				marker = "●"
				fg = m.colors.Primary
			}
			line := fmt.Sprintf("%s %s", paint(fg, marker), clean(b.Name))
			if b.Track != "" {
				line += "  " + clean(b.Track)
			}
			if b.Hash != "" {
				line += "  " + muted(b.Hash)
			}
			if b.Subject != "" {
				line += "  " + clean(b.Subject)
			} else if !b.Date.IsZero() {
				line += "  " + muted(gitShortWhen(b.Date))
			}
			lines = append(lines, line)
		}
		if len(s.Branches) > shown {
			lines = append(lines, muted(fmt.Sprintf("… +%d more branches", len(s.Branches)-shown)))
		}
	}

	lines = addSection(lines, "Activity")
	sparkWidth := min(len(s.Frequency), max(12, min(24, width-20)))
	lines = append(lines, muted("Frequency ")+m.gitSparkline(sparkWidth, s.Frequency))
	lines = append(lines, muted("          ")+"last 12 weeks · cached history")
	if len(s.Contributors) == 0 {
		lines = append(lines, muted("Contributors  none yet"))
	} else {
		var parts []string
		for i, contrib := range s.Contributors {
			if i >= 4 {
				break
			}
			name := contrib.Name
			if name == "" {
				name = contrib.Email
			}
			parts = append(parts, fmt.Sprintf("%s (%d)", clean(name), contrib.Commits))
		}
		lines = append(lines, muted("Contributors  ")+strings.Join(parts, "  ·  "))
	}
	if len(s.Commits) == 0 {
		lines = append(lines, muted("No commits yet"))
	} else {
		for i, commit := range s.Commits {
			if i >= 6 {
				break
			}
			line := fmt.Sprintf("%s %s %s  %s", accent(commit.Short), muted(gitShortWhen(commit.Date)), clean(commit.Author), clean(commit.Subject))
			lines = append(lines, line)
		}
		if len(s.Commits) > 6 {
			lines = append(lines, muted(fmt.Sprintf("… %d more recent commits", len(s.Commits)-6)))
		}
	}

	lines = addSection(lines, "Remotes")
	if len(s.Remotes) == 0 {
		lines = append(lines, muted("No remotes configured"))
	} else {
		for _, r := range s.Remotes {
			lines = append(lines, accent(clean(r.Name))+"  "+clean(r.URL))
			if r.PushURL != "" {
				lines = append(lines, "  "+muted("push ")+clean(r.PushURL))
			}
		}
	}
	fetch := "last fetch unknown"
	if !s.LastFetch.IsZero() {
		fetch = "last fetch " + gitWhen(s.LastFetch)
	}
	lines = append(lines, muted("Tracking  ")+clean(tracking)+"   "+muted(fetch))

	lines = addSection(lines, "Repository state")
	tagSummary := "none"
	if len(s.Tags) > 0 {
		shown := s.Tags
		if len(shown) > 5 {
			shown = shown[:5]
		}
		tagSummary = strings.Join(shown, ", ")
		if len(s.Tags) > len(shown) {
			tagSummary += fmt.Sprintf(" +%d more", len(s.Tags)-len(shown))
		}
	}
	lines = append(lines, fmt.Sprintf("%s %d   %s %d   %s %s",
		muted("Stashes"), s.Stashes, muted("Tags"), len(s.Tags), muted("Tag list"), clean(tagSummary)))
	ops := "none"
	if s.State.Active() {
		ops = s.State.String()
	}
	lines = append(lines, fmt.Sprintf("%s %s   %s %s   %s %s",
		muted("Merge"), gitBool(s.State.Merge), muted("Rebase"), gitBool(s.State.Rebase),
		muted("Cherry-pick"), gitBool(s.State.CherryPick)))
	lines = append(lines, fmt.Sprintf("%s %s   %s %s   %s %s",
		muted("Revert"), gitBool(s.State.Revert), muted("Conflicts"), fmt.Sprintf("%d", s.Status.Conflicted),
		muted("Operations"), clean(ops)))
	lines = append(lines, muted("Repository initialized · ")+clean(s.Context.GitDir))
	return lines
}

func gitBool(b bool) string {
	if b {
		return "active"
	}
	return "no"
}

func (m *Model) overlayGit(scr uv.Screen, _ image.Rectangle) *tea.Cursor {
	d, c, l := m.git, m.colors, m.layout
	r := l.modal
	draw(scr, r, "")
	defer tint(scr, r, m.compBG(theme.ComponentDialog, m.raised()), c.FG)
	x, y, w := r.Min.X+2, r.Min.Y+1, max(1, r.Dx()-4)
	title := "Git"
	if d.snap != nil {
		title += " · " + clean(d.snap.Name)
	} else if d.dir != "" {
		title += " · " + clean(lastPath(d.dir))
	}
	left := m.section(title, w, nil)
	if d.loading && m.level() >= 1 {
		left = paint(m.glow(0), m.gitSpinner()+" ") + left
	}
	row(scr, x, y, w, left)
	status := "ready"
	if d.loading {
		status = "refreshing"
	}
	if d.snap != nil {
		status = fmt.Sprintf("%s · %d changed", gitStateText(d.snap), len(d.snap.Status.Files))
	}
	status = clean(status)
	sw := ansi.StringWidth(status)
	if sw+ansi.StringWidth(ansi.Strip(left))+2 < w {
		row(scr, x+w-sw, y, sw, m.styled(theme.ComponentMuted, c.Muted, false, status))
	}
	// Animated margin and subtle header rule.
	border := m.compFG(theme.ComponentBorder, c.Border)
	for i := 0; i < r.Dy(); i++ {
		col := border
		if m.customTheme && m.level() >= 2 && !m.cfg.Config().QuietEffects {
			col = m.glow(float64(i) * .45)
		}
		row(scr, r.Min.X, r.Min.Y+i, 1, paint(col, "▌"))
		row(scr, r.Max.X-1, r.Min.Y+i, 1, paint(col, "▐"))
	}
	ruleWidth := max(0, r.Dx()-4)
	rule := strings.Repeat("─", ruleWidth)
	if m.customTheme && m.level() >= 2 && !m.cfg.Config().QuietEffects {
		rule = styleRuleGradient(m, rule)
	} else {
		rule = paint(m.compFG(theme.ComponentBorder, c.Border), rule)
	}
	row(scr, x, y+1, w, rule)

	contentTop := y + 2
	height := max(1, r.Max.Y-2-contentTop)
	lines := m.gitLines(w)
	maxScroll := max(0, len(lines)-height)
	d.maxScroll = maxScroll
	d.scroll = min(max(0, d.scroll), maxScroll)
	for i := 0; i < height && d.scroll+i < len(lines); i++ {
		row(scr, x, contentTop+i, w, lines[d.scroll+i])
	}
	hint := "↑↓ scroll   r refresh   Esc close   every 15s"
	if maxScroll > 0 {
		hint = fmt.Sprintf("↑↓ scroll %d/%d   r refresh   Esc close   every 15s", d.scroll+1, maxScroll+1)
	}
	if d.loading {
		hint = "Refreshing repository…   ↑↓ scroll   Esc close"
	}
	if w < 44 {
		if maxScroll > 0 {
			hint = fmt.Sprintf("↑↓ %d/%d  r refresh  Esc", d.scroll+1, maxScroll+1)
		} else {
			hint = "r refresh  Esc close"
		}
	}
	row(scr, x, r.Max.Y-2, w, m.styled(theme.ComponentMuted, c.Muted, false, hint))
	return nil
}

func lastPath(path string) string {
	path = strings.TrimRight(path, "/\\")
	if i := strings.LastIndexAny(path, "/\\"); i >= 0 && i+1 < len(path) {
		return path[i+1:]
	}
	return path
}

func styleRuleGradient(m *Model, rule string) string {
	if rule == "" {
		return ""
	}
	a, b := m.glow(0), m.glow(1.6)
	runes := []rune(rule)
	var out strings.Builder
	for i, r := range runes {
		t := float64(i) / float64(max(1, len(runes)-1))
		out.WriteString(paint(blend(a, b, t), string(r)))
	}
	return out.String()
}
