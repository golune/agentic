package supervisor

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/utility"
)

type utilityTransport func(*http.Request) (*http.Response, error)

func (f utilityTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSessionTitle(t *testing.T) {
	for _, scenario := range []string{"success", "failure", "manual", "renamed", "disabled", "sensitive"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("KILO_API_KEY", "fixture")
			h := newHub(10, filepath.Join(t.TempDir(), "recent.json"))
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
			again := newHub(10, h.recent)
			if len(again.sessions) != 1 || again.sessions[0].Title != want || again.sessions[0].Untitled {
				t.Fatal("persistence", again.sessions)
			}
		})
	}
}
