package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/store"
)

type JobManager struct {
	store   *store.Store
	funds   *FundService
	mu      sync.Mutex
	running map[string]bool
}

func NewJobManager(store *store.Store, funds *FundService) *JobManager {
	return &JobManager{store: store, funds: funds, running: make(map[string]bool)}
}

func (j *JobManager) Enqueue(ctx context.Context, jobType string, payload map[string]any, createdBy *string) (domain.SyncJob, error) {
	job, err := j.store.CreateJob(ctx, jobType, payload, createdBy)
	if err != nil {
		return job, err
	}
	go j.run(job)
	return job, nil
}

func (j *JobManager) run(job domain.SyncJob) {
	j.mu.Lock()
	if j.hasConflict(job.JobType) {
		j.mu.Unlock()
		_ = j.store.UpdateJob(context.Background(), job.ID, "failed", 0, "同类任务正在运行")
		return
	}
	j.running[job.JobType] = true
	j.mu.Unlock()
	defer func() { j.mu.Lock(); delete(j.running, job.JobType); j.mu.Unlock() }()
	timeout := 30 * time.Minute
	if job.JobType == "refresh_all_funds" {
		timeout = 7 * 24 * time.Hour
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := j.store.UpdateJob(ctx, job.ID, "running", 1, "任务开始"); err != nil {
		slog.Error("mark job running", "job", job.ID, "error", err)
		return
	}
	progress := func(value int, message string) {
		if err := j.store.UpdateJob(context.Background(), job.ID, "running", value, message); err != nil {
			slog.Error("update job progress", "job", job.ID, "error", err)
		}
	}
	var err error
	switch job.JobType {
	case "sync_universe":
		err = j.funds.SyncUniverse(ctx, progress)
	case "sync_rankings":
		err = j.funds.SyncRankings(ctx, progress)
	case "refresh_watchlist":
		err = j.funds.RefreshWatchlist(ctx, progress)
	case "refresh_advice_candidates":
		err = j.funds.RefreshAdviceCandidates(ctx, progress)
	case "refresh_all_funds":
		err = j.funds.RefreshAllFunds(ctx, progress)
	case "refresh_fund":
		code, _ := job.Payload["code"].(string)
		if code == "" {
			err = fmt.Errorf("missing fund code")
		} else {
			err = j.funds.RefreshFund(ctx, code, progress)
		}
	default:
		err = fmt.Errorf("unknown job type %s", job.JobType)
	}
	if err != nil {
		slog.Error("background job failed", "job", job.ID, "type", job.JobType, "error", err)
		if updateErr := j.store.UpdateJob(context.Background(), job.ID, "failed", 100, err.Error()); updateErr != nil {
			slog.Error("mark job failed", "job", job.ID, "error", updateErr)
		}
		return
	}
	if err := j.store.UpdateJob(context.Background(), job.ID, "completed", 100, "任务完成"); err != nil {
		slog.Error("mark job completed", "job", job.ID, "error", err)
	}
}

func (j *JobManager) hasConflict(jobType string) bool {
	if jobType == "sync_universe" || jobType == "sync_rankings" {
		return j.running[jobType]
	}
	for runningType := range j.running {
		if runningType != "sync_universe" && runningType != "sync_rankings" {
			return true
		}
	}
	return false
}
