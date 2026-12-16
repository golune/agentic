package store

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/golune/agentic/internal/session"
)

func TestOpenPRAGMAsAndPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v %v", fi, err)
	}
	for _, name := range []string{sessionsFile, roomsFile, historyFile} {
		path := filepath.Join(dir, name)
		fi, err := os.Stat(path)
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode %v %v", name, fi, err)
		}
		for _, suffix := range []string{"-wal", "-shm"} {
			if fi, err := os.Stat(path + suffix); err == nil && fi.Mode().Perm() != 0o600 {
				t.Fatalf("%s%s mode %v", name, suffix, fi.Mode().Perm())
			}
		}
	}
	// Force a newly opened pooled connection and verify every connection setting.
	ctx := context.Background()
	conns := make([]interface{ Close() error }, 0, 2)
	for range 2 {
		c, err := st.Sessions.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, c)
		for _, check := range []struct {
			query string
			want  string
		}{
			{"PRAGMA journal_mode", "wal"},
			{"PRAGMA synchronous", "1"},
			{"PRAGMA busy_timeout", "5000"},
			{"PRAGMA foreign_keys", "1"},
			{"PRAGMA wal_autocheckpoint", "1000"},
		} {
			var value any
			if err := c.QueryRowContext(ctx, check.query).Scan(&value); err != nil {
				t.Fatal(err)
			}
			got := stringsLower(value)
			if got != check.want {
				t.Fatalf("%s: want %s got %s", check.query, check.want, got)
			}
		}
	}
	for _, c := range conns {
		_ = c.Close()
	}
}

func stringsLower(v any) string {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case string:
		return x
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func TestHistoryRoundTripAndCascade(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	msgs := []session.Message{{ID: 7, Role: "You", Text: "hi"}, {ID: 8, Role: "Assistant", Text: "hello"}}
	if err := st.SaveHistory("session", "s1", msgs); err != nil {
		t.Fatal(err)
	}
	got, err := st.LoadHistory("session", "s1")
	if err != nil || len(got) != 2 || got[1].Text != "hello" {
		t.Fatalf("%v %+v", err, got)
	}
	if err := st.DeleteHistory("session", "s1"); err != nil {
		t.Fatal(err)
	}
	got, err = st.LoadHistory("session", "s1")
	if err != nil || len(got) != 0 {
		t.Fatalf("cascade: %v %+v", err, got)
	}
}

func TestLegacyMigrationIdempotentAndNonDestructive(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	legacy := filepath.Join(t.TempDir(), "run")
	if err := os.MkdirAll(legacy, 0o700); err != nil {
		t.Fatal(err)
	}
	recent, _ := json.Marshal([]session.Session{{ID: "s1", UUID: "uuid-1", Title: "agentic-old-pty-uuid-1", AgentID: "codex", AgentName: "Codex", Executable: "/bin/codex", CWD: "/tmp", Model: "m", Untitled: true}})
	rooms := []byte(`[{"ID":"r1","UUID":"ruuid","Title":"agentic-lab-room-ruuid","CWD":"/tmp","Policy":{"mode":"manual"},"Archived":false,"Members":[{"Title":"A","AgentID":"kilo-acp","AgentName":"Kilo","Executable":"/bin/kilo","CWD":"/tmp","Profile":{"Role":"review"}}]}]`)
	recentPath, roomsPath := filepath.Join(legacy, "recent.json"), filepath.Join(legacy, "rooms.json")
	if err := os.WriteFile(recentPath, recent, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(roomsPath, rooms, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := MigrateLegacy(st, dir, legacy); err != nil {
		t.Fatal(err)
	}
	if err := MigrateLegacy(st, dir, legacy); err != nil {
		t.Fatal(err)
	}
	sessions, err := st.LoadSessions(20)
	if err != nil || len(sessions) != 1 || sessions[0].UUID != "uuid-1" || sessions[0].Title != "agentic-old-pty-uuid-1" {
		t.Fatalf("%v %+v", err, sessions)
	}
	// Existing changes must not be overwritten by another import attempt.
	if err := st.SaveSessions([]SessionRecord{{ID: "s1", UUID: "uuid-1", Title: "renamed"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Sessions.Exec(`DELETE FROM meta WHERE key='legacy_sessions'`); err != nil {
		t.Fatal(err)
	}
	if err := MigrateLegacy(st, dir, legacy); err != nil {
		t.Fatal(err)
	}
	sessions, _ = st.LoadSessions(20)
	if len(sessions) != 1 || sessions[0].Title != "renamed" {
		t.Fatalf("overwrote existing row: %+v", sessions)
	}
	loadedRooms, err := st.LoadRooms()
	if err != nil || len(loadedRooms) != 1 || loadedRooms[0].UUID != "ruuid" {
		t.Fatalf("%v %+v", err, loadedRooms)
	}
	var recipe struct {
		UUID    string
		Members []struct {
			Title   string
			Profile struct{ Role string }
		}
	}
	if err := json.Unmarshal(loadedRooms[0].Recipe, &recipe); err != nil || recipe.UUID != "ruuid" || len(recipe.Members) != 1 || recipe.Members[0].Profile.Role != "review" {
		t.Fatalf("%v %+v", err, recipe)
	}
	if _, err := os.Stat(recentPath); err != nil {
		t.Fatal("legacy recent.json removed")
	}
	if _, err := os.Stat(roomsPath); err != nil {
		t.Fatal("legacy rooms.json removed")
	}
	st.Close()
}
