package utility

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestExtractSessionStrictJSON(t *testing.T) {
	valid := `{"session_id":"valid-session-123"}`
	for _, tc := range []struct {
		content, want string
		ok            bool
	}{
		{valid, "valid-session-123", true},
		{`{"session_id":"bad;rm -rf /"}`, "", false},
		{`{"session_id":"-starts-with-dash"}`, "", false},
		{`{"session_id":""}`, "", false},
		{`{"session_id":"valid-1234","extra":"x"}`, "", false},
		{"```json\n" + valid + "\n```", "", false},
		{`{"session_id":` + `"valid-1234"}` + ` trailing`, "", false},
	} {
		s := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/models") {
				_, _ = io.WriteString(w, candidates)
				return
			}
			b, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(b), "terminal_output") || strings.Contains(string(b), `"tools"`) {
				t.Errorf("unexpected payload %s", b)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{
					"message":       map[string]string{"content": tc.content},
					"finish_reason": "stop",
				}},
			})
		})
		got, err := s.ExtractSession(t.Context(), Defaults(), "Session ID: fake\n", "/tmp/project")
		if tc.ok && (err != nil || got != tc.want) {
			t.Fatalf("%s: got %q err %v", tc.content, got, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("%s: accepted unsafe response %q", tc.content, got)
		}
	}
}

func TestExtractSessionPlanFieldsValidated(t *testing.T) {
	valid := `{"session_id":"valid-session-123","resume_args":["--resume","{session}"],"extract_pattern":"session-([a-z0-9-]+)"}`
	for _, tc := range []struct {
		content string
		ok      bool
		args    int
		pattern string
	}{
		{valid, true, 2, "session-([a-z0-9-]+)"},
		{`{"session_id":"valid-session-123"}`, true, 0, ""},
		{`{"session_id":"valid-session-123","resume_args":["--resume","{session};rm"]}`, false, 0, ""},
		{`{"session_id":"valid-session-123","resume_args":["--resume"]}`, false, 0, ""},
		{`{"session_id":"valid-session-123","extract_pattern":"(a)(b)"}`, false, 0, ""},
	} {
		s := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/models") {
				_, _ = io.WriteString(w, candidates)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{
					"message":       map[string]string{"content": tc.content},
					"finish_reason": "stop",
				}},
			})
		})
		plan, err := s.ExtractSessionPlan(t.Context(), Defaults(), "Session ID: valid-session-123\n", "/tmp/project")
		if tc.ok {
			if err != nil || plan.SessionID != "valid-session-123" || len(plan.ResumeArgs) != tc.args || plan.ExtractPattern != tc.pattern {
				t.Fatalf("%s: plan=%+v err=%v", tc.content, plan, err)
			}
		} else if err == nil {
			t.Fatalf("%s: accepted unsafe plan %+v", tc.content, plan)
		}
	}
}

func TestExtractSessionRejectsOversizedOrEmptyOutput(t *testing.T) {
	var s Service
	if _, err := s.ExtractSession(t.Context(), Defaults(), "", ""); err == nil {
		t.Fatal("empty output accepted")
	}
	if _, err := s.ExtractSession(t.Context(), Defaults(), strings.Repeat("x", 64*1024+1), ""); err == nil {
		t.Fatal("oversized output accepted")
	}
	_ = fmt.Sprint
}
