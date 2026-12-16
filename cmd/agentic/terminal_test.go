//go:build linux

package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/cvt"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// TestTerminal exercises the actual production executable, including setsid,
// Unix reconnection, termios, and Bubble Tea's delta renderer.
func TestTerminal(t *testing.T) {
	exe := os.Getenv("AGENTIC_BIN")
	if exe == "" {
		t.Skip("set AGENTIC_BIN to the absolute path of the production build")
	}
	home, err := os.MkdirTemp("", "ag-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(home) }()
	defer func() {
		pids, _ := os.ReadFile(filepath.Join(home, "pids"))
		for _, id := range strings.Fields(string(pids)) {
			cmdline, _ := os.ReadFile("/proc/" + id + "/cmdline")
			if bytes.Contains(cmdline, []byte(home+"/")) {
				pid, _ := strconv.Atoi(id)
				_ = unix.Kill(pid, unix.SIGTERM)
			}
		}
	}()
	if err := os.Mkdir(filepath.Join(home, "test space"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"codex", "kilo"} {
		err := os.WriteFile(filepath.Join(home, name), []byte(`#!/bin/sh
stty -echo
echo "$$" >> "$HOME/pids"
printf '\033[32mReady %s\033[0m 世界\n' "${0##*/}"
while IFS= read -r line; do
    if [ "$line" = history ]; then
  i=0; while [ "$i" -lt 80 ]; do echo "history-$i"; i=$((i+1)); done
  while [ ! -f "$HOME/continue" ]; do sleep 0.05; done
  echo background-finished
  touch "$HOME/done"
  continue
fi
if [ "$line" = hello ]; then
  touch "$HOME/continue"
  while [ ! -f "$HOME/done" ]; do sleep 0.05; done
fi
printf 'cwd %s\n' "$PWD"
    printf 'reply %s\n' "$line"
    printf 'progress'; sleep 0.15; printf '\rcomplete ✓\n'
done
`), 0700)
		if err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		data, _ := os.ReadFile(filepath.Join(home, "pids"))
		if n := len(strings.Fields(string(data))); n != 3 {
			t.Errorf("expected exactly three launches, got %d", n)
		}
	}()
	for pass := 0; pass < 2; pass++ {
		func() {
			f, slave, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			defer func() { _ = slave.Close() }()
			size := func(w, h int) {
				if err := pty.Setsize(f, &pty.Winsize{Cols: uint16(w), Rows: uint16(h)}); err != nil {
					t.Fatal(err)
				}
			}
			size(96, 24)
			attr := func() *unix.Termios {
				v, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			before := attr()
			cmd := exec.Command(exe)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "XDG_RUNTIME_DIR=" + home, "TERM=xterm-256color", "PATH=" + home + ":/usr/bin:/bin", "LANG=C.UTF-8"}
			cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cmd.Process.Kill() }()
			vt := cvt.NewEmulator(96, 24)
			defer func() { _ = vt.Close() }()
			go func() { _, _ = io.Copy(io.Discard, vt) }()
			var raw bytes.Buffer
			fd := int(f.Fd())
			read := func() {
				if err := unix.SetNonblock(fd, true); err != nil {
					t.Fatal(err)
				}
				buf := make([]byte, 65536)
				for {
					n, _ := unix.Read(fd, buf)
					if n <= 0 {
						return
					}
					if _, err := vt.Write(buf[:n]); err != nil {
						t.Fatal(err)
					}
					raw.Write(buf[:n])
				}
			}
			step := func(keys, want string) {
				t.Helper()
				if _, err := io.WriteString(f, keys); err != nil {
					t.Fatal(err)
				}
				until := time.Now().Add(5 * time.Second)
				for time.Now().Before(until) {
					read()
					if strings.Contains(vt.String(), want) {
						return
					}
					time.Sleep(10 * time.Millisecond)
				}
				t.Fatalf("missing %q after %q\n%s", want, keys, vt.String())
			}
			if pass == 0 {
				step("", "Any key to skip")
				// Keep the cwd assertion on one terminal line even with a long TMPDIR.
				width := max(81, len(home)+46)
				size(width, 21)
				vt.Resize(width, 21)
				if err := cmd.Process.Signal(unix.SIGWINCH); err != nil {
					t.Fatal(err)
				}
				step(" ", "Start a session")
				step("/th", "/theme")
				step("eme\r", "Matte Graphite")
				step("\x1b", "Start a session")
				step("/new codex ~/test space\r", "Ready codex 世界")
				if strings.Contains(vt.String(), "Send a message") {
					t.Fatal("native composer")
				}
				step("\x1b[19~", "Terminal prompt")
				step("reviewed request\r", "Verify an empty agent prompt")
				if strings.Contains(vt.String(), "reply reviewed request") {
					t.Fatal("prompt escaped review")
				}
				step("\r", "reply reviewed request")
				step("query/q\r", "progress")
				step("", "complete ✓")
				step("", "cwd "+home+"/test space")
				step("/help\r", "reply /help")
				step("history\r", "history-79")
				step("\x1b[5~", "F4 live")
				step("\x1b[<64;45;9M", "↑ 20")
				step("\x1bOQ", "Agentic  /  Commands")
				step("new kilo\r", "Ready kilo 世界")
				step("hello\r", "cwd "+home)
				step("\x14\x1b[B\r", "↓ New · F4 live")
				step("\x1bOS", "background-finished")
				size(46, 12)
				vt.Resize(46, 12)
				if err := cmd.Process.Signal(unix.SIGWINCH); err != nil {
					t.Fatal(err)
				}
				step("", "F2 menu")
				step("\x1bOQ", "Agentic  /  Commands")
				step("detach\r", "Start a session")
				size(120, 28)
				vt.Resize(120, 28)
				if err := cmd.Process.Signal(unix.SIGWINCH); err != nil {
					t.Fatal(err)
				}
				step("/room Studio\r", "/add an agent")
				step("/add codex-pty\r", "Directory")
				step("\rShell\x13", "PARTICIPANTS")
				step("/ask @Shell\r", "Ready codex")
				step("check\r", "reply check")
				step("\x1b[18~", "PARTICIPANTS")
				step("/ask @Shell review\r", "F8 deliver")
				step("still-here\r", "reply still-here")
				if strings.Contains(vt.String(), "reply review") {
					t.Fatal("unreviewed PTY input")
				}
				step("\x1b[18~", "PARTICIPANTS")
				step("/disband confirm\r", "Start a session")
			} else {
				step("", "Ready kilo 世界")
				step("\x1bOQstop\r", "1 live")
				step("\x1bOR", "Sessions · sessions")
				step("\x1b[B\r", "history-79")
				step("\x1bOQstop\r", "0 live")
			}
			if _, err := io.WriteString(f, "\x11"); err != nil {
				t.Fatal(err)
			}
			timeout := time.AfterFunc(5*time.Second, func() { _ = cmd.Process.Kill() })
			defer timeout.Stop()
			if err := cmd.Wait(); err != nil {
				t.Fatal(err, vt.String())
			}
			read()
			if !bytes.Contains(raw.Bytes(), []byte("\x1b[?1049h")) || !bytes.Contains(raw.Bytes(), []byte("\x1b[?1049l")) || vt.IsAltScreen() || !reflect.DeepEqual(before, attr()) {
				t.Fatal("terminal mode was not restored")
			}
		}()
	}
}
