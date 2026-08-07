package store

import (
	"context"
	"encoding/json"
	"time"
)

type AdminLogFilter struct {
	Query     string
	UserID    string
	EventType string
	Status    string
	From      *time.Time
	To        *time.Time
	Page      int
	PageSize  int
}

type AdminLogEntry struct {
	ID               string         `json:"id"`
	EventType        string         `json:"eventType"`
	Action           string         `json:"action"`
	Status           string         `json:"status"`
	ActorUserID      string         `json:"actorUserId,omitempty"`
	ActorUsername    string         `json:"actorUsername,omitempty"`
	ActorDisplayName string         `json:"actorDisplayName,omitempty"`
	TargetType       string         `json:"targetType,omitempty"`
	TargetID         string         `json:"targetId,omitempty"`
	Message          string         `json:"message,omitempty"`
	Details          map[string]any `json:"details"`
	CreatedAt        time.Time      `json:"createdAt"`
}

type AdminLogPage struct {
	Items    []AdminLogEntry `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

const adminLogEntriesSQL = `
SELECT
    'audit:' || audit.id::text AS id,
    CASE
        WHEN audit.action LIKE 'auth.%' THEN 'auth'
        WHEN audit.action LIKE 'ai.message.%' THEN 'ai_user_message'
        WHEN audit.action LIKE 'ai.%' THEN 'ai_admin'
        WHEN audit.action LIKE 'user.%' THEN 'user'
        WHEN audit.action LIKE 'settings.%' THEN 'system'
        ELSE 'audit'
    END::text AS event_type,
    audit.action::text AS action,
    CASE WHEN audit.details->>'success' = 'false' THEN 'failed' ELSE 'success' END::text AS status,
    COALESCE(audit.actor_user_id::text, '') AS actor_user_id,
    COALESCE(actor.username, '')::text AS actor_username,
    COALESCE(actor.display_name, '')::text AS actor_display_name,
    COALESCE(audit.target_type, '')::text AS target_type,
    COALESCE(audit.target_id, '')::text AS target_id,
    COALESCE(audit.details->>'message', '')::text AS message,
    audit.details AS details,
    audit.created_at
FROM audit_logs audit
LEFT JOIN users actor ON actor.id = audit.actor_user_id

UNION ALL

SELECT
    'ai:' || message.id::text AS id,
    CASE WHEN message.role = 'user' THEN 'ai_user_message' ELSE 'ai_assistant_message' END::text AS event_type,
    ('ai.message.' || message.role)::text AS action,
    message.status::text AS status,
    conversation.user_id::text AS actor_user_id,
    actor.username::text AS actor_username,
    actor.display_name::text AS actor_display_name,
    'ai_conversation'::text AS target_type,
    conversation.id::text AS target_id,
    message.content::text AS message,
    jsonb_strip_nulls(jsonb_build_object(
        'conversationTitle', conversation.title,
        'portfolioName', NULLIF(conversation.portfolio_name, ''),
        'providerName', conversation.provider_name,
        'model', conversation.model,
        'targetSnapshot', NULLIF(message.target_snapshot, '{}'::jsonb),
        'inputTokens', CASE WHEN message.role = 'assistant' THEN message.input_tokens ELSE NULL END,
        'outputTokens', CASE WHEN message.role = 'assistant' THEN message.output_tokens ELSE NULL END,
        'totalTokens', CASE WHEN message.role = 'assistant' THEN message.total_tokens ELSE NULL END,
        'tokenUsageEstimated', CASE WHEN message.role = 'assistant' THEN message.token_usage_estimated ELSE NULL END,
        'errorCode', NULLIF(message.error_code, '')
    )) AS details,
    message.created_at
FROM ai_messages message
JOIN ai_conversations conversation ON conversation.id = message.conversation_id
JOIN users actor ON actor.id = conversation.user_id

UNION ALL

SELECT
    'job:' || job.id::text AS id,
    'sync_job'::text AS event_type,
    ('sync.' || job.job_type)::text AS action,
    job.status::text AS status,
    COALESCE(job.created_by::text, '') AS actor_user_id,
    COALESCE(actor.username, '')::text AS actor_username,
    COALESCE(actor.display_name, '')::text AS actor_display_name,
    'sync_job'::text AS target_type,
    job.id::text AS target_id,
    COALESCE(job.message, '')::text AS message,
    job.payload || jsonb_strip_nulls(jsonb_build_object(
        'progress', job.progress,
        'startedAt', job.started_at,
        'completedAt', job.completed_at
    )) AS details,
    job.created_at
FROM sync_jobs job
LEFT JOIN users actor ON actor.id = job.created_by
`

const adminLogWhereSQL = `
WHERE ($1 = '' OR CONCAT_WS(' ', entry.actor_username, entry.actor_display_name, entry.action,
        entry.target_type, entry.target_id, entry.message, entry.details::text) ILIKE '%' || $1 || '%')
  AND ($2 = '' OR entry.actor_user_id = $2)
  AND ($3 = '' OR entry.event_type = $3)
  AND ($4 = '' OR entry.status = $4)
  AND ($5::timestamptz IS NULL OR entry.created_at >= $5)
  AND ($6::timestamptz IS NULL OR entry.created_at <= $6)
`

func (s *Store) ListAdminLogs(ctx context.Context, filter AdminLogFilter) (AdminLogPage, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 30
	}
	args := []any{filter.Query, filter.UserID, filter.EventType, filter.Status, filter.From, filter.To}
	result := AdminLogPage{Items: []AdminLogEntry{}, Page: filter.Page, PageSize: filter.PageSize}
	countSQL := `WITH entries AS (` + adminLogEntriesSQL + `) SELECT COUNT(*) FROM entries entry ` + adminLogWhereSQL
	if err := s.db.QueryRowContext(ctx, countSQL, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	listSQL := `WITH entries AS (` + adminLogEntriesSQL + `)
		SELECT entry.id,entry.event_type,entry.action,entry.status,entry.actor_user_id,
		       entry.actor_username,entry.actor_display_name,entry.target_type,entry.target_id,
		       entry.message,entry.details,entry.created_at
		FROM entries entry ` + adminLogWhereSQL + ` ORDER BY entry.created_at DESC,entry.id DESC LIMIT $7 OFFSET $8`
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := s.db.QueryContext(ctx, listSQL, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var item AdminLogEntry
		var details []byte
		if err = rows.Scan(&item.ID, &item.EventType, &item.Action, &item.Status, &item.ActorUserID,
			&item.ActorUsername, &item.ActorDisplayName, &item.TargetType, &item.TargetID,
			&item.Message, &details, &item.CreatedAt); err != nil {
			return result, err
		}
		item.Details = map[string]any{}
		_ = json.Unmarshal(details, &item.Details)
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}
