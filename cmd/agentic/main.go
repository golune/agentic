package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/supervisor"
	"github.com/kilocode/agentic/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "agentic:", err)
		os.Exit(1)
	}
}
func run() error {
	if len(os.Args) == 3 && os.Args[1] == "--serve" {
		limit, err := strconv.Atoi(os.Args[2])
		if err != nil {
			return err
		}
		return supervisor.Serve(limit)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	cfg, err := config.NewService(filepath.Join(dir, "agentic", config.DefaultConfigFile))
	if err != nil {
		return err
	}
	agents, err := discovery.NewDiscovery().Discover()
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	conn, err := supervisor.Connect(cfg.Config().SocketDir, cfg.Config().OutputBufferMaxLines)
	if err != nil {
		return err
	}
	defer conn.Close()
	out := make(chan session.Request, 128)
	done := make(chan error, 1)
	go func() {
		enc := json.NewEncoder(conn)
		for r := range out {
			conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
			if err := enc.Encode(r); err != nil {
				conn.Close()
				done <- err
				return
			}
		}
		done <- nil
	}()
	m := tui.NewModel(cfg, agents, cwd, json.NewDecoder(conn), out)
	_, err = tea.NewProgram(m, tea.WithEnvironment(os.Environ())).Run()
	m.SaveDraft()
	close(out)
	if e := <-done; err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if m.Err != nil {
		return m.Err
	}
	return cfg.Save()
}
