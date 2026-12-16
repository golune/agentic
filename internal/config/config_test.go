package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	runtime := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	c := DefaultConfig()
	if c.Theme != ThemeMatte {
		t.Fatalf("expected matte theme, got %s", c.Theme)
	}
	if c.OutputBufferMaxLines != 10000 {
		t.Fatalf("expected 10000 buffer lines, got %d", c.OutputBufferMaxLines)
	}
	expected := filepath.Join(runtime, "agentic")
	if c.SocketDir != expected {
		t.Fatalf("expected socket dir %s, got %s", expected, c.SocketDir)
	}
}

func TestLegacySocketDirMigratesAndCustomIsPreserved(t *testing.T) {
	home := t.TempDir()
	runtime := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	path := filepath.Join(t.TempDir(), "agentic.json")
	legacy := filepath.Join(home, ".local", "state", "agentic", "run")
	if err := os.WriteFile(path, []byte(`{"version":1,"socket_dir":`+"\""+legacy+"\""+`,"rounds":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Config().SocketDir != filepath.Join(runtime, "agentic") || s.Config().Rounds != 2 {
		t.Fatal(s.Config())
	}
	custom := filepath.Join(t.TempDir(), "custom")
	if err := os.WriteFile(path, []byte(`{"version":1,"socket_dir":`+"\""+custom+"\""+`}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Load(); err != nil {
		t.Fatal(err)
	}
	if s.Config().SocketDir != custom {
		t.Fatal(s.Config().SocketDir)
	}
}

func TestSetTheme(t *testing.T) {
	s := &Service{config: DefaultConfig()}
	if err := s.SetTheme(ThemeLight); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Config().Theme != ThemeLight {
		t.Fatalf("expected light theme, got %s", s.Config().Theme)
	}
	if err := s.SetTheme("neon"); err == nil {
		t.Fatal("expected error for unknown theme")
	}
	// theme must remain unchanged after a failed set.
	if s.Config().Theme != ThemeLight {
		t.Fatalf("theme should be unchanged, got %s", s.Config().Theme)
	}
}

func TestAllThemes(t *testing.T) {
	themes := AllThemes()
	if len(themes) < 5 {
		t.Fatalf("expected at least 5 themes, got %d", len(themes))
	}
}

func TestOrchestrationConfigMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agentic.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"version":1,"rounds":2,"global_prompt":"use tests"}`)
	s, err := NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	if c := s.Config(); c.Defaults.Context != 12288 || c.Defaults.Mode != "collaborative" || c.Rounds != 2 || c.Duration != 160 {
		t.Fatal("incompatible legacy settings")
	}
	write(`{"room_defaults":{"mode":"parallel","concurrent":2,"retain":5}}`)
	if err := s.Load(); err != nil {
		t.Fatal(err)
	}
	before := *s.Config()
	if before.Defaults.Concurrent != 2 || before.Defaults.Retain != 5 || before.Defaults.Timeout != 300 {
		t.Fatal(before)
	}
	for _, bad := range []string{`{"room_defaults":{"mode":"random"}}`, `{"room_defaults":{"context":-1}}`, `{"room_defaults":{"turns":0}}`, `{"motion_ms":-5}`} {
		write(bad)
		if s.Load() == nil || !reflect.DeepEqual(*s.Config(), before) {
			t.Fatalf("accepted or partially applied %s", bad)
		}
	}
}

func TestLearnedResumeTemplatesRoundTripAndFilterInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	valid := `"learned_resumes":[{"executable":"/bin/custom","agent_id":"custom","args":["--resume","{session}"],"extract_pattern":"(sess-[a-z0-9]+)"},{"executable":"relative","args":["--resume","{session}"],"extract_pattern":"(sess-[a-z0-9]+)"}]`
	if err := os.WriteFile(path, []byte(`{`+valid+`}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	list := s.Config().LearnedResumes
	if len(list) != 1 || list[0].Executable != "/bin/custom" || len(list[0].Args) != 2 {
		t.Fatalf("invalid learned templates not filtered: %+v", list)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	again, err := NewService(path)
	if err != nil || len(again.Config().LearnedResumes) != 1 || !reflect.DeepEqual(again.Config().LearnedResumes, list) {
		t.Fatalf("learned templates round trip: %v %+v", err, again)
	}
}

func TestUtilityAndSelectionConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	c := s.Config()
	if !c.Utility.Auto || !c.Utility.Enhance || !c.Utility.Name || !c.Selection.AutoCopy || !c.Selection.Enabled {
		t.Fatal("bad defaults")
	}
	c.Utility.Auto = false
	c.Utility.Provider = "kilo"
	c.Utility.Model = "mini:free"
	c.Utility.Naming = "short"
	c.Utility.Name = false
	c.Selection.Backend = "xsel"
	c.Selection.Background = "#123ABC"
	if err = s.Save(); err != nil {
		t.Fatal(err)
	}
	again, err := NewService(path)
	if err != nil || again.Config().Utility != c.Utility || again.Config().Selection != c.Selection {
		t.Fatal("config round trip", err)
	}
	for _, body := range []string{`{"utility_inference":{"timeout_seconds":0}}`, `{"selection":{"backend":"custom-command"}}`, `{"selection":{"foreground":"invalid"}}`} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := NewService(path); err == nil {
			t.Fatal(body)
		}
	}
}
