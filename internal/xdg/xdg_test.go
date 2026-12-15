package xdg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirectoriesRespectEnvironment(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		env, name string
		fn        func() string
	}{
		{"XDG_CONFIG_HOME", "config", ConfigDir},
		{"XDG_DATA_HOME", "data", DataDir},
		{"XDG_STATE_HOME", "state", StateDir},
		{"XDG_CACHE_HOME", "cache", CacheDir},
	} {
		base := filepath.Join(root, tc.name)
		t.Setenv(tc.env, base)
		if got, want := tc.fn(), filepath.Join(base, "agentic"); got != want {
			t.Fatalf("%s: want %s got %s", tc.env, want, got)
		}
	}
	rt := filepath.Join(root, "runtime")
	t.Setenv("XDG_RUNTIME_DIR", rt)
	if got, want := RuntimeDir(), filepath.Join(rt, "agentic"); got != want {
		t.Fatalf("runtime: want %s got %s", want, got)
	}
	t.Setenv("XDG_RUNTIME_DIR", "relative")
	if got := RuntimeDir(); got != filepath.Join(root, "state", "agentic", "run") {
		t.Fatalf("runtime fallback: %s", got)
	}
}

func TestEnsureAndSecureFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v %v", fi, err)
	}
	file := filepath.Join(dir, "secret.db")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SecureFile(file); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %v %v", fi, err)
	}
	if err := SecureFile(filepath.Join(dir, "missing")); err != nil {
		t.Fatal(err)
	}
}
