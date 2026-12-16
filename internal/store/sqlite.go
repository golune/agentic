// Package store persists Agentic state in independent SQLite databases.
package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/xdg"
	"modernc.org/sqlite"
)

const (
	sessionsFile = "sessions.db"
	roomsFile    = "rooms.db"
	historyFile  = "history.db"
)

// Store groups the domain-specific SQLite databases.
type Store struct {
	Sessions *sql.DB
	Rooms    *sql.DB
	History  *sql.DB
}

// Open creates or opens the sessions, rooms and history databases.
func Open(dir string) (*Store, error) {
	if err := xdg.Ensure(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{}
	var err error
	if s.Sessions, err = openDB(filepath.Join(dir, sessionsFile)); err != nil {
		return nil, err
	}
	if s.Rooms, err = openDB(filepath.Join(dir, roomsFile)); err != nil {
		s.Close()
		return nil, err
	}
	if s.History, err = openDB(filepath.Join(dir, historyFile)); err != nil {
		s.Close()
		return nil, err
	}
	if err = s.init(); err != nil {
		s.Close()
		return nil, err
	}
	for _, name := range []string{sessionsFile, roomsFile, historyFile} {
		if err := secureDatabaseFiles(filepath.Join(dir, name)); err != nil {
			s.Close()
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) Close() {
	for _, db := range []*sql.DB{s.Sessions, s.Rooms, s.History} {
		if db != nil {
			_ = db.Close()
		}
	}
}

type connector struct {
	driver *sqlite.Driver
	dsn    string
	path   string
}

func (c connector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.driver.Open(c.dsn)
	if err != nil {
		return nil, err
	}
	if err := secureDatabaseFiles(c.path); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func (c connector) Driver() driver.Driver { return c.driver }

// configureConnection applies and verifies connection-specific settings on
// every pooled connection, including connections opened later under load.
func configureConnection(conn sqlite.ExecQuerierContext, _ string) error {
	ctx := context.Background()
	settings := []struct {
		name, set, get, want string
	}{
		{"busy_timeout", "PRAGMA busy_timeout = 5000", "PRAGMA busy_timeout", "5000"},
		{"journal_mode", "PRAGMA journal_mode = WAL", "PRAGMA journal_mode", "wal"},
		{"synchronous", "PRAGMA synchronous = NORMAL", "PRAGMA synchronous", "1"},
		{"foreign_keys", "PRAGMA foreign_keys = ON", "PRAGMA foreign_keys", "1"},
		{"wal_autocheckpoint", "PRAGMA wal_autocheckpoint = 1000", "PRAGMA wal_autocheckpoint", "1000"},
	}
	for _, setting := range settings {
		if _, err := conn.ExecContext(ctx, setting.set, nil); err != nil {
			return fmt.Errorf("sqlite %s: %w", setting.name, err)
		}
		rows, err := conn.QueryContext(ctx, setting.get, nil)
		if err != nil {
			return fmt.Errorf("sqlite verify %s: %w", setting.name, err)
		}
		dest := make([]driver.Value, 1)
		if err = rows.Next(dest); err == nil {
			err = rows.Close()
		} else {
			_ = rows.Close()
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = errors.New("empty result")
			}
			return fmt.Errorf("sqlite verify %s: %w", setting.name, err)
		}
		got := strings.ToLower(strings.TrimSpace(fmt.Sprint(dest[0])))
		if got != setting.want {
			return fmt.Errorf("sqlite %s: want %s, got %s", setting.name, setting.want, got)
		}
	}
	return nil
}

func openDB(path string) (*sql.DB, error) {
	if err := xdg.Ensure(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err != nil {
		return nil, err
	} else {
		if err = file.Chmod(0o600); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err = file.Close(); err != nil {
			return nil, err
		}
	}
	drv := &sqlite.Driver{}
	drv.RegisterConnectionHook(configureConnection)
	db := sql.OpenDB(connector{driver: drv, dsn: path, path: path})
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := secureDatabaseFiles(path); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// secureDatabaseFiles restricts the database and its SQLite sidecars.
func secureDatabaseFiles(path string) error {
	for _, name := range []string{path, path + "-wal", path + "-shm", path + "-journal"} {
		if err := xdg.SecureFile(name); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) init() error {
	schema := []struct {
		db     *sql.DB
		tables []string
	}{
		{s.Sessions, []string{
			`CREATE TABLE IF NOT EXISTS workspace(id TEXT PRIMARY KEY,data BLOB NOT NULL)`,
			`CREATE TABLE IF NOT EXISTS decisions(data BLOB NOT NULL)`,
			`CREATE TABLE IF NOT EXISTS meta (
				key TEXT PRIMARY KEY,
				value TEXT NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS sessions (
				id TEXT PRIMARY KEY,
				uuid TEXT NOT NULL DEFAULT '',
				title TEXT NOT NULL DEFAULT '',
				agent_id TEXT NOT NULL DEFAULT '',
				agent_name TEXT NOT NULL DEFAULT '',
				executable TEXT NOT NULL DEFAULT '',
				cwd TEXT NOT NULL DEFAULT '',
				model TEXT NOT NULL DEFAULT '',
				untitled INTEGER NOT NULL DEFAULT 0,
				agent_session TEXT NOT NULL DEFAULT '',
				pty_session TEXT NOT NULL DEFAULT '',
				position INTEGER NOT NULL DEFAULT 0,
				updated_at INTEGER NOT NULL DEFAULT 0
			)`,
		}},
		{s.Rooms, []string{
			`CREATE TABLE IF NOT EXISTS meta (
				key TEXT PRIMARY KEY,
				value TEXT NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS rooms (
				id TEXT PRIMARY KEY,
				uuid TEXT NOT NULL DEFAULT '',
				title TEXT NOT NULL DEFAULT '',
				recipe BLOB NOT NULL,
				updated_at INTEGER NOT NULL DEFAULT 0
			)`,
		}},
		{s.History, []string{
			`CREATE TABLE IF NOT EXISTS histories (
				kind TEXT NOT NULL,
				id TEXT NOT NULL,
				updated_at INTEGER NOT NULL DEFAULT 0,
				PRIMARY KEY (kind, id)
			)`,
			`CREATE TABLE IF NOT EXISTS messages (
				kind TEXT NOT NULL,
				id TEXT NOT NULL,
				seq INTEGER NOT NULL,
				message BLOB NOT NULL,
				PRIMARY KEY (kind, id, seq),
				FOREIGN KEY (kind, id) REFERENCES histories(kind, id) ON DELETE CASCADE
			)`,
		}},
	}
	for _, entry := range schema {
		for _, stmt := range entry.tables {
			if _, err := entry.db.Exec(stmt); err != nil {
				return err
			}
		}
	}
	return nil
}

// SessionRecord is the persisted launch state for one Agentic session.
type SessionRecord struct {
	ID, UUID, Title, AgentID, AgentName, Executable, CWD, Model string
	Untitled                                                    bool
	AgentSession, PTYSession                                    string
}

// LoadSessions returns up to limit sessions, newest first.
func (s *Store) LoadSessions(limit int) ([]SessionRecord, error) {
	if limit < 1 {
		limit = 20
	}
	rows, err := s.Sessions.Query(`SELECT id, uuid, title, agent_id, agent_name, executable, cwd, model, untitled, agent_session, pty_session
		FROM sessions ORDER BY position ASC, rowid ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []SessionRecord
	for rows.Next() {
		var r SessionRecord
		if err := rows.Scan(&r.ID, &r.UUID, &r.Title, &r.AgentID, &r.AgentName, &r.Executable, &r.CWD, &r.Model, &r.Untitled, &r.AgentSession, &r.PTYSession); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveSessions updates session records without deleting older persisted rows.
func (s *Store) SaveSessions(records []SessionRecord) error {
	tx, err := s.Sessions.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for i, r := range records {
		_, err := tx.Exec(`INSERT INTO sessions
			(id, uuid, title, agent_id, agent_name, executable, cwd, model, untitled, agent_session, pty_session, position, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, strftime('%s','now'))
			ON CONFLICT(id) DO UPDATE SET
				uuid = CASE WHEN sessions.uuid <> '' THEN sessions.uuid ELSE excluded.uuid END,
				title = excluded.title,
				agent_id = excluded.agent_id,
				agent_name = excluded.agent_name,
				executable = excluded.executable,
				cwd = excluded.cwd,
				model = excluded.model,
				untitled = excluded.untitled,
				agent_session = excluded.agent_session,
				pty_session = excluded.pty_session,
				position = excluded.position,
				updated_at = excluded.updated_at`,
			r.ID, r.UUID, r.Title, r.AgentID, r.AgentName, r.Executable, r.CWD, r.Model, r.Untitled, r.AgentSession, r.PTYSession, i)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RoomRecord stores one room recipe as JSON bytes.
type RoomRecord struct {
	ID, UUID, Title string
	Recipe          []byte
}

// LoadRooms returns persisted room recipes in insertion order.
func (s *Store) LoadRooms() ([]RoomRecord, error) {
	rows, err := s.Rooms.Query(`SELECT id, uuid, title, recipe FROM rooms ORDER BY rowid ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []RoomRecord
	for rows.Next() {
		var r RoomRecord
		if err := rows.Scan(&r.ID, &r.UUID, &r.Title, &r.Recipe); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveRooms replaces the persisted room set.
func (s *Store) SaveRooms(records []RoomRecord) error {
	tx, err := s.Rooms.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	keep := make([]any, 0, len(records))
	for _, r := range records {
		_, err := tx.Exec(`INSERT INTO rooms (id, uuid, title, recipe, updated_at)
			VALUES (?, ?, ?, ?, strftime('%s','now'))
			ON CONFLICT(id) DO UPDATE SET uuid=CASE WHEN rooms.uuid <> '' THEN rooms.uuid ELSE excluded.uuid END, title=excluded.title, recipe=excluded.recipe, updated_at=excluded.updated_at`,
			r.ID, r.UUID, r.Title, r.Recipe)
		if err != nil {
			return err
		}
		keep = append(keep, r.ID)
	}
	if len(keep) == 0 {
		if _, err := tx.Exec(`DELETE FROM rooms`); err != nil {
			return err
		}
	} else {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(keep)), ",")
		if _, err := tx.Exec(`DELETE FROM rooms WHERE id NOT IN (`+placeholders+`)`, keep...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LoadHistory returns one persisted transcript and rebuilds its order.
func (s *Store) LoadHistory(kind, id string) ([]session.Message, error) {
	rows, err := s.History.Query(`SELECT message FROM messages WHERE kind = ? AND id = ? ORDER BY seq ASC`, kind, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []session.Message
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var m session.Message
		if err := jsonUnmarshal(data, &m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SaveHistory replaces one persisted transcript atomically.
func (s *Store) SaveHistory(kind, id string, messages []session.Message) error {
	tx, err := s.History.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`INSERT INTO histories (kind, id, updated_at) VALUES (?, ?, strftime('%s','now'))
		ON CONFLICT(kind, id) DO UPDATE SET updated_at=excluded.updated_at`, kind, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM messages WHERE kind = ? AND id = ?`, kind, id); err != nil {
		return err
	}
	for i, m := range messages {
		data, err := jsonMarshal(m)
		if err == nil && session.Credential.Match(data) {
			data, err = jsonMarshal(session.Message{ID: m.ID, CreatedMs: m.CreatedMs, Role: "System", Text: "Sensitive message omitted from local history"})
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO messages (kind, id, seq, message) VALUES (?, ?, ?, ?)`, kind, id, i, data); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteHistory removes one transcript and its message rows.
func (s *Store) DeleteHistory(kind, id string) error {
	_, err := s.History.Exec(`DELETE FROM histories WHERE kind = ? AND id = ?`, kind, id)
	return err
}

// DeleteSession removes the transcript first. The separate metadata database
// retains the session for a retry if either operation fails.
func (s *Store) DeleteSession(id string) error {
	if err := s.DeleteHistory("session", id); err != nil {
		return err
	}
	if _, err := s.Sessions.Exec("DELETE FROM workspace WHERE id=?", id); err != nil {
		return err
	}
	_, err := s.Sessions.Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}
