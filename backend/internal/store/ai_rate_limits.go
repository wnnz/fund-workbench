package store

import (
	"context"
	"fmt"
	"time"
)

const (
	DefaultAIRateLimitWindowMinutes = 60
	DefaultAIRateLimitMaxMessages   = 30
	DefaultAIRateLimitMaxTokens     = int64(200000)
)

type AIRateLimitSettings struct {
	WindowMinutes int   `json:"windowMinutes"`
	MaxMessages   int   `json:"maxMessages"`
	MaxTokens     int64 `json:"maxTokens"`
}

type AIRateLimitUsage struct {
	MessageCount int64
	TotalTokens  int64
}

func (s *Store) GetAIRateLimitSettings(ctx context.Context) (AIRateLimitSettings, error) {
	settings := AIRateLimitSettings{
		WindowMinutes: DefaultAIRateLimitWindowMinutes,
		MaxMessages:   DefaultAIRateLimitMaxMessages,
		MaxTokens:     DefaultAIRateLimitMaxTokens,
	}
	rows, err := s.db.QueryContext(ctx, `SELECT setting_key,(setting_value #>> '{}')::bigint
		FROM system_settings WHERE setting_key IN (
			'ai_rate_limit_window_minutes','ai_rate_limit_max_messages','ai_rate_limit_max_tokens'
		)`)
	if err != nil {
		return settings, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var value int64
		if err = rows.Scan(&key, &value); err != nil {
			return settings, err
		}
		switch key {
		case "ai_rate_limit_window_minutes":
			settings.WindowMinutes = int(value)
		case "ai_rate_limit_max_messages":
			settings.MaxMessages = int(value)
		case "ai_rate_limit_max_tokens":
			settings.MaxTokens = value
		}
	}
	return settings, rows.Err()
}

func (s *Store) UpdateAIRateLimitSettings(ctx context.Context, userID string, settings AIRateLimitSettings) error {
	if settings.WindowMinutes < 1 || settings.WindowMinutes > 10080 || settings.MaxMessages < 0 || settings.MaxMessages > 10000 || settings.MaxTokens < 0 || settings.MaxTokens > 1000000000 {
		return fmt.Errorf("invalid AI rate limit settings")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	values := []struct {
		key         string
		value       int64
		description string
	}{
		{"ai_rate_limit_window_minutes", int64(settings.WindowMinutes), "AI 用户限流统计窗口，单位为分钟"},
		{"ai_rate_limit_max_messages", int64(settings.MaxMessages), "每位用户在统计窗口内最多发送的 AI 消息数，0 表示关闭"},
		{"ai_rate_limit_max_tokens", settings.MaxTokens, "每位用户在统计窗口内最多消耗的 AI Token，0 表示关闭"},
	}
	for _, item := range values {
		if _, err = tx.ExecContext(ctx, `INSERT INTO system_settings(setting_key,setting_value,description,updated_by)
			VALUES($1,to_jsonb($2::bigint),$3,$4)
			ON CONFLICT(setting_key) DO UPDATE SET setting_value=EXCLUDED.setting_value,description=EXCLUDED.description,
			updated_by=EXCLUDED.updated_by,updated_at=NOW()`, item.key, item.value, item.description, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) GetAIRateLimitUsage(ctx context.Context, userID string, since time.Time) (AIRateLimitUsage, error) {
	var usage AIRateLimitUsage
	err := s.db.QueryRowContext(ctx, `SELECT
		COUNT(*) FILTER (WHERE m.role='user'),
		COALESCE(SUM(m.total_tokens) FILTER (WHERE m.role='assistant'),0)
		FROM ai_messages m
		JOIN ai_conversations c ON c.id=m.conversation_id
		WHERE c.user_id=$1 AND m.created_at >= $2`, userID, since).Scan(&usage.MessageCount, &usage.TotalTokens)
	return usage, err
}
