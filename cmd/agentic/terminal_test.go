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
	defer os.RemoveAll(home)
	defer func() {
		pids, _ := os.ReadFile(filepath.Join(home, "pids"))
		for _, id := range strings.Fields(string(pids)) {
			cmdline, _ := os.ReadFile("/proc/" + id + "/cmdline")
			if bytes.Contains(cmdline, []byte(home+"/")) {
				pid, _ := strconv.Atoi(id)
				unix.Kill(pid, unix.SIGTERM)
			}
		}
	}()
	for _, name := range []string{"codex", "kilo"} {
		err := os.WriteFile(filepath.Join(home, name), []byte(`#!/bin/sh
stty -echo
echo "$$" >> "$HOME/pids"
printf '\033[32mReady %s\033[0m 世界\n' "${0##*/}"
while IFS= read -r line; do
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
		if n := len(strings.Fields(string(data))); n != 2 {
			t.Errorf("expected exactly two launches, got %d", n)
		}
	}()
	for pass := 0; pass < 2; pass++ {
		func() {
			f, slave, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			defer slave.Close()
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
			cmd.Env = []string{"HOME=" + home, "TERM=xterm-256color", "PATH=" + home + ":/usr/bin:/bin", "LANG=C.UTF-8"}
			cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer cmd.Process.Kill()
			vt := cvt.NewEmulator(96, 24)
			defer vt.Close()
			go io.Copy(io.Discard, vt)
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
					vt.Write(buf[:n])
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
				step("", "Start a session")
				step("/th", "/theme")
				step("eme\r", "Midnight")
				step("\x1b", "Start a session")
				step("/new codex\r", "Ready codex 世界")
				step("query/q\r", "progress")
				step("", "complete ✓")
				step("//help\r", "reply /help")
				step("/new kilo\r", "Ready kilo 世界")
				step("\t\x1b[B\r", "reply query/q")
				size(46, 12)
				vt.Resize(46, 12)
				cmd.Process.Signal(unix.SIGWINCH)
				step("", "Tab switch")
				step("/s", "/sessions")
				step("\x1b", "Tab switch")
			} else {
				step("", "Ready kilo 世界")
				step("/stop\r", "1 live")
				step("/switch\r", "Sessions · switch")
				step("\x1b[B\r", "reply query/q")
				step("/stop\r", "0 live")
			}
			if _, err := io.WriteString(f, "/quit\r"); err != nil {
				t.Fatal(err)
			}
			timeout := time.AfterFunc(5*time.Second, func() { cmd.Process.Kill() })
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
