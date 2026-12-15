package config

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

var Backends = []string{"auto", "wl-copy", "xclip", "xsel", "pbcopy", "clip.exe", "osc52"}

type Selection struct {
	Enabled    bool   `json:"enabled"`
	AutoCopy   bool   `json:"auto_copy"`
	Backend    string `json:"backend"`
	Notify     bool   `json:"notify"`
	Foreground string `json:"foreground"`
	Background string `json:"background"`
	AutoScroll bool   `json:"auto_scroll"`
}

func (s Selection) Validate() error {
	if !slices.Contains(Backends, s.Backend) {
		return errors.New("invalid clipboard backend")
	}
	for _, hex := range []string{s.Foreground, s.Background} {
		if hex == "" {
			continue
		}
		hex = strings.TrimPrefix(hex, "#")
		if _, err := strconv.ParseUint(hex, 16, 24); err != nil || len(hex) != 6 {
			return errors.New("use six hexadecimal digits or blank for theme default")
		}
	}
	return nil
}
