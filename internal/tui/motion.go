package tui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/tui/style"
)

type motion struct {
	running          bool
	gen              uint64
	due              time.Time
	now              func() time.Time
	effects          effects
	start, pulse     time.Time
	t, energy, awake float64
	intro            bool
}

func (a *motion) begin(level int) { a.start = a.clock(); a.intro = level >= 2 }
func (a *motion) reset() {
	a.gen++
	a.running = false
	a.t = 0
	a.awake = 1
	a.effects = effects{}
	a.start = a.clock()
	a.pulse = time.Time{}
	a.energy = 0
}
func (a *motion) skip()  { a.intro = false }
func (a *motion) burst() { a.pulse = a.clock() }
func (a *motion) step() {
	now := a.clock()
	if a.start.IsZero() {
		a.start = now
	}
	a.t = now.Sub(a.start).Seconds()
	a.energy = 1 - theme.Ease(now.Sub(a.pulse).Seconds())
	if a.t >= 1.65 {
		a.skip()
	}
}

func (m *Model) level() int {
	cfg := m.cfg.Config()
	if cfg.ReducedMotion {
		return 0
	}
	switch cfg.Animations {
	case "off":
		return 0
	case "minimal":
		return 1
	case "normal":
		return 2
	}
	return 3
}
func (m *Model) animate() tea.Cmd {
	lvl := m.level()
	if lvl == 0 {
		return nil
	}
	fps := max(1, m.cfg.Config().FPS)
	if !m.motion.intro {
		if m.Active != "" && !m.working() && !m.reacting() {
			fps = min(fps, 6)
		}
		// Streaming snapshots already redraw the conversation. Use those
		// frames to advance motion and keep a slower fallback for silent tools.
		if m.working() && m.current().Phase == "generating" {
			fps = min(fps, 8)
		}
		if lvl == 1 {
			fps = min(fps, 5)
		}
		if lvl == 2 && !m.matte() {
			fps = min(fps, 12)
		}
	}
	a := &m.motion
	if a.running && a.clock().Before(a.due.Add(time.Second)) {
		return nil
	}
	a.running = false
	if !m.needsFrame(lvl) {
		return nil
	}
	interval := time.Second / time.Duration(fps)
	a.due = a.clock().Add(interval)
	a.gen++
	a.running = true
	next := animTickMsg{gen: a.gen}
	return tea.Tick(interval, func(time.Time) tea.Msg { return next })
}

type animTickMsg struct{ gen uint64 }

func (a *motion) clock() time.Time {
	if a.now == nil {
		return time.Now()
	}
	return a.now()
}

func (m *Model) needsFrame(lvl int) bool {
	if m.git != nil {
		return m.git.loading || m.git.highlight > m.motion.t || m.motion.t < m.motion.awake
	}
	if m.dialog != nil && m.dialog.review != "" {
		return m.matte() && m.motion.effects.last.kind == "present" && m.motion.t-m.motion.effects.last.at < transitionSeconds && m.reacting()
	}
	if m.motion.intro || m.working() || m.aux.cancel != nil || m.current() != nil && m.current().Naming {
		return true
	}
	dashboard := !m.matte() && m.Active == "" && m.dialog == nil
	return lvl >= 2 && (dashboard || m.reacting() || m.motion.t < m.motion.awake)
}
func blend(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	f := func(x, y uint32) uint8 { return uint8((float64(x)*(1-t) + float64(y)*t) / 257) }
	return color.RGBA{f(ar, br), f(ag, bg), f(ab, bb), 255}
}
func (m *Model) glow(phase float64) color.Color {
	c := m.colors
	if m.level() < 2 || !m.effects.Glow {
		return c.Primary
	}
	speed := m.effects.GlowSpeed
	if speed <= 0 {
		speed = 3
	}
	return blend(c.Primary, m.compFG(theme.ComponentAccent, c.Accent), .5+.5*math.Sin(m.motion.t*speed+phase))
}
func (m *Model) wave(n int) string {
	if !m.effects.Waveform {
		return ""
	}
	var b strings.Builder
	n = max(0, n)
	for i := range n {
		v := math.Sin(float64(i)*.72+m.motion.t*6) + math.Cos(float64(i)*.4-m.motion.t*4)
		b.WriteRune([]rune("▁▂▃▄▅▆▇█")[int(3.5+1.7*v)])
	}
	return style.ApplyForegroundGrad(lipgloss.NewStyle(), b.String(), m.glow(0), m.glow(math.Pi))
}

