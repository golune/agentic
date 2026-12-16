// Package collab records public room metadata. Text, prompts, model settings
// and process credentials never enter the wire format.
package collab

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/sys/unix"
)

const Version = 1
const History = 512
const maxBytes = 2 << 20

var ident = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var ErrDuplicate = errors.New("duplicate room request")
var ErrInvalid = errors.New("invalid room journal")
var kinds = []string{"request", "assignment", "submitted", "review", "paste", "handoff", "complete", "cancelled", "failed", "interrupted", "closed", "help", "human", "finding", "progress", "ack", "question", "response"}

type Participant struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}
type Payload struct {
	Turn      int    `json:"turn,omitempty"`
	Transport string `json:"transport,omitempty"`
}
type Event struct {
	Version  int       `json:"version"`
	ID       string    `json:"id"`
	Room     string    `json:"room"`
	Sequence uint64    `json:"sequence"`
	Time     time.Time `json:"time"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Kind     string    `json:"kind"`
	Reply    string    `json:"reply,omitempty"`
	Payload  Payload   `json:"payload"`
}
type Journal struct {
	Version int           `json:"version"`
	Room    string        `json:"room"`
	Members []Participant `json:"members"`
	Events  []Event       `json:"events"`
}

func label(s string, n int) bool { return len(s) <= n && strings.IndexFunc(s, unicode.IsControl) < 0 }
func (j Journal) validate(room string) error {
	if j.Version != Version || j.Room != room || len(j.Events) > History || len(j.Members) > 6 {
		return ErrInvalid
	}
	for _, m := range j.Members {
		if m.Name == "" || !label(m.Name, 64) || !label(m.Role, 256) {
			return ErrInvalid
		}
	}
	seen := map[string]bool{}
	for i, e := range j.Events {
		if e.Version != Version || e.Room != room || !ident.MatchString(e.ID) || seen[e.ID] || e.Time.IsZero() || e.Sequence == 0 {
			return ErrInvalid
		}
		if i > 0 && e.Sequence != j.Events[i-1].Sequence+1 {
			return ErrInvalid
		}
		if !slices.Contains(kinds, e.Kind) || !label(e.From, 65) || !label(e.To, 65) || e.From == "" || e.To == "" {
			return ErrInvalid
		}
		if e.Reply != "" && !ident.MatchString(e.Reply) {
			return ErrInvalid
		}
		if !label(e.Payload.Transport, 16) || e.Payload.Turn < 0 || e.Payload.Turn > 36 {
			return ErrInvalid
		}
		seen[e.ID] = true
	}
	return nil
}
func (j *Journal) add(e Event) error {
	for _, old := range j.Events {
		if e.ID != "" && old.ID == e.ID {
			return ErrDuplicate
		}
	}
	if e.ID == "" {
		e.ID = rand.Text()
	}
	e.Version, e.Room, e.Time = Version, j.Room, time.Now().UTC()
	e.Sequence = 1
	if n := len(j.Events); n > 0 {
		e.Sequence = j.Events[n-1].Sequence + 1
	}
	j.Events = append(j.Events, e)
	if len(j.Events) > History {
		j.Events = j.Events[1:]
	}
	return nil
}

type Store struct{ Dir, Room string }

// Resolve one component at a time. Never follow links, even to a sibling
// room. All writes replace a directory entry, never mutate an existing inode.
func directory(parent int, name string, create bool) (int, error) {
	if create {
		err := unix.Mkdirat(parent, name, 0700)
		if err == nil {
			err = unix.Fsync(parent)
		}
		if err != nil && err != unix.EEXIST {
			return -1, err
		}
	}
	return unix.Openat(parent, name, unix.O_NOFOLLOW|unix.O_DIRECTORY|unix.O_RDONLY|unix.O_CLOEXEC, 0)
}
func (s Store) open() (int, error) {
	if !ident.MatchString(s.Room) || !filepath.IsAbs(s.Dir) || filepath.Clean(s.Dir) != s.Dir {
		return -1, ErrInvalid
	}
	fd, err := directory(unix.AT_FDCWD, "/", false)
	if err != nil {
		return -1, err
	}
	for _, name := range strings.Split(strings.TrimPrefix(s.Dir, "/"), "/") {
		if name == "" {
			continue
		}
		next, e := directory(fd, name, false)
		_ = unix.Close(fd)
		if e != nil {
			return -1, e
		}
		fd = next
	}
	for _, name := range []string{".agentic", "rooms", s.Room} {
		next, e := directory(fd, name, true)
		_ = unix.Close(fd)
		if e != nil {
			return -1, e
		}
		fd = next
	}
	return fd, nil
}
func read(fd int, name string) ([]byte, error) {
	n, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(n), name)
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > maxBytes || st.Size() == 0 {
		return nil, ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if len(data) > maxBytes {
		return nil, ErrInvalid
	}
	return data, err
}
func replace(fd int, name string, data []byte, exclusive bool) error {
	tmp := ".tmp-" + rand.Text()
	n, err := unix.Openat(fd, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = unix.Unlinkat(fd, tmp, 0) }()
	f := os.NewFile(uintptr(n), tmp)
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if exclusive {
		err = unix.Linkat(fd, tmp, fd, name, 0)
	} else {
		err = unix.Renameat(fd, tmp, fd, name)
	}
	if err != nil {
		return err
	}
	return unix.Fsync(fd)
}
func (s Store) transaction(fn func(int, *Journal) error) (Journal, error) {
	var j Journal
	fd, err := s.open()
	if err != nil {
		return j, err
	}
	defer func() { _ = unix.Close(fd) }()
	// A bounded wait prevents a stalled writer from wedging the supervisor.
	deadline := time.Now().Add(200 * time.Millisecond)
	for {
		err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			break
		}
		if err != unix.EWOULDBLOCK || time.Now().After(deadline) {
			return j, err
		}
		time.Sleep(time.Millisecond)
	}
	data, err := read(fd, "protocol.json")
	if errors.Is(err, unix.ENOENT) {
		j = Journal{Version: Version, Room: s.Room}
	} else if err != nil {
		return j, err
	} else if json.Unmarshal(data, &j) != nil || j.validate(s.Room) != nil {
		return Journal{}, ErrInvalid
	}
	if fn == nil {
		return j, nil
	}
	if err = fn(fd, &j); err != nil {
		return j, err
	}
	if err = j.validate(s.Room); err != nil {
		return j, err
	}
	data, err = json.Marshal(j)
	if err != nil || len(data) > maxBytes {
		return j, ErrInvalid
	}
	return j, replace(fd, "protocol.json", data, false)
}
func (s Store) Read() (Journal, error) { return s.transaction(nil) }
func (s Store) Append(e Event) error {
	_, err := s.transaction(func(_ int, j *Journal) error { return j.add(e) })
	return err
}

// Configure publishes the roster and recovers a previous in-flight cycle
// without ever replaying an agent request.
func (s Store) Configure(team []Participant, recoverCycle bool) error {
	_, err := s.transaction(func(fd int, j *Journal) error {
		j.Members = team
		if err := j.validate(s.Room); err != nil {
			return err
		}
		if recoverCycle {
			for i := len(j.Events) - 1; i >= 0; i-- {
				e := j.Events[i]
				if slices.Contains([]string{"closed", "failed", "cancelled", "interrupted"}, e.Kind) {
					break
				}
				if e.Kind == "request" {
					if err := j.add(Event{Kind: "interrupted", Reply: e.ID, From: "host", To: "room"}); err != nil {
						return err
					}
					break
				}
			}
		}
		if err := replace(fd, ".gitignore", []byte("*\n"), true); err != nil && !errors.Is(err, unix.EEXIST) {
			return err
		}
		return instructions(fd, s, team)
	})
	return err
}
func (s Store) Path() string { return filepath.Join(".agentic", "rooms", s.Room, "AGENTS.md") }
func (s Store) Timeline(filter string) (string, error) {
	j, err := s.Read()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, e := range j.Events {
		line := fmt.Sprintf("%04d  %s  %-12s %s → %s  %s  turn %d  %s  %s", e.Sequence, e.Time.Local().Format("01-02 15:04:05"), e.Kind, e.From, e.To, e.Payload.Transport, e.Payload.Turn, e.ID, e.Reply)
		if strings.Contains(strings.ToLower(line), strings.ToLower(filter)) {
			b.WriteString(line + "\n")
		}
	}
	if b.Len() == 0 {
		return "No matching room events", nil
	}
	return b.String(), nil
}
