package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/utility"
)

type utilityState struct {
	seq                      uint64
	cancel                   context.CancelFunc
	original, result, active string
	picker                   context.CancelFunc
	loading                  *dialog
}
type enhancement struct {
	seq  uint64
	text string
	err  error
}
type catalog struct {
	dialog    *dialog
	provider  utility.Provider
	providers []utility.Provider
	models    []utility.Model
	err       error
}

func (m *Model) cancelEnhancement() {
	a := &m.aux
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
		a.seq++
	}
}
func (m *Model) Close() {
	m.cancelEnhancement()
	if m.aux.picker != nil {
		m.aux.picker()
	}
}
func (m *Model) checkDraft() {
	a := &m.aux
	if a.loading != nil && a.loading != m.dialog {
		a.picker()
		a.picker = nil
		a.loading = nil
	}
	if a.cancel == nil && a.result == "" {
		return
	}
	expected := a.original
	if a.result != "" {
		expected = a.result
	}
	if a.active != m.Active || m.editor.Value() != expected {
		m.cancelEnhancement()
		a.original, a.result = "", ""
	}
}
func (m *Model) enhance() tea.Cmd {
	if m.aux.cancel != nil {
		m.cancelEnhancement()
		m.notice = "Enhancement cancelled"
		return nil
	}
	cfg := m.cfg.Config().Utility
	if !cfg.Enhance {
		m.notice = "Enable enhancement in /settings"
		return nil
	}
	text := m.editor.Value()
	if m.native() || m.sidebar || strings.TrimSpace(text) == "" || strings.HasPrefix(strings.TrimSpace(text), "/") {
		m.notice = "Enter a prompt in the composer first"
		return nil
	}
	dir := m.cwd
	if s := m.current(); s != nil {
		dir = s.CWD
	}
	body, mention := text, ""
	if strings.HasPrefix(text, "@") {
		who, rest, ok := strings.Cut(text, " ")
		if !ok || strings.TrimSpace(rest) == "" {
			m.notice = "Complete the mention first"
			return nil
		}
		body, mention = rest, who+" "
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := &m.aux
	a.seq++
	seq := a.seq
	a.cancel, a.original, a.result, a.active = cancel, text, "", m.Active
	service := m.inference
	return func() tea.Msg {
		defer cancel()
		out, err := service.Run(ctx, cfg, utility.Enhance, body, dir)
		return enhancement{seq, mention + out, err}
	}
}
func (m *Model) enhanced(v enhancement) {
	a := &m.aux
	if a.cancel == nil || v.seq != a.seq {
		return
	}
	m.cancelEnhancement()
	if a.active != m.Active || a.original != m.editor.Value() {
		return
	}
	if v.err != nil {
		m.notice = "Enhancement · " + v.err.Error()
		return
	}
	m.editor.SetValue(v.text)
	if m.editor.Value() != v.text {
		m.editor.SetValue(a.original)
		m.notice = "Enhanced text exceeds composer limits"
		return
	}
	m.menu = nil
	m.argument = ""
	a.result = v.text
	m.react("send")
	m.notice = "Enhanced · Ctrl+Z undo · Enter to send"
}
func (m *Model) utilityPicker(p utility.Provider) tea.Cmd {
	m.cancelEnhancement()
	if m.aux.picker != nil {
		m.aux.picker()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(m.cfg.Config().Utility.Timeout)*time.Second)
	m.inspect("Discovering utility inference models…")
	d := m.dialog
	m.aux.picker, m.aux.loading = cancel, d
	service := m.inference
	return func() tea.Msg {
		defer cancel()
		v := catalog{dialog: d, provider: p}
		if p.ID == "" {
			v.providers = service.Providers()
		} else {
			v.models, v.err = service.Models(ctx, p)
		}
		return v
	}
}
func (m *Model) showCatalog(v catalog) {
	if m.dialog != v.dialog {
		return
	}
	m.dialog = nil
	if v.err != nil {
		m.notice = v.err.Error()
		return
	}
	c := &m.cfg.Config().Utility
	mark := func(b bool) string {
		if b {
			return "◆ "
		}
		return "  "
	}
	if v.provider.ID == "" {
		opts := []choice{{"auto", mark(c.Auto) + "Automatic · verified free models only"}}
		for _, p := range v.providers {
			opts = append(opts, choice{p.ID, mark(!c.Auto && p.ID == c.Provider) + p.Name + "   ·   " + p.Status})
		}
		m.show("utility", "Agentic Utility Inference   /   Provider", opts)
		m.dialog.hint = "Enter choose   Esc cancel   Separate from coding model"
		m.dialog.run = func(id string) tea.Cmd {
			if id == "auto" {
				c.Auto, c.Provider, c.Model, c.AllowPaid = true, "", "", false
				m.notice = "Utility · automatic free models"
				return nil
			}
			for _, p := range v.providers {
				if p.ID == id {
					if !p.Ready() {
						m.notice = p.Name + " · " + p.Status
						return nil
					}
					return m.utilityPicker(p)
				}
			}
			return nil
		}
		return
	}
	if len(v.models) == 0 {
		m.notice = "No compatible text models"
		return
	}
	var opts []choice
	for _, model := range v.models {
		price := "price unknown"
		if model.Free {
			price = "free"
		} else if model.Paid {
			price = "paid"
		}
		opts = append(opts, choice{model.ID, mark(!c.Auto && v.provider.ID == c.Provider && c.Model == model.ID) + price + " · " + model.ID})
	}
	m.choose("Utility   /   "+v.provider.Name, opts, func(id string) {
		for _, model := range v.models {
			if model.ID == id {
				choose := func() {
					c.Auto, c.Provider, c.Model, c.AllowPaid = false, v.provider.ID, id, !model.Free
					m.notice = "Utility · " + id
				}
				if model.Free {
					choose()
				} else {
					m.choose("May incur charges · "+id, []choice{{"cancel", "Cancel"}, {"accept", "Allow charges for enhancement and naming"}}, func(value string) {
						if value == "accept" {
							choose()
						}
					})
				}
				return
			}
		}
	})
	m.dialog.hint = "Enter select   Esc cancel   ◆ current"
}
func (m *Model) utilitySettings() {
	c := &m.cfg.Config().Utility
	selected := "Auto · free only"
	if !c.Auto {
		selected = c.Provider + " / " + c.Model
	}
	m.show("utilitySettings", "Agentic Utility Inference", []choice{
		{"model", "Provider and model   " + selected}, {"enhance", fmt.Sprintf("Ctrl+L enhancement   %t", c.Enhance)},
		{"name", fmt.Sprintf("Auto name sessions   %t", c.Name)}, {"timeout", fmt.Sprintf("Timeout   %ds", c.Timeout)},
		{"rewrite", "Prompt enhancement instructions"}, {"title", "Session naming instructions"},
	})
	m.dialog.hint = "The selected service receives prompt text and project name"
	m.dialog.run = func(k string) tea.Cmd {
		switch k {
		case "model":
			return m.utilityPicker(utility.Provider{})
		case "name":
			c.Name = !c.Name
		case "enhance":
			c.Enhance = !c.Enhance
			if !c.Enhance {
				m.cancelEnhancement()
			}
		case "timeout":
			m.inputValue("Timeout · 1–120 seconds", strconv.Itoa(c.Timeout), func(s string) {
				n, err := strconv.Atoi(s)
				if err != nil || n < 1 || n > 120 {
					m.notice = "Use 1–120 seconds"
					return
				}
				c.Timeout = n
			})
			return nil
		default:
			field, def := &c.Enhancement, utility.Defaults().Enhancement
			if k == "title" {
				field, def = &c.Naming, utility.Defaults().Naming
			}
			m.inputValue("Instructions · blank restores defaults", *field, func(s string) {
				if s == "" {
					s = def
				}
				*field = s
			})
			return nil
		}
		m.utilitySettings()
		return nil
	}
}
func (m *Model) selectionSettings() {
	c := &m.cfg.Config().Selection
	m.show("selectionSettings", "Text selection and clipboard", []choice{
		{"enabled", fmt.Sprintf("Mouse selection   %t", c.Enabled)}, {"copy", fmt.Sprintf("Auto copy on release   %t", c.AutoCopy)},
		{"backend", "Clipboard   " + c.Backend}, {"notify", fmt.Sprintf("Copy notices   %t", c.Notify)},
		{"scroll", fmt.Sprintf("Drag scrolling   %t", c.AutoScroll)}, {"fg", "Text   " + c.Foreground}, {"bg", "Highlight   " + c.Background},
	})
	m.dialog.accept = func(k string) {
		switch k {
		case "enabled":
			c.Enabled = !c.Enabled
			m.clearSelection()
		case "copy":
			c.AutoCopy = !c.AutoCopy
		case "notify":
			c.Notify = !c.Notify
		case "scroll":
			c.AutoScroll = !c.AutoScroll
		case "backend":
			var opts []choice
			for _, b := range config.Backends {
				opts = append(opts, choice{b, b})
			}
			m.choose("Clipboard backend", opts, func(s string) { c.Backend = s })
			return
		default:
			field := &c.Foreground
			if k == "bg" {
				field = &c.Background
			}
			m.inputValue("RGB hex · blank for theme", *field, func(s string) {
				old := *field
				*field = strings.TrimPrefix(s, "#")
				if err := c.Validate(); err != nil {
					*field = old
					m.notice = err.Error()
				}
			})
			return
		}
		m.selectionSettings()
	}
}
