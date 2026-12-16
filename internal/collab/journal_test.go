package collab

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestJournal(t *testing.T) {
	s := Store{t.TempDir(), "abc"}
	if err := s.Configure([]Participant{{"one", "Reviewer"}}, false); err != nil {
		t.Fatal(err)
	}
	e := Event{From: "user", To: "room", ID: "a", Kind: "request"}
	if err := s.Append(e); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(s.Append(e), ErrDuplicate) {
		t.Fatal("duplicate accepted")
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if err := s.Append(Event{From: "host", To: "@one", Kind: "assignment", Reply: "a"}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if err := s.Configure(nil, true); err != nil {
		t.Fatal(err)
	}
	j, err := s.Read()
	if err != nil || len(j.Events) != 18 || j.Events[17].Kind != "interrupted" {
		t.Fatal(j, err)
	}
	for i, e := range j.Events {
		if e.Sequence != uint64(i+1) {
			t.Fatal(e)
		}
	}
	if err := s.Append(Event{From: "agent", To: "host", Kind: "execute"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	path := filepath.Join(s.Dir, filepath.Dir(s.Path()))
	if err := os.WriteFile(filepath.Join(path, ".tmp-interrupted"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if j, err = s.Read(); err != nil || len(j.Events) != 18 {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "protocol.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(s.Append(e), ErrInvalid) {
		t.Fatal("corruption overwritten")
	}
}
func TestConfined(t *testing.T) {
	s := Store{t.TempDir(), "abc"}
	root := filepath.Join(s.Dir, "AGENTS.md")
	if err := os.WriteFile(root, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Configure([]Participant{{"Tester", "Review"}}, false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(root)
	if string(data) != "mine" {
		t.Fatal(string(data))
	}
	guide := filepath.Join(s.Dir, s.Path())
	data, _ = os.ReadFile(guide)
	if !strings.Contains(string(data), "Tester") {
		t.Fatal("roster")
	}
	if err := os.WriteFile(guide, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if s.Configure(nil, false) == nil {
		t.Fatal("edited guide overwritten")
	}
	for _, id := range []string{"..", "../x", "/", "a/b", ""} {
		if (Store{s.Dir, id}).Configure(nil, false) == nil {
			t.Fatal(id)
		}
	}
	for _, part := range []string{".agentic", ".agentic/rooms", ".agentic/rooms/abc", ".agentic/rooms/abc/protocol.json", ".agentic/rooms/abc/AGENTS.md"} {
		s.Dir = t.TempDir()
		dst := t.TempDir()
		path := filepath.Join(s.Dir, part)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(dst, path); err != nil {
			t.Fatal(err)
		}
		if err := s.Configure(nil, false); err == nil {
			t.Fatal(part)
		}
		if files, _ := os.ReadDir(dst); len(files) != 0 {
			t.Fatal(files)
		}
	}
}
