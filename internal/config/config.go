// Package config manages Agentic configuration persisted to disk.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kilocode/agentic/internal/discovery"
)

// DefaultConfigFile is the default path to the Agentic config file.
const DefaultConfigFile = "agentic.json"

// Theme is the name of a color theme.
type Theme string

const (
	// ThemeDark is the default dark theme (Crush-like Charmtone palette).
	ThemeDark Theme = "dark"
	// ThemeLight is the light theme variant.
	ThemeLight Theme = "light"
	// ThemeCharm is the Charmtone-inspired theme.
	ThemeCharm Theme = "charm"
)

// AllThemes returns every supported theme name.
func AllThemes() []Theme {
	return []Theme{ThemeDark, ThemeLight, ThemeCharm}
}

// Config is the Agentic configuration.
type Config struct {
	// Version is the config schema version.
	Version int `json:"version"`
	// Theme is the active UI theme.
	Theme Theme `json:"theme"`
	// DataDir is the directory used to persist session state and sockets.
	DataDir string `json:"data_dir"`
	// SocketDir is the directory for Unix domain sockets used to reconnect
	// to background sessions.
	SocketDir string `json:"socket_dir"`
	// OutputBufferMaxLines bounds the number of output lines retained per
	// session to avoid unbounded memory growth.
	OutputBufferMaxLines int `json:"output_buffer_max_lines"`
	// DiscoveredAgents caches the last agent discovery result.
	DiscoveredAgents []discovery.Agent `json:"discovered_agents,omitempty"`
	// LastRefresh records when agents were last discovered.
	LastRefresh time.Time `json:"last_refresh,omitempty"`
	// ShowResourcePanel controls whether CPU/memory is shown in the sidebar.
	ShowResourcePanel bool `json:"show_resource_panel"`
}

// DefaultConfig returns a config with sensible defaults.
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		Version:              1,
		Theme:                ThemeDark,
		DataDir:              filepath.Join(home, ".local", "share", "agentic"),
		SocketDir:            filepath.Join(home, ".local", "state", "agentic", "sockets"),
		OutputBufferMaxLines: 10000,
		ShowResourcePanel:    true,
	}
}

// Service loads, saves, and provides access to configuration.
type Service struct {
	path   string
	config *Config
}

// NewService loads config from path, creating it with defaults if absent.
func NewService(path string) (*Service, error) {
	if path == "" {
		path = DefaultConfigFile
	}
	s := &Service{path: path, config: DefaultConfig()}
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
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
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.OutputBufferMaxLines == 0 {
		cfg.OutputBufferMaxLines = 10000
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
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

// Config returns the current configuration.
func (s *Service) Config() *Config {
	return s.config
}

// SetTheme updates the active theme. It returns an error if the theme is
// unknown.
func (s *Service) SetTheme(t Theme) error {
	if !validTheme(t) {
		return fmt.Errorf("unknown theme: %q (available: %s)", t, availableThemes())
	}
	s.config.Theme = t
	return nil
}

// SetDataDir updates the data directory.
func (s *Service) SetDataDir(dir string) {
	s.config.DataDir = strings.TrimSpace(dir)
}

// SetSocketDir updates the socket directory.
func (s *Service) SetSocketDir(dir string) {
	s.config.SocketDir = strings.TrimSpace(dir)
}

// SetOutputBufferMaxLines bounds the output buffer size.
func (s *Service) SetOutputBufferMaxLines(n int) {
	if n > 0 {
		s.config.OutputBufferMaxLines = n
	}
}

// SetShowResourcePanel toggles the resource panel.
func (s *Service) SetShowResourcePanel(v bool) {
	s.config.ShowResourcePanel = v
}

// SetDiscoveredAgents caches the discovered agent list.
func (s *Service) SetDiscoveredAgents(agents []discovery.Agent) {
	s.config.DiscoveredAgents = agents
	s.config.LastRefresh = time.Now()
}

// DiscoveredAgents returns the cached discovered agents.
func (s *Service) DiscoveredAgents() []discovery.Agent {
	return s.config.DiscoveredAgents
}

// Path returns the config file path.
func (s *Service) Path() string {
	return s.path
}

// validTheme reports whether t is a known theme.
func validTheme(t Theme) bool {
	switch t {
	case ThemeDark, ThemeLight, ThemeCharm:
		return true
	}
	return false
}

// availableThemes returns a comma-separated list of theme names.
func availableThemes() string {
	names := []string{}
	for _, t := range AllThemes() {
		names = append(names, string(t))
	}
	return strings.Join(names, ", ")
}
