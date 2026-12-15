package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kilocode/agentic/internal/adapters"
)

func TestCustomAgentsPersistAndSyncRegistry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom-agent")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "agentic.json")
	svc, err := NewService(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	svc.Config().CustomAgents = []adapters.CustomAgent{{
		ID:         "local",
		Name:       "Local",
		Executable: path,
		Args:       []string{"--flag"},
		Protocols:  []adapters.CustomProtocol{{Protocol: adapters.Native}, {Protocol: adapters.ACP, Args: []string{"--acp"}}},
	}}
	if err := svc.Save(); err != nil {
		t.Fatal(err)
	}
	if !adapters.IsCustom("local") || !adapters.IsCustom("local-acp") {
		t.Fatal("save did not sync custom registry")
	}
	again, err := NewService(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Config().CustomAgents) != 1 || again.Config().CustomAgents[0].Name != "Local" {
		t.Fatalf("custom agents not reloaded: %+v", again.Config().CustomAgents)
	}
	if !adapters.IsCustom("local") {
		t.Fatal("load did not sync custom registry")
	}

	// Missing executables keep their stored definition so they can be fixed with
	// /agent edit; malformed definitions are filtered.
	missing := again.Config().CustomAgents[0]
	missing.ID = "missing"
	missing.Executable = filepath.Join(dir, "missing")
	again.Config().CustomAgents = append(again.Config().CustomAgents, missing, adapters.CustomAgent{ID: "codex", Name: "Collision", Executable: path, Protocols: []adapters.CustomProtocol{{Protocol: adapters.Native}}})
	if err := again.Save(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewService(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Config().CustomAgents) != 2 {
		t.Fatalf("stored custom agents = %+v", reloaded.Config().CustomAgents)
	}
	if !adapters.IsCustom("missing") {
		t.Fatal("missing executable custom agent was dropped from registry")
	}
}
