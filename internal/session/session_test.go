package session

import (
	"testing"
)

func TestCreateGetList(t *testing.T) {
	s := NewService(100, nil)

	sess := s.Create("s1", "one", "a1", "Agent One", "cli", ".", "")
	if sess.ID == "" {
		t.Fatal("expected non-empty session id")
	}
	if sess.Status != StatusStarting {
		t.Fatalf("expected starting status, got %s", sess.Status)
	}

	got, err := s.Get(sess.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Title != "one" {
		t.Fatalf("expected title 'one', got %q", got.Title)
	}

	list := s.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 session, got %d", len(list))
	}
}

func TestSetStatusAndOutput(t *testing.T) {
	s := NewService(100, nil)
	sess := s.Create("s1", "one", "a1", "Agent One", "cli", ".", "")

	if err := s.SetStatus(sess.ID, StatusRunning); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, _ := s.Get(sess.ID)
	if got.Status != StatusRunning {
		t.Fatalf("expected running, got %s", got.Status)
	}

	s.AppendOutput(sess.ID, "stdout", "hello world")
	got, _ = s.Get(sess.ID)
	if len(got.Output) != 1 || got.Output[0].Text != "hello world" {
		t.Fatalf("expected output line, got %+v", got.Output)
	}
}

func TestBoundedOutputBuffer(t *testing.T) {
	s := NewService(3, nil)
	sess := s.Create("s1", "one", "a1", "Agent One", "cli", ".", "")

	for i := 0; i < 5; i++ {
		s.AppendOutput(sess.ID, "stdout", string(rune('a'+i)))
	}
	got, _ := s.Get(sess.ID)
	if len(got.Output) != 3 {
		t.Fatalf("expected buffer bound to 3, got %d", len(got.Output))
	}
	if got.Output[0].Text != "c" || got.Output[2].Text != "e" {
		t.Fatalf("unexpected buffer contents: %+v", got.Output)
	}
}

func TestNotFound(t *testing.T) {
	s := NewService(100, nil)
	_, err := s.Get("nope")
	if err == nil {
		t.Fatal("expected error for missing session")
	}
	if err := s.SetStatus("nope", StatusRunning); err == nil {
		t.Fatal("expected error for missing session")
	}
	if err := s.Delete("nope"); err == nil {
		t.Fatal("expected error for missing session")
	}
}

func TestDelete(t *testing.T) {
	s := NewService(100, nil)
	sess := s.Create("s1", "one", "a1", "Agent One", "cli", ".", "")
	if err := s.Delete(sess.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := s.Get(sess.ID); err == nil {
		t.Fatal("expected session to be deleted")
	}
	if len(s.List()) != 0 {
		t.Fatal("expected no sessions after delete")
	}
}

func TestResourcesAndPermissions(t *testing.T) {
	s := NewService(100, nil)
	sess := s.Create("s1", "one", "a1", "Agent One", "cli", ".", "")

	s.SetResources(sess.ID, 12.5, 1024)
	s.SetPermissionsPending(sess.ID, true)
	got, _ := s.Get(sess.ID)
	if got.Resources.CPUPerc != 12.5 || got.Resources.MemKB != 1024 {
		t.Fatalf("unexpected resources: %+v", got.Resources)
	}
	if !got.PermissionsPending {
		t.Fatal("expected permissions pending")
	}
	s.SetPermissionsPending(sess.ID, false)
	got, _ = s.Get(sess.ID)
	if got.PermissionsPending {
		t.Fatal("expected permissions cleared")
	}
}
