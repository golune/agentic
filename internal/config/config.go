// Package config manages Agentic configuration persisted to disk.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/utility"
	"github.com/golune/agentic/internal/xdg"
)

// DefaultConfigFile is the default path to the Agentic config file.
const DefaultConfigFile = "agentic.json"

// Theme is the name of a color theme.
type Theme = theme.ID

const (
	ThemeMatte    = theme.Matte
	ThemeMiku     = theme.Miku
	ThemeTeto     = theme.Teto
	ThemeKagamine = theme.Kagamine
	ThemeGumi     = theme.Gumi
)

// AllThemes returns every supported built-in and discovered user theme name.
func AllThemes() []Theme {
	var ids []Theme
	for _, d := range theme.All() {
		ids = append(ids, d.ID)
	}
	return ids
}

// Config is the Agentic configuration.
type Config struct {
	SavedIdeas []string `json:"saved_ideas,omitempty"`
	ChatKey    string   `json:"chat_key"`
	InboxKey   string   `json:"inbox_key"`

	Utility utility.Config `json:"utility_inference"`
	// LearnedResumes holds user-confirmed PTY resume templates without literal
	// session identifiers. Entries are keyed by executable and invocation.
	LearnedResumes []adapters.ResumeTemplate `json:"learned_resumes,omitempty"`
	// CustomAgents holds user-registered agent integrations.
	CustomAgents  []adapters.CustomAgent `json:"custom_agents,omitempty"`
	Selection     Selection              `json:"selection"`
	Defaults      session.Policy         `json:"room_defaults"`
	Compact       bool                   `json:"compact"`
	Duration      int                    `json:"motion_ms"`
	GlobalPrompt  string                 `json:"global_prompt,omitempty"`
	Rounds        int                    `json:"rounds"`
	ComposerRows  int                    `json:"composer_rows"`
	WheelLines    int                    `json:"wheel_lines"`
	SkipIntro     bool                   `json:"skip_intro"`
	QuietEffects  bool                   `json:"quiet_effects"`
	HideParticles bool                   `json:"hide_particles"`
	HideArt       bool                   `json:"hide_art"`
	ExpandTools   bool                   `json:"expand_tools"`
	PlainText     bool                   `json:"plain_text"`
	NerdFont      bool                   `json:"nerd_font"`
	HideUsage     bool                   `json:"hide_usage"`
	Animations    string                 `json:"animations"`
	FPS           int                    `json:"fps"`
	ReducedMotion bool                   `json:"reduced_motion"`

	Collapsed bool `json:"collapsed"`
	// Version is the config schema version.
	Version int `json:"version"`
	// Theme is the active UI theme.
	Theme Theme `json:"theme"`
	// SocketDir is the directory for Unix domain sockets used to reconnect
	// to background sessions.
	SocketDir string `json:"socket_dir"`
	// OutputBufferMaxLines bounds the number of output lines retained per
	// session to avoid unbounded memory growth.
	OutputBufferMaxLines int `json:"output_buffer_max_lines"`
}

// DefaultConfig returns a config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{ChatKey: "alt+j", InboxKey: "shift+right",
		Utility: utility.Defaults(), Selection: Selection{Enabled: true, AutoCopy: true, Backend: "auto", Notify: true, AutoScroll: true},
		Version: 1, Defaults: session.DefaultPolicy(), Duration: 160, Rounds: 1, ComposerRows: 4, WheelLines: 3,
		Theme: ThemeMatte, Animations: "normal", FPS: 24,
		SocketDir:            xdg.RuntimeDir(),
		OutputBufferMaxLines: 10000,
	}
}

// Service loads, saves, and provides access to configuration.
type Service struct {
	MigratedTheme string
	path          string
	config        *Config
	themeDir      string
}

// NewService loads config from path, creating it with defaults if absent.
func NewService(path string) (*Service, error) {
	if path == "" {
		path = DefaultConfigFile
	}
	s := &Service{path: path, config: DefaultConfig(), themeDir: theme.ThemeDirectory(path)}
	// Invalid user theme files must not prevent Agentic from starting. Valid
	// siblings still load and unavailable custom themes fall back to Matte.
	_, _ = theme.Reload(s.themeDir)
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		adapters.SetCustomAgents(nil)
		return nil, err
	}
	adapters.SetCustomAgents(s.config.CustomAgents)
	return s, nil
}

// Load reloads config from disk.
func (s *Service) Load() error {
	return s.load()
}

