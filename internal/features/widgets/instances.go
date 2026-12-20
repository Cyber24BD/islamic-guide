package widgets

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

const instanceColumns = `id, kind, options_json, size, theme, position_json, enabled, created_at, updated_at, last_refresh_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanInstance(row rowScanner) (Instance, error) {
	var inst Instance
	var optsJSON, posJSON string
	var enabled int
	if err := row.Scan(&inst.ID, &inst.Kind, &optsJSON, &inst.Size, &inst.Theme, &posJSON, &enabled, &inst.CreatedAt, &inst.UpdatedAt, &inst.LastRefreshAt); err != nil {
		return Instance{}, err
	}
	inst.Enabled = enabled == 1
	inst.Options = map[string]any{}
	if optsJSON != "" {
		_ = json.Unmarshal([]byte(optsJSON), &inst.Options)
	}
	inst.Position = nil
	if posJSON != "" && posJSON != "{}" {
		pos := map[string]any{}
		if err := json.Unmarshal([]byte(posJSON), &pos); err == nil && len(pos) > 0 {
			inst.Position = pos
		}
	}
	return inst, nil
}

func (s *Service) listRows() ([]Instance, error) {
	rows, err := s.st.DB().Query(`SELECT ` + instanceColumns + ` FROM widget_instances ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Instance, 0, 4)
	for rows.Next() {
		inst, err := scanInstance(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inst)
	}
	return out, rows.Err()
}

func (s *Service) getInstance(id string) (Instance, error) {
	row := s.st.DB().QueryRow(`SELECT `+instanceColumns+` FROM widget_instances WHERE id=?`, id)
	inst, err := scanInstance(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Instance{}, ErrNotFound
	}
	if err != nil {
		return Instance{}, err
	}
	return inst, nil
}

func encodeJSONMap(m map[string]any) (string, error) {
	if m == nil {
		m = map[string]any{}
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("widgets: encode json: %w", err)
	}
	return string(raw), nil
}

func (s *Service) insertRow(inst Instance) error {
	opts, err := encodeJSONMap(inst.Options)
	if err != nil {
		return err
	}
	pos, err := encodeJSONMap(inst.Position)
	if err != nil {
		return err
	}
	enabled := 0
	if inst.Enabled {
		enabled = 1
	}
	_, err = s.st.DB().Exec(`INSERT INTO widget_instances(`+instanceColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		inst.ID, inst.Kind, opts, inst.Size, inst.Theme, pos, enabled, inst.CreatedAt, inst.UpdatedAt, inst.LastRefreshAt)
	return err
}

func (s *Service) updateRow(inst Instance) error {
	opts, err := encodeJSONMap(inst.Options)
	if err != nil {
		return err
	}
	pos, err := encodeJSONMap(inst.Position)
	if err != nil {
		return err
	}
	enabled := 0
	if inst.Enabled {
		enabled = 1
	}
	res, err := s.st.DB().Exec(`UPDATE widget_instances SET kind=?, options_json=?, size=?, theme=?, position_json=?, enabled=?, updated_at=?, last_refresh_at=? WHERE id=?`,
		inst.Kind, opts, inst.Size, inst.Theme, pos, enabled, inst.UpdatedAt, inst.LastRefreshAt, inst.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) deleteRow(id string) error {
	res, err := s.st.DB().Exec(`DELETE FROM widget_instances WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) touchRefreshed(id, stamp string) error {
	_, err := s.st.DB().Exec(`UPDATE widget_instances SET last_refresh_at=? WHERE id=?`, stamp, id)
	return err
}
