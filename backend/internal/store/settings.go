package store

import (
	"context"
	"database/sql"
	"errors"
)

type SystemSettings struct {
	RegistrationEnabled bool `json:"registrationEnabled"`
}

func (s *Store) GetSystemSettings(ctx context.Context) (SystemSettings, error) {
	settings := SystemSettings{RegistrationEnabled: true}
	var enabled bool
	err := s.db.QueryRowContext(ctx, `SELECT (setting_value #>> '{}')::boolean FROM system_settings WHERE setting_key='registration_enabled'`).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	settings.RegistrationEnabled = enabled
	return settings, nil
}

func (s *Store) UpdateSystemSettings(ctx context.Context, userID string, settings SystemSettings) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO system_settings(setting_key,setting_value,description,updated_by) VALUES('registration_enabled',to_jsonb($1::boolean),'是否允许新用户通过注册页面创建账号',$2)
		ON CONFLICT(setting_key) DO UPDATE SET setting_value=EXCLUDED.setting_value,updated_by=EXCLUDED.updated_by,updated_at=NOW()`, settings.RegistrationEnabled, userID)
	return err
}
