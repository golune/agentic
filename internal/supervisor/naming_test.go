package supervisor

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/utility"
)

type utilityTransport func(*http.Request) (*http.Response, error)

func (f utilityTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSessionTitle(t *testing.T) {
	for _, scenario := range []string{"success", "failure", "manual", "renamed", "disabled", "sensitive"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("KILO_API_KEY", "fixture")
			dir := t.TempDir()
			h := newHub(10, dir)
			p := &process{Session: session.Session{ID: "a", Title: "Original", Untitled: scenario != "manual", AgentID: "kilo-acp", Status: "running"}, rpc: &conversation{thread: "test"}, in: make(chan string, 4)}
			h.sessions = []*process{p}
			cfg := utility.Defaults()
			cfg.Name = scenario != "disabled"
			q := session.Request{ID: "a", Op: "send", Text: "fix a problem with chat and resizing quickly", Utility: &cfg}
			if scenario == "sensitive" {
				q.Text = "api_key=secret"
			}
			started, release := make(chan struct{}), make(chan struct{})
			h.inference.Client = &http.Client{Transport: utilityTransport(func(r *http.Request) (*http.Response, error) {
				data := `{"data":[{"id":"test:free","pricing":{"prompt":"0","completion":"0"}}]}`
				if r.Method == "POST" {
					close(started)
					select {
					case <-release:
					case <-r.Context().Done():
						return nil, r.Context().Err()
					}
					data = `{"choices":[{"message":{"content":"Fix chat resize issue"},"finish_reason":"stop"}]}`
					if scenario == "failure" {
						data = "invalid"
					}
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
			})}
			c := &client{}
			h.mu.Lock()
			err := h.handle(c, q)
			pending := p.Naming
			h.mu.Unlock()
			if err != nil || len(p.in) != 1 || len(p.rpc.history) != 1 {
				t.Fatal("main turn", err)
			}
			want := "Original"
			if scenario == "manual" || scenario == "disabled" || scenario == "sensitive" {
				if pending {
					t.Fatal("sent unwanted title request")
				}
			} else {
				select {
				case <-started:
				case <-time.After(time.Second):
					t.Fatal("title did not start")
				}
				want = "Fix chat resize issue"
				if scenario == "failure" {
					want = "fix a problem with chat and resizing"
				}
				if scenario == "renamed" {
					want = "My title"
					h.mu.Lock()
					err = h.handle(c, session.Request{Op: "rename", ID: p.ID, Text: want})
					h.mu.Unlock()
					if err != nil {
						t.Fatal(err)
					}
				}
				close(release)
				for range 200 {
					h.mu.Lock()
					done := !p.Naming
					h.mu.Unlock()
					if done {
						break
					}
					time.Sleep(5 * time.Millisecond)
				}
			}
			h.mu.Lock()
			defer h.mu.Unlock()
			if scenario != "manual" && scenario != "disabled" && scenario != "sensitive" {
				want = session.Name(want, "ACP", p.UUID)
			}
			if p.Naming || p.Title != want {
				t.Fatal(p.Title, want)
			}
			if scenario == "manual" {
				h.save()
			}
			again := newHub(10, dir)
			if len(again.sessions) != 1 || again.sessions[0].Title != want || again.sessions[0].Untitled {
				t.Fatal("persistence", again.sessions)
			}
		})
	}
}

func TestConfiguredFirstRequest(t *testing.T) {
	for _, kind := range []string{"room", "terminal"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("KILO_API_KEY", "fixture")
			dir := t.TempDir()
			h := newHub(10, dir)
			defer h.close()
			c := &client{}
			cfg := utility.Defaults()
			cfg.Auto, cfg.Provider, cfg.Model = false, "kilo", "chosen:free"
			q := session.Request{Utility: &cfg, Text: "investigate resize", Op: "send"}
			h.inference.Client = &http.Client{Transport: utilityTransport(func(r *http.Request) (*http.Response, error) {
				data := `{"data":[{"id":"other:free","pricing":{"prompt":"0","completion":"0"}},{"id":"chosen:free","pricing":{"prompt":"0","completion":"0"}}]}`
				if r.Method == "POST" {
					body, _ := io.ReadAll(r.Body)
					if !strings.Contains(string(body), `"model":"chosen:free"`) || !strings.Contains(string(body), q.Text) {
						t.Errorf("wrong request %s", body)
					}
					data = `{"choices":[{"message":{"content":"Fix viewport resizing"},"finish_reason":"stop"}]}`
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
			})}
			var target *session.Session
			p := &process{Session: session.Session{ID: "a", Title: "Nova", AgentID: "kilo-acp", Status: "running", PID: 123, CWD: dir, Executable: "/bin/cat"}, in: make(chan string, 16)}
			if kind == "room" {
				if err := h.newRoom(c, session.Request{}); err != nil {
					t.Fatal(err)
				}
				r := h.rooms[0]
				p.room, p.rpc = r, &conversation{thread: "test"}
				r.members = []*process{p}
				target = &r.Session
			} else {
				p.terminal = newTerminal(80, 24, 10)
				defer func() { _ = p.vt.Close() }()
				p.Untitled, p.AgentID, p.promptTicket = true, "freebuff", "once"
				h.sessions = []*process{p}
				c.active = p.ID
				q.Op, q.Token = "prompt", "once"
				target = &p.Session
			}
			q.ID = c.active
			h.mu.Lock()
			err := h.handle(c, q)
			if kind == "terminal" && h.handle(c, q) == nil {
				t.Error("duplicate accepted")
			}
			h.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			for range 200 {
				h.mu.Lock()
				ready := h.naming == 0
				h.mu.Unlock()
				if ready {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			h.mu.Lock()
			defer h.mu.Unlock()
			if target.Naming || session.Short(target.Title) != "fix-viewport-resizing" || len(p.in) != 1 {
				t.Fatal(target.Title, target.NameNote)
			}
			again := newHub(10, dir)
			defer again.close()
			if kind == "room" {
				if len(again.rooms) != 1 || again.rooms[0].Untitled || again.rooms[0].Title != target.Title {
					t.Fatal("room lost")
				}
			} else if len(again.sessions) != 1 || again.sessions[0].Title != target.Title {
				t.Fatal("session lost")
			}
		})
	}
}
