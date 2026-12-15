package adapters

import (
	"slices"
	"testing"
)

func TestResumeTemplateValidationAndExpansion(t *testing.T) {
	tpl := ResumeTemplate{
		Executable: "/usr/bin/custom",
		Invocation: []string{"--model", ModelPlaceholder},
		AgentID:    "custom",
		Args:       []string{"--resume", SessionPlaceholder, "--model", ModelPlaceholder},
		Pattern:    `(?i)resume\s+([A-Za-z0-9._:-]{4,})`,
	}
	if !tpl.Validate() {
		t.Fatal("valid template rejected")
	}
	args, ok := ExpandTemplate(tpl, "sess-1234", "org/model")
	if !ok || !slices.Equal(args, []string{"--resume", "sess-1234", "--model", "org/model"}) {
		t.Fatalf("unexpected expansion: %v %v", ok, args)
	}
	if _, ok := ExpandTemplate(tpl, "bad;id", "org/model"); ok {
		t.Fatal("unsafe session ID accepted")
	}
	if _, ok := ExpandTemplate(tpl, "sess-1234", ""); ok {
		t.Fatal("missing required model accepted")
	}
	if got, ok := ExtractWithPattern(tpl.Pattern, "old resume old-1111\nnew resume new-2222\n"); !ok || got != "new-2222" {
		t.Fatalf("pattern extraction = %q %v", got, ok)
	}
	if _, ok := ExtractWithPattern(tpl.Pattern, "resume bad;id\n"); ok {
		t.Fatal("unsafe captured ID accepted")
	}

	bad := []ResumeTemplate{
		{Executable: "relative", Args: []string{SessionPlaceholder}, Pattern: "(session-[0-9]+)"},
		{Executable: "/bin/a", Args: []string{"--resume"}, Pattern: "(session-[0-9]+)"},
		{Executable: "/bin/a", Args: []string{"--resume", SessionPlaceholder, SessionPlaceholder}, Pattern: "(session-[0-9]+)"},
		{Executable: "/bin/a", Args: []string{"--resume", SessionPlaceholder, ";rm"}, Pattern: "(session-[0-9]+)"},
		{Executable: "/bin/a", Args: []string{"--resume", SessionPlaceholder}, Pattern: "no-group"},
		{Executable: "/bin/a", Args: []string{SessionPlaceholder}, Pattern: "(a)(b)"},
		{Executable: "/bin/a", Invocation: []string{SessionPlaceholder}, Args: []string{SessionPlaceholder}, Pattern: "(a)"},
	}
	for _, tpl := range bad {
		if tpl.Validate() {
			t.Fatalf("unsafe template accepted: %+v", tpl)
		}
	}
}

func TestInvocationNormalizesModel(t *testing.T) {
	a := Invocation("codex", "org/model")
	b := Invocation("codex", "other/model")
	if !slices.Equal(a, []string{"--model", ModelPlaceholder}) || !slices.Equal(a, b) {
		t.Fatalf("invocation not normalized: %v %v", a, b)
	}
	if got := Invocation("codex", ""); len(got) != 0 {
		t.Fatalf("empty model invocation = %v", got)
	}
}
