package tui

import (
	"fmt"
	"strconv"
	"strings"
)

func (m *Model) gear() string {
	return m.icon("settings")
}

func (m *Model) settings() {
	c := m.cfg.Config()
	on := func(v bool) string {
		if v {
			return "● On"
		}
		return "○ Off"
	}
	var opts []choice
	add := func(id, group, label string, value any) {
		opts = append(opts, choice{id, fmt.Sprintf("%-9s %-23s %v", group, label, value)})
	}
	add("prompt", "Prompts", "Global prefix", on(c.GlobalPrompt != ""))
	add("inboxkey", "Controls", "Next request", c.InboxKey)
	add("chatkey", "Controls", "AgenticChat", c.ChatKey)
	add("utility", "Inference", "Agentic Utility", "Configure")
	add("resumes", "Terminal", "Learned PTY resumes", len(c.LearnedResumes))
	add("selection", "Terminal", "Selection / clipboard", on(c.Selection.Enabled))
	add("instructions", "Prompts", "Project instructions", "Preview")
	add("rtk", "Terminal", "RTK integration", "Setup")
	add("defaults", "Rooms", "New room defaults", c.Defaults.Mode)
	if r := m.selectedRoom(); r != nil {
		add("mode", "Rooms", "Strategy", r.Policy.Mode)
		add("budget", "Rooms", "Turn and usage limits", r.Policy.Turns)
		add("profile", "Rooms", "Member profiles", len(r.Members))
		add("roomprompt", "Rooms", "Room instructions", on(r.Policy.Prompt != ""))
	}
	add("rounds", "Rooms", "Rounds per message", c.Rounds)
	add("theme", "Display", "Theme", c.Theme)
	add("sidebar", "Display", "Sidebar", on(!c.Collapsed))
	add("nerd", "Display", "Nerd Font icons", on(c.NerdFont))
	add("art", "Display", "Character artwork", on(!c.HideArt))
	add("animations", "Motion", "Preset / frame rate", fmt.Sprintf("%s · %d fps", c.Animations, c.FPS))
	add("duration", "Motion", "Trail duration (ms)", c.Duration)
	add("reduce", "Motion", "Reduced motion", on(c.ReducedMotion))
	add("intro", "Motion", "Startup sequence", on(!c.SkipIntro))
	add("particles", "Motion", "Particles", on(!c.HideParticles))
	add("effects", "Motion", "Reactive effects", on(!c.QuietEffects))
	add("compact", "Chat", "Compact messages", on(c.Compact))
	add("rows", "Chat", "Composer rows", c.ComposerRows)
	add("wheel", "Chat", "Scroll per wheel tick", c.WheelLines)
	add("tools", "Chat", "Expand tool output", on(c.ExpandTools))
	add("markdown", "Chat", "Render Markdown", on(!c.PlainText))
	add("usage", "Chat", "Usage counters", on(!c.HideUsage))
	add("buffer", "Terminal", "Scrollback lines", c.OutputBufferMaxLines)
	m.show("settings", m.gear()+"  Settings   /   Agentic", opts)
	m.dialog.hint = "Filter   ↑↓ navigate   Enter edit or toggle   Esc close"
}

func (m *Model) changeSetting(id string) {
	c := m.cfg.Config()
	var toggle *bool
	switch id {
	case "inboxkey", "chatkey":
		opts := []choice{{"shift+right", "Shift + Right"}, {"alt+j", "Alt + J"}, {"alt+i", "Alt + I"}, {"alt+g", "Alt + G"}}
		m.choose("Shortcut", opts, func(v string) {
			if id == "inboxkey" && v != c.ChatKey {
				c.InboxKey = v
			} else if id == "chatkey" && v != c.InboxKey {
				c.ChatKey = v
			} else {
				m.notice = "Shortcut already in use"
			}
		})
		return
	case "utility":
		m.utilitySettings()
		return
	case "sidebar":
		m.collapse()
	case "compact":
		toggle = &c.Compact
		m.chat = chatCache{}
	case "duration":
		m.inputValue("Effect duration · 100–3000 ms", strconv.Itoa(c.Duration), func(v string) {
			n, err := strconv.Atoi(v)
			if err != nil || n < 100 || n > 3000 {
				m.notice = "Use 100–3000 ms"
				return
			}
			c.Duration = n
		})
		return
	case "nerd":
		toggle = &c.NerdFont
	case "intro":
		toggle = &c.SkipIntro
	case "reduce":
		toggle = &c.ReducedMotion
	case "effects":
		toggle = &c.QuietEffects
	case "art":
		toggle = &c.HideArt
	case "particles":
		toggle = &c.HideParticles
	case "usage":
		toggle = &c.HideUsage
	case "markdown":
		toggle = &c.PlainText
		m.chat = chatCache{}
	case "tools":
		toggle = &c.ExpandTools
		m.expanded = map[string]bool{m.Active: !c.ExpandTools}
		m.toolExpanded = map[string]bool{}
		m.chat = chatCache{}
	case "rows", "wheel", "buffer":
		title := map[string]string{"rows": "Composer height · 1–10", "wheel": "Chat wheel lines · 1–12", "buffer": "Scrollback · 1–10000 · next supervisor start"}[id]
		m.show(id, title, nil)
		return
	default:
		m.command(id, "")
		return
	}
	if toggle != nil {
		*toggle = !*toggle
	}
	m.settings()
	for i, item := range m.dialog.items.Items() {
		if item.(*CompletionItem).Value() == id {
			m.dialog.items.SetSelected(i)
			break
		}
	}
}

func (m *Model) numberSetting(name, arg string) {
	c := m.cfg.Config()
	limit := map[string]int{"rounds": 3, "rows": 10, "wheel": 12, "buffer": 10000}[name]
	n, err := strconv.Atoi(arg)
	if err != nil || n < 1 || n > limit {
		m.notice = fmt.Sprintf("Choose 1–%d", limit)
		return
	}
	switch name {
	case "rounds":
		c.Rounds = n
	case "rows":
		c.ComposerRows = n
	case "wheel":
		c.WheelLines = n
	case "buffer":
		c.OutputBufferMaxLines = n
	}
	m.notice = fmt.Sprintf("Saved · %s %d", name, n)
}

func (m *Model) promptSetting(arg string) {
	if arg == "" {
		m.show("prefix", "Global prompt · structured, rooms and PTY F8", nil)
		m.dialog.field.SetValue(m.cfg.Config().GlobalPrompt)
		m.dialog.field.CursorEnd()
		m.dialog.hint = "Enter save   Empty clears   Stored locally in plain text"
		return
	}
	if arg == "off" {
		arg = ""
	}
	m.setPrefix(arg)
}

func (m *Model) setPrefix(text string) {
	m.cfg.Config().GlobalPrompt = strings.TrimSpace(text)
	m.notice = "Global prompt updated · F8 to insert in a PTY"
	if m.cfg.Config().GlobalPrompt == "" {
		m.notice = "Global prompt cleared"
	}
}
