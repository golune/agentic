package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/golune/agentic/internal/session"
)

func migrated(db interface {
	QueryRow(string, ...any) *sql.Row
}, key string) bool {
	var value string
	return db.QueryRow(`SELECT value FROM meta WHERE key = ?`, key).Scan(&value) == nil && value == "1"
}

// ImportLegacySessions imports the old recent.json once. Existing rows and the
// source file are preserved. A missing or unreadable source is left for retry.
func (s *Store) ImportLegacySessions(path string) error {
	if path == "" || migrated(s.Sessions, "legacy_sessions") {
		return nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var legacy []session.Session
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	tx, err := s.Sessions.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for i, v := range legacy {
		if v.ID == "" {
			continue
		}
		record := SessionRecord{
			ID: v.ID, UUID: v.UUID, Title: v.Title, AgentID: v.AgentID, AgentName: v.AgentName,
			Executable: v.Executable, CWD: v.CWD, Model: v.Model, Untitled: v.Untitled,
		}
		_, err := tx.Exec(`INSERT INTO sessions
			(id, uuid, title, agent_id, agent_name, executable, cwd, model, untitled, agent_session, pty_session, position, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', ?, strftime('%s','now'))
			ON CONFLICT(id) DO NOTHING`,
			record.ID, record.UUID, record.Title, record.AgentID, record.AgentName, record.Executable, record.CWD, record.Model, record.Untitled, i)
		if err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO meta (key, value) VALUES ('legacy_sessions', '1')
		ON CONFLICT(key) DO UPDATE SET value='1'`); err != nil {
		return err
	}
	return tx.Commit()
}

// ImportLegacyRooms imports the old rooms.json once without touching existing
// room rows or rooms.json itself.
func (s *Store) ImportLegacyRooms(path string) error {
	if path == "" || migrated(s.Rooms, "legacy_rooms") {
		return nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	tx, err := s.Rooms.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, raw := range entries {
		var meta struct {
			ID, UUID, Title string
		}
		if json.Unmarshal(raw, &meta) != nil || meta.ID == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO rooms (id, uuid, title, recipe, updated_at)
			VALUES (?, ?, ?, ?, strftime('%s','now'))
			ON CONFLICT(id) DO NOTHING`, meta.ID, meta.UUID, meta.Title, []byte(raw)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO meta (key, value) VALUES ('legacy_rooms', '1')
		ON CONFLICT(key) DO UPDATE SET value='1'`); err != nil {
		return err
	}
	return tx.Commit()
}

// MigrateLegacy checks the current state directory and the old hardcoded run
// directory for recent.json and rooms.json.
func MigrateLegacy(s *Store, stateDir, legacyRunDir string) error {
	dirs := []string{}
	if stateDir != "" {
		dirs = append(dirs, filepath.Join(stateDir, "run"))
	}
	if legacyRunDir != "" {
		dirs = append(dirs, legacyRunDir)
	}
	seen := map[string]bool{}
	for _, dir := range dirs {
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		if err := s.ImportLegacySessions(filepath.Join(dir, "recent.json")); err != nil {
			return err
		}
		if err := s.ImportLegacyRooms(filepath.Join(dir, "rooms.json")); err != nil {
			return err
		}
	}
	return nil
}
