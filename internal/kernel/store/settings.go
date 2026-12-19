package store

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var identifierRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,60}$`)
var settingKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,60}$`)

// AllSettings returns every key/value pair.
func (s *Store) AllSettings() (map[string]string, error) {
	rows, err := s.DB().Query(`SELECT key, value FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// GetSetting returns the value and whether the key exists.
func (s *Store) GetSetting(key string) (string, bool, error) {
	var v string
	err := s.DB().QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return "", false, nil
		}
		return "", false, err
	}
	return v, true, nil
}

// SetSetting validates and upserts one setting.
func (s *Store) SetSetting(key, value string) error {
	key = strings.TrimSpace(key)
	if !settingKeyRe.MatchString(key) {
		return fmt.Errorf("setting key is invalid: %q", key)
	}
	value = strings.TrimSpace(value)
	if len(value) > 8192 {
		return fmt.Errorf("setting %q value is too long", key)
	}
	if err := ValidateSetting(key, value); err != nil {
		return err
	}
	_, err := s.DB().Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?,?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`, key, value, nowUTC())
	return err
}

// SetSettings upserts several settings atomically.
func (s *Store) SetSettings(values map[string]string) error {
	for k, v := range values {
		if err := ValidateSetting(k, strings.TrimSpace(v)); err != nil {
			return err
		}
	}
	tx, err := s.DB().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowUTC()
	for k, v := range values {
		if _, err := tx.Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?,?,?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`, k, strings.TrimSpace(v), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteSetting removes a key (no error when absent).
func (s *Store) DeleteSetting(key string) error {
	_, err := s.DB().Exec(`DELETE FROM settings WHERE key=?`, key)
	return err
}

// ValidateSetting enforces validation for well-known global settings.
func ValidateSetting(key, value string) error {
	switch key {
	case "theme":
		if value != "system" && value != "light" && value != "dark" {
			return fmt.Errorf("theme must be system, light, or dark")
		}
	case "mcp_port":
		p, err := strconv.Atoi(value)
		if err != nil || p < 1024 || p > 65535 {
			return fmt.Errorf("mcp_port must be a number between 1024 and 65535")
		}
	case "mcp_read_only":
		if value != "0" && value != "1" {
			return fmt.Errorf("mcp_read_only must be 0 or 1")
		}
	case "hijri_adjustment":
		n, err := strconv.Atoi(value)
		if err != nil || n < -2 || n > 2 {
			return fmt.Errorf("hijri_adjustment must be between -2 and 2")
		}
	case "timezone":
		if value == "" {
			return fmt.Errorf("timezone is required")
		}
		if _, err := time.LoadLocation(value); err != nil {
			return fmt.Errorf("unknown timezone %q", value)
		}
		if len(value) > 64 {
			return fmt.Errorf("timezone is too long")
		}
	case "backup_retention":
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 100 {
			return fmt.Errorf("backup_retention must be between 1 and 100")
		}
	case "backup_auto_enabled", "daily_reminder_enabled":
		if value != "0" && value != "1" {
			return fmt.Errorf("%s must be 0 or 1", key)
		}
	case "backup_time", "daily_reminder_time":
		if _, err := time.Parse("15:04", value); err != nil {
			return fmt.Errorf("%s must be HH:MM", key)
		}
	case "profile_name":
		if len([]rune(value)) > 80 {
			return fmt.Errorf("profile_name is too long")
		}
	}
	return nil
}

// GetSettingDefault returns the value or fallback when absent.
func (s *Store) GetSettingDefault(key, fallback string) string {
	v, ok, err := s.GetSetting(key)
	if err != nil || !ok {
		return fallback
	}
	return v
}
