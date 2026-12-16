package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/config"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/supervisor"
	"github.com/golune/agentic/internal/tui"
	"github.com/golune/agentic/internal/xdg"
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
	cfg, err := config.NewService(filepath.Join(xdg.ConfigDir(), config.DefaultConfigFile))
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	out := make(chan session.Request, 128)
	done := make(chan error, 1)
	type connection struct {
		conn net.Conn
		err  error
	}
	ready := make(chan connection, 1)
	dir, limit := cfg.Config().SocketDir, cfg.Config().OutputBufferMaxLines
	m := tui.NewModel(cfg, nil, cwd, nil, out)
	m.Connect = func() (*json.Decoder, error) {
		result := <-ready
		if result.err != nil {
			return nil, result.err
		}
		return json.NewDecoder(result.conn), nil
	}
	// The writer must also finish if terminal initialization fails before Init.
	go func() {
		conn, err := supervisor.Connect(dir, limit)
		ready <- connection{conn, err}
		if conn == nil {
			done <- nil
			return
		}
		defer func() { _ = conn.Close() }()
		enc := json.NewEncoder(conn)
		for r := range out {
			if err := conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
				done <- err
				return
			}
			if err := enc.Encode(r); err != nil {
				_ = conn.Close()
				done <- err
				return
			}
		}
		done <- nil
	}()

	_, err = tea.NewProgram(m, tea.WithEnvironment(os.Environ())).Run()
	m.Close()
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
