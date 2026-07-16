package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

func (s *Store) CreateJob(ctx context.Context, jobType string, payload map[string]any, createdBy *string) (domain.SyncJob, error) {
	job := domain.SyncJob{ID: uuid.NewString(), JobType: jobType, Status: "queued", Payload: payload, CreatedBy: createdBy}
	body, _ := json.Marshal(payload)
	err := s.db.QueryRowContext(ctx, `INSERT INTO sync_jobs(id,job_type,status,payload,created_by) VALUES($1,$2,$3,$4,$5) RETURNING created_at`, job.ID, job.JobType, job.Status, body, createdBy).Scan(&job.CreatedAt)
	return job, err
}

func (s *Store) UpdateJob(ctx context.Context, id, status string, progress int, message string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sync_jobs SET status=$2::varchar,progress=$3,message=$4,started_at=CASE WHEN $2::varchar='running' THEN COALESCE(started_at,NOW()) ELSE started_at END,completed_at=CASE WHEN $2::varchar IN ('completed','failed') THEN NOW() ELSE completed_at END WHERE id=$1`, id, status, progress, message)
	return err
}

func (s *Store) GetJob(ctx context.Context, id string) (domain.SyncJob, error) {
	var j domain.SyncJob
	var payload []byte
	var createdBy sql.NullString
	var started, completed sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT id,job_type,status,progress,COALESCE(message,''),payload,created_by,created_at,started_at,completed_at FROM sync_jobs WHERE id=$1`, id).Scan(&j.ID, &j.JobType, &j.Status, &j.Progress, &j.Message, &payload, &createdBy, &j.CreatedAt, &started, &completed)
	if errors.Is(err, sql.ErrNoRows) {
		return j, ErrNotFound
	}
	if err != nil {
		return j, err
	}
	_ = json.Unmarshal(payload, &j.Payload)
	if createdBy.Valid {
		j.CreatedBy = &createdBy.String
	}
	if started.Valid {
		j.StartedAt = &started.Time
	}
	if completed.Valid {
		j.CompletedAt = &completed.Time
	}
	return j, nil
}

func (s *Store) ListJobs(ctx context.Context, limit int) ([]domain.SyncJob, error) {
	if limit < 1 || limit > 100 {
		limit = 25
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM sync_jobs ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	result := make([]domain.SyncJob, 0, len(ids))
	for _, id := range ids {
		job, err := s.GetJob(ctx, id)
		if err == nil {
			result = append(result, job)
		}
	}
	return result, nil
}

func (s *Store) CleanupExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE expires_at < $1 OR revoked_at < $2`, time.Now().Add(-24*time.Hour), time.Now().Add(-30*24*time.Hour))
	return err
}
