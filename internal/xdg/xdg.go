// Package xdg resolves Agentic's private XDG directories.
package xdg

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func homeDir() string {
	home, _ := os.UserHomeDir()
	return home
}

func base(env, fallback string) string {
	if dir := os.Getenv(env); dir != "" && filepath.IsAbs(dir) {
		return dir
	}
	if home := homeDir(); home != "" {
		return filepath.Join(home, filepath.FromSlash(fallback))
	}
	return ""
}

func ConfigDir() string { return filepath.Join(base("XDG_CONFIG_HOME", ".config"), "agentic") }
func DataDir() string {
	return filepath.Join(base("XDG_DATA_HOME", ".local/share"), "agentic")
}
func StateDir() string {
	return filepath.Join(base("XDG_STATE_HOME", ".local/state"), "agentic")
}
func CacheDir() string {
	return filepath.Join(base("XDG_CACHE_HOME", ".cache"), "agentic")
}

// RuntimeDir returns the private runtime directory for sockets and locks.
func RuntimeDir() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" && filepath.IsAbs(dir) {
		return filepath.Join(dir, "agentic")
	}
	if state := StateDir(); state != "" {
		return filepath.Join(state, "run")
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("agentic-%d", os.Getuid()))
}

// Ensure creates dir with perm and tightens permissions on the private app dir.
func Ensure(dir string, perm fs.FileMode) error {
	if dir == "" || !filepath.IsAbs(dir) {
		return fmt.Errorf("invalid directory: %q", dir)
	}
	if err := os.MkdirAll(dir, perm); err != nil {
		return err
	}
	return os.Chmod(dir, perm)
}

// SecureFile tightens permissions on a sensitive file. Missing files are ignored.
func SecureFile(path string) error {
	if err := os.Chmod(path, 0o600); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