// Stateless particle trajectories stay bounded regardless of uptime.
func (m *Model) particles(scr uv.Screen, r image.Rectangle) {
	if m.cfg.Config().HideParticles || !m.effects.Particles || r.Empty() || m.level() < 2 {
		return
	}
	t := m.motion.t
	n := r.Dx() * r.Dy() / 75
	if m.level() == 2 {
		n /= 2
	}
	for _, s := range m.Sessions {
		if s.Busy {
			n += 4
		}
	}
	glyphs := []rune(m.effects.ParticleGlyphs)
	if len(glyphs) == 0 {
		glyphs = []rune("·⋅⋆✦·♪✧♫∘♪")
	}
	for i := range min(n+int(m.motion.energy*20), 140) {
		x := r.Min.X + int(math.Mod(float64(i*47)+5+4*math.Sin(t+float64(i)), float64(r.Dx())))
		y := r.Max.Y - 1 - int(math.Mod(float64(i*31)+t*(1+float64(i%5)*.43), float64(r.Dy())))
		fg := blend(m.colors.BG, m.glow(float64(i)), .52+.35*math.Sin(t*3+float64(i)))
		scr.SetCell(x, y, &uv.Cell{Content: string(glyphs[i%len(glyphs)]), Width: 1, Style: uv.Style{Fg: fg}})
	}
}
func (m *Model) logo(scr uv.Screen, x, y, w int, progress float64) {
	if w < 20 {
		row(scr, x, y, w, bold(m.colors.Primary, m.brand(w)))
		return
	}
	for i, line := range m.signature() {
		row(scr, x, y+i, w, bold(m.colors.Primary, line))
	}
}
func (m *Model) startup(scr uv.Screen, r image.Rectangle) {
	c := m.colors
	if m.matte() {
		x, y := max(1, (r.Dx()-22)/2), max(0, r.Dy()/2-2)
		row(scr, x, y, r.Dx()-x, bold(c.FG, "Opening workspace"))
		row(scr, x, y+4, r.Dx()-x, paint(c.Muted, "Any key to skip"))
		return
	}
	t := m.motion.t
	m.particles(scr, r)
	w, h := r.Dx(), r.Dy()
	x, y := max(1, (w-42)/2), max(0, h-7)
	art := image.Rect(0, 0, w, max(0, y))
	if !m.cfg.Config().HideArt && w >= 72 && h >= 13 {
		x = w/2 + 2
		y = h/2 - 4
		art = image.Rect(0, 1, w/2, h-1)
		if h >= 17 && m.Active == "" {
			// Land the artwork and title on their dashboard anchors.
			k := theme.Ease((t - 1.25) / .4)
			move := func(from, to int) int { return from + int(math.Round(float64(to-from)*k)) }
			x, y = move(x, m.layout.home.Min.X), move(y, m.layout.home.Min.Y-6)
			bottom := m.layout.editor.Min.Y - 1
			if bottom >= 19 && len(m.Sessions) > 0 {
				bottom -= 3
			}
			art = image.Rect(move(0, 1), 1, move(w/2, m.layout.home.Min.X-2), move(h-1, bottom))
		}
	}
	shift := int((1 - theme.Ease(t*2.8)) * float64(art.Dx()) * .6)
	m.drawArt(scr, art.Sub(image.Pt(shift, 0)), t, true)
	m.logo(scr, x, y, w-x, theme.Ease((t+.1)*1.6))
	scan := "◌  Discovering agents"
	if m.scanned {
		scan = fmt.Sprintf("◆  %d CLIs detected", m.installed)
	}
	link := "◌  Connecting to supervisor"
	if m.linked {
		link = "◆  Supervisor connected"
	}
	row(scr, x, y+3, w-x, m.wave(min(26, w-x)))
	row(scr, x, y+4, w-x, paint(c.Primary, scan))
	row(scr, x, y+5, w-x, paint(c.FG, link))
	row(scr, x, y+6, w-x, paint(c.Muted, "Any key to skip"))
}
