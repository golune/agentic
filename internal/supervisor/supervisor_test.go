package supervisor

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
)

func TestLaunchAndStop(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep not available")
	}
	svc := session.NewService(100, nil)
	sup := NewSupervisor(svc, t.TempDir(), nil)
	sess := svc.Create("s1", "one", "sleep", "Sleep", sleep, ".", "")

	agent := discovery.Agent{ID: "sleep", Name: "Sleep", Executable: sleep}
	if err := sup.Launch(context.Background(), sess, agent, []string{"0.2"}); err != nil {
		t.Fatalf("unexpected launch error: %v", err)
	}
	if !sup.Running(sess.ID) {
		t.Fatal("expected session to be running")
	}
	got, _ := svc.Get(sess.ID)
	if got.Status != session.StatusRunning {
		t.Fatalf("expected running status, got %s", got.Status)
	}

	if err := sup.Stop(sess.ID); err != nil {
		t.Fatalf("unexpected stop error: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !sup.Running(sess.ID) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if sup.Running(sess.ID) {
		t.Fatal("expected session to have stopped")
	}
}
