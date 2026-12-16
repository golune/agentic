package utility

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const candidates = `{"data":[
 {"id":"fast:free","pricing":{"prompt":"0.00001","completion":"0"}},
 {"id":"unknown:free"},
 {"id":"full:free","pricing":{"prompt":"0","completion":"0"}},
 {"id":"flash:free","pricing":{"prompt":"0","completion":"0","request":"0"}},
 {"id":"hidden:free","pricing":{"prompt":"0","completion":"0","request":"0.01"}}
]}`

func fixture(t *testing.T, handler http.HandlerFunc) Service {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return Service{Sources: func() []Provider {
		return []Provider{{ID: "fake", Name: "fixture", endpoint: srv.URL, key: "test", FreeCatalog: true}}
	}}
}
func TestFreeSelectionAndPrivacy(t *testing.T) {
	s := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			_, _ = io.WriteString(w, candidates)
			return
		}
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/chat/completions" || !strings.Contains(string(b), `"model":"flash:free"`) || strings.Contains(string(b), "/private") || strings.Contains(string(b), `"tools"`) || !strings.Contains(string(b), "test-repo") {
			t.Errorf("unexpected payload %s", b)
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"Fix resizing in chat"},"finish_reason":"stop"}]}`)
	})
	c := Defaults()
	out, err := s.Run(t.Context(), c, Enhance, "fix chat", "/private/test-repo")
	if out != "Fix resizing in chat" || err != nil {
		t.Fatal(out, err)
	}
	c.Auto = false
	c.Provider = "fake"
	for _, id := range []string{"fast:free", "hidden:free", "unknown:free", "missing"} {
		c.Model = id
		if _, _, err = s.resolve(t.Context(), c); err == nil {
			t.Fatal("paid or unknown admitted", id)
		}
	}
	c.Model = "fast:free"
	c.AllowPaid = true
	if _, id, err := s.resolve(t.Context(), c); err != nil || id != c.Model {
		t.Fatal(err, id)
	}
}
func TestFailures(t *testing.T) {
	for _, code := range []int{401, 402, 403, 429, 500} {
		s := fixture(t, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "private", code) })
		_, err := s.Run(t.Context(), Defaults(), Enhance, "hello", "")
		var e *Error
		if !errors.As(err, &e) || e.Status != code || strings.Contains(err.Error(), "private") {
			t.Fatal(err)
		}
	}
	for _, text := range []string{`{"content":"/quit"}`, `{"content":"bad\u001b[31m"}`, `{"content":"ok","tool_calls":[{}]}`, `{"content":""}`, `{"content":"@other task"}`} {
		s := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/models" {
				_, _ = fmt.Fprint(w, candidates)
				return
			}
			_, _ = fmt.Fprintf(w, `{"choices":[{"message":%s,"finish_reason":"stop"}]}`, text)
		})
		if _, err := s.Run(t.Context(), Defaults(), Enhance, "fix", ""); err == nil {
			t.Fatal(text)
		}
	}
}
func TestCancel(t *testing.T) {
	started := make(chan struct{})
	s := fixture(t, func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done() })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { <-started; cancel() }()
	if _, err := s.Run(ctx, Defaults(), Enhance, "abc", ""); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(t.Context(), 0*time.Second)
	defer stop()
	if _, err := s.Run(ctx, Defaults(), Enhance, "abc", ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestCatalogExcludesOtherEndpoints(t *testing.T) {
	list := models([]catalogEntry{{ID: "gpt-image-1"}, {ID: "gpt-4o-mini"}, {ID: "gpt-realtime"}, {ID: "omni-moderation-latest"}}, "openai")
	if len(list) != 1 || list[0].ID != "gpt-4o-mini" || list[0].Free {
		t.Fatal(list)
	}
}

func TestIdeasOnlyUseSuppliedContext(t *testing.T) {
	s := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			_, _ = io.WriteString(w, candidates)
			return
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), "Suggest three") || !strings.Contains(string(b), "Explore better search") || strings.Contains(string(b), "/home/") {
			t.Errorf("unexpected context %s", b)
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"Add local filters"},"finish_reason":"stop"}]}`)
	})
	out, err := s.Run(t.Context(), Defaults(), Ideas, "Explore better search", "")
	if err != nil || out != "Add local filters" {
		t.Fatal(out, err)
	}
}
