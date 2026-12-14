// Package main is the entry point for Agentic, a unified terminal dashboard
// for managing multiple AI coding agents.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	tea "charm.land/bubbletea/v2"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/supervisor"
	"github.com/kilocode/agentic/internal/tui"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("Agentic failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	cfg, err := config.NewService(config.DefaultConfigFile)
	if err != nil {
		return err
	}

	// Ensure runtime directories exist.
	if err := os.MkdirAll(cfg.Config().DataDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.Config().SocketDir, 0o755); err != nil {
		return err
	}

	svc := session.NewService(cfg.Config().OutputBufferMaxLines, log)
	disc := discovery.NewDiscovery()
	registry := adapters.Builtin()
	sup := supervisor.NewSupervisor(svc, cfg.Config().SocketDir, log)

	// Discover installed agents and cache the result.
	if agents, err := disc.Discover(); err == nil {
		cfg.SetDiscoveredAgents(agents)
		_ = cfg.Save()
	} else {
		log.Warn("Initial agent discovery failed", "error", err)
	}

	model := tui.NewModel(ctx, svc, sup, registry, disc, cfg, log)

	prog := tea.NewProgram(model, tea.WithOutput(os.Stdout), tea.WithInput(os.Stdin))

	// Handle terminal signals gracefully without stopping background agents.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		prog.Quit()
	}()

	if _, err := prog.Run(); err != nil {
		return err
	}

	// Persist config on exit.
	_ = cfg.Save()

	// Closing the dashboard does not stop background agent sessions. They
	// continue under the supervisor and can be reconnected via their Unix
	// domain sockets the next time Agentic is opened.
	sup.Shutdown()
	return nil
}