func (s *Service) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return err
	}
	if err := cfg.Utility.Validate(); err != nil {
		return err
	}
	if err := cfg.Selection.Validate(); err != nil {
		return err
	}
	if err := cfg.Defaults.Validate(); err != nil {
		return err
	}
	if cfg.Duration < 100 || cfg.Duration > 3000 {
		return errors.New("motion_ms must be 100–3000")
	}
	cfg.Rounds = min(3, max(1, cfg.Rounds))
	cfg.ComposerRows = min(10, max(1, cfg.ComposerRows))
	cfg.WheelLines = min(12, max(1, cfg.WheelLines))
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.OutputBufferMaxLines == 0 {
		cfg.OutputBufferMaxLines = 10000
	}
	if cfg.FPS < 1 || cfg.FPS > 60 {
		cfg.FPS = 24
	}
	validResumes := make([]adapters.ResumeTemplate, 0, len(cfg.LearnedResumes))
	for _, t := range cfg.LearnedResumes {
		t = adapters.CloneResumeTemplate(t)
		if !t.Validate() {
			continue
		}
		replaced := false
		for i := range validResumes {
			if validResumes[i].SameTarget(t.Executable, t.AgentID, t.Invocation) {
				validResumes[i] = t
				replaced = true
				break
			}
		}
		if !replaced {
			validResumes = append(validResumes, t)
		}
	}
	if len(validResumes) == 0 {
		validResumes = nil
	}
	cfg.LearnedResumes = validResumes
	var validCustom []adapters.CustomAgent
	for _, c := range cfg.CustomAgents {
		c = adapters.CloneCustomAgent(c)
		if adapters.ValidateStoredCustomAgent(c, validCustom, "") != nil {
			continue
		}
		validCustom = append(validCustom, c)
	}
	if len(validCustom) > 0 {
		cfg.CustomAgents = validCustom
	} else {
		cfg.CustomAgents = nil
	}
	legacyState := filepath.Join(xdg.StateDir(), "run")
	legacyHome := ""
	if home, err := os.UserHomeDir(); err == nil {
		legacyHome = filepath.Join(home, ".local", "state", "agentic", "run")
	}
	if cfg.SocketDir == "" || filepath.Clean(cfg.SocketDir) == filepath.Clean(legacyState) || legacyHome != "" && filepath.Clean(cfg.SocketDir) == legacyHome {
		cfg.SocketDir = xdg.RuntimeDir()
	}
	switch cfg.Animations {
	case "off", "minimal", "normal", "maximal":
	default:
		cfg.Animations = "maximal"
	}
	if _, ok := theme.Resolve(cfg.Theme); !ok {
		s.MigratedTheme = string(cfg.Theme)
		cfg.Theme = theme.Matte
	}
	s.config = cfg
	return nil
}

// Save persists config to disk, creating parent directories as needed.
func (s *Service) Save() error {
	if s.path == "" {
		s.path = DefaultConfigFile
	}
	if dir := filepath.Dir(s.path); dir != "" && dir != "." {
		if err := xdg.Ensure(dir, 0o700); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.path), ".agentic-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(f.Name(), s.path); err != nil {
		return err
	}
	if err := xdg.SecureFile(s.path); err != nil {
		return err
	}
	adapters.SetCustomAgents(s.config.CustomAgents)
	return nil
}

// Config returns the current configuration.
func (s *Service) Config() *Config {
	return s.config
}

// SetTheme updates the active theme. It returns an error if the theme is
// unknown or its custom definition is unavailable.
func (s *Service) SetTheme(t Theme) error {
	if !validTheme(t) {
		return fmt.Errorf("unknown theme: %q (available: %s)", t, availableThemes())
	}
	s.config.Theme = t
	return nil
}

// ReloadThemes rescans the user theme directory. It returns the loaded custom
// IDs and any per-file validation errors. Valid themes still load when one
// file is malformed.
func (s *Service) ReloadThemes() ([]string, error) {
	if s.themeDir == "" {
		path := s.path
		if path == "" {
			path = DefaultConfigFile
		}
		s.themeDir = theme.ThemeDirectory(path)
	}
	return theme.Reload(s.themeDir)
}

// ThemeDir returns the directory scanned for shareable user theme JSON files.
func (s *Service) ThemeDir() string {
	if s.themeDir == "" {
		path := s.path
		if path == "" {
			path = DefaultConfigFile
		}
		s.themeDir = theme.ThemeDirectory(path)
	}
	return s.themeDir
}

// Path returns the config file path.
func (s *Service) Path() string {
	return s.path
}

// validTheme reports whether t is a known theme.
func validTheme(t Theme) bool {
	_, ok := theme.Resolve(t)
	return ok
}

// availableThemes returns a comma-separated list of theme names.
func availableThemes() string {
	names := []string{}
	for _, t := range AllThemes() {
		names = append(names, string(t))
	}
	return strings.Join(names, ", ")
}
