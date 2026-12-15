package tui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/utility"
)

func TestEnhancementLifecycle(t *testing.T) {
	m, out := model(t)
	m.cfg.Config().Animations = "off"
	m.Update(active())
	m.editor.SetValue("fix this\nkeep API")
	original := m.editor.Value()
	start := func() uint64 {
		if m.key(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}) == nil {
			t.Fatal("missing enhancement")
		}
		return m.aux.seq
	}
	seq := start()
	m.Update(enhancement{seq, "Fix the resize bug.\nKeep the API.", nil})
	if m.editor.Value() != "Fix the resize bug.\nKeep the API." || len(out) > 0 {
		t.Fatal(m.editor.Value(), len(out))
	}
	m.Update(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	if m.editor.Value() != original {
		t.Fatal("undo failed", m.editor.Value())
	}
	seq = start()
	typeText(m, "x")
	modified := m.editor.Value()
	m.Update(enhancement{seq, "stale", nil})
	if m.editor.Value() != modified || m.aux.cancel != nil {
		t.Fatal("stale result")
	}
	seq = start()
	press(m, tea.KeyEsc)
	m.Update(enhancement{seq, "cancelled", nil})
	if m.editor.Value() != modified {
		t.Fatal("cancellation failed")
	}
	seq = start()
	m.Update(enhancement{seq, "", errors.New("quota")})
	if m.editor.Value() != modified {
		t.Fatal("failed request lost draft")
	}
	seq = start()
	m.Update(activeOther())
	m.Update(enhancement{seq, "wrong session", nil})
	if m.editor.Value() == "wrong session" {
		t.Fatal("overwritten unrelated session")
	}
}
func activeOther() session.Snapshot { s := active(); s.Active = "2"; return s }
func TestUtilityPicker(t *testing.T) {
	m, _ := model(t)
	m.Update(active())
	m.inference = utility.Service{Sources: func() []utility.Provider { return []utility.Provider{{ID: "test", Name: "Test", Status: "offline"}} }}
	cmd := m.key(tea.KeyPressMsg{Code: 'l', Mod: tea.ModAlt})
	if cmd == nil {
		t.Fatal("missing picker")
	}
	m.Update(cmd())
	if m.dialog == nil || m.dialog.name != "utility" {
		t.Fatal("no provider picker")
	}
	press(m, tea.KeyEnter)
	if !m.cfg.Config().Utility.Auto {
		t.Fatal("auto disabled")
	}
	if m.key(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl | tea.ModShift}) == nil || m.aux.loading == nil {
		t.Fatal("missing shifted picker shortcut")
	}
	m.Close()
	m.inspect("loading")
	m.showCatalog(catalog{dialog: m.dialog, provider: utility.Provider{ID: "test"}, models: []utility.Model{{ID: "paid", Paid: true}}})
	press(m, tea.KeyEnter)
	press(m, tea.KeyEnter)
	if !m.cfg.Config().Utility.Auto {
		t.Fatal("paid by default")
	}
	m.inspect("loading")
	m.showCatalog(catalog{dialog: m.dialog, provider: utility.Provider{ID: "test"}, models: []utility.Model{{ID: "mini", Free: true}}})
	press(m, tea.KeyEnter)
	if m.cfg.Config().Utility.Model != "mini" || m.current().Model != "" {
		t.Fatal("changed primary model")
	}
	m.Close()
}
