package adapters

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateRTKPreservesSourceAndExisting(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "old")
	dst := filepath.Join(root, "new")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "a.json"), []byte("old-a"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "b.json"), []byte("old-b"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "a.json"), []byte("new-a"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, ".lock"), []byte("lock"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MigrateRTK(dst, src); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dst); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("destination mode %v %v", fi, err)
	}
	if data, _ := os.ReadFile(filepath.Join(dst, "a.json")); string(data) != "new-a" {
		t.Fatalf("existing receipt overwritten: %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(dst, "b.json")); string(data) != "old-b" {
		t.Fatalf("receipt not migrated: %q", data)
	}
	if _, err := os.Stat(filepath.Join(dst, ".lock")); !os.IsNotExist(err) {
		t.Fatal("lock file migrated")
	}
	if data, _ := os.ReadFile(filepath.Join(src, "b.json")); string(data) != "old-b" {
		t.Fatal("source receipt removed")
	}
}
