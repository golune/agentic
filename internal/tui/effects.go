package tui

import (
	"image"
	"image/color"
	"math"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

// Short trails share the frame clock. Rapid typing and streaming replace
// the oldest trail instead of queuing more animation commands.
type trail struct {
	at   float64
	kind string
}
type effects struct {
	trails [8]trail
	next   int
	last   trail
}

func (m *Model) duration() float64 { return float64(m.cfg.Config().Duration) / 1000 }
func (m *Model) wake() {
	if m.level() < 2 {
		return
	}
	a := &m.motion
	if !a.running && !a.intro {
		a.start = a.clock().Add(-time.Duration(a.t * float64(time.Second)))
	}
	a.awake = a.t + max(transitionSeconds, m.duration())
}
func (m *Model) react(kind string) {
	m.wake()
	if m.level() < 2 || m.cfg.Config().QuietEffects {
		return
	}
	e := &m.motion.effects
	event := trail{m.motion.t, kind}
	if kind == e.last.kind && event.at-e.last.at < .065 {
		return
	}
	e.trails[e.next] = event
	e.next = (e.next + 1) % len(e.trails)
	e.last = event
}
func (m *Model) reacting() bool {
	e := m.motion.effects.last
	return e.kind != "" && m.level() >= 2 && !m.cfg.Config().QuietEffects && m.motion.t-e.at < m.duration()
}

func (m *Model) agentEffects(next session.Snapshot) {
	if m.Active != next.Active {
		m.react("switch")
		return
	}
	old := m.current()
	if old == nil || !old.Structured() {
		return
	}
	rows := next.Sessions
	if old.Shared {
		rows = next.Rooms
	}
	for _, s := range rows {
		if s.ID != old.ID {
			continue
		}
		switch {
		case len(old.Members) != len(s.Members):
			m.react("roster")
		case s.Paused != old.Paused:
			m.react("queue")
		case old.Speaker != s.Speaker && s.Speaker != "":
			kind := "handoff"
			switch s.Policy.Mode {
			case "supervisor", "consensus", "adversarial", "parallel":
				kind = s.Policy.Mode
			}
			m.react(kind)
		case len(old.Pending) != len(s.Pending) && s.Busy:
			m.react("queue")
		case s.State() != old.State():
			m.react(s.State())
		case len(next.Messages) > 0 && (len(m.Messages) != len(next.Messages) || next.Messages[len(next.Messages)-1] != m.Messages[len(m.Messages)-1]):
			last := next.Messages[len(next.Messages)-1]
			if last.Role == "Room" {
				m.react("roster")
			} else {
				m.react(s.State())
			}
		}
		if s.Phase == "completed" && old.Busy && !s.Busy {
			m.motion.burst()
		}
		return
	}
}

func (m *Model) signalStyle(kind string) (string, color.Color) {
	c := m.colors
	switch kind {
	case "supervisor":
		return "◆╶╴◇╶╴", c.Accent
	case "consensus":
		return "·›◆‹·", c.Success
	case "adversarial":
		return "›»×«‹", c.Warning
	case "queue", "parallel":
		return "·▂▄▆▄▂", c.Primary
	case "notice":
		return "·✧!✧", c.Warning
	case "reasoning":
		return "◌◔◑◕●◕◑◔", c.Accent
	case "generating":
		return "▁▃▅▇█▇▅▃", c.Primary
	case "executing":
		return "▖▘▝▗", c.Success
	case "approval", "failed", "interrupted":
		return "◇◆◇!", c.Warning
	case "completed", "consensus reached":
		return "·✧✦★✦✧", c.Success
	case "handoff", "switch", "send":
		return "·›»◆»›", c.Accent
	case "roster", "open":
		return "·+✧✦", c.Primary
	default:
		return "·⋅∙♪", c.Primary
	}
}

// Draw only in the unoccupied padding of the composer or dialog.
func (m *Model) trails(scr uv.Screen, area image.Rectangle) {
	if !m.effects.Trails || !m.reacting() || area.Dx() < 6 {
		return
	}
	e := &m.motion.effects
	for i := range e.trails {
		t := e.trails[(e.next+i)%len(e.trails)]
		age := (m.motion.t - t.at) / m.duration()
		if t.kind == "" || age < 0 || age >= 1 {
			continue
		}
		glyphs, fg := m.signalStyle(t.kind)
		cycle := []rune(glyphs)
		progress := 1 - (1-age)*(1-age)
		length := 5
		if m.level() == 3 {
			length = 10
		}
		if m.effects.TrailLength > 0 {
			length = m.effects.TrailLength
		}
		for j := range length {
			x := int(progress*float64(area.Dx()+length)) - j
			if x < 0 || x >= area.Dx() {
				continue
			}
			ch := "─"
			if j == 0 {
				ch = string(cycle[int(age*16)%len(cycle)])
			}
			if j > 2 && j%2 == 0 {
				ch = "·"
			}
			strength := (1 - theme.Ease(age)) * (1 - float64(j)/float64(length))
			side := t.kind == "generating" || t.kind == "executing" || t.kind == "reasoning"
			y := area.Min.Y
			if side {
				y = area.Max.Y - 1
				x = area.Dx() - 1 - x
			}
			scr.SetCell(area.Min.X+x, y, &uv.Cell{Content: ch, Width: 1, Style: uv.Style{Fg: blend(m.colors.Surface, fg, strength)}})
		}
	}
}

// The header visualizer follows the current phase even when a tool is
// running silently. No transcript or terminal cell is animated.
func (m *Model) visualizer(scr uv.Screen, left, width int) {
	if m.level() < 2 || !m.effects.Waveform || m.cfg.Config().QuietEffects || width < 3 {
		return
	}
	kind := m.motion.effects.last.kind
	if !m.reacting() {
		if !m.working() {
			return
		}
		kind = m.current().State()
	}
	glyphs, fg := m.signalStyle(kind)
	seq := []rune(glyphs)
	for i := range width {
		phase := float64(i)*.58 - m.motion.t*8
		v := .5 + .5*math.Cos(phase)
		ch := seq[(int(m.motion.t*14)+i)%len(seq)]
		if kind == "completed" {
			v = v * v * v
		}
		scr.SetCell(left+i, 0, &uv.Cell{Content: string(ch), Width: 1, Style: uv.Style{Fg: blend(m.colors.Surface, fg, .12+.88*v)}})
	}
}

// The label is always readable. Only one cell advances on the shared clock.
// Deterministic frames keep the indicator stable across snapshot updates.
func (m *Model) activityLabel(state string) string {
	glyphs, fg := m.signalStyle(state)
	if m.matte() {
		glyphs, fg = "◴◷◶◵", m.colors.Primary
	}
	if asciiBrand() {
		glyphs = ".-+*"
	}
	frames := []rune(glyphs)
	if len(frames) == 0 || m.level() == 0 {
		return clean(state)
	}
	return paint(fg, string(frames[int(m.motion.t*8)%len(frames)])) + " " + paint(m.colors.FG, clean(state))
}
