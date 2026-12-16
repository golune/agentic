package store

import (
	"encoding/json"
	"github.com/golune/agentic/internal/session"
)

func (s *Store) PutWorkspace(id string, v session.Workspace) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.Sessions.Exec("INSERT OR REPLACE INTO workspace(id,data) VALUES(?,?)", id, data)
	return err
}
func (s *Store) Workspaces() (map[string]session.Workspace, error) {
	rows, err := s.Sessions.Query("SELECT id,data FROM workspace")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	res := map[string]session.Workspace{}
	for rows.Next() {
		var id string
		var data []byte
		var v session.Workspace
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, err
		}
		res[id] = v
	}
	return res, rows.Err()
}
func (s *Store) RecordDecision(v session.Decision) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.Sessions.Exec("INSERT INTO decisions(data) VALUES(?)", data)
	if err == nil {
		_, err = s.Sessions.Exec("DELETE FROM decisions WHERE rowid <= (SELECT max(rowid)-256 FROM decisions)")
	}
	return err
}
func (s *Store) Decisions() ([]session.Decision, error) {
	rows, err := s.Sessions.Query("SELECT data FROM decisions ORDER BY rowid DESC LIMIT 256")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var res []session.Decision
	for rows.Next() {
		var data []byte
		var v session.Decision
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, rows.Err()
}
